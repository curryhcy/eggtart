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
	ListByStatusAndCreatedAtRange(ctx context.Context, status int8, startAt, endAt time.Time, limit int) ([]model.RecordingRetryTask, error)
	UpdateStatusByMainID(ctx context.Context, mainID string, status int8) (int64, error)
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

func (r *recordingRetryTaskRepository) ListByStatusAndCreatedAtRange(ctx context.Context, status int8, startAt, endAt time.Time, limit int) ([]model.RecordingRetryTask, error) {
	if limit <= 0 {
		limit = 200
	}

	var rows []model.RecordingRetryTask
	err := r.db.WithContext(ctx).
		Model(&model.RecordingRetryTask{}).
		Where("status = ?", status).
		Where("created_at >= ? AND created_at <= ?", startAt, endAt).
		Order("id ASC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func (r *recordingRetryTaskRepository) UpdateStatusByMainID(ctx context.Context, mainID string, status int8) (int64, error) {
	mainID = strings.TrimSpace(mainID)
	if mainID == "" {
		return 0, nil
	}

	result := r.db.WithContext(ctx).
		Model(&model.RecordingRetryTask{}).
		Where("main_id = ?", mainID).
		Updates(map[string]interface{}{"status": status, "updated_at": time.Now()})
	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}
