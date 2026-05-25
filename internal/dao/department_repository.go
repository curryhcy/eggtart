package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(ctx context.Context, department *model.Department) error
	FindAll(ctx context.Context) ([]model.Department, error)
	FindByID(ctx context.Context, id uint) (*model.Department, error)
	FindByIDs(ctx context.Context, ids []uint) ([]model.Department, error)
	Update(ctx context.Context, department *model.Department) error
	Delete(ctx context.Context, id uint) error
}

type departmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) Create(ctx context.Context, department *model.Department) error {
	return r.db.WithContext(ctx).Create(department).Error
}

func (r *departmentRepository) FindAll(ctx context.Context) ([]model.Department, error) {
	var departments []model.Department
	err := r.db.WithContext(ctx).Where("is_deleted = ?", 0).Find(&departments).Error
	return departments, err
}

func (r *departmentRepository) FindByID(ctx context.Context, id uint) (*model.Department, error) {
	var department model.Department
	err := r.db.WithContext(ctx).Where("id = ? AND is_deleted = ?", id, 0).First(&department).Error
	if err != nil {
		return nil, err
	}
	return &department, nil
}

func (r *departmentRepository) FindByIDs(ctx context.Context, ids []uint) ([]model.Department, error) {
	departments := make([]model.Department, 0)
	if len(ids) == 0 {
		return departments, nil
	}
	err := r.db.WithContext(ctx).Where("id IN ? AND is_deleted = ?", ids, 0).Find(&departments).Error
	return departments, err
}

func (r *departmentRepository) Update(ctx context.Context, department *model.Department) error {
	return r.db.WithContext(ctx).Save(department).Error
}

func (r *departmentRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&model.Department{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_deleted": 1,
		"deleted_at": time.Now(),
	}).Error
}
