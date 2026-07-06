package model

import "encoding/json"

// SlaRule SLA 规则配置。
type SlaRule struct {
	BaseModel
	RuleName                     string          `json:"ruleName" gorm:"column:rule_name;type:varchar(64);not null;comment:规则名称"`
	ActiveRuleNameKey            *string         `json:"-" gorm:"column:active_rule_name_key;type:varchar(128);uniqueIndex:uk_sla_rule_active_name;comment:未删除规则名称唯一键"`
	Priority                     int             `json:"priority" gorm:"column:priority;type:int;not null;comment:SLA 规则优先级"`
	ActivePriorityKey            *int            `json:"-" gorm:"column:active_priority_key;uniqueIndex:uk_sla_rule_active_priority;comment:未删除优先级唯一键"`
	Urgency                      int8            `json:"urgency" gorm:"column:urgency;type:tinyint;not null;comment:规则紧急程度"`
	Status                       int8            `json:"status" gorm:"column:status;type:tinyint(1);not null;default:0;comment:状态 0=禁用 1=启用"`
	Version                      int             `json:"version" gorm:"column:version;type:int;not null;default:1;comment:规则版本"`
	ConditionsJSON               json.RawMessage `json:"conditionsJson" gorm:"column:conditions_json;type:json;comment:触发条件 JSON"`
	BusinessTypeValuesJSON       json.RawMessage `json:"businessTypeValuesJson" gorm:"column:business_type_values_json;type:json;comment:业务主体 value 列表"`
	OverallDurationSeconds       int             `json:"overallDurationSeconds" gorm:"column:overall_duration_seconds;type:int;not null;comment:整体处理时长目标，单位秒"`
	FirstResponseDurationSeconds int             `json:"firstResponseDurationSeconds" gorm:"column:first_response_duration_seconds;type:int;not null;comment:人工首响应时长目标，单位秒"`
	HandlingDurationSeconds      int             `json:"handlingDurationSeconds" gorm:"column:handling_duration_seconds;type:int;not null;comment:人工处理时长目标，单位秒"`
	ReminderConfigJSON           json.RawMessage `json:"reminderConfigJson" gorm:"column:reminder_config_json;type:json;comment:提醒配置 JSON"`
	CreatedBy                    uint            `json:"createdBy" gorm:"column:created_by;comment:创建人 ID"`
	UpdatedBy                    uint            `json:"updatedBy" gorm:"column:updated_by;comment:更新人 ID"`
}

func (SlaRule) TableName() string {
	return "t_sla_rule"
}
