package service

import (
	"context"
	"sort"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/pkg/gormplugin"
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
	ticketRepo       dao.TicketRepository
	roleRepo         dao.RoleRepository
	agentProfileRepo dao.AgentProfileRepository
	ticker           *time.Ticker
	stopChan         chan bool
	once             sync.Once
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
		s.roleRepo = dao.NewRoleRepository(db)
		s.agentProfileRepo = dao.NewAgentProfileRepository(db)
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

	logger.Infof(nil, "工单定时任务已启动")
}

// Stop 停止定时任务
func (s *ticketJobService) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
		close(s.stopChan)
		logger.Infof(nil, "工单定时任务已停止")
	}
}

// autoAssignTickets 自动分配工单
func (s *ticketJobService) autoAssignTickets() {
	// 注入系统用户的日志上下文
	ctx := gormplugin.WithLogContext(context.Background(), &gormplugin.LogContext{
		OperatorID:   0,
		OperatorName: "系统自动分配",
	})

	// 获取待分配工单列表
	tickets, err := s.ticketRepo.ListPendingAssign(ctx)
	if err != nil {
		logger.Errorf(nil, "获取待分配工单失败: %v", err)
		return
	}

	// 过滤掉已有处理人的工单（只处理真正需要分配的工单）
	var ticketsToAssign []*model.Ticket
	for _, ticket := range tickets {
		if ticket.AssigneeID == 0 {
			ticketsToAssign = append(ticketsToAssign, ticket)
		}
	}

	if len(ticketsToAssign) == 0 {
		return
	}

	// 获取具有接单权限的二线坐席用户列表（角色为secondLineSeat且接单开关开启）
	users, err := s.getSecondLineSeatsWithAcceptOrderSwitch(ctx)
	if err != nil {
		logger.Errorf(nil, "获取二线坐席列表失败: %v", err)
		return
	}

	if len(users) == 0 {
		logger.Infof(nil, "没有可用的二线坐席（接单开关关闭或无二线坐席角色）")
		return
	}

	// 查询每个处理人员的待处理工单数量
	type assigneeLoad struct {
		id    uint64
		name  string
		count int64
	}
	loads := make([]assigneeLoad, 0, len(users))

	for _, user := range users {
		count, err := s.ticketRepo.CountPendingByAssignee(ctx, uint64(user.ID))
		if err != nil {
			continue
		}
		loads = append(loads, assigneeLoad{id: uint64(user.ID), name: user.Nickname, count: count})
	}

	// 按工单数量升序排序
	sort.Slice(loads, func(i, j int) bool {
		return loads[i].count < loads[j].count
	})

	// 依次分配工单
	for i, ticket := range ticketsToAssign {
		if i >= len(loads) {
			break
		}

		assignee := loads[i]
		assigneeName := assignee.name
		if assigneeName == "" {
			assigneeName = "处理人" + string(rune(assignee.id))
		}

		// 保存原始数据用于日志记录（第一次保存：用于Assign）
		originalTicket := *ticket

		// 分配工单（使用 WithBeforeData 记录变更前数据）
		assignCtx := gormplugin.WithBeforeData(ctx, &originalTicket)
		err := s.ticketRepo.Assign(assignCtx, ticket, assignee.id, assigneeName, uint(assignee.id))
		if err != nil {
			logger.Errorf(nil, "自动分配工单失败, ticketId: %d, assigneeId: %d, err: %v",
				ticket.ID, assignee.id, err)
			continue
		}

		// 保存分配后的状态（用于Update的before_data）
		ticketAfterAssign := *ticket

		// 更新状态为待处理（使用分配后的状态作为before_data）
		ticket.Status = model.TicketStatusPending
		updateCtx := gormplugin.WithBeforeData(ctx, &ticketAfterAssign)
		if err := s.ticketRepo.Update(updateCtx, ticket); err != nil {
			logger.Errorf(nil, "更新工单状态失败, ticketId: %d, err: %v", ticket.ID, err)
		}

		logger.Infof(nil, "自动分配工单成功, ticketId: %d, assigneeId: %d",
			ticket.ID, assignee.id)

		// 更新负载
		loads[i].count++
		// 重新排序
		sort.Slice(loads, func(i, j int) bool {
			return loads[i].count < loads[j].count
		})
	}
}

// getSecondLineSeatsWithAcceptOrderSwitch 获取具有接单权限的二线坐席用户列表
// 条件：用户角色为secondLineSeat，且接单开关开启（accept_order_switch=1）
func (s *ticketJobService) getSecondLineSeatsWithAcceptOrderSwitch(ctx context.Context) ([]model.User, error) {
	// 1. 查询具有secondLineSeat角色的所有用户
	users, err := s.roleRepo.FindUsersByRoleCode(ctx, "secondLineSeat")
	if err != nil {
		return nil, err
	}

	// 2. 过滤出接单开关开启的用户
	var filteredUsers []model.User
	for _, user := range users {
		// 从agent_profiles表查询接单开关
		agentProfile, err := s.agentProfileRepo.FindByUserID(ctx, user.ID)
		if err != nil {
			logger.Errorf(nil, "查询用户坐席档案失败, userId: %d, err: %v", user.ID, err)
			continue
		}
		if agentProfile.AcceptOrderSwitch == 1 {
			filteredUsers = append(filteredUsers, user)
		}
	}

	return filteredUsers, nil
}
