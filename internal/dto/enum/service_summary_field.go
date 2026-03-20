package enum

const StringUnknown = "未知"

// ServiceSummaryFieldType 模板字段类型枚举
type ServiceSummaryFieldType string

const (
	ServiceSummaryFieldTypeText     ServiceSummaryFieldType = "text"     // 单行文本
	ServiceSummaryFieldTypeTextarea ServiceSummaryFieldType = "textarea" // 多行文本
	ServiceSummaryFieldTypeSelect   ServiceSummaryFieldType = "select"   // 下拉列表
	ServiceSummaryFieldTypeRadio    ServiceSummaryFieldType = "radio"    // 单选框
	ServiceSummaryFieldTypeCheckbox ServiceSummaryFieldType = "checkbox" // 复选框
)

func (t ServiceSummaryFieldType) String() string {
	switch t {
	case ServiceSummaryFieldTypeText:
		return "单行文本"
	case ServiceSummaryFieldTypeTextarea:
		return "多行文本"
	case ServiceSummaryFieldTypeSelect:
		return "下拉列表"
	case ServiceSummaryFieldTypeRadio:
		return "单选框"
	case ServiceSummaryFieldTypeCheckbox:
		return "复选框"
	default:
		return StringUnknown
	}
}

// ServiceSummaryFieldEnabledStatus 字段启用状态枚举
// 0-启用, 1-禁用
type ServiceSummaryFieldEnabledStatus int8

const (
	ServiceSummaryFieldEnabled  ServiceSummaryFieldEnabledStatus = 0
	ServiceSummaryFieldDisabled ServiceSummaryFieldEnabledStatus = 1
)

func (s ServiceSummaryFieldEnabledStatus) String() string {
	if s == ServiceSummaryFieldEnabled {
		return "启用"
	}
	return "禁用"
}

// ServiceSummaryFieldRequiredStatus 字段必填状态枚举
// 0-非必填, 1-必填
type ServiceSummaryFieldRequiredStatus int8

const (
	ServiceSummaryFieldOptional ServiceSummaryFieldRequiredStatus = 0
	ServiceSummaryFieldRequired ServiceSummaryFieldRequiredStatus = 1
)

func (s ServiceSummaryFieldRequiredStatus) String() string {
	if s == ServiceSummaryFieldRequired {
		return "是"
	}
	return "否"
}
