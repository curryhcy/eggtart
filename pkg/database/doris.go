package database

import (
	"fmt"
	"log"
	"time"

	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/logger"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var dorisDB *gorm.DB

// InitDorisDB 初始化 Doris 数据源连接（MySQL 协议）
func InitDorisDB(cfg *config.Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Doris.Username,
		cfg.Doris.Password,
		cfg.Doris.Host,
		cfg.Doris.Port,
		cfg.Doris.DBName,
	)

	var err error
	dorisDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.NewGormLogger(cfg),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to doris: %w", err)
	}

	sqlDB, err := dorisDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get doris instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.Doris.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Doris.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Doris connected successfully")
	return nil
}

// GetDorisDB 获取 Doris 数据源实例
func GetDorisDB() *gorm.DB {
	return dorisDB
}

// CloseDorisDB 关闭 Doris 数据源连接
func CloseDorisDB() error {
	if dorisDB != nil {
		sqlDB, err := dorisDB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
