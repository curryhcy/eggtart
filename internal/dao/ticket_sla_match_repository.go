package dao

import (
	"context"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TicketSlaMatchRepository interface {
	FindByID(ctx context.Context, id uint64) (*model.TicketSlaMatch, error)
	FindCurrentByTicketID(ctx context.Context, ticketID uint64) (*model.TicketSlaMatch, error)
	FindCurrentByTicketIDForUpdate(ctx context.Context, ticketID uint64) (*model.TicketSlaMatch, error)
	FindCurrentByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatch, error)
	FindLatestByTicketID(ctx context.Context, ticketID uint64) (*model.TicketSlaMatch, error)
	ListCurrentMatchedForReminderCompensation(ctx context.Context, afterID uint64, limit int) ([]model.TicketSlaMatch, error)
	ListPriorityRematchCompensationCandidates(ctx context.Context, limit int) ([]model.Ticket, error)
	ListReactivationCompensationCandidates(ctx context.Context, limit int) ([]model.Ticket, error)
	FindBySourceTaskID(ctx context.Context, sourceTaskID uint64) (*model.TicketSlaMatch, error)
	FindByTicketRound(ctx context.Context, ticketID uint64, slaRound int) (*model.TicketSlaMatch, error)
	Create(ctx context.Context, row *model.TicketSlaMatch) error
	SupersedeCurrentByID(ctx context.Context, id uint64, supersededAt time.Time, operatorID uint64) (bool, error)
	UpdateByID(ctx context.Context, id uint64, updates map[string]any) error
}

type ticketSlaMatchRepository struct {
	db *gorm.DB
}

func NewTicketSlaMatchRepository(db *gorm.DB) TicketSlaMatchRepository {
	return &ticketSlaMatchRepository{db: db}
}

func (r *ticketSlaMatchRepository) FindByID(ctx context.Context, id uint64) (*model.TicketSlaMatch, error) {
	var row model.TicketSlaMatch
	if err := r.db.WithContext(ctx).
		Where("id = ? AND is_deleted = 0", id).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ticketSlaMatchRepository) FindCurrentByTicketID(ctx context.Context, ticketID uint64) (*model.TicketSlaMatch, error) {
	var row model.TicketSlaMatch
	if err := r.db.WithContext(ctx).
		Where("ticket_id = ? AND current_ticket_key = ? AND is_deleted = 0", ticketID, ticketID).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ticketSlaMatchRepository) FindCurrentByTicketIDForUpdate(ctx context.Context, ticketID uint64) (*model.TicketSlaMatch, error) {
	var row model.TicketSlaMatch
	if err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("ticket_id = ? AND current_ticket_key = ? AND is_deleted = 0", ticketID, ticketID).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ticketSlaMatchRepository) FindCurrentByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatch, error) {
	out := make(map[uint64]*model.TicketSlaMatch, len(ticketIDs))
	if len(ticketIDs) == 0 {
		return out, nil
	}

	var rows []model.TicketSlaMatch
	if err := r.db.WithContext(ctx).
		Where("ticket_id IN ? AND current_ticket_key = ticket_id AND is_deleted = 0", ticketIDs).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		row := rows[i]
		out[row.TicketID] = &row
	}
	return out, nil
}

func (r *ticketSlaMatchRepository) FindLatestByTicketID(ctx context.Context, ticketID uint64) (*model.TicketSlaMatch, error) {
	var row model.TicketSlaMatch
	if err := r.db.WithContext(ctx).
		Where("ticket_id = ? AND is_deleted = 0", ticketID).
		Order("sla_round DESC, id DESC").
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ticketSlaMatchRepository) ListCurrentMatchedForReminderCompensation(ctx context.Context, afterID uint64, limit int) ([]model.TicketSlaMatch, error) {
	if limit <= 0 {
		return []model.TicketSlaMatch{}, nil
	}
	rows := make([]model.TicketSlaMatch, 0, limit)
	query := r.currentMatchedReminderCompensationQuery(ctx)
	if afterID > 0 {
		query = query.Where("id > ?", afterID)
	}
	if err := query.
		Order("id ASC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	if afterID == 0 || len(rows) >= limit {
		return rows, nil
	}

	wrappedRows := make([]model.TicketSlaMatch, 0, limit-len(rows))
	if err := r.currentMatchedReminderCompensationQuery(ctx).
		Where("id <= ?", afterID).
		Order("id ASC").
		Limit(limit - len(rows)).
		Find(&wrappedRows).Error; err != nil {
		return nil, err
	}
	rows = append(rows, wrappedRows...)
	return rows, nil
}

func (r *ticketSlaMatchRepository) ListPriorityRematchCompensationCandidates(ctx context.Context, limit int) ([]model.Ticket, error) {
	if limit <= 0 {
		return []model.Ticket{}, nil
	}
	var rows []model.Ticket
	query, args := priorityRematchCompensationCandidatesQuery(limit)
	err := r.db.WithContext(ctx).
		Raw(query, args...).
		Scan(&rows).Error
	return rows, err
}

func priorityRematchCompensationCandidatesQuery(limit int) (string, []any) {
	return `
SELECT t.*
FROM t_ticket t
JOIN t_ticket_sla_match m
  ON m.ticket_id = t.id
 AND m.current_ticket_key = t.id
 AND m.round_status = ?
 AND m.is_deleted = 0
WHERE t.is_deleted = 0
  AND t.sla_applicable = 1
  AND t.status <> ?
  AND t.priority_level > COALESCE(m.to_priority_level, m.sla_rule_urgency, 0)
  AND NOT EXISTS (
    SELECT 1
    FROM t_ticket_sla_match_task task
    WHERE task.ticket_id = t.id
      AND task.task_type = ?
      AND task.status IN ?
  )
  AND NOT EXISTS (
    SELECT 1
    FROM t_ticket_sla_match_task task
    WHERE task.ticket_id = t.id
      AND task.task_type = ?
      AND task.current_match_id = m.id
      AND task.to_priority_level = t.priority_level
      AND task.status = ?
  )
ORDER BY t.id ASC
LIMIT ?`,
		[]any{
			model.TicketSlaRoundStatusActive,
			model.TicketStatusClosed,
			model.TicketSlaTaskTypePriorityUpgradeRematch,
			[]string{model.TicketSlaTaskStatusPending, model.TicketSlaTaskStatusProcessing},
			model.TicketSlaTaskTypePriorityUpgradeRematch,
			model.TicketSlaTaskStatusNoRuleKeepOriginal,
			limit,
		}
}

func (r *ticketSlaMatchRepository) ListReactivationCompensationCandidates(ctx context.Context, limit int) ([]model.Ticket, error) {
	if limit <= 0 {
		return []model.Ticket{}, nil
	}
	var rows []model.Ticket
	err := r.db.WithContext(ctx).
		Raw(`
SELECT t.*
FROM t_ticket t
WHERE t.is_deleted = 0
  AND t.sla_applicable = 1
  AND t.status <> ?
  AND NOT EXISTS (
    SELECT 1
    FROM t_ticket_sla_match m
    WHERE m.ticket_id = t.id
      AND m.current_ticket_key = t.id
      AND m.is_deleted = 0
  )
  AND EXISTS (
    SELECT 1
    FROM t_ticket_sla_match old_m
    WHERE old_m.ticket_id = t.id
      AND old_m.is_deleted = 0
  )
  AND NOT EXISTS (
    SELECT 1
    FROM t_ticket_sla_match_task task
    WHERE task.ticket_id = t.id
      AND task.task_type = ?
      AND task.status IN ?
  )
ORDER BY t.id ASC
LIMIT ?`,
			model.TicketStatusClosed,
			model.TicketSlaTaskTypeReactivateRematch,
			[]string{model.TicketSlaTaskStatusPending, model.TicketSlaTaskStatusProcessing},
			limit,
		).
		Scan(&rows).Error
	return rows, err
}

func (r *ticketSlaMatchRepository) currentMatchedReminderCompensationQuery(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).
		Where("current_ticket_key = ticket_id AND round_status = ? AND match_status = ? AND is_deleted = 0",
			model.TicketSlaRoundStatusActive, model.TicketSlaMatchStatusMatched).
		Where(`(
			(first_response_start_at IS NOT NULL AND first_response_due_at IS NOT NULL AND first_response_finished_at IS NULL AND first_response_final_status IS NULL)
			OR
			(handling_start_at IS NOT NULL AND handling_due_at IS NOT NULL AND handling_finished_at IS NULL AND handling_final_status IS NULL)
		)`)
}

func (r *ticketSlaMatchRepository) FindBySourceTaskID(ctx context.Context, sourceTaskID uint64) (*model.TicketSlaMatch, error) {
	var row model.TicketSlaMatch
	if err := r.db.WithContext(ctx).
		Where("source_task_id = ? AND is_deleted = 0", sourceTaskID).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ticketSlaMatchRepository) FindByTicketRound(ctx context.Context, ticketID uint64, slaRound int) (*model.TicketSlaMatch, error) {
	var row model.TicketSlaMatch
	if err := r.db.WithContext(ctx).
		Where("ticket_id = ? AND sla_round = ? AND is_deleted = 0", ticketID, slaRound).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ticketSlaMatchRepository) Create(ctx context.Context, row *model.TicketSlaMatch) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *ticketSlaMatchRepository) SupersedeCurrentByID(ctx context.Context, id uint64, supersededAt time.Time, operatorID uint64) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&model.TicketSlaMatch{}).
		Where("id = ? AND current_ticket_key IS NOT NULL AND round_status = ? AND is_deleted = 0", id, model.TicketSlaRoundStatusActive).
		Updates(map[string]any{
			"current_ticket_key": nil,
			"round_status":       model.TicketSlaRoundStatusSuperseded,
			"superseded_at":      supersededAt,
			"updated_by":         operatorID,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *ticketSlaMatchRepository) UpdateByID(ctx context.Context, id uint64, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&model.TicketSlaMatch{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates).Error
}
