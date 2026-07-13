package dao

import (
	"context"
	"errors"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrDepartmentLoginIPConfigNotFound = errors.New("department login IP config not found")

type DepartmentLoginIPRepository interface {
	FindByDepartmentID(ctx context.Context, departmentID uint) (*model.DepartmentLoginIPConfig, error)
	Upsert(ctx context.Context, config *model.DepartmentLoginIPConfig) error
}

type departmentLoginIPRepository struct {
	db *gorm.DB
}

func NewDepartmentLoginIPRepository(db *gorm.DB) DepartmentLoginIPRepository {
	return &departmentLoginIPRepository{db: db}
}

func (r *departmentLoginIPRepository) FindByDepartmentID(
	ctx context.Context,
	departmentID uint,
) (*model.DepartmentLoginIPConfig, error) {
	var config model.DepartmentLoginIPConfig
	err := r.db.WithContext(ctx).
		Where("department_id = ? AND is_deleted = ?", departmentID, 0).
		First(&config).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDepartmentLoginIPConfigNotFound
	}
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *departmentLoginIPRepository) Upsert(ctx context.Context, config *model.DepartmentLoginIPConfig) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "department_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"ip_list":    config.IPList,
			"is_deleted": false,
			"deleted_at": nil,
			"updated_at": gorm.Expr("CURRENT_TIMESTAMP"),
		}),
	}).Create(config).Error
}
