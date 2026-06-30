package model

import "time"

// SMSSendLog 短信发送记录。
type SMSSendLog struct {
	ID            uint64    `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	SMSScene      string    `json:"sms_scene" gorm:"column:sms_scene;type:varchar(32);not null;default:'outbound_fail_followup'"`
	CustomerPhone string    `json:"customer_phone" gorm:"column:customer_phone;type:varchar(32);not null"`
	MainID        string    `json:"main_id" gorm:"column:main_id;type:varchar(128);not null;default:''"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (SMSSendLog) TableName() string {
	return "t_sms_send_log"
}
