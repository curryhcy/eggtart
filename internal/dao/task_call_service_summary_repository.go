package dao

import (
	"context"
	"fmt"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type TaskCallServiceSummaryRepository interface {
	CreateWithValues(ctx context.Context, row *model.TaskCallServiceSummary, values []model.TaskCallServiceSummaryValue) error
	FindLatestByCallID(ctx context.Context, callID string) (*model.TaskCallServiceSummary, error)
	ListValuesBySummaryID(ctx context.Context, summaryID string) ([]model.TaskCallServiceSummaryValue, error)
}

type taskCallServiceSummaryRepository struct {
	db *gorm.DB
}

func NewTaskCallServiceSummaryRepository(db *gorm.DB) TaskCallServiceSummaryRepository {
	return &taskCallServiceSummaryRepository{db: db}
}

func (r *taskCallServiceSummaryRepository) CreateWithValues(ctx context.Context, row *model.TaskCallServiceSummary, values []model.TaskCallServiceSummaryValue) error {
	if err := r.db.WithContext(ctx).Create(row).Error; err != nil {
		return err
	}
	if len(values) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&values).Error
}

func (r *taskCallServiceSummaryRepository) FindLatestByCallID(ctx context.Context, callID string) (*model.TaskCallServiceSummary, error) {
	var row model.TaskCallServiceSummary
	err := r.db.WithContext(ctx).
		Model(&model.TaskCallServiceSummary{}).
		Where("call_id = ? AND is_deleted = 0", callID).
		Order("submit_time DESC, id DESC").
		First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *taskCallServiceSummaryRepository) ListValuesBySummaryID(ctx context.Context, summaryID string) ([]model.TaskCallServiceSummaryValue, error) {
	if summaryID == "" {
		return nil, fmt.Errorf("summaryID 不能为空")
	}
	var rows []model.TaskCallServiceSummaryValue
	err := r.db.WithContext(ctx).
		Model(&model.TaskCallServiceSummaryValue{}).
		Where("summary_id = ?", summaryID).
		Order("sort_order ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}
