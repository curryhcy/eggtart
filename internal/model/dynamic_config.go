package model

import "time"

// DynamicConfig gigi 动态配置表
type DynamicConfig struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Category    string    `gorm:"column:category;type:varchar(255);not null" json:"category"`
	ConfigKey   string    `gorm:"column:config_key;type:varchar(255);not null" json:"config_key"`
	ConfigValue string    `gorm:"column:config_value;type:text;not null" json:"config_value"`
	ConfigType  string    `gorm:"column:config_type;type:varchar(64);not null" json:"config_type"`
	Doc         string    `gorm:"column:doc;type:varchar(255);not null" json:"doc"`
	Operator    int64     `gorm:"column:operator" json:"operator"` // 操作人ID
	CreatedAt   time.Time `gorm:"column:created_at;type:timestamp;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:timestamp;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" json:"updated_at"`

	OperatorCn string `gorm:"-" json:"operator_cn"` // 操作人
}

func (DynamicConfig) TableName() string {
	return "dynamic_config"
}
