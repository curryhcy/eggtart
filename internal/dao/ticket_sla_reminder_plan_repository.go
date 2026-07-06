package dao

import (
	"context"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TicketSlaReminderPlanRepository interface {
	CreateBatchIgnoreDuplicate(ctx context.Context, rows []model.TicketSlaReminderPlan) error
	FindOpenByMatchID(ctx context.Context, matchID uint64) ([]model.TicketSlaReminderPlan, error)
	FindOpenByMatchMetric(ctx context.Context, matchID uint64, metricType string) ([]model.TicketSlaReminderPlan, error)
	ExistsByMatchMetricIndex(ctx context.Context, matchID uint64, metricType string, reminderIndex int) (bool, error)
	FindByID(ctx context.Context, planID uint64) (*model.TicketSlaReminderPlan, error)
	ClaimRunnable(ctx context.Context, limit int, worker string, lockedAt time.Time) ([]model.TicketSlaReminderPlan, error)
	ReleaseStaleProcessing(ctx context.Context, before time.Time, limit int) (int64, error)
	MarkSent(ctx context.Context, planID uint64, sentAt time.Time) error
	MarkRetry(ctx context.Context, planID uint64, lastError string, nextRunAt time.Time) error
	MarkFailed(ctx context.Context, planID uint64, lastError string) error
	MarkCanceled(ctx context.Context, planID uint64, reason string) error
	MarkPaused(ctx context.Context, planID uint64, pausedAt time.Time) error
	CancelOpenByMatchID(ctx context.Context, matchID uint64, reason string) error
	CancelOpenByMatchMetric(ctx context.Context, matchID uint64, metricType string, reason string) error
	PauseOpenByMatchID(ctx context.Context, matchID uint64, pausedAt time.Time) error
	ResumePausedByMatchID(ctx context.Context, matchID uint64, resumedAt time.Time) error
}

type ticketSlaReminderPlanRepository struct {
	db *gorm.DB
}

func NewTicketSlaReminderPlanRepository(db *gorm.DB) TicketSlaReminderPlanRepository {
	return &ticketSlaReminderPlanRepository{db: db}
}

func (r *ticketSlaReminderPlanRepository) CreateBatchIgnoreDuplicate(ctx context.Context, rows []model.TicketSlaReminderPlan) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		DoUpdates: clause.Assignments(map[string]any{"updated_at": gorm.Expr("updated_at")}),
	}).Create(&rows).Error
}

func (r *ticketSlaReminderPlanRepository) FindOpenByMatchID(ctx context.Context, matchID uint64) ([]model.TicketSlaReminderPlan, error) {
	var rows []model.TicketSlaReminderPlan
	err := r.db.WithContext(ctx).
		Where("sla_match_id = ? AND is_deleted = 0", matchID).
		Where("status IN ?", openTicketSlaReminderPlanStatuses()).
		Find(&rows).Error
	return rows, err
}

func (r *ticketSlaReminderPlanRepository) FindOpenByMatchMetric(ctx context.Context, matchID uint64, metricType string) ([]model.TicketSlaReminderPlan, error) {
	var rows []model.TicketSlaReminderPlan
	err := r.db.WithContext(ctx).
		Where("sla_match_id = ? AND metric_type = ? AND is_deleted = 0", matchID, metricType).
		Where("status IN ?", openTicketSlaReminderPlanStatuses()).
		Find(&rows).Error
	return rows, err
}

func (r *ticketSlaReminderPlanRepository) ExistsByMatchMetricIndex(ctx context.Context, matchID uint64, metricType string, reminderIndex int) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.TicketSlaReminderPlan{}).
		Where("sla_match_id = ? AND metric_type = ? AND reminder_index = ? AND is_deleted = 0", matchID, metricType, reminderIndex).
		Count(&count).Error
	return count > 0, err
}

func (r *ticketSlaReminderPlanRepository) FindByID(ctx context.Context, planID uint64) (*model.TicketSlaReminderPlan, error) {
	var row model.TicketSlaReminderPlan
	err := r.db.WithContext(ctx).
		Where("id = ? AND is_deleted = 0", planID).
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *ticketSlaReminderPlanRepository) ClaimRunnable(ctx context.Context, limit int, worker string, lockedAt time.Time) ([]model.TicketSlaReminderPlan, error) {
	if limit <= 0 {
		return nil, nil
	}
	var rows []model.TicketSlaReminderPlan
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND next_run_at <= ? AND scheduled_at <= ? AND is_deleted = 0",
				model.TicketSlaReminderPlanStatusPending, lockedAt, lockedAt).
			Order("scheduled_at ASC, id ASC").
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
		return tx.Model(&model.TicketSlaReminderPlan{}).
			Where("id IN ? AND status = ?", ids, model.TicketSlaReminderPlanStatusPending).
			Updates(map[string]any{
				"status":    model.TicketSlaReminderPlanStatusProcessing,
				"locked_at": lockedAt,
				"locked_by": worker,
				"attempts":  gorm.Expr("attempts + 1"),
			}).Error
	})
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].Status = model.TicketSlaReminderPlanStatusProcessing
		rows[i].LockedAt = &lockedAt
		rows[i].LockedBy = &worker
		rows[i].Attempts++
	}
	return rows, nil
}

func (r *ticketSlaReminderPlanRepository) ReleaseStaleProcessing(ctx context.Context, before time.Time, limit int) (int64, error) {
	if limit <= 0 {
		return 0, nil
	}
	var rows []model.TicketSlaReminderPlan
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND locked_at < ? AND is_deleted = 0", model.TicketSlaReminderPlanStatusProcessing, before).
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
		return tx.Model(&model.TicketSlaReminderPlan{}).
			Where("id IN ? AND status = ?", ids, model.TicketSlaReminderPlanStatusProcessing).
			Updates(map[string]any{
				"status":      model.TicketSlaReminderPlanStatusPending,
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

func (r *ticketSlaReminderPlanRepository) MarkSent(ctx context.Context, planID uint64, sentAt time.Time) error {
	return r.updateByID(ctx, planID, []string{model.TicketSlaReminderPlanStatusProcessing}, map[string]any{
		"status":     model.TicketSlaReminderPlanStatusSent,
		"sent_at":    sentAt,
		"locked_at":  nil,
		"locked_by":  nil,
		"last_error": nil,
	})
}

func (r *ticketSlaReminderPlanRepository) MarkRetry(ctx context.Context, planID uint64, lastError string, nextRunAt time.Time) error {
	return r.updateByID(ctx, planID, []string{model.TicketSlaReminderPlanStatusProcessing}, map[string]any{
		"status":      model.TicketSlaReminderPlanStatusPending,
		"last_error":  lastError,
		"next_run_at": nextRunAt,
		"locked_at":   nil,
		"locked_by":   nil,
	})
}

func (r *ticketSlaReminderPlanRepository) MarkFailed(ctx context.Context, planID uint64, lastError string) error {
	return r.updateByID(ctx, planID, []string{model.TicketSlaReminderPlanStatusProcessing}, map[string]any{
		"status":     model.TicketSlaReminderPlanStatusFailed,
		"last_error": lastError,
		"locked_at":  nil,
		"locked_by":  nil,
	})
}

func (r *ticketSlaReminderPlanRepository) MarkCanceled(ctx context.Context, planID uint64, reason string) error {
	return r.updateByID(ctx, planID, openTicketSlaReminderPlanStatuses(), map[string]any{
		"status":          model.TicketSlaReminderPlanStatusCanceled,
		"canceled_reason": reason,
		"locked_at":       nil,
		"locked_by":       nil,
	})
}

func (r *ticketSlaReminderPlanRepository) MarkPaused(ctx context.Context, planID uint64, pausedAt time.Time) error {
	return r.updateByID(ctx, planID, []string{model.TicketSlaReminderPlanStatusProcessing}, map[string]any{
		"status":    model.TicketSlaReminderPlanStatusPaused,
		"paused_at": pausedAt,
		"locked_at": nil,
		"locked_by": nil,
	})
}

func (r *ticketSlaReminderPlanRepository) CancelOpenByMatchID(ctx context.Context, matchID uint64, reason string) error {
	return r.db.WithContext(ctx).Model(&model.TicketSlaReminderPlan{}).
		Where("sla_match_id = ? AND status IN ? AND is_deleted = 0", matchID, openTicketSlaReminderPlanStatuses()).
		Updates(map[string]any{
			"status":          model.TicketSlaReminderPlanStatusCanceled,
			"canceled_reason": reason,
			"locked_at":       nil,
			"locked_by":       nil,
		}).Error
}

func (r *ticketSlaReminderPlanRepository) CancelOpenByMatchMetric(ctx context.Context, matchID uint64, metricType string, reason string) error {
	return r.db.WithContext(ctx).Model(&model.TicketSlaReminderPlan{}).
		Where("sla_match_id = ? AND metric_type = ? AND status IN ? AND is_deleted = 0", matchID, metricType, openTicketSlaReminderPlanStatuses()).
		Updates(map[string]any{
			"status":          model.TicketSlaReminderPlanStatusCanceled,
			"canceled_reason": reason,
			"locked_at":       nil,
			"locked_by":       nil,
		}).Error
}

func (r *ticketSlaReminderPlanRepository) PauseOpenByMatchID(ctx context.Context, matchID uint64, pausedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&model.TicketSlaReminderPlan{}).
		Where("sla_match_id = ? AND status IN ? AND is_deleted = 0", matchID, []string{
			model.TicketSlaReminderPlanStatusPending,
			model.TicketSlaReminderPlanStatusProcessing,
		}).
		Updates(map[string]any{
			"status":    model.TicketSlaReminderPlanStatusPaused,
			"paused_at": pausedAt,
			"locked_at": nil,
			"locked_by": nil,
		}).Error
}

func (r *ticketSlaReminderPlanRepository) ResumePausedByMatchID(ctx context.Context, matchID uint64, resumedAt time.Time) error {
	var rows []model.TicketSlaReminderPlan
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("sla_match_id = ? AND status = ? AND paused_at IS NOT NULL AND is_deleted = 0",
				matchID, model.TicketSlaReminderPlanStatusPaused).
			Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			pausedSeconds := int(resumedAt.Sub(*row.PausedAt).Seconds())
			if pausedSeconds < 0 {
				pausedSeconds = 0
			}
			scheduledAt := row.ScheduledAt.Add(time.Duration(pausedSeconds) * time.Second)
			if err := tx.Model(&model.TicketSlaReminderPlan{}).
				Where("id = ? AND status = ?", row.ID, model.TicketSlaReminderPlanStatusPaused).
				Updates(map[string]any{
					"status":       model.TicketSlaReminderPlanStatusPending,
					"paused_at":    nil,
					"scheduled_at": scheduledAt,
					"next_run_at":  scheduledAt,
					"locked_at":    nil,
					"locked_by":    nil,
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ticketSlaReminderPlanRepository) updateByID(ctx context.Context, planID uint64, allowedStatuses []string, updates map[string]any) error {
	db := r.db.WithContext(ctx).
		Model(&model.TicketSlaReminderPlan{}).
		Where("id = ? AND is_deleted = 0", planID)
	if len(allowedStatuses) > 0 {
		db = db.Where("status IN ?", allowedStatuses)
	}
	res := db.Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrConcurrentStateChanged
	}
	return nil
}

func openTicketSlaReminderPlanStatuses() []string {
	return []string{
		model.TicketSlaReminderPlanStatusPending,
		model.TicketSlaReminderPlanStatusProcessing,
		model.TicketSlaReminderPlanStatusPaused,
	}
}
