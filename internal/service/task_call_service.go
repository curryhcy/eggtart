package service

import (
	"eggtart-backend/internal/common/bizerr"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	"sync"

	"github.com/gin-gonic/gin"
)

type TaskCallService interface {
	AddTaskRecordCall(ctx *gin.Context, data model.TiCallRecord) bizerr.Error
}

type taskCallService struct {
	repo dao.TaskCallRepository
	once sync.Once
}

var (
	taskCallServiceInstance *taskCallService
	taskCallOnce            sync.Once
)

func GetTaskCallService() TaskCallService {
	taskCallOnce.Do(func() {
		taskCallServiceInstance = &taskCallService{}
	})
	return taskCallServiceInstance
}

func (s *taskCallService) getRepo() dao.TaskCallRepository {
	s.once.Do(func() {
		s.repo = dao.NewTaskCallRepository(database.GetDB())
	})
	return s.repo
}

// AddTaskRecordCall 添加通话记录服务方法
func (s *taskCallService) AddTaskRecordCall(ctx *gin.Context, data model.TiCallRecord) bizerr.Error {
	logger.Info(ctx, "AddTaskRecordCall start")
	if err := s.getRepo().AddTaskRecordCall(ctx, data); err != nil {
		return bizerr.NewInternalError(err)
	}
	return nil
}
