package model

import "encoding/json"

// ServiceSummaryTemplate 服务总结模板表
type ServiceSummaryTemplate struct {
	BaseModel
	TemplateID   string          `json:"templateId" gorm:"column:template_id;type:varchar(64);not null;uniqueIndex:uk_template_id;comment:模板ID"`
	TemplateName string          `json:"templateName" gorm:"column:template_name;type:varchar(128);not null;index:idx_template_name;comment:模板名称"`
	TemplateDesc string          `json:"templateDesc" gorm:"column:template_desc;type:text;comment:模板描述"`
	FieldIDs     json.RawMessage `json:"fieldIds" gorm:"column:field_ids;type:json;not null;comment:字段ID组"`
	FieldConfig  json.RawMessage `json:"fieldConfig" gorm:"column:field_config;type:json;comment:字段配置"`
	Sort         int             `json:"sort" gorm:"column:sort;type:int;not null;default:0;index:idx_sort;comment:排序值"`
	IsEnabled    int8            `json:"isEnabled" gorm:"column:is_enabled;type:tinyint(1);default:0;comment:启用状态：0-默认启用，1-禁用"`
	CreatedBy    string          `json:"createdBy" gorm:"column:created_by;type:varchar(32);comment:创建人"`
	UpdatedBy    string          `json:"updatedBy" gorm:"column:updated_by;type:varchar(32);comment:更新人"`
}

func (ServiceSummaryTemplate) TableName() string {
	return "t_service_summary_template"
}
