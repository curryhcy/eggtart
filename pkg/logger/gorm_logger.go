package logger

import (
	"context"
	"errors"
	"strings"
	"time"

	"eggtart-backend/pkg/config"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type GormLogger struct {
	level                gormlogger.LogLevel
	slowThreshold        time.Duration
	ignoreRecordNotFound bool
}

// NewGormLogger builds a gorm logger that uses zerolog and includes trace_id.
func NewGormLogger(cfg *config.Config) gormlogger.Interface {
	var level gormlogger.LogLevel
	switch strings.ToLower(cfg.Log.Level) {
	case "error":
		level = gormlogger.Error
	case "warn", "warning":
		level = gormlogger.Warn
	case "silent", "off":
		level = gormlogger.Silent
	default:
		level = gormlogger.Info
	}

	return &GormLogger{
		level:                level,
		slowThreshold:        200 * time.Millisecond, //nolint:mnd
		ignoreRecordNotFound: true,
	}
}

func (gl *GormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	clone := *gl
	clone.level = level
	return &clone
}

func (gl *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if gl.level < gormlogger.Info {
		return
	}
	traceID := TraceIDFromContext(ctx)
	log.Info().Str("trace_id", traceID).Msgf(msg, data...)
}

func (gl *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if gl.level < gormlogger.Warn {
		return
	}
	traceID := TraceIDFromContext(ctx)
	log.Warn().Str("trace_id", traceID).Msgf(msg, data...)
}

func (gl *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if gl.level < gormlogger.Error {
		return
	}
	traceID := TraceIDFromContext(ctx)
	log.Error().Str("trace_id", traceID).Msgf(msg, data...)
}

func (gl *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if gl.level == gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()
	traceID := TraceIDFromContext(ctx)

	if err != nil && (!gl.ignoreRecordNotFound || !errors.Is(err, gorm.ErrRecordNotFound)) {
		log.Error().
			Str("trace_id", traceID).
			Err(err).
			Str("sql", sql).
			Int64("rows", rows).
			Dur("elapsed", elapsed).
			Msg("gorm")
		return
	}

	if gl.slowThreshold > 0 && elapsed > gl.slowThreshold {
		log.Warn().
			Str("trace_id", traceID).
			Str("sql", sql).
			Int64("rows", rows).
			Dur("elapsed", elapsed).
			Msg("gorm_slow")
		return
	}

	if gl.level >= gormlogger.Info {
		log.Info().
			Str("trace_id", traceID).
			Str("sql", sql).
			Int64("rows", rows).
			Dur("elapsed", elapsed).
			Msg("gorm")
	}
}
