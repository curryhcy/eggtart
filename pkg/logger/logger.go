package logger

import (
	"eggtart-backend/pkg/config"
	"io"
	"os"
	"time"

	"github.com/natefinch/lumberjack"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func Init(cfg *config.Config) {
	zerolog.TimeFieldFormat = time.RFC3339

	// 文件输出（JSON 格式）
	fileWriter := &lumberjack.Logger{
		Filename:   cfg.Log.Filename,   // 日志文件路径
		MaxSize:    cfg.Log.MaxSize,    // 每个日志文件最大 50 MB
		MaxBackups: cfg.Log.MaxBackups, // 最多保留 7 个备份
		MaxAge:     cfg.Log.MaxAge,     // 日志保留 30 天
		Compress:   cfg.Log.Compress,   // 压缩 gzip
	}

	// stdout 使用 JSON，便于 TKE 采集结构化日志
	multi := io.MultiWriter(os.Stdout, fileWriter)

	log.Logger = zerolog.New(multi).With().
		Timestamp().
		Caller().
		Logger()
}
