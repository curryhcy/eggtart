package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LLMRiskTagCount struct {
	Tag   string `gorm:"column:tag"`
	Count int64  `gorm:"column:total"`
}

type LLMRiskAlertFilter struct {
	DepartmentID uint
	StartTime    *time.Time
	EndTime      *time.Time
	SeatName     string
	RiskTag      string
	Offset       int
	Limit        int
}

type LLMRiskAlertRepository interface {
	CountRiskTags(ctx context.Context, mainID string, categories, subTypes []string) ([]LLMRiskTagCount, error)
	FindTaskCall(ctx context.Context, mainID string) (*model.TaskCall, bool, error)
	FindLatestTiCallRecord(ctx context.Context, mainID string) (*model.TiCallRecord, bool, error)
	CreateAlertWithManagerDeliveries(ctx context.Context, alert *model.LLMRiskAlert, managerRoleCode string) (bool, []uint64, error)
	List(ctx context.Context, filter LLMRiskAlertFilter) ([]model.LLMRiskAlert, int64, error)
}

type llmRiskAlertRepository struct{ db *gorm.DB }

func NewLLMRiskAlertRepository(db *gorm.DB) LLMRiskAlertRepository {
	return &llmRiskAlertRepository{db: db}
}

func (r *llmRiskAlertRepository) CountRiskTags(ctx context.Context, mainID string, categories, subTypes []string) ([]LLMRiskTagCount, error) {
	rows := make([]LLMRiskTagCount, 0)
	categoryExpr := "CASE WHEN sub_type IN ? THEN sub_type WHEN category IN ? THEN category ELSE '' END"
	err := r.db.WithContext(ctx).Table(model.LLMAnalysisResult{}.TableName()).
		Select(categoryExpr+" AS tag, COUNT(*) AS total", subTypes, categories).
		Where("main_unique_id = ?", strings.TrimSpace(mainID)).
		Where("sub_type IN ? OR category IN ?", subTypes, categories).
		Group("tag").Having("tag <> ''").Order("tag ASC").Scan(&rows).Error
	return rows, err
}

func (r *llmRiskAlertRepository) FindTaskCall(ctx context.Context, mainID string) (*model.TaskCall, bool, error) {
	var row model.TaskCall
	err := r.db.WithContext(ctx).
		Where("main_unique_id = ? OR main_id = ?", mainID, mainID).
		Clauses(clause.OrderBy{Expression: clause.Expr{SQL: "CASE WHEN main_unique_id = ? THEN 0 ELSE 1 END, id DESC", Vars: []any{mainID}, WithoutParentheses: true}}).
		First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, false, nil
	}
	return &row, err == nil, err
}

func (r *llmRiskAlertRepository) FindLatestTiCallRecord(ctx context.Context, mainID string) (*model.TiCallRecord, bool, error) {
	var row model.TiCallRecord
	err := r.db.WithContext(ctx).
		Where("main_unique_id = ? AND cno IS NOT NULL AND cno <> ''", strings.TrimSpace(mainID)).
		Order("id DESC").
		First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, false, nil
	}
	return &row, err == nil, err
}

func (r *llmRiskAlertRepository) CreateAlertWithManagerDeliveries(ctx context.Context, alert *model.LLMRiskAlert, managerRoleCode string) (bool, []uint64, error) {
	created := false
	managerIDs := make([]uint64, 0)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(alert)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		created = true

		if err := tx.Table("users u").Distinct("u.id").
			Joins("JOIN user_roles ur ON ur.user_id = u.id AND ur.is_deleted = 0").
			Joins("JOIN roles r ON r.id = ur.role_id AND r.is_deleted = 0").
			Where("u.department_id = ? AND u.status = 1 AND u.is_deleted = 0 AND r.code = ?", alert.DepartmentID, managerRoleCode).
			Order("u.id ASC").Pluck("u.id", &managerIDs).Error; err != nil {
			return err
		}
		messageID := fmt.Sprintf("LLMRISK%d", alert.ID)
		message := model.InternalMessage{MessageID: messageID, Title: "外溢风险预警", Content: alert.AlertContent,
			MessageType: "llm_risk_alert", Priority: 1, BizKey: alert.MainUniqueID, CreatedBy: "0", UpdatedBy: "0", IsEnabled: 1}
		if err := tx.Create(&message).Error; err != nil {
			return err
		}
		deliveries := buildLLMRiskAlertDeliveries(messageID, managerIDs)
		if len(deliveries) > 0 {
			if err := tx.Create(&deliveries).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return created, managerIDs, err
}

func buildLLMRiskAlertDeliveries(messageID string, managerIDs []uint64) []model.InternalMessageDelivery {
	deliveries := make([]model.InternalMessageDelivery, 0, len(managerIDs))
	for i, managerID := range managerIDs {
		deliveries = append(deliveries, model.InternalMessageDelivery{
			DeliveryID: fmt.Sprintf("%s_%d", messageID, i+1),
			MessageID:  messageID,
			UserID:     managerID,
			Status:     model.InternalMessageStatusPending,
		})
	}
	return deliveries
}

func (r *llmRiskAlertRepository) List(ctx context.Context, filter LLMRiskAlertFilter) ([]model.LLMRiskAlert, int64, error) {
	rows := make([]model.LLMRiskAlert, 0)
	q := r.db.WithContext(ctx).Model(&model.LLMRiskAlert{})
	if filter.DepartmentID > 0 {
		q = q.Where("department_id = ?", filter.DepartmentID)
	}
	if filter.StartTime != nil {
		q = q.Where("incoming_time >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		q = q.Where("incoming_time <= ?", *filter.EndTime)
	}
	if v := strings.TrimSpace(filter.SeatName); v != "" {
		q = q.Where("seat_name LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filter.RiskTag); v != "" {
		q = q.Where("JSON_CONTAINS(risk_hits, JSON_OBJECT('tag', ?), '$')", v)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.Order("created_at DESC, id DESC").Offset(filter.Offset).Limit(filter.Limit).Find(&rows).Error
	return rows, total, err
}
