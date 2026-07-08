package model

import "time"

// CallPhoneTemp 临时号码池表
// sex: 1-男, 2-女
type CallPhoneTemp struct {
	ID        uint64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	CallPhone string     `json:"call_phone" gorm:"column:call_phone;type:varchar(32);not null;comment:呼入号码"`
	Sex       int8       `json:"sex" gorm:"column:sex;type:tinyint;not null;comment:性别:1-男,2-女"`
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
	IsDeleted int8       `json:"-" gorm:"column:is_deleted;type:tinyint;default:0;comment:是否删除:0-否,1-是"`
	DeletedAt *time.Time `json:"-" gorm:"column:deleted_at"`
}

func (CallPhoneTemp) TableName() string {
	return "t_call_phone_temp"
}
