package dao

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const slaRuleSwapPairSize = 2

type SlaRuleListQuery struct {
	RuleName      string
	BusinessType  string
	BusinessTypes []string
	Status        *int8
	Urgency       *int8
	CreatedBy     *uint
	StartTime     *time.Time
	EndTime       *time.Time
	Page          int
	PageSize      int
}

type SlaRuleRepository interface {
	Create(ctx context.Context, row *model.SlaRule) error
	FindByID(ctx context.Context, id uint) (*model.SlaRule, error)
	ListByPage(ctx context.Context, query SlaRuleListQuery) ([]model.SlaRule, int64, error)
	UpdateByID(ctx context.Context, id uint, updates map[string]any) error
	ExistsActiveName(ctx context.Context, nameKey string, excludeID uint) (bool, error)
	GetMaxActivePriority(ctx context.Context) (int, error)
	SwapPriority(ctx context.Context, sourceID, targetID uint, operatorID uint) error
	ListEnabledByUrgencyOrdered(ctx context.Context, urgency int) ([]model.SlaRule, error)
}

type slaRuleRepository struct {
	db *gorm.DB
}

func NewSlaRuleRepository(db *gorm.DB) SlaRuleRepository {
	return &slaRuleRepository{db: db}
}

func (r *slaRuleRepository) Create(ctx context.Context, row *model.SlaRule) error {
	return r.db.WithContext(ctx).
		Select(
			"rule_name", "active_rule_name_key",
			"priority", "active_priority_key", "urgency", "status", "version",
			"conditions_json", "business_type_values_json",
			"overall_duration_seconds", "first_response_duration_seconds", "handling_duration_seconds",
			"reminder_config_json", "created_by", "updated_by",
			"created_at", "updated_at", "is_deleted",
		).
		Create(row).Error
}

func (r *slaRuleRepository) FindByID(ctx context.Context, id uint) (*model.SlaRule, error) {
	var row model.SlaRule
	if err := r.db.WithContext(ctx).Unscoped().
		Where("id = ? AND is_deleted = 0", id).
		First(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *slaRuleRepository) ListByPage(ctx context.Context, query SlaRuleListQuery) ([]model.SlaRule, int64, error) {
	var rows []model.SlaRule
	db := r.db.WithContext(ctx).Unscoped().Model(&model.SlaRule{}).Where("is_deleted = 0")
	if name := strings.TrimSpace(query.RuleName); name != "" {
		db = db.Where("rule_name LIKE ?", "%"+name+"%")
	}
	if businessTypes := normalizeSlaBusinessTypeFilters(query); len(businessTypes) > 0 {
		clauses := make([]string, 0, len(businessTypes))
		args := make([]any, 0, len(businessTypes))
		for _, businessType := range businessTypes {
			clauses = append(clauses, "JSON_CONTAINS(business_type_values_json, JSON_QUOTE(?), '$')")
			args = append(args, businessType)
		}
		db = db.Where("("+strings.Join(clauses, " OR ")+")", args...)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.Urgency != nil {
		db = db.Where("urgency = ?", *query.Urgency)
	}
	if query.CreatedBy != nil {
		db = db.Where("created_by = ?", *query.CreatedBy)
	}
	if query.StartTime != nil {
		db = db.Where("created_at >= ?", *query.StartTime)
	}
	if query.EndTime != nil {
		db = db.Where("created_at <= ?", *query.EndTime)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}
	offset := (query.Page - 1) * query.PageSize
	if err := db.Order("priority ASC, id ASC").Offset(offset).Limit(query.PageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func normalizeSlaBusinessTypeFilters(query SlaRuleListQuery) []string {
	out := make([]string, 0, len(query.BusinessTypes)+1)
	seen := make(map[string]struct{}, len(query.BusinessTypes)+1)
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		if _, ok := seen[value]; ok {
			return
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}

	for _, value := range query.BusinessTypes {
		add(value)
	}
	add(query.BusinessType)
	return out
}

func (r *slaRuleRepository) UpdateByID(ctx context.Context, id uint, updates map[string]any) error {
	result := r.db.WithContext(ctx).Unscoped().
		Model(&model.SlaRule{}).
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

func (r *slaRuleRepository) ExistsActiveName(ctx context.Context, nameKey string, excludeID uint) (bool, error) {
	var count int64
	db := r.db.WithContext(ctx).Unscoped().
		Model(&model.SlaRule{}).
		Where("is_deleted = 0 AND active_rule_name_key = ?", nameKey)
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	if err := db.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *slaRuleRepository) GetMaxActivePriority(ctx context.Context) (int, error) {
	type result struct {
		MaxPriority int `gorm:"column:max_priority"`
	}
	var out result
	if err := r.db.WithContext(ctx).Unscoped().
		Model(&model.SlaRule{}).
		Select("COALESCE(MAX(priority), 0) AS max_priority").
		Where("is_deleted = 0").
		Scan(&out).Error; err != nil {
		return 0, err
	}
	return out.MaxPriority, nil
}

func (r *slaRuleRepository) SwapPriority(ctx context.Context, sourceID, targetID uint, operatorID uint) error {
	if sourceID == targetID {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ids := []uint{sourceID, targetID}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

		var rows []model.SlaRule
		if err := tx.Unscoped().
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ? AND is_deleted = 0", ids).
			Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) != slaRuleSwapPairSize {
			return fmt.Errorf("规则不存在或已删除")
		}

		byID := make(map[uint]model.SlaRule, slaRuleSwapPairSize)
		for _, row := range rows {
			byID[row.ID] = row
		}
		source := byID[sourceID]
		target := byID[targetID]

		if err := tx.Unscoped().Model(&model.SlaRule{}).
			Where("id IN ?", ids).
			Update("active_priority_key", nil).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Model(&model.SlaRule{}).
			Where("id = ? AND is_deleted = 0", sourceID).
			Updates(map[string]any{
				"priority":            target.Priority,
				"active_priority_key": target.Priority,
				"updated_by":          operatorID,
			}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Model(&model.SlaRule{}).
			Where("id = ? AND is_deleted = 0", targetID).
			Updates(map[string]any{
				"priority":            source.Priority,
				"active_priority_key": source.Priority,
				"updated_by":          operatorID,
			}).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *slaRuleRepository) ListEnabledByUrgencyOrdered(ctx context.Context, urgency int) ([]model.SlaRule, error) {
	var rows []model.SlaRule
	if err := r.db.WithContext(ctx).Unscoped().
		Where("is_deleted = ? AND status = ? AND urgency = ?", 0, 1, urgency).
		Order("priority ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
