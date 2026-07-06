package dao

import (
	"context"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TicketSlaReminderDeliveryRepository interface {
	CreateBatchIgnoreDuplicate(ctx context.Context, rows []model.TicketSlaReminderDelivery) error
	ListByPlanID(ctx context.Context, planID uint64) ([]model.TicketSlaReminderDelivery, error)
	MarkSending(ctx context.Context, deliveryID uint64, worker string, lockedAt time.Time) error
	MarkSent(ctx context.Context, deliveryID uint64, sentAt time.Time) error
	MarkRetry(ctx context.Context, deliveryID uint64, lastError string, nextRetryAt time.Time) error
	MarkFailed(ctx context.Context, deliveryID uint64, lastError string) error
	MarkCanceled(ctx context.Context, deliveryID uint64, reason string) error
	CancelOpenByPlanID(ctx context.Context, planID uint64, reason string) error
	ReleaseStaleSending(ctx context.Context, before time.Time, limit int) (int64, error)
}

type ticketSlaReminderDeliveryRepository struct {
	db *gorm.DB
}

func NewTicketSlaReminderDeliveryRepository(db *gorm.DB) TicketSlaReminderDeliveryRepository {
	return &ticketSlaReminderDeliveryRepository{db: db}
}

func (r *ticketSlaReminderDeliveryRepository) CreateBatchIgnoreDuplicate(ctx context.Context, rows []model.TicketSlaReminderDelivery) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		DoUpdates: clause.Assignments(map[string]any{"updated_at": gorm.Expr("updated_at")}),
	}).Create(&rows).Error
}

func (r *ticketSlaReminderDeliveryRepository) ListByPlanID(ctx context.Context, planID uint64) ([]model.TicketSlaReminderDelivery, error) {
	var rows []model.TicketSlaReminderDelivery
	err := r.db.WithContext(ctx).
		Where("reminder_plan_id = ? AND is_deleted = 0", planID).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *ticketSlaReminderDeliveryRepository) MarkSending(ctx context.Context, deliveryID uint64, worker string, lockedAt time.Time) error {
	res := r.db.WithContext(ctx).Model(&model.TicketSlaReminderDelivery{}).
		Where("id = ? AND status = ? AND is_deleted = 0", deliveryID, model.TicketSlaReminderDeliveryStatusPending).
		Updates(map[string]any{
			"status":    model.TicketSlaReminderDeliveryStatusSending,
			"locked_at": lockedAt,
			"locked_by": worker,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrConcurrentStateChanged
	}
	return nil
}

func (r *ticketSlaReminderDeliveryRepository) MarkSent(ctx context.Context, deliveryID uint64, sentAt time.Time) error {
	return r.updateByID(ctx, deliveryID, []string{model.TicketSlaReminderDeliveryStatusSending}, map[string]any{
		"status":     model.TicketSlaReminderDeliveryStatusSent,
		"sent_at":    sentAt,
		"locked_at":  nil,
		"locked_by":  nil,
		"last_error": nil,
	})
}

func (r *ticketSlaReminderDeliveryRepository) MarkRetry(ctx context.Context, deliveryID uint64, lastError string, nextRetryAt time.Time) error {
	return r.updateByID(ctx, deliveryID, []string{model.TicketSlaReminderDeliveryStatusSending}, map[string]any{
		"status":        model.TicketSlaReminderDeliveryStatusPending,
		"last_error":    lastError,
		"next_retry_at": nextRetryAt,
		"retry_count":   gorm.Expr("retry_count + 1"),
		"locked_at":     nil,
		"locked_by":     nil,
	})
}

func (r *ticketSlaReminderDeliveryRepository) MarkFailed(ctx context.Context, deliveryID uint64, lastError string) error {
	return r.updateByID(ctx, deliveryID, []string{model.TicketSlaReminderDeliveryStatusSending}, map[string]any{
		"status":     model.TicketSlaReminderDeliveryStatusFailed,
		"last_error": lastError,
		"locked_at":  nil,
		"locked_by":  nil,
	})
}

func (r *ticketSlaReminderDeliveryRepository) MarkCanceled(ctx context.Context, deliveryID uint64, reason string) error {
	return r.updateByID(ctx, deliveryID, []string{
		model.TicketSlaReminderDeliveryStatusPending,
		model.TicketSlaReminderDeliveryStatusSending,
	}, map[string]any{
		"status":          model.TicketSlaReminderDeliveryStatusCanceled,
		"canceled_reason": reason,
		"locked_at":       nil,
		"locked_by":       nil,
	})
}

func (r *ticketSlaReminderDeliveryRepository) CancelOpenByPlanID(ctx context.Context, planID uint64, reason string) error {
	return r.db.WithContext(ctx).Model(&model.TicketSlaReminderDelivery{}).
		Where("reminder_plan_id = ? AND status IN ? AND is_deleted = 0", planID, []string{
			model.TicketSlaReminderDeliveryStatusPending,
			model.TicketSlaReminderDeliveryStatusSending,
		}).
		Updates(map[string]any{
			"status":          model.TicketSlaReminderDeliveryStatusCanceled,
			"canceled_reason": reason,
			"locked_at":       nil,
			"locked_by":       nil,
		}).Error
}

func (r *ticketSlaReminderDeliveryRepository) ReleaseStaleSending(ctx context.Context, before time.Time, limit int) (int64, error) {
	if limit <= 0 {
		return 0, nil
	}
	var rows []model.TicketSlaReminderDelivery
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status = ? AND locked_at < ? AND is_deleted = 0", model.TicketSlaReminderDeliveryStatusSending, before).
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
		return tx.Model(&model.TicketSlaReminderDelivery{}).
			Where("id IN ? AND status = ?", ids, model.TicketSlaReminderDeliveryStatusSending).
			Updates(map[string]any{
				"status":    model.TicketSlaReminderDeliveryStatusPending,
				"locked_at": nil,
				"locked_by": nil,
			}).Error
	})
	if err != nil {
		return 0, err
	}
	return int64(len(rows)), nil
}

func (r *ticketSlaReminderDeliveryRepository) updateByID(ctx context.Context, deliveryID uint64, allowedStatuses []string, updates map[string]any) error {
	db := r.db.WithContext(ctx).
		Model(&model.TicketSlaReminderDelivery{}).
		Where("id = ? AND is_deleted = 0", deliveryID)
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
