package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NegativePRCollectorRepository interface {
	GetCursor(ctx context.Context, chatID string, defaultTS int64) (int64, error)
	SetCursor(ctx context.Context, chatID string, ts int64) error
	IsSeen(ctx context.Context, messageID string) (bool, error)
	MarkSeen(ctx context.Context, messageID, chatID string, createdAtTS int64) error
}

type negativePRCollectorRepository struct {
	db *gorm.DB
}

func NewNegativePRCollectorRepository(db *gorm.DB) NegativePRCollectorRepository {
	return &negativePRCollectorRepository{db: db}
}

func (r *negativePRCollectorRepository) GetCursor(ctx context.Context, chatID string, defaultTS int64) (int64, error) {
	var cursor model.NegativePRChatCursor
	err := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		First(&cursor).Error
	if err == nil {
		return cursor.LastTS, nil
	}
	if err == gorm.ErrRecordNotFound {
		return defaultTS, nil
	}
	return 0, err
}

func (r *negativePRCollectorRepository) SetCursor(ctx context.Context, chatID string, ts int64) error {
	cursor := model.NegativePRChatCursor{ChatID: chatID, LastTS: ts}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "chat_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"last_ts":    ts,
				"updated_at": gorm.Expr("CURRENT_TIMESTAMP"),
			}),
		}).
		Create(&cursor).Error
}

func (r *negativePRCollectorRepository) IsSeen(ctx context.Context, messageID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.NegativePRSeenMessage{}).
		Where("message_id = ?", messageID).
		Count(&count).Error
	return count > 0, err
}

func (r *negativePRCollectorRepository) MarkSeen(ctx context.Context, messageID, chatID string, createdAtTS int64) error {
	msg := model.NegativePRSeenMessage{
		MessageID:   messageID,
		ChatID:      chatID,
		CreatedAtTS: createdAtTS,
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&msg).Error
}
