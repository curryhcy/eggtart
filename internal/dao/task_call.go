package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type TaskCallRepository interface {
	AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error
	FindTaskCallByMainUniqueId(ctx context.Context, callId string) (*model.TaskCall, bool, error)
	CreateTaskCall(ctx context.Context, data model.TaskCall) error
	FindTaskCallByCallId(ctx context.Context, callId string) (*model.TaskCall, bool, error)
	UpdateTaskCall(ctx context.Context, mainId string, data map[string]interface{}) (int64, error)
}

type taskCallRepository struct {
	db *gorm.DB
}

func NewTaskCallRepository(db *gorm.DB) TaskCallRepository {
	return &taskCallRepository{db: db}
}

func (t *taskCallRepository) AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

// UpdateTaskCall 根据 main_id 更新任务通话记录，返回影响的行数和错误
func (t *taskCallRepository) UpdateTaskCall(ctx context.Context, mainId string, data map[string]interface{}) (int64, error) {
	if mainId == "" {
		return 0, nil
	}

	// 如果更新数据为空，直接返回
	if len(data) == 0 {
		return 0, nil
	}

	// 执行更新操作
	result := t.db.WithContext(ctx).
		Model(&model.TaskCall{}).
		Where("main_id = ?", mainId).
		Updates(data)

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}

func (t *taskCallRepository) FindTaskCallByCallId(ctx context.Context, callId string) (*model.TaskCall, bool, error) {
	var data model.TaskCall
	err := t.db.WithContext(ctx).Where("call_id = ?", callId).First(&data).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

func (t *taskCallRepository) FindTaskCallByMainUniqueId(ctx context.Context, mainId string) (*model.TaskCall, bool, error) {
	var data model.TaskCall
	err := t.db.WithContext(ctx).Where("main_id = ?", mainId).First(&data).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

func (t *taskCallRepository) CreateTaskCall(ctx context.Context, data model.TaskCall) error {
	return t.db.WithContext(ctx).Create(&data).Error
}
