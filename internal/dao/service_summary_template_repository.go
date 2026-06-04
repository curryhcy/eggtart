package dao

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ServiceSummaryTemplateRepository interface {
	FindByID(ctx context.Context, id uint) (*model.ServiceSummaryTemplate, error)
	FindByTemplateID(ctx context.Context, templateID string) (*model.ServiceSummaryTemplate, error)
	ListTemplateOptions(ctx context.Context) ([]dto.ServiceSummaryTemplateOption, error)
	ListByPage(ctx context.Context, req dto.ServiceSummaryTemplatePageReq) ([]model.ServiceSummaryTemplate, int64, error)
	Create(ctx context.Context, row *model.ServiceSummaryTemplate) error
	UpdateBasic(ctx context.Context, id uint, updates map[string]any) error
	Delete(ctx context.Context, id uint, updatedBy string) error
	UpdateStatus(ctx context.Context, id uint, isEnabled int8, updatedBy string) error
}

type serviceSummaryTemplateRepository struct {
	db *gorm.DB
}

func NewServiceSummaryTemplateRepository(db *gorm.DB) ServiceSummaryTemplateRepository {
	return &serviceSummaryTemplateRepository{db: db}
}

func (r *serviceSummaryTemplateRepository) FindByID(ctx context.Context, id uint) (*model.ServiceSummaryTemplate, error) {
	var row model.ServiceSummaryTemplate
	err := r.db.WithContext(ctx).Unscoped().Where("id = ? AND is_deleted = 0", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *serviceSummaryTemplateRepository) FindByTemplateID(ctx context.Context, templateID string) (*model.ServiceSummaryTemplate, error) {
	var row model.ServiceSummaryTemplate
	err := r.db.WithContext(ctx).Unscoped().Where("template_id = ? AND is_deleted = 0", templateID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *serviceSummaryTemplateRepository) ListTemplateOptions(ctx context.Context) ([]dto.ServiceSummaryTemplateOption, error) {
	var rows []dto.ServiceSummaryTemplateOption
	err := r.db.WithContext(ctx).
		Model(&model.ServiceSummaryTemplate{}).
		Select("template_id, template_name").
		Where("is_deleted = 0").
		Order("id DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *serviceSummaryTemplateRepository) Create(ctx context.Context, row *model.ServiceSummaryTemplate) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *serviceSummaryTemplateRepository) UpdateBasic(ctx context.Context, id uint, updates map[string]any) error {
	result := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplate{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("模板不存在或已删除")
	}
	return nil
}

func (r *serviceSummaryTemplateRepository) ListByPage(ctx context.Context, req dto.ServiceSummaryTemplatePageReq) ([]model.ServiceSummaryTemplate, int64, error) {
	var rows []model.ServiceSummaryTemplate
	db := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplate{}).Where("is_deleted = 0")
	if req.TemplateName != "" {
		db = db.Where("template_name LIKE ?", "%"+req.TemplateName+"%")
	}
	if req.IsEnabled != nil {
		db = db.Where("is_enabled = ?", *req.IsEnabled)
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
	if err := db.Order("sort ASC, id DESC").Offset(offset).Limit(req.PageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *serviceSummaryTemplateRepository) Delete(ctx context.Context, id uint, updatedBy string) error {
	updates := map[string]any{
		"is_deleted": 1,
		"deleted_at": time.Now(),
	}
	if updatedBy != "" {
		updates["updated_by"] = updatedBy
	}
	result := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplate{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("模板不存在或已删除")
	}
	return nil
}

func (r *serviceSummaryTemplateRepository) UpdateStatus(ctx context.Context, id uint, isEnabled int8, updatedBy string) error {
	updates := map[string]any{"is_enabled": isEnabled}
	if updatedBy != "" {
		updates["updated_by"] = updatedBy
	}
	result := r.db.WithContext(ctx).Unscoped().Model(&model.ServiceSummaryTemplate{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("模板不存在或已删除")
	}
	return nil
}
