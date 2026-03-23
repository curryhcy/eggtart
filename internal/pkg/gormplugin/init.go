package gormplugin

import (
	"fmt"

	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
)

var (
	// operationLogPlugin 全局插件实例
	operationLogPlugin *OperationLogPlugin
	// asyncLogInserter 异步日志插入器实例
	asyncLogInserter *AsyncLogInserter
)

// InitOperationLogPlugin 初始化操作日志插件
func InitOperationLogPlugin(db *gorm.DB) error {
	// 创建异步日志插入器
	asyncLogInserter = NewAsyncLogInserter(db)
	SetLogInserter(asyncLogInserter)

	// 创建并注册 GORM 插件
	operationLogPlugin = NewOperationLogPlugin()
	if err := db.Use(operationLogPlugin); err != nil {
		logger.Errorf(nil, "注册操作日志插件失败: %v", err)
		return fmt.Errorf("register operation log plugin failed: %w", err)
	}

	logger.Infof(nil, "操作日志插件初始化成功")
	return nil
}

// CloseOperationLogPlugin 关闭操作日志插件
func CloseOperationLogPlugin() {
	if operationLogPlugin != nil {
		operationLogPlugin.Close()
	}
	if asyncLogInserter != nil {
		asyncLogInserter.Stop()
	}
}
