package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
)

// WorkbenchService 提供座席与通话查询功能
type WorkbenchService interface {
	GetAgentInfo(ctx context.Context, seatCode string) (*dto.WorkbenchAgentInfo, error)
	GetAgentInfoByPhone(ctx context.Context, phone string) (*dto.WorkbenchAgentInfo, error)
	QueryCallRecords(ctx context.Context, q dto.WorkbenchCallQuery) ([]dto.WorkbenchCallItem, int64, error)
}

type workbenchService struct {
	repo dao.TaskCallRepository
	once sync.Once
}

var (
	workbenchServiceInstance *workbenchService
	workbenchServiceOnce     sync.Once
)

func GetWorkbenchService() WorkbenchService {
	workbenchServiceOnce.Do(func() {
		workbenchServiceInstance = &workbenchService{}
	})
	return workbenchServiceInstance
}

func (s *workbenchService) getRepo() dao.TaskCallRepository {
	if s.repo != nil {
		return s.repo
	}
	s.once.Do(func() {
		s.repo = dao.NewTaskCallRepository(database.GetDB())
	})
	return s.repo
}

// mapTaskCallToDTO 辅助函数: model.TaskCall -> dto.WorkbenchCallItem
func mapTaskCallToDTO(c model.TaskCall) dto.WorkbenchCallItem {
	return dto.WorkbenchCallItem{TaskCall: c}
}

// GetAgentInfo 查询座席最近一条通话作为示例信息
func (s *workbenchService) GetAgentInfo(ctx context.Context, seatCode string) (*dto.WorkbenchAgentInfo, error) {
	repo := s.getRepo()
	calls, total, err := repo.FindCallsByFilters(ctx, "", 0, 0, 0, 1, 1)
	if err != nil {
		return nil, err
	}
	if total == 0 || len(calls) == 0 {
		return &dto.WorkbenchAgentInfo{
			LastCallTime: 0,
			LastCallID:   "",
			Status:       "idle",
		}, nil
	}
	last := calls[0]
	var lastUnix int64
	if last.CallStartTime != nil {
		lastUnix = last.CallStartTime.Unix()
	}
	return &dto.WorkbenchAgentInfo{
		LastCallTime: lastUnix,
		LastCallID:   last.CallID,
		Status:       "idle",
	}, nil
}

// GetAgentInfoByPhone 根据客户手机号查询最近通话并返回座席相关信息
func (s *workbenchService) GetAgentInfoByPhone(ctx context.Context, phone string) (*dto.WorkbenchAgentInfo, error) {
	repo := s.getRepo()
	calls, total, err := repo.FindCallsByFilters(ctx, phone, 0, 0, 0, 1, 1)
	if err != nil {
		return nil, err
	}
	if total == 0 || len(calls) == 0 {
		return &dto.WorkbenchAgentInfo{
			LastCallTime: 0,
			LastCallID:   "",
			Status:       "idle",
		}, nil
	}
	last := calls[0]
	var lastUnix int64
	if last.CallStartTime != nil {
		lastUnix = last.CallStartTime.Unix()
	}
	return &dto.WorkbenchAgentInfo{
		LastCallTime: lastUnix,
		LastCallID:   last.CallID,
		Status:       "idle",
	}, nil
}

// QueryCallRecords 分页查询通话记录
func (s *workbenchService) QueryCallRecords(ctx context.Context, q dto.WorkbenchCallQuery) ([]dto.WorkbenchCallItem, int64, error) {
	repo := s.getRepo()
	calls, total, err := repo.FindCallsByFilters(ctx, q.CustomerPhone, q.CallStatus, q.StartTime, q.EndTime, q.Page, q.PageSize)
	if err != nil {
		return nil, 0, err
	}
	items := make([]dto.WorkbenchCallItem, 0, len(calls))
	for _, c := range calls {
		items = append(items, mapTaskCallToDTO(c))
	}
	return items, total, nil
}

// NewWorkbenchServiceWithRepo 用于测试，可注入自定义 repo
func NewWorkbenchServiceWithRepo(r dao.TaskCallRepository) WorkbenchService {
	return &workbenchService{repo: r}
}
