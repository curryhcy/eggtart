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

	// 控制台彩色输出
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "2006-01-02 15:04:05.000",
		NoColor:    true,
	}

	// 文件输出（JSON 格式）
	fileWriter := &lumberjack.Logger{
		Filename:   cfg.Log.Filename,   // 日志文件路径
		MaxSize:    cfg.Log.MaxSize,    // 每个日志文件最大 50 MB
		MaxBackups: cfg.Log.MaxBackups, // 最多保留 7 个备份
		MaxAge:     cfg.Log.MaxAge,     // 日志保留 30 天
		Compress:   cfg.Log.Compress,   // 压缩 gzip
	}

	// 同时写入 console + file
	multi := io.MultiWriter(consoleWriter, fileWriter)

	log.Logger = zerolog.New(multi).With().
		Timestamp().
		Caller().
		Logger()
}
