package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type TaskCall struct {
	db *gorm.DB
}

func NewTaskCall(db *gorm.DB) *TaskCall {
	return &TaskCall{db: db}
}

func (t *TaskCall) AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error {
	return t.db.WithContext(ctx).Create(&data).Error
}
