package dao

import (
	"context"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TicketSlaMatchTaskRepository interface {
	Create(ctx context.Context, row *model.TicketSlaMatchTask) error
	FindLatestByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatchTask, error)
	ClaimRunnable(ctx context.Context, limit int, worker string, lockedAt time.Time) ([]model.TicketSlaMatchTask, error)
	ReleaseStaleProcessing(ctx context.Context, before time.Time, limit int) (int64, error)
	MarkMatched(ctx context.Context, taskID uint64, matchID uint64) error
	MarkUnmatched(ctx context.Context, taskID uint64, matchID uint64) error
	MarkCanceled(ctx context.Context, taskID uint64, reason string) error
	MarkNoRuleKeepOriginal(ctx context.Context, taskID uint64, matchID uint64) error
	ReviveFailedByIdempotencyKey(ctx context.Context, idempotencyKey string, nextRunAt time.Time) (bool, error)
	ExistsOpenByTicketAndType(ctx context.Context, ticketID uint64, taskType string) (bool, error)
	MarkRetry(ctx context.Context, taskID uint64, lastError string, nextRunAt time.Time) error
	MarkFailed(ctx context.Context, taskID uint64, lastError string, nextRunAt time.Time) error
}

type ticketSlaMatchTaskRepository struct {
	db *gorm.DB
}

func NewTicketSlaMatchTaskRepository(db *gorm.DB) TicketSlaMatchTaskRepository {
	return &ticketSlaMatchTaskRepository{db: db}
}

func (r *ticketSlaMatchTaskRepository) Create(ctx context.Context, row *model.TicketSlaMatchTask) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *ticketSlaMatchTaskRepository) FindLatestByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64]*model.TicketSlaMatchTask, error) {
	out := make(map[uint64]*model.TicketSlaMatchTask, len(ticketIDs))
	if len(ticketIDs) == 0 {
		return out, nil
	}

	var rows []model.TicketSlaMatchTask
	if err := r.db.WithContext(ctx).
		Where("ticket_id IN ? AND task_type = ?", ticketIDs, model.TicketSlaTaskTypeInitialMatch).
		Order("created_at DESC, id DESC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		row := rows[i]
		if _, exists := out[row.TicketID]; exists {
			continue
		}
		out[row.TicketID] = &row
	}
	return out, nil
}

func (r *ticketSlaMatchTaskRepository) ClaimRunnable(ctx context.Context, limit int, worker string, lockedAt time.Time) ([]model.TicketSlaMatchTask, error) {
	if limit <= 0 {
		return nil, nil
	}

	var rows []model.TicketSlaMatchTask
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND next_run_at <= ?", model.TicketSlaTaskStatusPending, lockedAt).
			Order("match_priority DESC, created_at ASC, id ASC").
			Limit(limit).
			Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]uint64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		return tx.Model(&model.TicketSlaMatchTask{}).
			Where("id IN ? AND status = ?", ids, model.TicketSlaTaskStatusPending).
			Updates(map[string]any{
				"status":    model.TicketSlaTaskStatusProcessing,
				"locked_at": lockedAt,
				"locked_by": worker,
				"attempts":  gorm.Expr("attempts + 1"),
			}).Error
	})
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Status = model.TicketSlaTaskStatusProcessing
		rows[i].LockedAt = &lockedAt
		rows[i].LockedBy = &worker
		rows[i].Attempts++
	}
	return rows, nil
}

func (r *ticketSlaMatchTaskRepository) ReleaseStaleProcessing(ctx context.Context, before time.Time, limit int) (int64, error) {
	if limit <= 0 {
		return 0, nil
	}

	var rows []model.TicketSlaMatchTask
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND locked_at < ?", model.TicketSlaTaskStatusProcessing, before).
			Order("locked_at ASC, id ASC").
			Limit(limit).
			Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		ids := make([]uint64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		return tx.Model(&model.TicketSlaMatchTask{}).
			Where("id IN ? AND status = ?", ids, model.TicketSlaTaskStatusProcessing).
			Updates(map[string]any{
				"status":      model.TicketSlaTaskStatusPending,
				"locked_at":   nil,
				"locked_by":   nil,
				"next_run_at": time.Now(),
			}).Error
	})
	if err != nil {
		return 0, err
	}
	return int64(len(rows)), nil
}

func (r *ticketSlaMatchTaskRepository) MarkMatched(ctx context.Context, taskID uint64, matchID uint64) error {
	return r.markCompleted(ctx, taskID, model.TicketSlaTaskStatusMatched, matchID)
}

func (r *ticketSlaMatchTaskRepository) MarkUnmatched(ctx context.Context, taskID uint64, matchID uint64) error {
	return r.markCompleted(ctx, taskID, model.TicketSlaTaskStatusUnmatched, matchID)
}

func (r *ticketSlaMatchTaskRepository) MarkCanceled(ctx context.Context, taskID uint64, reason string) error {
	result := r.db.WithContext(ctx).
		Model(&model.TicketSlaMatchTask{}).
		Where("id = ? AND status = ?", taskID, model.TicketSlaTaskStatusProcessing).
		Updates(map[string]any{
			"status":     model.TicketSlaTaskStatusCanceled,
			"last_error": reason,
			"locked_at":  nil,
			"locked_by":  nil,
		})
	return ticketSlaMatchTaskUpdateResult(result)
}

func (r *ticketSlaMatchTaskRepository) MarkNoRuleKeepOriginal(ctx context.Context, taskID uint64, matchID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&model.TicketSlaMatchTask{}).
		Where("id = ? AND status = ?", taskID, model.TicketSlaTaskStatusProcessing).
		Updates(map[string]any{
			"status":          model.TicketSlaTaskStatusNoRuleKeepOriginal,
			"result_match_id": matchID,
			"locked_at":       nil,
			"locked_by":       nil,
			"last_error":      nil,
		})
	return ticketSlaMatchTaskUpdateResult(result)
}

func (r *ticketSlaMatchTaskRepository) ReviveFailedByIdempotencyKey(ctx context.Context, idempotencyKey string, nextRunAt time.Time) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&model.TicketSlaMatchTask{}).
		Where("idempotency_key = ? AND status = ?", idempotencyKey, model.TicketSlaTaskStatusFailed).
		Updates(map[string]any{
			"status":      model.TicketSlaTaskStatusPending,
			"attempts":    0,
			"next_run_at": nextRunAt,
			"locked_at":   nil,
			"locked_by":   nil,
			"last_error":  nil,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *ticketSlaMatchTaskRepository) ExistsOpenByTicketAndType(ctx context.Context, ticketID uint64, taskType string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.TicketSlaMatchTask{}).
		Where("ticket_id = ? AND task_type = ? AND status IN ?", ticketID, taskType, []string{
			model.TicketSlaTaskStatusPending,
			model.TicketSlaTaskStatusProcessing,
		}).
		Count(&count).Error
	return count > 0, err
}

func (r *ticketSlaMatchTaskRepository) markCompleted(ctx context.Context, taskID uint64, status string, matchID uint64) error {
	result := r.db.WithContext(ctx).
		Model(&model.TicketSlaMatchTask{}).
		Where("id = ? AND status = ?", taskID, model.TicketSlaTaskStatusProcessing).
		Updates(map[string]any{
			"status":          status,
			"result_match_id": matchID,
			"locked_at":       nil,
			"locked_by":       nil,
			"last_error":      nil,
		})
	return ticketSlaMatchTaskUpdateResult(result)
}

func (r *ticketSlaMatchTaskRepository) MarkRetry(ctx context.Context, taskID uint64, lastError string, nextRunAt time.Time) error {
	return r.markFailure(ctx, taskID, model.TicketSlaTaskStatusPending, lastError, nextRunAt)
}

func (r *ticketSlaMatchTaskRepository) MarkFailed(ctx context.Context, taskID uint64, lastError string, nextRunAt time.Time) error {
	return r.markFailure(ctx, taskID, model.TicketSlaTaskStatusFailed, lastError, nextRunAt)
}

func (r *ticketSlaMatchTaskRepository) markFailure(ctx context.Context, taskID uint64, status string, lastError string, nextRunAt time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&model.TicketSlaMatchTask{}).
		Where("id = ? AND status = ?", taskID, model.TicketSlaTaskStatusProcessing).
		Updates(map[string]any{
			"status":      status,
			"last_error":  lastError,
			"next_run_at": nextRunAt,
			"locked_at":   nil,
			"locked_by":   nil,
		})
	return ticketSlaMatchTaskUpdateResult(result)
}

func ticketSlaMatchTaskUpdateResult(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrConcurrentStateChanged
	}
	return nil
}
