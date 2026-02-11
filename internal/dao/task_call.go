package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TaskCallRepository interface {
	AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error
	FindTaskCallByMainUniqueId(ctx *gin.Context, callId string) (*model.TaskCall, bool, error)
	CreateTaskCall(ctx *gin.Context, data model.TaskCall) error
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

func (t *taskCallRepository) FindTaskCallByMainUniqueId(ctx *gin.Context, callId string) (*model.TaskCall, bool, error) {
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

func (t *taskCallRepository) CreateTaskCall(ctx *gin.Context, data model.TaskCall) error {
	return t.db.WithContext(ctx).Create(&data).Error
}
