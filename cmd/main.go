package main

import (
	"eggtart-backend/internal/router"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// 初始化日志
	logger.Init(cfg)

	// 初始化 JWT
	utils.InitJWT(cfg.JWT.Secret, cfg.JWT.ExpireHours)

	// 初始化数据库
	var db *gorm.DB
	if err := database.InitDB(cfg); err != nil {
		logger.Error(nil, fmt.Sprintf("Failed to connect to database: %v", err)).Send()
		// 注意：这里不 panic，让应用继续启动，健康检查会返回失败
	} else {
		defer database.CloseDB()
		db = database.GetDB() // 获取数据库连接
	}

	// 初始化 Redis
	if err := database.InitRedis(cfg); err != nil {
		logger.Error(nil, fmt.Sprintf("Failed to connect to redis: %v", err)).Send()
		// 注意：这里不 panic，让应用继续启动
	} else {
		defer database.CloseRedis()
	}

	// 初始化 Redis
	if err := database.InitRedis(cfg); err != nil {
		logger.Error(nil, fmt.Sprintf("Failed to connect to redis: %v", err)).Send()
		// 注意：这里不 panic，让应用继续启动
	} else {
		defer database.CloseRedis()
	}

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化天润客户端
	clinkcc.Init(
		cfg.ClinkCC.APIKey,
		cfg.ClinkCC.APISecret,
		cfg.ClinkCC.APIURL,
	)

	// 初始化路由
	r := router.SetupRouter(db)

	// 创建 HTTP 服务器（优化配置）
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 记录启动信息
	startupMsg := fmt.Sprintf(`
========================================
🚀 eggTart Backend Server Starting...
----------------------------------------
📡 Port: %d
🔧 Mode: %s
🖥️  Database: %s:%d
🗃️  Redis: %s:%d
----------------------------------------
🔍 Health Check Endpoints:
   http://localhost:%d/
   http://localhost:%d/healthz
   http://localhost:%d/ready
   http://localhost:%d/health
----------------------------------------
✅ Server is ready to accept connections
========================================
`,
		cfg.Server.Port,
		cfg.Server.Mode,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Server.Port,
		cfg.Server.Port,
		cfg.Server.Port,
		cfg.Server.Port,
	)

	logger.Info(nil, startupMsg).Send()
	fmt.Println(startupMsg)

	// 启动服务器
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error(nil, fmt.Sprintf("Failed to start server: %v", err)).Send()
		panic(fmt.Sprintf("Server failed to start: %v", err))
	}
}
