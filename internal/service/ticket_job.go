package service

import (
	"context"
	"errors"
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
	ticketRepo              dao.TicketRepository
	agentProfileRepo        dao.AgentProfileRepository
	customerServiceRuleRepo dao.CustomerServiceRuleRepository
	userRepo                dao.UserRepository
	internalMessageService  InternalMessageService
	ticketSlaService        TicketSlaService
	ticker                  *time.Ticker
	stopChan                chan bool
	once                    sync.Once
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
		s.agentProfileRepo = dao.NewAgentProfileRepository(db)
		s.customerServiceRuleRepo = dao.NewCustomerServiceRuleRepository(db)
		s.userRepo = dao.NewUserRepository(db)
		s.internalMessageService = GetInternalMessageService()
		s.ticketSlaService = GetTicketSlaService()
	})
}

// Start 启动定时任务
func (s *ticketJobService) Start() {
	s.initRepos()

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

	logger.Infof(nil, "工单定时分配规则任务已启动")
}

// Stop 停止定时任务
func (s *ticketJobService) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
		close(s.stopChan)
		logger.Infof(nil, "工单定时分配规则任务已停止")
	}
}

// autoAssignTickets 自动分配待分配工单：先匹配分单规则，再在规则分配人中筛接单开关并选负载最少者
func (s *ticketJobService) autoAssignTickets() {
	ctx := gormplugin.WithLogContext(context.Background(), &gormplugin.LogContext{
		OperatorID:   0,
		OperatorName: "系统自动分配",
	})

	tickets, err := s.ticketRepo.ListPendingAssign(ctx)
	if err != nil {
		logger.Errorf(nil, "[分单任务] 获取待分配工单失败: %v", err)
		return
	}

	var ticketsToAssign []*model.Ticket
	for _, ticket := range tickets {
		if ticket.AssigneeID == 0 {
			ticketsToAssign = append(ticketsToAssign, ticket)
		}
	}

	logger.Infof(nil, "[分单任务] 待分配工单 %d 条，需处理 %d 条", len(tickets), len(ticketsToAssign))
	if len(ticketsToAssign) == 0 {
		return
	}

	for _, ticket := range ticketsToAssign {
		s.assignTicketByRule(ctx, ticket)
	}
}

func (s *ticketJobService) assignTicketByRule(ctx context.Context, ticket *model.Ticket) {
	input := ticketDispatchMatchInputFromTicket(ticket)

	matchResult, err := ResolveTicketDispatchMatch(ctx, s.customerServiceRuleRepo, input)
	if err != nil {
		if errors.Is(err, ErrTicketDispatchNoMatch) {
			logger.Infof(nil, "[分单任务] 未命中分单规则, ticket_id=%d ticket_no=%s", ticket.ID, ticket.TicketNo)
			return
		}
		logger.Errorf(nil, "[分单任务] 规则匹配失败, ticket_id=%d ticket_no=%s err=%v", ticket.ID, ticket.TicketNo, err)
		return
	}

	rule := matchResult.Rule
	logger.Infof(nil, "[分单任务] 命中规则, ticket_id=%d rule_id=%d rule_name=%s 规则分配人=%d",
		ticket.ID, rule.ID, rule.RuleName, len(matchResult.TargetUserIDs))

	acceptingIDs := s.filterUsersWithAcceptOrderSwitch(ctx, matchResult.TargetUserIDs)
	if len(acceptingIDs) == 0 {
		logger.Infof(nil, "[分单任务] 规则分配人均未开启接单开关, 跳过, ticket_id=%d rule_id=%d",
			ticket.ID, rule.ID)
		return
	}
	logger.Infof(nil, "[分单任务] 规则分配人中可接单 %d 人, ticket_id=%d", len(acceptingIDs), ticket.ID)

	assigneeID, assigneeName, ok := s.pickAssigneeWithLowestLoad(ctx, acceptingIDs)
	if !ok {
		logger.Infof(nil, "[分单任务] 无法选出处理人, ticket_id=%d", ticket.ID)
		return
	}

	originalTicket := *ticket
	ticket.AssigneeID = assigneeID
	ticket.AssigneeName = assigneeName
	if assignee, err := s.userRepo.FindByID(ctx, uint(assigneeID)); err == nil && assignee != nil {
		ticket.DepartCode = model.DepartCodeFromDepartmentID(assignee.DepartmentID)
	}
	ticket.Status = model.TicketStatusPending
	ticket.UpdatedBy = 0
	if ticket.FirstAssignTime == nil {
		now := time.Now()
		ticket.FirstAssignTime = &now
	}
	updateCtx := gormplugin.WithBeforeData(ctx, &originalTicket)
	if err := s.ticketRepo.Update(updateCtx, ticket); err != nil {
		logger.Errorf(nil, "[分单任务] 分配工单失败, ticket_id=%d assignee_id=%d err=%v",
			ticket.ID, assigneeID, err)
		return
	}
	if s.ticketSlaService != nil {
		if err := s.ticketSlaService.RefreshTimelineForTicket(ctx, ticket, 0); err != nil {
			logger.Errorf(nil, "[分单任务] 刷新SLA时间线失败, ticket_id=%d err=%v", ticket.ID, err)
		}
	}

	SendTicketDispatchNotification(ctx, s.internalMessageService, ticket, 0, rule.RuleName, []uint64{assigneeID})

	logger.Infof(nil, "[分单任务] 分配成功, ticket_id=%d ticket_no=%s rule_id=%d assignee_id=%d assignee_name=%s",
		ticket.ID, ticket.TicketNo, rule.ID, assigneeID, assigneeName)
}

func (s *ticketJobService) filterUsersWithAcceptOrderSwitch(ctx context.Context, userIDs []uint64) []uint64 {
	if len(userIDs) == 0 {
		return nil
	}
	uintIDs := make([]uint, 0, len(userIDs))
	seen := make(map[uint64]struct{}, len(userIDs))
	for _, id := range userIDs {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uintIDs = append(uintIDs, uint(id))
	}
	if len(uintIDs) == 0 {
		return nil
	}

	profiles, err := s.agentProfileRepo.FindByUserIDs(ctx, uintIDs)
	if err != nil {
		logger.Errorf(nil, "[分单任务] 批量查询坐席档案失败: %v", err)
		return nil
	}
	accepting := make(map[uint]struct{}, len(profiles))
	for i := range profiles {
		if profiles[i].AcceptOrderSwitch == 1 {
			accepting[profiles[i].UserID] = struct{}{}
		}
	}

	out := make([]uint64, 0, len(uintIDs))
	for _, uid := range uintIDs {
		if _, ok := accepting[uid]; ok {
			out = append(out, uint64(uid))
		}
	}
	return out
}

func (s *ticketJobService) pickAssigneeWithLowestLoad(ctx context.Context, candidateIDs []uint64) (uint64, string, bool) {
	type assigneeLoad struct {
		id    uint64
		name  string
		count int64
	}
	loads := make([]assigneeLoad, 0, len(candidateIDs))

	for _, id := range candidateIDs {
		count, err := s.ticketRepo.CountPendingByAssignee(ctx, id)
		if err != nil {
			logger.Errorf(nil, "[分单任务] 查询坐席待处理工单数失败, user_id=%d err=%v", id, err)
			continue
		}
		name := ""
		if user, err := s.userRepo.FindByID(ctx, uint(id)); err == nil && user != nil {
			name = user.Nickname
		}
		loads = append(loads, assigneeLoad{id: id, name: name, count: count})
	}
	if len(loads) == 0 {
		return 0, "", false
	}

	sort.Slice(loads, func(i, j int) bool {
		return loads[i].count < loads[j].count
	})
	best := loads[0]
	logger.Infof(nil, "[分单任务] 选中坐席 user_id=%d pending_count=%d", best.id, best.count)
	return best.id, best.name, true
}
