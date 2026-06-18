package database

import (
	"fmt"
	"log"
	"time"

	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/logger"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	DB     *gorm.DB
	ReadDB *gorm.DB
)

// InitDB 初始化数据库连接
func InitDB(cfg *config.Config) error {
	var err error
	DB, err = openMySQLDB(cfg.Database, cfg, "database")
	if err != nil {
		return err
	}

	// 初始化操作日志插件
	if err := gormplugin.InitOperationLogPlugin(DB); err != nil {
		log.Printf("Warning: 操作日志插件初始化失败: %v", err)
		// 插件初始化失败不影响主流程
	}

	log.Println("Database connected successfully")
	return nil
}

// InitReadDB 初始化读库连接
func InitReadDB(cfg *config.Config) error {
	if cfg.ReadDatabase.Host == "" {
		log.Println("Read database config not found, using primary database for reads")
		return nil
	}

	var err error
	ReadDB, err = openMySQLDB(cfg.ReadDatabase, cfg, "read database")
	if err != nil {
		return err
	}

	log.Println("Read database connected successfully")
	return nil
}

func openMySQLDB(dbCfg config.DatabaseConfig, appCfg *config.Config, name string) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbCfg.Username,
		dbCfg.Password,
		dbCfg.Host,
		dbCfg.Port,
		dbCfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.NewGormLogger(appCfg),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", name, err)
	}

	// 获取底层的 sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get %s instance: %w", name, err)
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(dbCfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(dbCfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}

// GetReadDB 获取读库实例；读库未初始化时回退到主库
func GetReadDB() *gorm.DB {
	if ReadDB != nil {
		return ReadDB
	}
	return DB
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	// 关闭操作日志插件
	gormplugin.CloseOperationLogPlugin()

	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// CloseReadDB 关闭读库连接
func CloseReadDB() error {
	if ReadDB != nil {
		sqlDB, err := ReadDB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
