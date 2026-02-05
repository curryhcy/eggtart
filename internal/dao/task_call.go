package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type TaskCallRepository interface {
	AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error
}

type taskCallRepository struct {
	db *gorm.DB
}

func NewTaskCallRepository(db *gorm.DB) TaskCallRepository {
	return &taskCallRepository{db: db}
}

func (t *taskCallRepository) AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error {
	return t.db.WithContext(ctx).Create(&data).Error
}
