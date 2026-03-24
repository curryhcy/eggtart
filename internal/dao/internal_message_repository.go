package dao

import (
	"context"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type ClaimedInternalMessage struct {
	DeliveryID string
	MessageID  string
	Title      string
	Content    string
	Type       string
	Priority   int
	DeadlineAt time.Time
}

type InternalMessageRepository interface {
	RecycleTimeoutClaims(ctx context.Context, userID uint64, now time.Time, maxRetry int) error
	ClaimPendingForUser(ctx context.Context, userID uint64, maxCount int, now time.Time, ackTimeout time.Duration) ([]ClaimedInternalMessage, error)
	AckDelivery(ctx context.Context, userID uint64, deliveryID string, now time.Time) (bool, error)
	CreateMessageWithDeliveries(ctx context.Context, message *model.InternalMessage, deliveries []model.InternalMessageDelivery) error
}

type internalMessageRepository struct {
	db *gorm.DB
}

func NewInternalMessageRepository(db *gorm.DB) InternalMessageRepository {
	return &internalMessageRepository{db: db}
}

func (r *internalMessageRepository) RecycleTimeoutClaims(ctx context.Context, userID uint64, now time.Time, maxRetry int) error {
	// 超时且可重试 -> 回到待播报
	if err := r.db.WithContext(ctx).
		Model(&model.InternalMessageDelivery{}).
		Where("user_id = ? AND is_deleted = 0 AND status = ? AND ack_deadline_at IS NOT NULL AND ack_deadline_at < ? AND retry_count < ?",
			userID, model.InternalMessageStatusClaimed, now, maxRetry).
		Updates(map[string]any{
			"status":      model.InternalMessageStatusPending,
			"retry_count": gorm.Expr("retry_count + 1"),
			"last_error":  "ack timeout",
		}).Error; err != nil {
		return err
	}

	// 超时且达到重试上限 -> 失败
	return r.db.WithContext(ctx).
		Model(&model.InternalMessageDelivery{}).
		Where("user_id = ? AND is_deleted = 0 AND status = ? AND ack_deadline_at IS NOT NULL AND ack_deadline_at < ? AND retry_count >= ?",
			userID, model.InternalMessageStatusClaimed, now, maxRetry).
		Updates(map[string]any{
			"status":     model.InternalMessageStatusFailed,
			"last_error": "ack timeout max retries reached",
		}).Error
}

func (r *internalMessageRepository) ClaimPendingForUser(ctx context.Context, userID uint64, maxCount int, now time.Time, ackTimeout time.Duration) ([]ClaimedInternalMessage, error) {
	if maxCount <= 0 {
		return []ClaimedInternalMessage{}, nil
	}
	type candidate struct {
		ID         uint64
		DeliveryID string
		MessageID  string
		Title      string
		Content    string
		Type       string
		Priority   int
	}

	deadline := now.Add(ackTimeout)
	claimed := make([]ClaimedInternalMessage, 0, maxCount)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		candidates := make([]candidate, 0, maxCount)
		err := tx.Table("t_internal_message_delivery d").
			Select("d.id, d.delivery_id, d.message_id, m.title, m.content, m.message_type as type, m.priority").
			Joins("JOIN t_internal_message m ON m.message_id = d.message_id AND m.is_deleted = 0").
			Where("d.user_id = ? AND d.is_deleted = 0 AND d.status = ?", userID, model.InternalMessageStatusPending).
			Where("(m.start_at IS NULL OR m.start_at <= ?)", now).
			Where("(m.end_at IS NULL OR m.end_at >= ?)", now).
			Order("m.priority DESC, m.created_at ASC, d.id ASC").
			Limit(maxCount).
			Find(&candidates).Error
		if err != nil {
			return err
		}

		for _, c := range candidates {
			res := tx.Model(&model.InternalMessageDelivery{}).
				Where("id = ? AND status = ?", c.ID, model.InternalMessageStatusPending).
				Updates(map[string]any{
					"status":          model.InternalMessageStatusClaimed,
					"claim_at":        now,
					"ack_deadline_at": deadline,
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				continue
			}
			claimed = append(claimed, ClaimedInternalMessage{
				DeliveryID: c.DeliveryID,
				MessageID:  c.MessageID,
				Title:      c.Title,
				Content:    c.Content,
				Type:       c.Type,
				Priority:   c.Priority,
				DeadlineAt: deadline,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

func (r *internalMessageRepository) AckDelivery(ctx context.Context, userID uint64, deliveryID string, now time.Time) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&model.InternalMessageDelivery{}).
		Where("delivery_id = ? AND user_id = ? AND is_deleted = 0 AND status IN (?, ?)",
			deliveryID, userID, model.InternalMessageStatusClaimed, model.InternalMessageStatusDone).
		Updates(map[string]any{
			"status": model.InternalMessageStatusDone,
			"ack_at": gorm.Expr("COALESCE(ack_at, ?)", now),
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *internalMessageRepository) CreateMessageWithDeliveries(ctx context.Context, message *model.InternalMessage, deliveries []model.InternalMessageDelivery) error {
	if message == nil || len(deliveries) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(message).Error; err != nil {
			return err
		}
		if err := tx.Create(&deliveries).Error; err != nil {
			return err
		}
		return nil
	})
}
