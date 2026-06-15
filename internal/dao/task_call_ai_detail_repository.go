package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// TaskCallAIDetailRepository AI 机器人通话详情仓储。
type TaskCallAIDetailRepository interface {
	BatchCreate(ctx context.Context, rows []model.TaskCallAIDetail) error
}

type taskCallAIDetailRepository struct {
	db *gorm.DB
}

func NewTaskCallAIDetailRepository(db *gorm.DB) TaskCallAIDetailRepository {
	return &taskCallAIDetailRepository{db: db}
}

func (r *taskCallAIDetailRepository) BatchCreate(ctx context.Context, rows []model.TaskCallAIDetail) error {
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&rows).Error
}
