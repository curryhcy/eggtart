package dao

import (
	"context"
	"fmt"
	"strings"
	"time"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type CustomerServiceRuleRepository interface {
	Create(ctx context.Context, row *model.CustomerServiceRule) error
	FindByID(ctx context.Context, id uint) (*model.CustomerServiceRule, error)
	ListEnabledByPriority(ctx context.Context) ([]model.CustomerServiceRule, error)
	ListByPage(ctx context.Context, req dto.CustomerServiceRuleListReq) ([]model.CustomerServiceRule, int64, error)
	UpdateByID(ctx context.Context, id uint, updates map[string]any) error
	SoftDeleteByID(ctx context.Context, id uint) error
	BatchUpdateStatus(ctx context.Context, ids []uint, status int8) error
	BatchSoftDelete(ctx context.Context, ids []uint) error
	GetMaxPriority(ctx context.Context) (int, error)
	// DecrementPriorityBetween 将 minExclusive < priority <= maxInclusive 且 priority>1 的规则 priority-1（排除 id=1 与 excludeID）
	DecrementPriorityBetween(ctx context.Context, minExclusive, maxInclusive int, excludeID uint, updatedAt time.Time) error
	// IncrementPriorityRange 将 minInclusive <= priority < maxExclusive 的规则 priority+1（排除 id=1 与 excludeID）
	IncrementPriorityRange(ctx context.Context, minInclusive, maxExclusive int, excludeID uint, updatedAt time.Time) error
}

type customerServiceRuleRepository struct {
	db *gorm.DB
}

func NewCustomerServiceRuleRepository(db *gorm.DB) CustomerServiceRuleRepository {
	return &customerServiceRuleRepository{db: db}
}

func (r *customerServiceRuleRepository) Create(ctx context.Context, row *model.CustomerServiceRule) error {
	// 显式列出列，避免 GORM 省略零值（如 status=0、condition_relation=0）导致落库走列 DEFAULT（历史上 status 默认为 1）
	return r.db.WithContext(ctx).
		Select(
			"rule_name", "priority", "priority_updated_at",
			"status", "condition_relation", "conditions", "dispatch_type", "target_user_id",
			"created_at", "updated_at", "is_deleted",
		).
		Create(row).Error
}

func (r *customerServiceRuleRepository) FindByID(ctx context.Context, id uint) (*model.CustomerServiceRule, error) {
	var row model.CustomerServiceRule
	if err := r.db.WithContext(ctx).Unscoped().
		Where("id = ? AND is_deleted = 0", id).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *customerServiceRuleRepository) ListEnabledByPriority(ctx context.Context) ([]model.CustomerServiceRule, error) {
	var rows []model.CustomerServiceRule
	err := r.db.WithContext(ctx).Unscoped().
		Model(&model.CustomerServiceRule{}).
		Where("is_deleted = 0 AND status = 1").
		Order("priority ASC, priority_updated_at DESC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *customerServiceRuleRepository) ListByPage(ctx context.Context, req dto.CustomerServiceRuleListReq) ([]model.CustomerServiceRule, int64, error) {
	var rows []model.CustomerServiceRule
	db := r.db.WithContext(ctx).Unscoped().Model(&model.CustomerServiceRule{}).Where("is_deleted = 0")
	if strings.TrimSpace(req.RuleName) != "" {
		db = db.Where("rule_name LIKE ?", "%"+strings.TrimSpace(req.RuleName)+"%")
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	offset := (req.Page - 1) * req.PageSize
	if err := db.Order("priority ASC, priority_updated_at DESC").Offset(offset).Limit(req.PageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *customerServiceRuleRepository) UpdateByID(ctx context.Context, id uint, updates map[string]any) error {
	result := r.db.WithContext(ctx).Unscoped().
		Model(&model.CustomerServiceRule{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("规则不存在或已删除")
	}
	return nil
}

func (r *customerServiceRuleRepository) SoftDeleteByID(ctx context.Context, id uint) error {
	now := time.Now()
	result := r.db.WithContext(ctx).Unscoped().
		Model(&model.CustomerServiceRule{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(map[string]any{
			"is_deleted": 1,
			"deleted_at": now,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("规则不存在或已删除")
	}
	return nil
}

func (r *customerServiceRuleRepository) BatchUpdateStatus(ctx context.Context, ids []uint, status int8) error {
	result := r.db.WithContext(ctx).Unscoped().
		Model(&model.CustomerServiceRule{}).
		Where("id IN ? AND is_deleted = 0", ids).
		Updates(map[string]any{"status": status})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *customerServiceRuleRepository) BatchSoftDelete(ctx context.Context, ids []uint) error {
	now := time.Now()
	result := r.db.WithContext(ctx).Unscoped().
		Model(&model.CustomerServiceRule{}).
		Where("id IN ? AND is_deleted = 0", ids).
		Updates(map[string]any{
			"is_deleted": 1,
			"deleted_at": now,
		})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *customerServiceRuleRepository) GetMaxPriority(ctx context.Context) (int, error) {
	type result struct {
		MaxPriority int `gorm:"column:max_priority"`
	}
	var out result
	if err := r.db.WithContext(ctx).Unscoped().
		Model(&model.CustomerServiceRule{}).
		Select("COALESCE(MAX(priority), 0) AS max_priority").
		Where("is_deleted = 0 AND id != 1").
		Scan(&out).Error; err != nil {
		return 0, err
	}
	return out.MaxPriority, nil
}

func (r *customerServiceRuleRepository) DecrementPriorityBetween(ctx context.Context, minExclusive, maxInclusive int, excludeID uint, updatedAt time.Time) error {
	q := r.db.WithContext(ctx).Unscoped().Model(&model.CustomerServiceRule{}).
		Where("is_deleted = 0 AND id != 1 AND priority > ? AND priority <= ? AND priority > 1", minExclusive, maxInclusive)
	if excludeID > 0 {
		q = q.Where("id != ?", excludeID)
	}
	return q.Updates(map[string]any{
		"priority":            gorm.Expr("priority - 1"),
		"priority_updated_at": updatedAt,
	}).Error
}

func (r *customerServiceRuleRepository) IncrementPriorityRange(ctx context.Context, minInclusive, maxExclusive int, excludeID uint, updatedAt time.Time) error {
	q := r.db.WithContext(ctx).Unscoped().Model(&model.CustomerServiceRule{}).
		Where("is_deleted = 0 AND id != 1 AND priority >= ? AND priority < ?", minInclusive, maxExclusive)
	if excludeID > 0 {
		q = q.Where("id != ?", excludeID)
	}
	return q.Updates(map[string]any{
		"priority":            gorm.Expr("priority + 1"),
		"priority_updated_at": updatedAt,
	}).Error
}
