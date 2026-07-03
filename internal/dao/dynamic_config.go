package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// DynamicConfigRepository 动态配置数据访问接口
type DynamicConfigRepository interface {
	GetConfigValueByKey(ctx context.Context, category, configKey string) (string, error)
}

type dynamicConfigRepository struct {
	db *gorm.DB
}

// NewDynamicConfigRepository 创建动态配置数据访问实例
func NewDynamicConfigRepository(db *gorm.DB) DynamicConfigRepository {
	return &dynamicConfigRepository{db: db}
}

func (r *dynamicConfigRepository) GetConfigValueByKey(ctx context.Context, category, configKey string) (string, error) {
	var config model.DynamicConfig
	err := r.db.WithContext(ctx).Model(&model.DynamicConfig{}).
		Where("category = ? AND config_key = ?", category, configKey).
		First(&config).Error
	if err != nil {
		return "", err
	}
	return config.ConfigValue, nil
}
