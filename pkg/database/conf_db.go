package database

import (
	"eggtart-backend/pkg/logger"
	"fmt"
	"log"
	"time"

	"eggtart-backend/pkg/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var confDB *gorm.DB

// InitConfDB 初始化 conf_db 数据源连接
func InitConfDB(cfg *config.Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.ConfDB.Username,
		cfg.ConfDB.Password,
		cfg.ConfDB.Host,
		cfg.ConfDB.Port,
		cfg.ConfDB.DBName,
	)

	lifetime, err := time.ParseDuration(cfg.ConfDB.ConnMaxLifetime)
	if err != nil {
		lifetime = time.Hour
	}
	idleTime, err := time.ParseDuration(cfg.ConfDB.ConnMaxIdleTime)
	if err != nil {
		idleTime = 10 * time.Minute //nolint:mnd
	}

	var err2 error
	confDB, err2 = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.NewGormLogger(cfg),
	})
	if err2 != nil {
		return fmt.Errorf("failed to connect to conf_db: %w", err2)
	}

	sqlDB, err2 := confDB.DB()
	if err2 != nil {
		return fmt.Errorf("failed to get conf_db instance: %w", err2)
	}

	sqlDB.SetMaxIdleConns(cfg.ConfDB.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.ConfDB.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(lifetime)
	sqlDB.SetConnMaxIdleTime(idleTime)

	log.Println("ConfDB connected successfully")
	return nil
}

// GetConfDB 获取 conf_db 数据源实例
func GetConfDB() *gorm.DB {
	return confDB
}

// CloseConfDB 关闭 conf_db 数据源连接
func CloseConfDB() error {
	if confDB != nil {
		sqlDB, err := confDB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
