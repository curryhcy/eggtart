package logger

import (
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

// 封装 info 日志
func Info(c *gin.Context, msg string) *zerolog.Event {
	return getLogger(c).Info().Str("msg", msg)
}

// 封装 error 日志
func Error(c *gin.Context, msg string) *zerolog.Event {
	return getLogger(c).Error().Str("msg", msg)
}

// 封装 debug 日志
func Debug(c *gin.Context, msg string) *zerolog.Event {
	return getLogger(c).Debug().Str("msg", msg)
}
