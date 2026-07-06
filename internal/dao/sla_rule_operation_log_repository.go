package dao

import (
	"context"
	"fmt"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type SlaRuleOperationLogRepository interface {
	Create(ctx context.Context, row *model.OperationLog) error
	ListByRuleID(ctx context.Context, ruleID uint, limit int) ([]model.OperationLog, error)
}

type slaRuleOperationLogRepository struct {
	db *gorm.DB
}

func NewSlaRuleOperationLogRepository(db *gorm.DB) SlaRuleOperationLogRepository {
	return &slaRuleOperationLogRepository{db: db}
}

func (r *slaRuleOperationLogRepository) Create(ctx context.Context, row *model.OperationLog) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *slaRuleOperationLogRepository) ListByRuleID(ctx context.Context, ruleID uint, limit int) ([]model.OperationLog, error) {
	if limit <= 0 {
		return []model.OperationLog{}, nil
	}
	var rows []model.OperationLog
	err := r.db.WithContext(ctx).
		Where("module = ? AND biz_id = ?", model.LogModuleSlaRule, fmt.Sprintf("%d", ruleID)).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}
