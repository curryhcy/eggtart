package model

import "time"

const (
	InternalMessageStatusPending int8 = 0 // 待播报
	InternalMessageStatusClaimed int8 = 1 // 已领取待确认
	InternalMessageStatusDone    int8 = 2 // 已播报
	InternalMessageStatusFailed  int8 = 3 // 失败
)

// InternalMessageDelivery 站内信投递状态表（按用户）
type InternalMessageDelivery struct {
	ID            uint64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	DeliveryID    string     `json:"deliveryId" gorm:"column:delivery_id;type:varchar(64);not null;uniqueIndex:uk_delivery_id;comment:投递ID"`
	MessageID     string     `json:"messageId" gorm:"column:message_id;type:varchar(64);not null;index:idx_message_id;comment:消息ID"`
	UserID        uint64     `json:"userId" gorm:"column:user_id;not null;uniqueIndex:uk_user_message,priority:1;index:idx_user_status,priority:1;comment:接收用户ID"`
	Status        int8       `json:"status" gorm:"column:status;type:tinyint;not null;default:0;index:idx_user_status,priority:2;index:idx_ack_deadline,priority:1;comment:状态"`
	ClaimAt       *time.Time `json:"claimAt" gorm:"column:claim_at;type:datetime;comment:领取时间"`
	AckAt         *time.Time `json:"ackAt" gorm:"column:ack_at;type:datetime;comment:确认时间"`
	AckDeadlineAt *time.Time `json:"ackDeadlineAt" gorm:"column:ack_deadline_at;type:datetime;index:idx_ack_deadline,priority:2;comment:确认截止时间"`
	RetryCount    int        `json:"retryCount" gorm:"column:retry_count;not null;default:0;comment:重试次数"`
	LastError     string     `json:"lastError" gorm:"column:last_error;type:varchar(255);comment:错误信息"`
	CreatedAt     time.Time  `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time  `json:"updatedAt" gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"`
	IsDeleted     int8       `json:"isDeleted" gorm:"column:is_deleted;type:tinyint;not null;default:0;uniqueIndex:uk_user_message,priority:2;comment:软删除"`
}

func (InternalMessageDelivery) TableName() string {
	return "t_internal_message_delivery"
}
