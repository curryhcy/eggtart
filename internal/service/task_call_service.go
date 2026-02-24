package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"

	"gorm.io/gorm"
)

type TaskCallService interface {
	AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error
	TiCallBackHandle(ctx context.Context, data req.TiCallBackReq) error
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

func (s *taskCallService) TiCallBackHandle(ctx context.Context, callBackData req.TiCallBackReq) error {

	_, exists, err := s.getRepo().FindTaskCallByMainUniqueId(ctx, callBackData.MainUniqueId)
	// 处理查询错误（排除记录不存在的正常情况）
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	// 如果存在，执行更新操作(正常都应该走更新)
	if exists {
		//s.handleExistingTaskCall(ctx, existingTaskCall, data)
	} else {
		// todo 创建新的回调记录
	}
	return nil
}

// AddTaskRecordCall 添加通话记录服务方法
func (s *taskCallService) AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error {

	// 首先执行基础的数据库操作
	if err := s.getRepo().AddTaskRecordCall(ctx, data); err != nil {
		return err
	}

	// 当uuid和mainUniqueId都不为空时，执行另一个数据库操作
	if data.UUID != "" && data.MainUniqueId != "" {
		s.handleTaskCallCreation(ctx, data)
	}

	return nil
}

func (s *taskCallService) handleTaskCallCreation(ctx context.Context, data model.TiCallRecord) {
	// 查询是否存在
	// existingTaskCall, exists, err := s.getRepo().FindTaskCallByMainUniqueId(ctx, data.MainUniqueId)
	_, exists, err := s.getRepo().FindTaskCallByMainUniqueId(ctx, data.MainUniqueId)

	// 处理查询错误（排除记录不存在的正常情况）
	if err != nil && err != gorm.ErrRecordNotFound {
		return
	}

	if exists {
		//s.handleExistingTaskCall(ctx, existingTaskCall, data)
	} else {
		s.createNewTaskCall(ctx, data)
	}
}

func (s *taskCallService) handleExistingTaskCall(ctx context.Context, existingTaskCall *model.TaskCall, data model.TiCallRecord) {
	if existingTaskCall == nil {
		return
	}

	// 更新现有记录
	// s.updateTaskCallIfNeeded(ctx, existingTaskCall, data)
}

func (s *taskCallService) createNewTaskCall(ctx context.Context, data model.TiCallRecord) {
	taskCall := model.TaskCall{
		// 将 MainUniqueId 映射到 CallID
		CallID:        data.MainUniqueId,
		CustomerPhone: data.CustomerNumber,
	}

	if err := s.getRepo().CreateTaskCall(ctx, taskCall); err != nil {
	} else {
	}
}
