package model

import (
	"time"
)

// TicketFeedbackFirstLine 一线升级工单反馈内容表
type TicketFeedbackFirstLine struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	// 关联工单
	TicketID uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`

	// 进线信息
	CallTime  *time.Time `json:"call_time" gorm:"type:datetime;not null;comment:进线时间"`
	CallPhone string     `json:"call_phone" gorm:"type:varchar(32);not null;comment:进线号码"`

	// 升级信息
	UpgradeReason string `json:"upgrade_reason" gorm:"type:varchar(255);not null;comment:升级原因"`

	// 服务分类
	CategoryID1   int    `json:"category_id1" gorm:"comment:一级分类ID"`
	CategoryName1 string `json:"category_name1" gorm:"type:varchar(64);comment:一级分类名称"`
	CategoryID2   int    `json:"category_id2" gorm:"comment:二级分类ID"`
	CategoryName2 string `json:"category_name2" gorm:"type:varchar(64);comment:二级分类名称"`

	// 关联信息
	RelatedPolicy  string `json:"related_policy" gorm:"type:varchar(64);comment:关联保单"`
	ServiceRecord  string `json:"service_record" gorm:"type:text;comment:服务记录"`

	// 坐席信息
	SeatName string `json:"seat_name" gorm:"type:varchar(64);not null;comment:接线坐席"`
	SeatID   string `json:"seat_id" gorm:"type:varchar(32);comment:坐席ID"`

	// 创建信息
	CreatedBy string `json:"created_by" gorm:"type:varchar(64);not null;comment:创建人"`
	CreatorID uint64 `json:"creator_id" gorm:"comment:创建人ID"`
	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
}

// TableName 指定表名
func (TicketFeedbackFirstLine) TableName() string {
	return "t_ticket_feedback_firstline"
}
