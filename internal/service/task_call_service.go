package service

import (
	"eggtart-backend/internal/common/bizerr"
	"eggtart-backend/internal/common/logger"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
	logger.InfofCtx(ctx, "AddTaskRecordCall start for UUID: %s, MainUniqueId: %s", data.UUID, data.MainUniqueId)

	// 首先执行基础的数据库操作
	if err := s.getRepo().AddTaskRecordCall(ctx, data); err != nil {
		return bizerr.NewInternalError(err)
	}

	// 当uuid和mainUniqueId都不为空时，执行另一个数据库操作
	if data.UUID != "" && data.MainUniqueId != "" {
		s.handleTaskCallCreation(ctx, data)
	}

	return nil
}

func (s *taskCallService) handleTaskCallCreation(ctx *gin.Context, data model.TiCallRecord) {
	// 查询是否存在
	existingTaskCall, exists, err := s.getRepo().FindTaskCallByMainUniqueId(ctx, data.MainUniqueId)

	// 处理查询错误（排除记录不存在的正常情况）
	if err != nil && err != gorm.ErrRecordNotFound {
		logger.ErrorfCtx(ctx, err, "Database query error for main_unique_id: %s", data.MainUniqueId)
		return
	}

	if exists {
		logger.InfofCtx(ctx, "Task call already exists (ID: %d, MainUniqueId: %s), skip creation", existingTaskCall.ID, data.MainUniqueId)
		//s.handleExistingTaskCall(ctx, existingTaskCall, data)
	} else {
		s.createNewTaskCall(ctx, data)
	}
}

func (s *taskCallService) handleExistingTaskCall(ctx *gin.Context, existingTaskCall *model.TaskCall, data model.TiCallRecord) {
	if existingTaskCall == nil {
		logger.InfoCtx(ctx, "Task call exists but data is nil")
		return
	}

	// 更新现有记录
	// s.updateTaskCallIfNeeded(ctx, existingTaskCall, data)
}

func (s *taskCallService) createNewTaskCall(ctx *gin.Context, data model.TiCallRecord) {
	taskCall := model.TaskCall{
		// 将 MainUniqueId 映射到 CallID
		CallID:        data.MainUniqueId,
		CustomerPhone: data.CustomerNumber,
	}

	if err := s.getRepo().CreateTaskCall(ctx, taskCall); err != nil {
		logger.ErrorfCtx(ctx, err, "Failed to create task call with main_unique_id: %s", data.MainUniqueId)
	} else {
		logger.InfofCtx(ctx, "Successfully created task call: %s", data.MainUniqueId)
	}
}
