package dto

import "encoding/json"

// TemplateFieldOrder 模板字段项（带顺序）
type TemplateFieldOrder struct {
	FieldID       string `json:"fieldId"`
	FieldName     string `json:"fieldName,omitempty"`
	FieldType     string `json:"fieldType,omitempty"`
	SelectOptions string `json:"selectOptions,omitempty"`
	IsRequired    int8   `json:"isRequired"`
	IsEnabled     int8   `json:"isEnabled"`
	Sort          int    `json:"sort"`
}

// SaveServiceSummaryTemplateReq 保存/编辑模板请求
// id 不传或为0时新增；id>0时更新
// isEnabled: 可不传，不传按默认值 0（启用）处理；更新不传保持原值
type SaveServiceSummaryTemplateReq struct {
	ID           uint                 `json:"id,omitempty"`
	TemplateName string               `json:"templateName"`
	TemplateDesc string               `json:"templateDesc,omitempty"`
	Sort         *int                 `json:"sort,omitempty"`
	IsEnabled    *int8                `json:"isEnabled,omitempty"`
	FieldItems   []TemplateFieldOrder `json:"fieldItems"`
}

// ServiceSummaryTemplateDetailResp 模板详情返回
type ServiceSummaryTemplateDetailResp struct {
	ID           uint                 `json:"id"`
	TemplateID   string               `json:"templateId"`
	TemplateName string               `json:"templateName"`
	TemplateDesc string               `json:"templateDesc"`
	Sort         int                  `json:"sort"`
	IsEnabled    int8                 `json:"isEnabled"`
	FieldItems   []TemplateFieldOrder `json:"fieldItems"`
	FieldIDs     []string             `json:"fieldIds"`
	FieldConfig  json.RawMessage      `json:"fieldConfig"`
}

// ServiceSummaryTemplatePageReq 模板列表分页请求
type ServiceSummaryTemplatePageReq struct {
	PageReq
	TemplateName string `json:"templateName" form:"templateName"`
	IsEnabled    *int8  `json:"isEnabled" form:"isEnabled"`
}

// ServiceSummaryTemplateListItem 模板列表项
type ServiceSummaryTemplateListItem struct {
	ID                 uint                 `json:"id"`
	TemplateID         string               `json:"templateId"`
	TemplateName       string               `json:"templateName"`
	TemplateDesc       string               `json:"templateDesc"`
	Sort               int                  `json:"sort"`
	FieldItems         []TemplateFieldOrder `json:"fieldItems"`
	FieldIDs           []string             `json:"fieldIds"`
	FieldConfig        json.RawMessage      `json:"fieldConfig"`
	SelectedFieldNames string               `json:"selectedFieldNames"` // 中文字段名逗号分割
	IsEnabled          int8                 `json:"isEnabled"`
	IsEnabledName      string               `json:"isEnabledName"`
	CreatedBy          string               `json:"createdBy"`
	UpdatedBy          string               `json:"updatedBy"`
	CreatedAt          string               `json:"createdAt"`
	UpdatedAt          string               `json:"updatedAt"`
}

// ServiceSummaryTemplateOption 模板下拉选项
type ServiceSummaryTemplateOption struct {
	TemplateID   string `json:"templateId"`
	TemplateName string `json:"templateName"`
}

// UpdateServiceSummaryTemplateStatusReq 模板删除/状态更新请求
// isDeleted 与 isEnabled 二选一
type UpdateServiceSummaryTemplateStatusReq struct {
	ID        uint  `json:"id"`
	IsDeleted *int8 `json:"isDeleted,omitempty"`
	IsEnabled *int8 `json:"isEnabled,omitempty"`
}
