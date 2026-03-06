package dao

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ServiceSummaryTemplateFieldRepository interface {
	ListByPage(ctx context.Context, req dto.ServiceSummaryTemplateFieldPageReq) ([]model.ServiceSummaryTemplateField, int64, error)
	FindByID(ctx context.Context, id uint) (*model.ServiceSummaryTemplateField, error)
	FindByFieldIDs(ctx context.Context, fieldIDs []string) ([]model.ServiceSummaryTemplateField, error)
	Create(ctx context.Context, row *model.ServiceSummaryTemplateField) error
	UpdateBasic(ctx context.Context, id uint, updates map[string]any) error
	Delete(ctx context.Context, id uint, updatedBy string) error
	UpdateStatus(ctx context.Context, id uint, isEnabled int8, updatedBy string) error
}

type serviceSummaryTemplateFieldRepository struct {
	db *gorm.DB
}

func NewServiceSummaryTemplateFieldRepository(db *gorm.DB) ServiceSummaryTemplateFieldRepository {
	return &serviceSummaryTemplateFieldRepository{db: db}
}

func (r *serviceSummaryTemplateFieldRepository) ListByPage(ctx context.Context, req dto.ServiceSummaryTemplateFieldPageReq) ([]model.ServiceSummaryTemplateField, int64, error) {
	var list []model.ServiceSummaryTemplateField
	db := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplateField{}).Where("is_deleted = 0")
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

	err := db.Order("sort_order ASC, id DESC").Offset(offset).Limit(req.PageSize).Find(&list).Error
	return list, total, err
}

func (r *serviceSummaryTemplateFieldRepository) FindByID(ctx context.Context, id uint) (*model.ServiceSummaryTemplateField, error) {
	var row model.ServiceSummaryTemplateField
	err := r.db.WithContext(ctx).Unscoped().Where("id = ? AND is_deleted = 0", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *serviceSummaryTemplateFieldRepository) FindByFieldIDs(ctx context.Context, fieldIDs []string) ([]model.ServiceSummaryTemplateField, error) {
	if len(fieldIDs) == 0 {
		return []model.ServiceSummaryTemplateField{}, nil
	}
	var rows []model.ServiceSummaryTemplateField
	err := r.db.WithContext(ctx).Unscoped().Where("field_id IN ? AND is_deleted = 0", fieldIDs).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *serviceSummaryTemplateFieldRepository) Create(ctx context.Context, row *model.ServiceSummaryTemplateField) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *serviceSummaryTemplateFieldRepository) UpdateBasic(ctx context.Context, id uint, updates map[string]any) error {
	result := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplateField{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("字段不存在或已删除")
	}
	return nil
}

func (r *serviceSummaryTemplateFieldRepository) Delete(ctx context.Context, id uint, updatedBy string) error {
	updates := map[string]any{
		"is_deleted": 1,
		"deleted_at": time.Now(),
	}
	if updatedBy != "" {
		updates["updated_by"] = updatedBy
	}
	result := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplateField{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("字段不存在或已删除")
	}
	return nil
}

func (r *serviceSummaryTemplateFieldRepository) UpdateStatus(ctx context.Context, id uint, isEnabled int8, updatedBy string) error {
	updates := map[string]any{"is_enabled": isEnabled}
	if updatedBy != "" {
		updates["updated_by"] = updatedBy
	}
	result := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplateField{}).
		Where("id = ?", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("字段不存在或已删除")
	}
	return nil
}
