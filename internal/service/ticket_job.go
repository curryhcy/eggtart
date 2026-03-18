package service

import (
	"context"
	"sort"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
)

// TicketJobService 工单定时任务服务
type TicketJobService interface {
	Start()
	Stop()
}

// ticketJobService 工单定时任务服务实现
type ticketJobService struct {
	ticketRepo dao.TicketRepository
	flowRepo   dao.TicketFlowRepository
	ticker     *time.Ticker
	stopChan   chan bool
	once       sync.Once
}

var (
	ticketJobServiceInstance TicketJobService
	ticketJobServiceOnce     sync.Once
)

// GetTicketJobService 获取工单定时任务服务实例
func GetTicketJobService() TicketJobService {
	ticketJobServiceOnce.Do(func() {
		ticketJobServiceInstance = &ticketJobService{
			stopChan: make(chan bool),
		}
	})
	return ticketJobServiceInstance
}

// initRepos 初始化仓库
func (s *ticketJobService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.ticketRepo = dao.NewTicketRepository(db)
		s.flowRepo = dao.NewTicketFlowRepository(db)
	})
}

// Start 启动定时任务
func (s *ticketJobService) Start() {
	s.initRepos()

	// 每分钟执行一次
	s.ticker = time.NewTicker(1 * time.Minute)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				s.autoAssignTickets()
			case <-s.stopChan:
				return
			}
		}
	}()

	logger.Info(nil, "工单定时任务已启动")
}

// Stop 停止定时任务
func (s *ticketJobService) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
		close(s.stopChan)
		logger.Info(nil, "工单定时任务已停止")
	}
}

// autoAssignTickets 自动分配工单
func (s *ticketJobService) autoAssignTickets() {
	ctx := context.Background()

	// 获取待分配工单列表
	tickets, err := s.ticketRepo.ListPendingAssign(ctx)
	if err != nil {
		logger.Error(nil, "获取待分配工单失败: %v", err)
		return
	}

	if len(tickets) == 0 {
		return
	}

	// 获取在线处理人员列表（这里简化处理，实际应该从用户服务获取）
	// 假设所有用户ID 1-10都是处理人员
	assignees := []uint64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// 查询每个处理人员的待处理工单数量
	type assigneeLoad struct {
		id    uint64
		count int64
	}
	loads := make([]assigneeLoad, 0, len(assignees))

	for _, assigneeID := range assignees {
		count, err := s.ticketRepo.CountPendingByAssignee(ctx, assigneeID)
		if err != nil {
			continue
		}
		loads = append(loads, assigneeLoad{id: assigneeID, count: count})
	}

	// 按工单数量升序排序
	sort.Slice(loads, func(i, j int) bool {
		return loads[i].count < loads[j].count
	})

	// 依次分配工单
	for i, ticket := range tickets {
		if i >= len(loads) {
			break
		}

		assignee := loads[i]
		assigneeName := "处理人" + string(rune(assignee.id))

		// 分配工单
		err := s.ticketRepo.Assign(ctx, ticket.ID, assignee.id, assigneeName)
		if err != nil {
			logger.Error(nil, "自动分配工单失败, ticketId: %d, assigneeId: %d, err: %v",
				ticket.ID, assignee.id, err)
			continue
		}

		// 更新状态为待处理
		s.ticketRepo.UpdateStatus(ctx, ticket.ID, model.TicketStatusPending)

		// 记录流转日志
		flow := &model.TicketFlow{
			TicketID:        ticket.ID,
			TicketNo:        ticket.TicketNo,
			Action:          model.TicketFlowActionAssign,
			BeforeStatus:    ticket.Status,
			AfterStatus:     model.TicketStatusPending,
			OperatorName:    "系统自动分配",
			NewAssigneeID:   assignee.id,
			NewAssigneeName: assigneeName,
		}
		s.flowRepo.Create(ctx, flow)

		logger.Info(nil, "自动分配工单成功, ticketId: %d, assigneeId: %d",
			ticket.ID, assignee.id)

		// 更新负载
		loads[i].count++
		// 重新排序
		sort.Slice(loads, func(i, j int) bool {
			return loads[i].count < loads[j].count
		})
	}
}
