package dto

import "encoding/json"

// ServiceSummaryTemplateFieldPageReq 字段列表分页请求
type ServiceSummaryTemplateFieldPageReq struct {
	Page     int `form:"page" json:"page" binding:"required,min=1"`
	PageSize int `form:"pageSize" json:"pageSize" binding:"required,min=1,max=100"`
}

// ServiceSummaryTemplateFieldListItem 字段列表项
type ServiceSummaryTemplateFieldListItem struct {
	ID             uint            `json:"id"`
	FieldID        string          `json:"fieldId"`
	FieldName      string          `json:"fieldName"`
	FieldType      string          `json:"fieldType"`
	FieldTypeName  string          `json:"fieldTypeName"`
	IsRequired     int8            `json:"isRequired"`
	IsRequiredName string          `json:"IsRequiredName"`
	FieldDesc      string          `json:"fieldDesc"`
	IsEnabled      int8            `json:"isEnabled"`
	IsEnabledName  string          `json:"isEnabledName"`
	FieldConfig    json.RawMessage `json:"fieldConfig"`
}

// UpdateServiceSummaryTemplateFieldStatusReq 字段状态变更请求
// isEnabled 与 isDeleted 二选一：
// - isEnabled: 0/1，更新启停
// - isDeleted: 1，执行删除
// 注意：当 isDeleted=1 时会更新 deleted_at
type UpdateServiceSummaryTemplateFieldStatusReq struct {
	ID        uint  `json:"id"`
	IsEnabled *int8 `json:"isEnabled,omitempty"`
	IsDeleted *int8 `json:"isDeleted,omitempty"`
}

// ServiceSummaryTemplateFieldDetailReq 根据ID查询字段详情请求
type ServiceSummaryTemplateFieldDetailReq struct {
	ID uint `json:"id"`
}

// SaveServiceSummaryTemplateFieldReq 保存/编辑字段请求
// id=0 或不传：新增；id>0：更新
type SaveServiceSummaryTemplateFieldReq struct {
	ID         uint   `json:"id,omitempty"`
	FieldName  string `json:"fieldName"`
	FieldType  string `json:"fieldType"`
	IsRequired int8   `json:"isRequired"`
	FieldDesc  string `json:"fieldDesc,omitempty"`
}
