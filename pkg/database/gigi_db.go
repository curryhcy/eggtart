package database

import (
	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/logger"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var gigiDB *gorm.DB

// InitGigiDB 初始化 gigi 数据库连接
func InitGigiDB(cfg config.DatabaseConfig) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.NewGormLogger(nil),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to gigi_db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get gigi_db instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)

	gigiDB = db
	log.Println("GigiDB connected successfully")
	return nil
}

// GetGigiDB 获取 gigi 数据库连接实例
func GetGigiDB() *gorm.DB {
	return gigiDB
}

// CloseGigiDB 关闭 gigi 数据库连接
func CloseGigiDB() error {
	if gigiDB != nil {
		sqlDB, err := gigiDB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
