package service

import (
	"eggtart-backend/internal/common/bizerr"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

type TaskCallService struct {
	taskCallDao *dao.TaskCall
}

func NewTaskCallService(taskCallDao *dao.TaskCall) *TaskCallService {
	// 确保返回有效的指针
	return &TaskCallService{
		taskCallDao: taskCallDao,
	}
}

// AddTaskRecordCall 添加通话记录服务方法
func (s *TaskCallService) AddTaskRecordCall(ctx *gin.Context, data model.TiCallRecord) bizerr.Error {
	logger.Info(ctx, "AddTaskRecordCall start")
	if err := s.taskCallDao.AddTaskRecordCall(ctx, data); err != nil {
		return bizerr.NewInternalError(err)
	}
	return nil
}
