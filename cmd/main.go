package main

import (
	"context"
	"eggtart-backend/internal/job"
	"eggtart-backend/internal/router"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	cos "eggtart-backend/pkg/oss"
	"eggtart-backend/pkg/utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

//nolint:maintidx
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

	if err := database.InitDB(cfg); err != nil {
		logger.Errorf(nil, "%s", fmt.Sprintf("Failed to connect to database: %v", err))
		// 注意：这里不 panic，让应用继续启动，健康检查会返回失败
	} else {
		defer database.CloseDB() //nolint:errcheck
	}

	if err := database.InitReadDB(cfg); err != nil {
		logger.Errorf(nil, "%s", fmt.Sprintf("Failed to connect to read database: %v", err))
		// 注意：这里不 panic，读库不可用时 GetReadDB 会回退主库
	} else {
		defer func() {
			if err := database.CloseReadDB(); err != nil {
				logger.Errorf(nil, "%s", fmt.Sprintf("Failed to close read database: %v", err))
			}
		}()
	}

	if err := database.InitDorisDB(cfg); err != nil {
		logger.Errorf(nil, "%s", fmt.Sprintf("Failed to connect to doris: %v", err))
		// 注意：这里不 panic，让应用继续启动
	} else {
		defer database.CloseDorisDB() //nolint:errcheck
	}

	if err := database.InitConfDB(cfg); err != nil {
		logger.Errorf(nil, "%s", fmt.Sprintf("Failed to connect to conf_db: %v", err))
	} else {
		defer database.CloseConfDB() //nolint:errcheck
	}

	if err := database.InitGigiDB(cfg.GigiDB); err != nil {
		logger.Errorf(nil, "%s", fmt.Sprintf("Failed to connect to gigi_db: %v", err))
	} else {
		defer database.CloseGigiDB() //nolint:errcheck
	}

	// 初始化 Redis
	if err := database.InitRedis(cfg); err != nil {
		logger.Errorf(nil, "%s", fmt.Sprintf("Failed to connect to redis: %v", err))
		// 注意：这里不 panic，让应用继续启动
	} else {
		service.GetNotificationStreamHub().StartRedisBridge(context.Background())
		defer database.CloseRedis() //nolint:errcheck
	}

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化天润客户端
	clinkcc.Init(
		cfg.ClinkCC.APIKey,
		cfg.ClinkCC.APISecret,
		cfg.ClinkCC.APIURL,
	)

	// 初始化COS客户端
	if err := cos.InitCOS(); err != nil {
		logger.Errorf(nil, "COS客户端初始化失败: %v", err)
		// 不panic，允许服务继续启动
	}

	// 本地/非发布模式不启动任何定时任务
	if cfg.Server.Mode == gin.ReleaseMode {
		jobManager := job.NewJobManager()
		jobManager.Start()
		defer jobManager.Stop()

		cronTask := startCronTask(cfg)
		defer func() {
			if cronTask != nil {
				cronTask.Stop()
			}
		}()
	} else {
		//nolint:staticcheck
		logger.InfofCtxf(nil, "Scheduled jobs skipped in local/non-release mode: mode=%s", cfg.Server.Mode)
	}

	// 初始化路由
	r := router.SetupRouter()

	// 创建 HTTP 服务器（优化配置）
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  30 * time.Second,  //nolint:mnd
		WriteTimeout: 0,                 // SSE streams must outlive the default 30s write deadline.
		IdleTimeout:  120 * time.Second, //nolint:mnd
	}
	readDatabaseHost := cfg.ReadDatabase.Host
	readDatabasePort := cfg.ReadDatabase.Port
	if readDatabaseHost == "" {
		readDatabaseHost = cfg.Database.Host
		readDatabasePort = cfg.Database.Port
	}

	// 记录启动信息
	startupMsg := fmt.Sprintf(`
========================================
🚀 eggTart Backend Server Starting...
----------------------------------------
📡 Port: %d
🔧 Mode: %s
🖥️  Database: %s:%d
📖 Read Database: %s:%d
📊 Doris: %s:%d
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
		readDatabaseHost,
		readDatabasePort,
		cfg.Doris.Host,
		cfg.Doris.Port,
		cfg.Redis.Host,
		cfg.Redis.Port,
		cfg.Server.Port,
		cfg.Server.Port,
		cfg.Server.Port,
		cfg.Server.Port,
	)

	logger.Infof(nil, "%s", startupMsg)
	//fmt.Println(startupMsg)

	// 启动服务器
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Errorf(nil, "%s", fmt.Sprintf("Failed to start server: %v", err))
		panic(fmt.Sprintf("Server failed to start: %v", err))
	}
}

//nolint:staticcheck
func startCronTask(cfg *config.Config) *job.CronJob {
	if cfg.Server.Mode == "release" {
		cronTask := job.NewCronJob()
		cronTask.Run()

		logger.InfofCtxf(nil, "Cron job start")
		return cronTask
	}

	logger.InfofCtxf(nil, "Cron task skipped (non-production)")
	return nil
}
