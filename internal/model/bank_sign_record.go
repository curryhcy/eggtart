package model

import "time"

// BankSignRecord gigi bank_sign_records 表（仅用于按手机号反查投保人真实姓名）
type BankSignRecord struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	PhoneNumber  string    `gorm:"column:phone_number;type:varchar(32);not null" json:"phone_number"`
	MaskMobileNo string    `gorm:"column:mask_mobile_no;type:varchar(32);not null" json:"mask_mobile_no"`
	RealName     string    `gorm:"column:real_name;type:varchar(16);not null" json:"real_name"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (BankSignRecord) TableName() string {
	return "bank_sign_records"
}
