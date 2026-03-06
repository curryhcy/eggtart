package model

import "encoding/json"

// ServiceSummaryTemplateField 服务总结模板字段定义表
type ServiceSummaryTemplateField struct {
	BaseModel
	FieldID     string          `json:"fieldId" gorm:"column:field_id;type:varchar(64);not null;uniqueIndex:uk_field_id;comment:字段ID"`
	FieldName   string          `json:"fieldName" gorm:"column:field_name;type:varchar(128);not null;index:idx_field_name;comment:字段名称"`
	FieldType   string          `json:"fieldType" gorm:"column:field_type;type:varchar(50);not null;comment:字段类型"`
	FieldConfig json.RawMessage `json:"fieldConfig" gorm:"column:field_config;type:json;comment:字段配置"`
	SortOrder   int             `json:"sortOrder" gorm:"column:sort_order;default:0;comment:排序顺序"`
	IsRequired  int8            `json:"isRequired" gorm:"column:is_required;type:tinyint(1);default:0;comment:是否必填：0-否，1-是"`
	IsEnabled   int8            `json:"isEnabled" gorm:"column:is_enabled;type:tinyint(1);default:0;comment:启用状态：0-默认启用，1-禁用"`
	CreatedBy   string          `json:"createdBy" gorm:"column:created_by;type:varchar(32);comment:创建人"`
	UpdatedBy   string          `json:"updatedBy" gorm:"column:updated_by;type:varchar(32);comment:更新人"`
}

func (ServiceSummaryTemplateField) TableName() string {
	return "t_service_summary_template_field"
}
