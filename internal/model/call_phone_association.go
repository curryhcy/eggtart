package model

import "time"

// CallPhoneAssociation 客服手工手机号关联记录
type CallPhoneAssociation struct {
	ID            uint64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	MainID        string     `json:"main_id" gorm:"column:main_id;type:varchar(64);not null;comment:当前通话唯一ID（前端传入）"`
	CallID        *string    `json:"call_id" gorm:"column:call_id;type:varchar(64);comment:通话ID（可选，便于和通话表关联）"`
	IncomingPhone string     `json:"incoming_phone" gorm:"column:incoming_phone;type:varchar(32);not null;comment:当前进线手机号"`
	ProvidedPhone string     `json:"provided_phone" gorm:"column:provided_phone;type:varchar(32);not null;comment:用户提供的新手机号"`
	CreatedBy     string     `json:"created_by" gorm:"column:created_by;type:varchar(64);comment:创建人"`
	UpdatedBy     string     `json:"updated_by" gorm:"column:updated_by;type:varchar(64);comment:更新人"`
	CreatedAt     time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
	IsDeleted     int8       `json:"-" gorm:"column:is_deleted;type:tinyint;default:0;comment:是否删除：0=否 1=是"`
	DeletedAt     *time.Time `json:"-" gorm:"column:deleted_at"`
}

func (CallPhoneAssociation) TableName() string {
	return "t_call_phone_association"
}
