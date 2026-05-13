package logger

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const TraceIDKey = "trace_id"

// 获取带 trace_id 的 logger
func getLogger(c *gin.Context) *zerolog.Logger {
	if c == nil {
		return &log.Logger
	}
	traceID := c.GetString(TraceIDKey)
	logger := log.Logger.With().Str("trace_id", traceID).Logger()
	return &logger
}

// getLoggerFromCtx 从 context.Context 获取带 trace_id 的 logger
func getLoggerFromCtx(ctx context.Context) *zerolog.Logger {
	if ctx == nil {
		return &log.Logger
	}
	traceID := TraceIDFromContext(ctx)
	if traceID != "" {
		logger := log.Logger.With().Str("trace_id", traceID).Logger()
		return &logger
	}
	return &log.Logger
}

// 封装 info 日志
func Infof(c *gin.Context, format string, args ...interface{}) {
	msg := format
	if len(args) > 0 {
		// 传入 format 和 args 时，使用 fmt.Sprintf 组合为单一消息字符串
		msg = fmt.Sprintf(format, args...)
	}
	getLogger(c).Info().Str("msg", msg).Send()
}

func InfoJSON(c *gin.Context, msg string, data interface{}) {
	if c == nil {
		// 如果 c 为 nil，使用默认 logger
		jsonData, _ := json.Marshal(data) // 改用 Marshal，不要缩进
		log.Info().Str("msg", fmt.Sprintf("%s: %s", msg, string(jsonData))).Send()
		return
	}

	// 使用现有的 Infof 方法
	jsonData, _ := json.Marshal(data) // Marshal，不缩进
	Infof(c, fmt.Sprintf("%s: %s", msg, string(jsonData)))
}

// 封装 error 日志
func Errorf(c *gin.Context, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	getLogger(c).Error().Str("msg", msg).Send()
}

// 封装 debug 日志
func Debug(c *gin.Context, msg string) {
	getLogger(c).Debug().Str("msg", msg).Send()
}

// InfofCtxf 使用 context.Context 输出 info 日志（自动附加 trace_id）
func InfofCtxf(ctx context.Context, format string, args ...interface{}) {
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	getLoggerFromCtx(ctx).Info().Str("msg", msg).Send()
}

// ErrorfCtxf 使用 context.Context 输出 error 日志（自动附加 trace_id）
func ErrorfCtxf(ctx context.Context, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	getLoggerFromCtx(ctx).Error().Str("msg", msg).Send()
}

// ErrorCtx2f 使用 context.Context 输出 error 日志（自动附加 trace_id）
func ErrorCtx2f(ctx context.Context, err error, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	getLoggerFromCtx(ctx).Err(err).Str("msg", msg).Send()
}
