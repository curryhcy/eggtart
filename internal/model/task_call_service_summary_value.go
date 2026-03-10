package model

import "time"

// TaskCallServiceSummaryValue 服务总结字段值表
type TaskCallServiceSummaryValue struct {
	ID         uint64    `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`
	SummaryID  string    `json:"summaryId" gorm:"column:summary_id;type:varchar(64);not null;index:idx_summary_id;comment:服务总结ID"`
	CallID     string    `json:"callId" gorm:"column:call_id;type:varchar(64);not null;index:idx_call_id;comment:通话记录ID"`
	FieldID    string    `json:"fieldId" gorm:"column:field_id;type:varchar(64);not null;index:idx_field_id;comment:字段ID"`
	FieldValue string    `json:"fieldValue" gorm:"column:field_value;type:text;comment:字段值"`
	FieldType  string    `json:"fieldType" gorm:"column:field_type;type:varchar(50);not null;comment:字段类型"`
	SortOrder  int       `json:"sortOrder" gorm:"column:sort_order;default:0;comment:排序顺序"`
	CreatedAt  time.Time `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt  time.Time `json:"updatedAt" gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}

func (TaskCallServiceSummaryValue) TableName() string {
	return "t_task_call_service_summary_value"
}
