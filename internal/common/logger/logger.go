package logger

import (
	"context"
	"eggtart-backend/internal/common/config"
	"eggtart-backend/internal/common/utils"
	"io"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var Logger zerolog.Logger

// Init 初始化全局日志记录器
func Init(hooks ...zerolog.Hook) {
	var (
		writers = []io.Writer{os.Stdout}
		cfg     = config.GetConfig()
		appName = utils.Or(os.Getenv("APP_NAME"), "app")
		ver     = os.Getenv("SERVER_VERSION")
	)

	if cfg != nil && cfg.Server.LogPath != "" {
		// 创建一个 lumberjack.Logger 进行日志轮转
		logFile := &lumberjack.Logger{
			Filename: cfg.Server.LogPath + appName + ".log",
			MaxSize:  600,  //nolint:gomnd
			MaxAge:   12,   //nolint:gomnd
			Compress: true, // 创建的文件进行 gzip 压缩
		}

		writers = append(writers, logFile)
	}

	// 创建 MultiLevelWriter
	multiWriter := zerolog.MultiLevelWriter(writers...)
	zerolog.TimeFieldFormat = time.RFC3339
	Logger = zerolog.New(multiWriter).With().Timestamp().
		Str("app", "naicha").Str("ver", ver).Logger().Hook(hooks...)
	log.Logger = Logger
	zerolog.DefaultContextLogger = &Logger
}

// SetOutputFile 设置日志输出到文件
func SetOutputFile(filename string) error {
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		return err
	}

	log := zerolog.New(file).With().Timestamp().Logger()
	Logger = log

	return nil
}

// SetLogLevel 设置日志记录的级别
func SetLogLevel(level string) {
	switch level {
	case "debug":
		Logger = Logger.Level(zerolog.DebugLevel)
	case "info":
		Logger = Logger.Level(zerolog.InfoLevel)
	case "warn":
		Logger = Logger.Level(zerolog.WarnLevel)
	case "error":
		Logger = Logger.Level(zerolog.ErrorLevel)
	case "fatal":
		Logger = Logger.Level(zerolog.FatalLevel)
	default:
		Logger = Logger.Level(zerolog.InfoLevel)
	}
}

// GetLogFilePath 获取日志文件的路径
func GetLogFilePath() string {
	executable, _ := os.Executable()
	dir := filepath.Dir(executable)
	return filepath.Join(dir, "logs", "app.log")
}

// Info 简化的 Info 方法
func Info(format string) {
	Logger.Info().Msg(format)
}

func InfoCtx(ctx context.Context, format string) {
	Logger.Info().Ctx(ctx).Msg(format)
}

// Infof 简化的 Infof 方法
func Infof(format string, args ...interface{}) {
	Logger.Info().Msgf(format, args...)
}

func InfofCtx(ctx context.Context, format string, args ...interface{}) {
	Logger.Info().Ctx(ctx).Msgf(format, args...)
}

// Error 简化的 Error 方法
func Error(err error, format string) {
	Logger.Error().Err(err).Msg(format)
}

func ErrorCtx(ctx context.Context, err error, format string) {
	Logger.Error().Err(err).Ctx(ctx).Msg(format)
}

// Errorf 简化的 Errorf 方法
func Errorf(err error, format string, args ...interface{}) {
	Logger.Error().Err(err).Msgf(format, args...)
}

func ErrorfCtx(ctx context.Context, err error, format string, args ...interface{}) {
	Logger.Error().Err(err).Ctx(ctx).Msgf(format, args...)
}

// Fatal 简化的 Fatal 方法
func Fatal(err error, msg string) {
	Logger.Fatal().Err(err).Msg(msg)
}

func FatalCtx(ctx context.Context, err error, format string) {
	Logger.Fatal().Err(err).Ctx(ctx).Msg(format)
}
