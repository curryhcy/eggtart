package model

import "time"

// CallPhoneAssociation 客服手工手机号关联记录
type CallPhoneAssociation struct {
	ID                       uint64     `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
	MainID                   string     `json:"main_id" gorm:"column:main_id;type:varchar(64);not null;comment:当前通话唯一ID（前端传入）"`
	IncomingPhone            string     `json:"incoming_phone" gorm:"column:incoming_phone;type:varchar(32);not null;comment:当前进线手机号"`
	IncomingIsPrimaryContact int8       `json:"incoming_is_primary_contact" gorm:"column:incoming_is_primary_contact;type:tinyint;not null;default:0;comment:incoming_phone是否主联系人：0=否 1=是"`
	IncomingContactDesc      string     `json:"incoming_contact_desc" gorm:"column:incoming_contact_desc;type:varchar(255);comment:incoming_phone关系描述（如本人/父亲/子女）"`
	ProvidedPhone            string     `json:"provided_phone" gorm:"column:provided_phone;type:varchar(32);not null;comment:用户提供的新手机号"`
	ProvidedIsPrimaryContact int8       `json:"provided_is_primary_contact" gorm:"column:provided_is_primary_contact;type:tinyint;not null;default:0;comment:provided_phone是否主联系人：0=否 1=是"`
	ProvidedContactDesc      string     `json:"provided_contact_desc" gorm:"column:provided_contact_desc;type:varchar(255);comment:provided_phone关系描述（如本人/父亲/子女）"`
	CreatedBy                string     `json:"created_by" gorm:"column:created_by;type:varchar(64);comment:创建人"`
	UpdatedBy                string     `json:"updated_by" gorm:"column:updated_by;type:varchar(64);comment:更新人"`
	CreatedAt                time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt                time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
	IsDeleted                int8       `json:"-" gorm:"column:is_deleted;type:tinyint;default:0;comment:是否删除：0=否 1=是"`
	DeletedAt                *time.Time `json:"-" gorm:"column:deleted_at"`
}

func (CallPhoneAssociation) TableName() string {
	return "t_call_phone_association"
}
