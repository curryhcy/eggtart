package model

import "time"

// TaskCallSubsidiary 任务通话标签附属记录。
type TaskCallSubsidiary struct {
	ID            uint64    `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	MainID        string    `json:"main_id" gorm:"column:main_id;type:varchar(64);not null;default:'';index:idx_main_id;index:idx_main_level,priority:1"`
	CustomerPhone string    `json:"customer_phone" gorm:"column:customer_phone;type:varchar(32);not null;default:'';index:idx_customer_phone"`
	TagCode       string    `json:"tag_code" gorm:"column:tag_code;type:varchar(64);not null;default:'';index:idx_tag_code"`
	TagLevel      string    `json:"tag_level" gorm:"column:tag_level;type:varchar(16);not null;default:'';index:idx_main_level,priority:2"`
	TagName       string    `json:"tag_name" gorm:"column:tag_name;type:varchar(128);not null;default:''"`
	IsDeleted     uint8     `json:"is_deleted" gorm:"column:is_deleted;type:tinyint(1);not null;default:0"`
	CreatedAt     time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (TaskCallSubsidiary) TableName() string {
	return "t_task_call_subsidiary"
}
