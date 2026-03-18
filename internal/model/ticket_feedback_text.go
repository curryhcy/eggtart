package model

import (
	"time"
)

// TicketFeedbackText 其他来源工单反馈内容表
type TicketFeedbackText struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	// 关联工单
	TicketID uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`

	// 富文本内容
	Content string `json:"content" gorm:"type:text;not null;comment:富文本内容"`

	// 创建信息
	CreatedBy string `json:"created_by" gorm:"type:varchar(64);not null;comment:创建人"`
	CreatorID uint64 `json:"creator_id" gorm:"comment:创建人ID"`
	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
}

// TableName 指定表名
func (TicketFeedbackText) TableName() string {
	return "t_ticket_feedback_text"
}
