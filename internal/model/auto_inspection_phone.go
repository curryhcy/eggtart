package model

import "time"

// AutoInspectionPhone 巡检手机号名单。
type AutoInspectionPhone struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	Phone     string    `json:"phone" gorm:"column:phone;type:varchar(32);not null;comment:手机号"`
	Name      string    `json:"name" gorm:"column:name;type:varchar(64);not null;default:'';comment:姓名"`
	Enabled   int       `json:"enabled" gorm:"column:enabled;type:tinyint;not null;default:1;comment:是否启用: 1启用 0停用"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime;comment:创建时间"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime;comment:更新时间"`
}

func (AutoInspectionPhone) TableName() string {
	return "t_auto_inspection_phone"
}
