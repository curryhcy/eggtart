package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/enum"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
)

type ServiceSummaryService interface {
	GetServiceSummaryTemplateFields(ctx context.Context, req dto.ServiceSummaryTemplateFieldPageReq) ([]dto.ServiceSummaryTemplateFieldListItem, int64, error)
	GetServiceSummaryTemplateFieldByID(ctx context.Context, id uint) (*dto.ServiceSummaryTemplateFieldListItem, error)
	SaveServiceSummaryTemplateField(ctx context.Context, req dto.SaveServiceSummaryTemplateFieldReq, updatedBy string) (*dto.ServiceSummaryTemplateFieldListItem, error)
	DeleteServiceSummaryTemplateField(ctx context.Context, id uint, updatedBy string) error
	UpdateStatus(ctx context.Context, id uint, isEnabled int8, updatedBy string) error
}

type serviceSummaryTemplateFieldService struct {
	repo dao.ServiceSummaryTemplateFieldRepository
	once sync.Once
}

var (
	serviceSummaryTemplateFieldServiceInstance *serviceSummaryTemplateFieldService
	serviceSummaryTemplateFieldServiceOnce     sync.Once
)

func GetServiceSummaryTemplateFieldService() ServiceSummaryService {
	serviceSummaryTemplateFieldServiceOnce.Do(func() {
		serviceSummaryTemplateFieldServiceInstance = &serviceSummaryTemplateFieldService{}
	})
	return serviceSummaryTemplateFieldServiceInstance
}

func (s *serviceSummaryTemplateFieldService) getRepo() dao.ServiceSummaryTemplateFieldRepository {
	s.once.Do(func() {
		s.repo = dao.NewServiceSummaryTemplateFieldRepository(database.GetDB())
	})
	return s.repo
}

func (s *serviceSummaryTemplateFieldService) GetServiceSummaryTemplateFields(ctx context.Context, req dto.ServiceSummaryTemplateFieldPageReq) ([]dto.ServiceSummaryTemplateFieldListItem, int64, error) {
	rows, total, err := s.getRepo().ListByPage(ctx, req)
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.ServiceSummaryTemplateFieldListItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, dto.ServiceSummaryTemplateFieldListItem{
			ID:             r.ID,
			FieldID:        r.FieldID,
			FieldName:      r.FieldName,
			FieldType:      r.FieldType,
			FieldTypeName:  enum.ServiceSummaryFieldType(r.FieldType).String(),
			IsRequired:     r.IsRequired,
			FieldDesc:      parseFieldDesc(r.FieldConfig),
			IsEnabled:      r.IsEnabled,
			IsRequiredName: enum.ServiceSummaryFieldRequiredStatus(r.IsRequired).String(),
			IsEnabledName:  enum.ServiceSummaryFieldEnabledStatus(r.IsEnabled).String(),
			FieldConfig:    r.FieldConfig,
		})
	}
	return items, total, nil
}

func (s *serviceSummaryTemplateFieldService) GetServiceSummaryTemplateFieldByID(ctx context.Context, id uint) (*dto.ServiceSummaryTemplateFieldListItem, error) {
	row, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	item := &dto.ServiceSummaryTemplateFieldListItem{
		ID:             row.ID,
		FieldID:        row.FieldID,
		FieldName:      row.FieldName,
		FieldType:      row.FieldType,
		FieldTypeName:  enum.ServiceSummaryFieldType(row.FieldType).String(),
		IsRequired:     row.IsRequired,
		IsRequiredName: enum.ServiceSummaryFieldRequiredStatus(row.IsRequired).String(),
		FieldDesc:      parseFieldDesc(row.FieldConfig),
		IsEnabled:      row.IsEnabled,
		IsEnabledName:  enum.ServiceSummaryFieldEnabledStatus(row.IsEnabled).String(),
		FieldConfig:    row.FieldConfig,
	}
	return item, nil
}

func (s *serviceSummaryTemplateFieldService) DeleteServiceSummaryTemplateField(ctx context.Context, id uint, updatedBy string) error {
	return s.getRepo().Delete(ctx, id, updatedBy)
}

func (s *serviceSummaryTemplateFieldService) UpdateStatus(ctx context.Context, id uint, isEnabled int8, updatedBy string) error {
	return s.getRepo().UpdateStatus(ctx, id, isEnabled, updatedBy)
}

func (s *serviceSummaryTemplateFieldService) SaveServiceSummaryTemplateField(ctx context.Context, req dto.SaveServiceSummaryTemplateFieldReq, updatedBy string) (*dto.ServiceSummaryTemplateFieldListItem, error) {
	name := strings.TrimSpace(req.FieldName)
	fieldType := strings.TrimSpace(req.FieldType)
	if name == "" {
		return nil, errors.New("fieldName 不能为空")
	}
	if !isValidFieldType(fieldType) {
		return nil, errors.New("fieldType 非法")
	}
	if req.IsRequired != 0 && req.IsRequired != 1 {
		return nil, errors.New("isRequired 仅支持 0/1")
	}

	fieldConfig, err := buildFieldConfig(fieldType, req.FieldDesc, req.SelectOptions)
	if err != nil {
		return nil, err
	}

	if req.ID == 0 {
		row := &model.ServiceSummaryTemplateField{
			FieldID:     generateShortFieldID(),
			FieldName:   name,
			FieldType:   fieldType,
			IsRequired:  req.IsRequired,
			FieldConfig: fieldConfig,
			IsEnabled:   0,
			CreatedBy:   updatedBy,
			UpdatedBy:   updatedBy,
		}
		if err := s.getRepo().Create(ctx, row); err != nil {
			return nil, err
		}
		return s.GetServiceSummaryTemplateFieldByID(ctx, row.ID)
	}

	updates := map[string]any{
		"field_name":   name,
		"field_type":   fieldType,
		"is_required":  req.IsRequired,
		"field_config": fieldConfig,
	}
	if updatedBy != "" {
		updates["updated_by"] = updatedBy
	}
	if err := s.getRepo().UpdateBasic(ctx, req.ID, updates); err != nil {
		return nil, err
	}
	return s.GetServiceSummaryTemplateFieldByID(ctx, req.ID)
}

func parseFieldDesc(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	if v, ok := m["description"].(string); ok {
		return v
	}
	if v, ok := m["desc"].(string); ok {
		return v
	}
	return ""
}

func buildFieldConfig(fieldType, desc string, selectOptionsRaw json.RawMessage) (json.RawMessage, error) {
	m := map[string]any{"description": strings.TrimSpace(desc)}
	if supportsSelectOptionsFieldType(fieldType) {
		opts, err := normalizeSelectOptions(selectOptionsRaw)
		if err != nil {
			return nil, err
		}
		m["selectOptions"] = opts
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("fieldConfig 生成失败: %w", err)
	}
	return json.RawMessage(b), nil
}

func supportsSelectOptionsFieldType(fieldType string) bool {
	//nolint:exhaustive
	switch enum.ServiceSummaryFieldType(fieldType) {
	case enum.ServiceSummaryFieldTypeSelect,
		enum.ServiceSummaryFieldTypeRadio,
		enum.ServiceSummaryFieldTypeCheckbox:
		return true
	default:
		return false
	}
}

func normalizeSelectOptions(raw json.RawMessage) ([]dto.ServiceSummarySelectOption, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []dto.ServiceSummarySelectOption{}, nil
	}

	// 兼容前端把数组整体作为字符串传入的场景。
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var encoded string
		if err := json.Unmarshal(trimmed, &encoded); err != nil {
			return nil, errors.New("selectOptions 格式错误")
		}
		trimmed = bytes.TrimSpace([]byte(encoded))
	}

	if len(trimmed) == 0 {
		return []dto.ServiceSummarySelectOption{}, nil
	}

	var options []dto.ServiceSummarySelectOption
	if err := json.Unmarshal(trimmed, &options); err != nil {
		return nil, errors.New("selectOptions 必须是合法 JSON 数组")
	}
	if options == nil {
		options = []dto.ServiceSummarySelectOption{}
	}
	return options, nil
}

func isValidFieldType(t string) bool {
	switch enum.ServiceSummaryFieldType(t) {
	case enum.ServiceSummaryFieldTypeText,
		enum.ServiceSummaryFieldTypeTextarea,
		enum.ServiceSummaryFieldTypeSelect,
		enum.ServiceSummaryFieldTypeRadio,
		enum.ServiceSummaryFieldTypeCheckbox:
		return true
	default:
		return false
	}
}

// 数据量不大，使用短时间戳编码即可
//
//nolint:mnd // 业务逻辑，限制字段ID长度为8位
func generateShortFieldID() string {
	base := strings.ToUpper(strconv.FormatInt(time.Now().UnixNano(), 36))
	if len(base) > 8 {
		base = base[len(base)-8:]
	}
	return "F" + base
}
