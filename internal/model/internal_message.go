package model

import "time"

// InternalMessage 站内信主表
type InternalMessage struct {
	ID          uint64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	MessageID   string     `json:"messageId" gorm:"column:message_id;type:varchar(64);not null;uniqueIndex:uk_message_id;comment:业务消息ID"`
	Title       string     `json:"title" gorm:"column:title;type:varchar(200);not null;default:'';comment:标题"`
	Content     string     `json:"content" gorm:"column:content;type:text;not null;comment:内容"`
	MessageType string     `json:"messageType" gorm:"column:message_type;type:varchar(32);not null;default:'broadcast';comment:消息类型"`
	Priority    int        `json:"priority" gorm:"column:priority;not null;default:0;index:idx_priority_created;comment:优先级"`
	StartAt     *time.Time `json:"startAt" gorm:"column:start_at;type:datetime;index:idx_time_window;comment:生效时间"`
	EndAt       *time.Time `json:"endAt" gorm:"column:end_at;type:datetime;index:idx_time_window;comment:失效时间"`
	BizKey      string     `json:"bizKey" gorm:"column:biz_key;type:varchar(128);comment:业务幂等键"`
	CreatedBy   string     `json:"createdBy" gorm:"column:created_by;type:varchar(64);comment:创建人"`
	UpdatedBy   string     `json:"updatedBy" gorm:"column:updated_by;type:varchar(64);comment:更新人"`
	IsEnabled   int8       `json:"isEnabled" gorm:"column:is_enabled;type:tinyint;not null;default:0;index:idx_is_enabled;comment:启用状态 0未启用 1启用"`
	CreatedAt   time.Time  `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time  `json:"updatedAt" gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
	IsDeleted   int8       `json:"isDeleted" gorm:"column:is_deleted;type:tinyint;not null;default:0;index:idx_is_deleted;comment:软删除"`
}

func (InternalMessage) TableName() string {
	return "t_internal_message"
}
