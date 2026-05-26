package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type TaskCallSubsidiaryRepository interface {
	Create(ctx context.Context, row *model.TaskCallSubsidiary) error
}

type taskCallSubsidiaryRepository struct {
	db *gorm.DB
}

func NewTaskCallSubsidiaryRepository(db *gorm.DB) TaskCallSubsidiaryRepository {
	return &taskCallSubsidiaryRepository{db: db}
}

func (r *taskCallSubsidiaryRepository) Create(ctx context.Context, row *model.TaskCallSubsidiary) error {
	return r.db.WithContext(ctx).Create(row).Error
}
