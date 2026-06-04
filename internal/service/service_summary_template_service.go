package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/enum"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
)

type ServiceSummaryTemplateService interface {
	SaveServiceSummaryTemplate(ctx context.Context, req dto.SaveServiceSummaryTemplateReq, updatedBy string) (*dto.ServiceSummaryTemplateDetailResp, error)
	GetServiceSummaryTemplateByID(ctx context.Context, id uint) (*dto.ServiceSummaryTemplateDetailResp, error)
	GetServiceSummaryTemplateOptions(ctx context.Context) ([]dto.ServiceSummaryTemplateOption, error)
	GetServiceSummaryTemplatePage(ctx context.Context, req dto.ServiceSummaryTemplatePageReq) ([]dto.ServiceSummaryTemplateListItem, int64, error)
	ChangeServiceSummaryTemplateStatus(ctx context.Context, req dto.UpdateServiceSummaryTemplateStatusReq, updatedBy string) error
}

type serviceSummaryTemplateService struct {
	repo      dao.ServiceSummaryTemplateRepository
	fieldRepo dao.ServiceSummaryTemplateFieldRepository
	once      sync.Once
}

var (
	serviceSummaryTemplateServiceInstance *serviceSummaryTemplateService
	serviceSummaryTemplateServiceOnce     sync.Once
)

func GetServiceSummaryTemplateService() ServiceSummaryTemplateService {
	serviceSummaryTemplateServiceOnce.Do(func() {
		serviceSummaryTemplateServiceInstance = &serviceSummaryTemplateService{}
	})
	return serviceSummaryTemplateServiceInstance
}

func (s *serviceSummaryTemplateService) getRepo() dao.ServiceSummaryTemplateRepository {
	s.once.Do(func() {
		s.repo = dao.NewServiceSummaryTemplateRepository(database.GetDB())
		s.fieldRepo = dao.NewServiceSummaryTemplateFieldRepository(database.GetDB())
	})
	return s.repo
}

func (s *serviceSummaryTemplateService) SaveServiceSummaryTemplate(ctx context.Context, req dto.SaveServiceSummaryTemplateReq, updatedBy string) (*dto.ServiceSummaryTemplateDetailResp, error) {
	name := strings.TrimSpace(req.TemplateName)
	if name == "" {
		return nil, errors.New("templateName 不能为空")
	}
	if len(req.FieldItems) == 0 {
		return nil, errors.New("fieldItems 不能为空")
	}

	items := normalizeFieldItems(req.FieldItems)
	_, fieldIDsRaw, fieldConfigRaw, err := buildTemplateFieldPayload(items)
	if err != nil {
		return nil, err
	}

	if req.ID == 0 {
		enabled := int8(0)
		if req.IsEnabled != nil {
			if *req.IsEnabled != 0 && *req.IsEnabled != 1 {
				return nil, errors.New("isEnabled 仅支持 0/1")
			}
			enabled = *req.IsEnabled
		}
		sortValue := 0
		if req.Sort != nil {
			sortValue = *req.Sort
		}

		row := &model.ServiceSummaryTemplate{
			TemplateID:   generateShortTemplateID(),
			TemplateName: name,
			TemplateDesc: strings.TrimSpace(req.TemplateDesc),
			FieldIDs:     fieldIDsRaw,
			FieldConfig:  fieldConfigRaw,
			Sort:         sortValue,
			IsEnabled:    enabled,
			CreatedBy:    updatedBy,
			UpdatedBy:    updatedBy,
		}
		if err := s.getRepo().Create(ctx, row); err != nil {
			return nil, err
		}
		// 统一返回结构：新增后也走详情查询，确保 fieldItems 回填 fieldName
		return s.GetServiceSummaryTemplateByID(ctx, row.ID)
	}

	var enabled int8
	var current *model.ServiceSummaryTemplate
	if req.IsEnabled == nil || req.Sort == nil {
		var findErr error
		current, findErr = s.getRepo().FindByID(ctx, req.ID)
		if findErr != nil {
			return nil, findErr
		}
	}
	if req.IsEnabled == nil {
		enabled = current.IsEnabled
	} else {
		if *req.IsEnabled != 0 && *req.IsEnabled != 1 {
			return nil, errors.New("isEnabled 仅支持 0/1")
		}
		enabled = *req.IsEnabled
	}

	var sortValue int
	if req.Sort == nil {
		sortValue = current.Sort
	} else {
		sortValue = *req.Sort
	}

	updates := map[string]any{
		"template_name": name,
		"template_desc": strings.TrimSpace(req.TemplateDesc),
		"field_ids":     fieldIDsRaw,
		"field_config":  fieldConfigRaw,
		"sort":          sortValue,
		"is_enabled":    enabled,
	}
	if updatedBy != "" {
		updates["updated_by"] = updatedBy
	}
	if err := s.getRepo().UpdateBasic(ctx, req.ID, updates); err != nil {
		return nil, err
	}
	return s.GetServiceSummaryTemplateByID(ctx, req.ID)
}

func (s *serviceSummaryTemplateService) GetServiceSummaryTemplateByID(ctx context.Context, id uint) (*dto.ServiceSummaryTemplateDetailResp, error) {
	row, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	items, fieldIDs := parseTemplateFieldPayload(row.FieldIDs, row.FieldConfig)
	items, err = s.fillFieldNames(ctx, items, fieldIDs)
	if err != nil {
		return nil, err
	}
	return &dto.ServiceSummaryTemplateDetailResp{
		ID:           row.ID,
		TemplateID:   row.TemplateID,
		TemplateName: row.TemplateName,
		TemplateDesc: row.TemplateDesc,
		Sort:         row.Sort,
		IsEnabled:    row.IsEnabled,
		FieldItems:   items,
		FieldIDs:     fieldIDs,
		FieldConfig:  row.FieldConfig,
	}, nil
}

func (s *serviceSummaryTemplateService) GetServiceSummaryTemplateOptions(ctx context.Context) ([]dto.ServiceSummaryTemplateOption, error) {
	rows, err := s.getRepo().ListTemplateOptions(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []dto.ServiceSummaryTemplateOption{}, nil
	}
	return rows, nil
}

func (s *serviceSummaryTemplateService) GetServiceSummaryTemplatePage(ctx context.Context, req dto.ServiceSummaryTemplatePageReq) ([]dto.ServiceSummaryTemplateListItem, int64, error) {
	rows, total, err := s.getRepo().ListByPage(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return []dto.ServiceSummaryTemplateListItem{}, total, nil
	}

	// 预分配切片容量，预估每个模板最多2个字段
	allFieldIDs := make([]string, 0, len(rows)*2) //nolint:mnd
	perRowFieldIDs := make([][]string, len(rows))
	perRowItems := make([][]dto.TemplateFieldOrder, len(rows))
	for i, r := range rows {
		items, ids := parseTemplateFieldPayload(r.FieldIDs, r.FieldConfig)
		perRowItems[i] = items
		perRowFieldIDs[i] = ids
		allFieldIDs = append(allFieldIDs, ids...)
	}

	type fieldExtra struct {
		name          string
		fieldType     string
		selectOptions string
		isRequired    int8
		isEnabled     int8
	}
	extraMap := map[string]fieldExtra{}
	if len(allFieldIDs) > 0 {
		fieldRows, qErr := s.fieldRepo.FindByFieldIDs(ctx, allFieldIDs)
		if qErr != nil {
			return nil, 0, qErr
		}
		for _, fr := range fieldRows {
			extraMap[fr.FieldID] = fieldExtra{
				name:          fr.FieldName,
				fieldType:     fr.FieldType,
				selectOptions: parseTemplateFieldSelectOptions(fr.FieldConfig),
				isRequired:    fr.IsRequired,
				isEnabled:     fr.IsEnabled,
			}
		}
	}

	list := make([]dto.ServiceSummaryTemplateListItem, 0, len(rows))
	for i, r := range rows {
		names := make([]string, 0, len(perRowFieldIDs[i]))
		items := perRowItems[i]
		for j := range items {
			if extra, ok := extraMap[items[j].FieldID]; ok {
				if extra.name != "" {
					items[j].FieldName = extra.name
					names = append(names, extra.name)
				}
				items[j].FieldType = extra.fieldType
				items[j].IsRequired = extra.isRequired
				items[j].IsEnabled = extra.isEnabled
				if extra.selectOptions != "" {
					items[j].SelectOptions = extra.selectOptions
				}
			}
		}
		list = append(list, dto.ServiceSummaryTemplateListItem{
			ID:                 r.ID,
			TemplateID:         r.TemplateID,
			TemplateName:       r.TemplateName,
			TemplateDesc:       r.TemplateDesc,
			Sort:               r.Sort,
			FieldItems:         items,
			FieldIDs:           perRowFieldIDs[i],
			FieldConfig:        r.FieldConfig,
			SelectedFieldNames: strings.Join(names, ","),
			IsEnabled:          r.IsEnabled,
			IsEnabledName:      enum.ServiceSummaryFieldEnabledStatus(r.IsEnabled).String(),
			CreatedBy:          r.CreatedBy,
			UpdatedBy:          r.UpdatedBy,
			CreatedAt:          r.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:          r.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return list, total, nil
}

func (s *serviceSummaryTemplateService) ChangeServiceSummaryTemplateStatus(ctx context.Context, req dto.UpdateServiceSummaryTemplateStatusReq, updatedBy string) error {
	if req.ID == 0 {
		return fmt.Errorf("id 不能为空")
	}
	if req.IsDeleted != nil && req.IsEnabled != nil {
		return fmt.Errorf("isDeleted 与 isEnabled 只能传一个")
	}
	if req.IsDeleted == nil && req.IsEnabled == nil {
		return fmt.Errorf("isDeleted 或 isEnabled 必传其一")
	}
	if req.IsDeleted != nil {
		if *req.IsDeleted != 1 {
			return fmt.Errorf("isDeleted 仅支持 1")
		}
		return s.getRepo().Delete(ctx, req.ID, updatedBy)
	}
	if *req.IsEnabled != 0 && *req.IsEnabled != 1 {
		return fmt.Errorf("isEnabled 仅支持 0/1")
	}
	return s.getRepo().UpdateStatus(ctx, req.ID, *req.IsEnabled, updatedBy)
}

func normalizeFieldItems(items []dto.TemplateFieldOrder) []dto.TemplateFieldOrder {
	out := make([]dto.TemplateFieldOrder, 0, len(items))
	for _, it := range items {
		fid := strings.TrimSpace(it.FieldID)
		if fid == "" {
			continue
		}
		out = append(out, dto.TemplateFieldOrder{FieldID: fid, Sort: it.Sort})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out
}

func buildTemplateFieldPayload(items []dto.TemplateFieldOrder) ([]string, json.RawMessage, json.RawMessage, error) {
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.FieldID)
	}
	idsRaw, err := json.Marshal(ids)
	if err != nil {
		return nil, nil, nil, err
	}
	cfgRaw, err := json.Marshal(items)
	if err != nil {
		return nil, nil, nil, err
	}
	return ids, json.RawMessage(idsRaw), json.RawMessage(cfgRaw), nil
}

func parseTemplateFieldPayload(fieldIDsRaw, fieldConfigRaw json.RawMessage) ([]dto.TemplateFieldOrder, []string) {
	var ids []string
	_ = json.Unmarshal(fieldIDsRaw, &ids)
	var items []dto.TemplateFieldOrder
	if len(fieldConfigRaw) > 0 {
		_ = json.Unmarshal(fieldConfigRaw, &items)
	}
	if len(items) == 0 && len(ids) > 0 {
		items = make([]dto.TemplateFieldOrder, 0, len(ids))
		for i, id := range ids {
			items = append(items, dto.TemplateFieldOrder{FieldID: id, Sort: i + 1})
		}
	}
	return items, ids
}

func (s *serviceSummaryTemplateService) fillFieldNames(ctx context.Context, items []dto.TemplateFieldOrder, fieldIDs []string) ([]dto.TemplateFieldOrder, error) {
	if len(items) == 0 {
		return items, nil
	}
	if len(fieldIDs) == 0 {
		fieldIDs = make([]string, 0, len(items))
		for _, it := range items {
			if it.FieldID != "" {
				fieldIDs = append(fieldIDs, it.FieldID)
			}
		}
	}
	rows, err := s.fieldRepo.FindByFieldIDs(ctx, fieldIDs)

	if err != nil {
		return nil, err
	}
	logger.Infof(nil, " rows: %+v", rows)
	type fieldExtra struct {
		name          string
		fieldType     string
		selectOptions string
		isRequired    int8
		isEnabled     int8
	}
	extraMap := make(map[string]fieldExtra, len(rows))
	for _, r := range rows {
		extraMap[r.FieldID] = fieldExtra{
			name:          r.FieldName,
			fieldType:     r.FieldType,
			selectOptions: parseTemplateFieldSelectOptions(r.FieldConfig),
			isRequired:    r.IsRequired,
			isEnabled:     r.IsEnabled,
		}
	}
	for i := range items {
		if extra, ok := extraMap[items[i].FieldID]; ok {
			items[i].FieldName = extra.name
			items[i].FieldType = extra.fieldType
			items[i].IsRequired = extra.isRequired
			items[i].IsEnabled = extra.isEnabled
			if extra.selectOptions != "" {
				items[i].SelectOptions = extra.selectOptions
			}
		}
	}
	return items, nil
}

func parseTemplateFieldSelectOptions(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var cfg struct {
		SelectOptions []dto.ServiceSummarySelectOption `json:"selectOptions"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil || len(cfg.SelectOptions) == 0 {
		return ""
	}
	b, err := json.Marshal(cfg.SelectOptions)
	if err != nil {
		return ""
	}
	return string(b)
}

//nolint:mnd // 业务逻辑，限制模板ID长度为8位
func generateShortTemplateID() string {
	base := strings.ToUpper(strconv.FormatInt(time.Now().UnixNano(), 36))
	if len(base) > 8 {
		base = base[len(base)-8:]
	}
	return "T" + base
}
