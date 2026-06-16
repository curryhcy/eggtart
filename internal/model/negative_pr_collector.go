package model

import "time"

type NegativePRChatCursor struct {
	ChatID    string    `json:"chat_id" gorm:"column:chat_id;type:varchar(128);primaryKey;comment:飞书群聊ID"`
	LastTS    int64     `json:"last_ts" gorm:"column:last_ts;type:bigint;not null;comment:已扫描窗口右端时间戳，单位秒"`
	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}

func (NegativePRChatCursor) TableName() string {
	return "t_negative_pr_chat_cursor"
}

type NegativePRSeenMessage struct {
	MessageID   string    `json:"message_id" gorm:"column:message_id;type:varchar(128);primaryKey;comment:飞书消息ID"`
	ChatID      string    `json:"chat_id" gorm:"column:chat_id;type:varchar(128);not null;index:idx_chat_id;comment:飞书群聊ID"`
	CreatedAtTS int64     `json:"created_at_ts" gorm:"column:created_at_ts;type:bigint;not null;index:idx_created_at_ts;comment:消息创建时间戳，单位秒"`
	CreatedAt   time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}

func (NegativePRSeenMessage) TableName() string {
	return "t_negative_pr_seen_message"
}
