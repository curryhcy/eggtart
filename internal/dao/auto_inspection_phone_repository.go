package dao

import (
	"context"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type AutoInspectionPhoneRepository interface {
	ListEnabled(ctx context.Context) ([]model.AutoInspectionPhone, error)
}

type autoInspectionPhoneRepository struct {
	db *gorm.DB
}

func NewAutoInspectionPhoneRepository(db *gorm.DB) AutoInspectionPhoneRepository {
	return &autoInspectionPhoneRepository{db: db}
}

func (r *autoInspectionPhoneRepository) ListEnabled(ctx context.Context) ([]model.AutoInspectionPhone, error) {
	var rows []model.AutoInspectionPhone
	err := r.db.WithContext(ctx).
		Where("enabled = ?", 1).
		Order("id ASC").
		Find(&rows).Error
	return rows, err
}
