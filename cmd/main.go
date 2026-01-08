package main

import (
	"fmt"
	"lighthouse-backend/internal/router"
	"lighthouse-backend/pkg/client/clinkcc"
	"lighthouse-backend/pkg/config"
	"lighthouse-backend/pkg/database"
	"lighthouse-backend/pkg/logger"
	"lighthouse-backend/pkg/utils"

	"github.com/gin-gonic/gin"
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
	if err := database.InitDB(cfg); err != nil {
		// 使用自己的日志
		logger.Error(nil, fmt.Sprintf("Failed to connect to database: %v", err)).Send()
	}
	defer database.CloseDB()

	// 初始化 Redis
	if err := database.InitRedis(cfg); err != nil {
		logger.Error(nil, fmt.Sprintf("Failed to connect to redis: %v", err)).Send()
	}
	defer database.CloseRedis()

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	clinkcc.Init(
		cfg.ClinkCC.APIKey,
		cfg.ClinkCC.APISecret,
		cfg.ClinkCC.APIURL,
	)
	// 初始化路由
	r := router.SetupRouter()

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	logger.Info(nil, fmt.Sprintf("Server is running on http://localhost%s", addr)).Send()
	if err := r.Run(addr); err != nil {
		logger.Error(nil, fmt.Sprintf("Failed to start server: %v", err)).Send()
	}
}
