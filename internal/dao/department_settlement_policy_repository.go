package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type DepartmentSettlementPolicyRepository interface {
	Create(ctx context.Context, policy *model.DepartmentSettlementPolicy) error
	FindByID(ctx context.Context, id uint) (*model.DepartmentSettlementPolicy, error)
	List(ctx context.Context, departmentIDs []uint, status *int, page, pageSize int) ([]model.DepartmentSettlementPolicy, int64, error)
	Update(ctx context.Context, policy *model.DepartmentSettlementPolicy) error
	Delete(ctx context.Context, id uint) error
	GetMaxVersion(ctx context.Context) (int, error)
	CreateLog(ctx context.Context, log *model.DepartmentSettlementPolicyLog) error
	ListLogsByPolicyID(ctx context.Context, policyID uint, page, pageSize int) ([]model.DepartmentSettlementPolicyLog, int64, error)
}

type departmentSettlementPolicyRepository struct {
	db *gorm.DB
}

func NewDepartmentSettlementPolicyRepository(db *gorm.DB) DepartmentSettlementPolicyRepository {
	return &departmentSettlementPolicyRepository{db: db}
}

func (r *departmentSettlementPolicyRepository) Create(ctx context.Context, policy *model.DepartmentSettlementPolicy) error {
	return r.db.WithContext(ctx).Create(policy).Error
}

func (r *departmentSettlementPolicyRepository) FindByID(ctx context.Context, id uint) (*model.DepartmentSettlementPolicy, error) {
	var policy model.DepartmentSettlementPolicy
	err := r.db.WithContext(ctx).Where("id = ? AND is_deleted = ?", id, 0).First(&policy).Error
	if err != nil {
		return nil, err
	}
	return &policy, nil
}

func (r *departmentSettlementPolicyRepository) List(ctx context.Context, departmentIDs []uint, status *int, page, pageSize int) ([]model.DepartmentSettlementPolicy, int64, error) {
	var (
		list  []model.DepartmentSettlementPolicy
		total int64
	)

	db := r.db.WithContext(ctx).Model(&model.DepartmentSettlementPolicy{}).Where("is_deleted = ?", 0)
	if len(departmentIDs) > 0 {
		departmentIDsJSON, err := json.Marshal(departmentIDs)
		if err != nil {
			return nil, 0, err
		}
		db = db.Where("JSON_OVERLAPS(department_ids, CAST(? AS JSON))", string(departmentIDsJSON))
	}
	if status != nil {
		db = db.Where("status = ?", *status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := db.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (r *departmentSettlementPolicyRepository) Update(ctx context.Context, policy *model.DepartmentSettlementPolicy) error {
	return r.db.WithContext(ctx).Save(policy).Error
}

func (r *departmentSettlementPolicyRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&model.DepartmentSettlementPolicy{}).Where("id = ?", id).Updates(map[string]any{
		"is_deleted": 1,
		"deleted_at": time.Now(),
	}).Error
}

func (r *departmentSettlementPolicyRepository) GetMaxVersion(ctx context.Context) (int, error) {
	var maxVersion int
	err := r.db.WithContext(ctx).
		Model(&model.DepartmentSettlementPolicy{}).
		Where("is_deleted = ?", 0).
		Select("COALESCE(MAX(version_no), 0)").
		Scan(&maxVersion).Error
	return maxVersion, err
}

func (r *departmentSettlementPolicyRepository) CreateLog(ctx context.Context, log *model.DepartmentSettlementPolicyLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *departmentSettlementPolicyRepository) ListLogsByPolicyID(ctx context.Context, policyID uint, page, pageSize int) ([]model.DepartmentSettlementPolicyLog, int64, error) {
	var (
		list  []model.DepartmentSettlementPolicyLog
		total int64
	)

	db := r.db.WithContext(ctx).Model(&model.DepartmentSettlementPolicyLog{}).
		Where("settlement_id = ? AND is_deleted = ?", policyID, 0)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	err := db.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list).Error
	return list, total, err
}
