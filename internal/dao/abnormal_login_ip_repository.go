package dao

import (
	"context"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type AbnormalLoginIPFilter struct {
	DepartmentID uint
	Offset       int
	Limit        int
}

type AbnormalLoginIPRepository interface {
	Create(ctx context.Context, record *model.AbnormalLoginIP) error
	List(ctx context.Context, filter AbnormalLoginIPFilter) ([]model.AbnormalLoginIP, int64, error)
}

type abnormalLoginIPRepository struct{ db *gorm.DB }

func NewAbnormalLoginIPRepository(db *gorm.DB) AbnormalLoginIPRepository {
	return &abnormalLoginIPRepository{db: db}
}

func (r *abnormalLoginIPRepository) Create(ctx context.Context, record *model.AbnormalLoginIP) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *abnormalLoginIPRepository) List(
	ctx context.Context,
	filter AbnormalLoginIPFilter,
) ([]model.AbnormalLoginIP, int64, error) {
	rows := make([]model.AbnormalLoginIP, 0)
	query := r.db.WithContext(ctx).Model(&model.AbnormalLoginIP{})
	if filter.DepartmentID > 0 {
		query = query.Where("department_id = ?", filter.DepartmentID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Order("login_at DESC, id DESC").Offset(filter.Offset).Limit(filter.Limit).Find(&rows).Error
	return rows, total, err
}
