package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
	"time"
)

// WorkbenchService 提供座席与通话查询功能
type WorkbenchService interface {
	GetAgentInfo(ctx context.Context, seatCode string) (*dto.WorkbenchAgentInfo, error)
	GetAgentInfoByPhone(ctx context.Context, phone string) (*dto.WorkbenchAgentInfo, error)
	GetAllCallsRecords(ctx context.Context, q dto.WorkbenchCallQuery) ([]dto.WorkbenchCallItem, int64, error)
	GetAllCallSummaries(ctx context.Context, q dto.WorkbenchCallQuery) ([]dto.WorkbenchCallSummary, int64, error)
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

func parseTimePtr(layout, val string) *time.Time {
	if val == "" {
		return nil
	}
	if t, err := time.ParseInLocation(layout, val, time.Local); err == nil {
		return &t
	}
	return nil
}

// mapTaskCallToDTO 辅助函数: model.TaskCall -> dto.WorkbenchCallItem
func mapTaskCallToDTO(c model.TaskCall) dto.WorkbenchCallItem {
	return dto.WorkbenchCallItem{TaskCall: c}
}

// GetAgentInfo 查询座席最近一条通话作为示例信息
func (s *workbenchService) GetAgentInfo(ctx context.Context, seatCode string) (*dto.WorkbenchAgentInfo, error) {
	repo := s.getRepo()
	// no time filter for agent info
	calls, total, err := repo.FindCallsByFilters(ctx, "", 0, nil, nil, 1, 1)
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
	calls, total, err := repo.FindCallsByFilters(ctx, phone, 0, nil, nil, 1, 1)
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

// GetAllCallsRecords 分页查询通话记录
func (s *workbenchService) GetAllCallsRecords(ctx context.Context, q dto.WorkbenchCallQuery) ([]dto.WorkbenchCallItem, int64, error) {
	repo := s.getRepo()
	start := parseTimePtr("2006-01-02 15:04:05", q.StartTime)
	end := parseTimePtr("2006-01-02 15:04:05", q.EndTime)
	calls, total, err := repo.FindCallsByFilters(ctx, q.CustomerPhone, q.CallStatus, start, end, q.Page, q.PageSize)
	if err != nil {
		return nil, 0, err
	}
	items := make([]dto.WorkbenchCallItem, 0, len(calls))
	for _, c := range calls {
		items = append(items, mapTaskCallToDTO(c))
	}
	return items, total, nil
}

// GetAllCallSummaries 返回简化的通话记录摘要：如果仓库数据缺失则使用写死的默认值
func (s *workbenchService) GetAllCallSummaries(ctx context.Context, q dto.WorkbenchCallQuery) ([]dto.WorkbenchCallSummary, int64, error) {
	repo := s.getRepo()
	start := parseTimePtr("2006-01-02 15:04:05", q.StartTime)
	end := parseTimePtr("2006-01-02 15:04:05", q.EndTime)
	calls, total, err := repo.FindCallsByFilters(ctx, q.CustomerPhone, q.CallStatus, start, end, q.Page, q.PageSize)
	if err != nil {
		return nil, 0, err
	}

	if total == 0 || len(calls) == 0 {
		return []dto.WorkbenchCallSummary{}, 0, nil
	}

	//TODO : 先使用写死的默认值进行展示，后续完善数据后再调整这里的逻辑
	summaries := make([]dto.WorkbenchCallSummary, 0, len(calls))
	for _, c := range calls {
		trunk := c.TrunkNumber
		skill := c.GroupCode
		agent := c.SeatCode
		queueWait := "1s"
		customerNames := "杨王陈"
		customerPhone := c.CustomerPhone
		callTime := "2天前 11:45"
		location := "江苏南通"

		// fallbacks
		if trunk == "" {
			trunk = "182838382（中继号码组）"
		}
		if skill == "" {
			skill = "1828383技能组"
		}
		if agent == "" {
			agent = "小丽"
		}
		if customerPhone == "" {
			customerPhone = "16619966337"
		}

		// if actual start time exists, format it as HH:MM
		if c.CallStartTime != nil {
			callTime = c.CallStartTime.Format("15:04")
		}

		summaries = append(summaries, dto.WorkbenchCallSummary{
			CallID:        c.CallID,
			TrunkNumber:   trunk,
			SkillGroup:    skill,
			AgentName:     agent,
			QueueWait:     queueWait,
			CustomerName:  customerNames,
			CustomerPhone: customerPhone,
			CallTime:      callTime,
			CustomerArea:  location,
			IvrValue:      "轨迹",
		})
	}

	return summaries, total, nil
}
