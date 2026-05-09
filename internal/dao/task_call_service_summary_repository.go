package dao

import (
	"context"
	"fmt"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type TaskCallServiceSummaryRepository interface {
	CreateWithValues(ctx context.Context, row *model.TaskCallServiceSummary, values []model.TaskCallServiceSummaryValue) error
	FindLatestByMainID(ctx context.Context, mainID string) (*model.TaskCallServiceSummary, error)
	ListHistorySummaryDisplayByMainIDs(ctx context.Context, mainIDs []string) ([]TaskCallHistorySummaryDisplay, error)
	ListValuesBySummaryID(ctx context.Context, summaryID string) ([]model.TaskCallServiceSummaryValue, error)
}

type TaskCallHistorySummaryDisplay struct {
	MainID       string `gorm:"column:main_id"`
	Remark       string `gorm:"column:remark"`
	TemplateName string `gorm:"column:template_name"`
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

func (r *taskCallServiceSummaryRepository) FindLatestByMainID(ctx context.Context, mainID string) (*model.TaskCallServiceSummary, error) {
	var row model.TaskCallServiceSummary
	err := r.db.WithContext(ctx).
		Model(&model.TaskCallServiceSummary{}).
		Where("main_id = ? AND is_deleted = 0", mainID).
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

func (r *taskCallServiceSummaryRepository) ListHistorySummaryDisplayByMainIDs(ctx context.Context, mainIDs []string) ([]TaskCallHistorySummaryDisplay, error) {
	rows := make([]TaskCallHistorySummaryDisplay, 0)
	if len(mainIDs) == 0 {
		return rows, nil
	}
	latestSub := r.db.WithContext(ctx).
		Table("t_task_call_service_summary").
		Select("MAX(id) AS id").
		Where("is_deleted = 0").
		Where("main_id IN ?", mainIDs).
		Group("main_id")
	err := r.db.WithContext(ctx).
		Table("t_task_call_service_summary t1").
		Select("t1.main_id, t1.remark, t2.template_name").
		Joins("JOIN (?) latest ON latest.id = t1.id", latestSub).
		Joins("LEFT JOIN t_service_summary_template t2 ON t1.template_id COLLATE utf8mb4_unicode_ci = t2.template_id").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}
