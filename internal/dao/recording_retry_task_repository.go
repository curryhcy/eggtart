package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RecordingRetryTaskRepository 录音重试任务仓储。
type RecordingRetryTaskRepository interface {
	CreateOrUpdateFailure(ctx context.Context, row *model.RecordingRetryTask) error
}

type recordingRetryTaskRepository struct {
	db *gorm.DB
}

func NewRecordingRetryTaskRepository(db *gorm.DB) RecordingRetryTaskRepository {
	return &recordingRetryTaskRepository{db: db}
}

const (
	maxRecordingRetryErrorCodeLen = 64
	maxRecordingRetryErrorMsgLen  = 1024
)

func (r *recordingRetryTaskRepository) CreateOrUpdateFailure(ctx context.Context, row *model.RecordingRetryTask) error {
	if row == nil {
		return nil
	}
	row.MainID = strings.TrimSpace(row.MainID)
	row.RecordFile = strings.TrimSpace(row.RecordFile)
	if row.MainID == "" {
		return nil
	}
	if len(row.LastErrorCode) > maxRecordingRetryErrorCodeLen {
		row.LastErrorCode = row.LastErrorCode[:maxRecordingRetryErrorCodeLen]
	}
	if len(row.LastErrorMsg) > maxRecordingRetryErrorMsgLen {
		row.LastErrorMsg = row.LastErrorMsg[:maxRecordingRetryErrorMsgLen]
	}
	now := time.Now()
	if row.LastErrorAt == nil {
		row.LastErrorAt = &now
	}
	row.Status = 0

	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "main_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"record_file":     row.RecordFile,
				"status":          0,
				"last_error_code": row.LastErrorCode,
				"last_error_msg":  row.LastErrorMsg,
				"last_error_at":   row.LastErrorAt,
				"payload":         row.Payload,
				"updated_at":      now,
			}),
		}).
		Create(row).Error
}
