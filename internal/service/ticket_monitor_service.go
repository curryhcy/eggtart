package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/utils"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	ticketMonitorRoleCodeSecondLineSeat    = "secondLineSeat" // 二线坐席
	ticketMonitorRoleCodeSecondLineManager = "exkfgl"         // 二线管理
	ticketMonitorDictKeyCategoryL1         = "serviceCategoryL1"
	ticketMonitorTrendDays                 = 7
	ticketMonitorStatusOnline              = "online"
	ticketMonitorStatusBusy                = "busy"
	ticketMonitorStatusOffline             = "offline"
	ticketMonitorStatusLabelOnline         = "Online"
	ticketMonitorStatusLabelBusy           = "Busy"
	ticketMonitorStatusLabelOffline        = "Offline"
	ticketMonitorClinkStatusIdle           = "IDLE"
	ticketMonitorClinkStatusBusy           = "BUSY"
	ticketMonitorClinkStatusPause          = "PAUSE"
	ticketMonitorClinkStatusOffline        = "OFFLINE"
	ticketMonitorSecondsPerMinute          = 60
	ticketMonitorCnoPadMaxUserID           = 9999
	ticketMonitorChangePercentBase         = 100
	ticketMonitorDecimalRoundFactor        = 10
	ticketMonitorDefaultPageSize           = 20
	ticketMonitorCacheTTL                  = 5 * time.Second
	ticketMonitorRealtimeCacheTTL          = 3 * time.Second
	ticketMonitorCacheKeyDashboardDB       = "ticket:monitor:dashboard:db:"
	ticketMonitorCacheKeySeats             = "ticket:monitor:seats"
	ticketMonitorCacheKeyClinkStatus       = "ticket:monitor:clink:status"
	ticketMonitorCacheKeyAgentStats        = "ticket:monitor:agent:stats:"
	ticketMonitorCacheKeyAcceptOrder       = "ticket:monitor:accept_order"
	ticketMonitorCacheKeyCategoryL1        = "ticket:monitor:category:l1"
	ticketMonitorCacheKeyDepartments       = "ticket:monitor:departments"
	ticketMonitorClinkBatchSize            = 300
	ticketMonitorClinkPageLimit            = 100
	ticketMonitorClinkMaxOffset            = 10000
)

var ticketMonitorRoleCodes = []string{
	ticketMonitorRoleCodeSecondLineSeat,
	ticketMonitorRoleCodeSecondLineManager,
}

// TicketMonitorService 工单监控看板服务。
type TicketMonitorService interface {
	GetDashboard(ctx context.Context, currentUserID uint) (*dto.TicketMonitorDashboardResp, error)
	ListAgents(ctx context.Context, currentUserID uint, req dto.TicketMonitorAgentListQuery) (*dto.PageResp[dto.TicketMonitorAgentItem], error)
}

// ticketMonitorDashboardDBPart 看板中可缓存的 DB 聚合指标。
type ticketMonitorDashboardDBPart struct {
	TicketSummary        dto.TicketMonitorTicketSummaryKPI `json:"ticket_summary"`
	ProcessTrend         []dto.TicketMonitorDailyCount     `json:"process_trend"`
	CategoryDistribution []dto.TicketMonitorCategoryCount  `json:"category_distribution"`
}

// ticketMonitorSeat 监控座席精简信息（避免缓存用户密码等敏感字段）。
type ticketMonitorSeat struct {
	ID           uint   `json:"id"`
	Nickname     string `json:"nickname"`
	DepartmentID uint   `json:"department_id"`
}

type ticketMonitorService struct {
	monitorRepo dao.TicketMonitorRepository
	roleRepo    dao.RoleRepository
	profileRepo dao.AgentProfileRepository
	deptRepo    dao.DepartmentRepository
	dictRepo    dao.DictRepository
	once        sync.Once
}

var (
	ticketMonitorServiceInstance TicketMonitorService
	ticketMonitorServiceOnce     sync.Once
)

// GetTicketMonitorService 获取工单监控服务单例。
func GetTicketMonitorService() TicketMonitorService {
	ticketMonitorServiceOnce.Do(func() {
		ticketMonitorServiceInstance = &ticketMonitorService{}
	})
	return ticketMonitorServiceInstance
}

func (s *ticketMonitorService) initRepos() {
	s.once.Do(func() {
		readDB := database.GetReadDB()
		s.monitorRepo = dao.NewTicketMonitorRepository(readDB)
		s.roleRepo = dao.NewRoleRepository(readDB)
		s.profileRepo = dao.NewAgentProfileRepository(readDB)
		s.deptRepo = dao.NewDepartmentRepository(readDB)
		s.dictRepo = dao.NewDictRepository(readDB)
	})
}

func (s *ticketMonitorService) GetDashboard(ctx context.Context, currentUserID uint) (*dto.TicketMonitorDashboardResp, error) {
	s.initRepos()

	todayStart, todayEnd := dayBounds(time.Now())
	cacheKey := ticketMonitorCacheKeyDashboardDB + todayStart.Format("2006-01-02")

	dbPart, err := utils.RedisGetOrLoadJSON(ctx, cacheKey, ticketMonitorCacheTTL, func(loadCtx context.Context) (ticketMonitorDashboardDBPart, error) {
		return s.loadDashboardDBPart(loadCtx, todayStart, todayEnd)
	})
	if err != nil {
		return nil, err
	}

	seats, err := s.listMonitorSeats(ctx)
	if err != nil {
		return nil, fmt.Errorf("list monitor seats: %w", err)
	}

	statusByCno, err := s.cachedMonitorClinkStatus(ctx)
	if err != nil {
		return nil, err
	}

	onlineCount := int64(0)
	for _, seat := range seats {
		status := normalizeMonitorAgentStatus(statusByCno[userCno(seat.ID)])
		if status == ticketMonitorStatusOnline || status == ticketMonitorStatusBusy {
			onlineCount++
		}
	}

	return &dto.TicketMonitorDashboardResp{
		AgentSummary: dto.TicketMonitorAgentSummaryKPI{
			Total:  int64(len(seats)),
			Online: onlineCount,
		},
		TicketSummary:        dbPart.TicketSummary,
		ProcessTrend:         dbPart.ProcessTrend,
		CategoryDistribution: dbPart.CategoryDistribution,
	}, nil
}

func (s *ticketMonitorService) loadDashboardDBPart(ctx context.Context, todayStart, todayEnd time.Time) (ticketMonitorDashboardDBPart, error) {
	yesterdayStart := todayStart.AddDate(0, 0, -1)
	trendStart := todayStart.AddDate(0, 0, -(ticketMonitorTrendDays - 1))

	var (
		summaryMetrics    *dao.TicketMonitorSummaryMetrics
		unfinished        int64
		dailyCategoryRows []dao.TicketMonitorDailyCategoryRow
	)

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var metricsErr error
		summaryMetrics, metricsErr = s.monitorRepo.GetSummaryMetrics(gctx, yesterdayStart, todayStart, todayEnd)
		return metricsErr
	})
	g.Go(func() error {
		var countErr error
		unfinished, countErr = s.monitorRepo.CountUnfinishedTickets(gctx)
		return countErr
	})
	g.Go(func() error {
		var trendErr error
		dailyCategoryRows, trendErr = s.monitorRepo.DailyCategoryCountsBetween(gctx, trendStart, todayEnd)
		return trendErr
	})
	if err := g.Wait(); err != nil {
		return ticketMonitorDashboardDBPart{}, fmt.Errorf("load dashboard metrics: %w", err)
	}

	categoryLabels, err := s.cachedCategoryLabelMap(ctx)
	if err != nil {
		return ticketMonitorDashboardDBPart{}, fmt.Errorf("load category dict: %w", err)
	}

	return ticketMonitorDashboardDBPart{
		TicketSummary: dto.TicketMonitorTicketSummaryKPI{
			TodayTotal:       summaryMetrics.TodayTotal,
			TodayTotalChange: calcChangePercent(summaryMetrics.TodayTotal, summaryMetrics.YesterdayTotal),
			Unfinished:       unfinished,
			AvgHandleMinutes: roundToOneDecimal(summaryMetrics.AvgHandleSeconds / ticketMonitorSecondsPerMinute),
		},
		ProcessTrend:         buildDailyTrend(trendStart, todayStart, dailyCategoryRows),
		CategoryDistribution: buildCategoryDistribution(todayStart, dailyCategoryRows, categoryLabels),
	}, nil
}

func (s *ticketMonitorService) ListAgents(ctx context.Context, currentUserID uint, req dto.TicketMonitorAgentListQuery) (*dto.PageResp[dto.TicketMonitorAgentItem], error) {
	s.initRepos()

	page, pageSize := normalizeTicketMonitorPage(req)

	users, err := s.listMonitorSeats(ctx)
	if err != nil {
		return nil, fmt.Errorf("list monitor seats: %w", err)
	}

	filtered, err := s.filterMonitorUsers(ctx, users, req)
	if err != nil {
		return nil, err
	}

	items, err := s.buildAgentMonitorItems(ctx, currentUserID, filtered, req)
	if err != nil {
		return nil, err
	}

	return paginateAgentMonitorItems(items, page, pageSize), nil
}

func normalizeTicketMonitorPage(req dto.TicketMonitorAgentListQuery) (page, pageSize int) {
	page = req.Page
	if page < 1 {
		page = 1
	}
	pageSize = req.PageSize
	if pageSize < 1 {
		pageSize = ticketMonitorDefaultPageSize
	}
	if pageSize > dto.PageSizeMax {
		pageSize = dto.PageSizeMax
	}
	return page, pageSize
}

func (s *ticketMonitorService) filterMonitorUsers(ctx context.Context, seats []ticketMonitorSeat, req dto.TicketMonitorAgentListQuery) ([]ticketMonitorSeat, error) {
	deptSet, err := s.buildDepartmentFilterSet(ctx, req.DepartmentIDs)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	filtered := make([]ticketMonitorSeat, 0, len(seats))
	for _, seat := range seats {
		if name != "" && !strings.Contains(seat.Nickname, name) {
			continue
		}
		if len(deptSet) > 0 {
			if _, ok := deptSet[seat.DepartmentID]; !ok {
				continue
			}
		}
		filtered = append(filtered, seat)
	}
	return filtered, nil
}

func (s *ticketMonitorService) buildAgentMonitorItems(
	ctx context.Context,
	_ uint,
	filtered []ticketMonitorSeat,
	req dto.TicketMonitorAgentListQuery,
) ([]dto.TicketMonitorAgentItem, error) {
	statusByCno, err := s.cachedMonitorClinkStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch clink agent status: %w", err)
	}

	acceptOrderByUserID, err := s.cachedAcceptOrderSwitchMap(ctx)
	if err != nil {
		return nil, err
	}

	statusFilter := strings.ToLower(strings.TrimSpace(req.AgentStatus))
	items := make([]dto.TicketMonitorAgentItem, 0, len(filtered))
	for _, seat := range filtered {
		clinkStatus := statusByCno[userCno(seat.ID)]
		normalizedStatus, statusLabel := monitorAgentStatusMeta(clinkStatus)
		if statusFilter != "" && normalizedStatus != statusFilter {
			continue
		}
		acceptOrderSwitch := acceptOrderByUserID[seat.ID]
		if req.AcceptOrderSwitch != nil && acceptOrderSwitch != *req.AcceptOrderSwitch {
			continue
		}
		items = append(items, dto.TicketMonitorAgentItem{
			UserID:            seat.ID,
			Nickname:          seat.Nickname,
			Cno:               userCno(seat.ID),
			ClinkAgentStatus:  clinkStatus,
			AgentStatus:       normalizedStatus,
			AgentStatusLabel:  statusLabel,
			AcceptOrderSwitch: acceptOrderSwitch,
		})
	}

	if err := s.enrichAgentMonitorItemsWithStats(ctx, items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *ticketMonitorService) enrichAgentMonitorItemsWithStats(ctx context.Context, items []dto.TicketMonitorAgentItem) error {
	if len(items) == 0 {
		return nil
	}

	statsByUserID, err := s.cachedAgentStatsByUserID(ctx)
	if err != nil {
		return err
	}

	for i := range items {
		stats := statsByUserID[items[i].UserID]
		items[i].TodayTotal = stats.TodayTotal
		items[i].UnfinishedCount = stats.UnfinishedCount
		items[i].AvgHandleMinutes = roundToOneDecimal(stats.AvgHandleSeconds / ticketMonitorSecondsPerMinute)
	}
	return nil
}

func paginateAgentMonitorItems(items []dto.TicketMonitorAgentItem, page, pageSize int) *dto.PageResp[dto.TicketMonitorAgentItem] {
	total := int64(len(items))
	start := (page - 1) * pageSize
	if start > len(items) {
		start = len(items)
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}

	return &dto.PageResp[dto.TicketMonitorAgentItem]{
		List:     items[start:end],
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}

func (s *ticketMonitorService) listMonitorSeats(ctx context.Context) ([]ticketMonitorSeat, error) {
	return utils.RedisGetOrLoadJSON(ctx, ticketMonitorCacheKeySeats, ticketMonitorCacheTTL, func(loadCtx context.Context) ([]ticketMonitorSeat, error) {
		users, err := s.roleRepo.FindUsersByRoleCodes(loadCtx, ticketMonitorRoleCodes)
		if err != nil {
			return nil, fmt.Errorf("list monitor seats: %w", err)
		}
		return toMonitorSeats(users), nil
	})
}

func toMonitorSeats(users []model.User) []ticketMonitorSeat {
	seats := make([]ticketMonitorSeat, 0, len(users))
	for _, user := range users {
		seats = append(seats, ticketMonitorSeat{
			ID:           user.ID,
			Nickname:     user.Nickname,
			DepartmentID: user.DepartmentID,
		})
	}
	return seats
}

func (s *ticketMonitorService) cachedMonitorClinkStatus(ctx context.Context) (map[string]string, error) {
	return utils.RedisGetOrLoadJSON(ctx, ticketMonitorCacheKeyClinkStatus, ticketMonitorRealtimeCacheTTL, func(loadCtx context.Context) (map[string]string, error) {
		seats, err := s.listMonitorSeats(loadCtx)
		if err != nil {
			return nil, err
		}
		return s.fetchClinkStatusBySeats(loadCtx, seats)
	})
}

func (s *ticketMonitorService) cachedAcceptOrderSwitchMap(ctx context.Context) (map[uint]int, error) {
	return utils.RedisGetOrLoadJSON(ctx, ticketMonitorCacheKeyAcceptOrder, ticketMonitorRealtimeCacheTTL, func(loadCtx context.Context) (map[uint]int, error) {
		seats, err := s.listMonitorSeats(loadCtx)
		if err != nil {
			return nil, err
		}
		userIDs := make([]uint, 0, len(seats))
		for _, seat := range seats {
			userIDs = append(userIDs, seat.ID)
		}
		return s.loadAcceptOrderSwitchByUserIDs(loadCtx, userIDs)
	})
}

func (s *ticketMonitorService) cachedAgentStatsByUserID(ctx context.Context) (map[uint]dao.TicketMonitorAgentStatsRow, error) {
	todayStart, todayEnd := dayBounds(time.Now())
	cacheKey := ticketMonitorCacheKeyAgentStats + todayStart.Format("2006-01-02")
	return utils.RedisGetOrLoadJSON(ctx, cacheKey, ticketMonitorCacheTTL, func(loadCtx context.Context) (map[uint]dao.TicketMonitorAgentStatsRow, error) {
		seats, err := s.listMonitorSeats(loadCtx)
		if err != nil {
			return nil, err
		}
		userIDs := make([]uint, 0, len(seats))
		for _, seat := range seats {
			userIDs = append(userIDs, seat.ID)
		}
		statsRows, err := s.monitorRepo.AgentStatsByUserIDs(loadCtx, userIDs, todayStart, todayEnd)
		if err != nil {
			return nil, fmt.Errorf("query agent ticket stats: %w", err)
		}
		statsByUserID := make(map[uint]dao.TicketMonitorAgentStatsRow, len(statsRows))
		for _, row := range statsRows {
			statsByUserID[row.UserID] = row
		}
		return statsByUserID, nil
	})
}

func (s *ticketMonitorService) cachedCategoryLabelMap(ctx context.Context) (map[string]string, error) {
	return utils.RedisGetOrLoadJSON(ctx, ticketMonitorCacheKeyCategoryL1, ticketMonitorCacheTTL, func(loadCtx context.Context) (map[string]string, error) {
		return s.categoryLabelMap(loadCtx)
	})
}

func (s *ticketMonitorService) cachedDepartments(ctx context.Context) ([]model.Department, error) {
	return utils.RedisGetOrLoadJSON(ctx, ticketMonitorCacheKeyDepartments, ticketMonitorCacheTTL, func(loadCtx context.Context) ([]model.Department, error) {
		departments, err := s.deptRepo.FindAll(loadCtx)
		if err != nil {
			return nil, fmt.Errorf("list departments: %w", err)
		}
		return departments, nil
	})
}

func (s *ticketMonitorService) loadAcceptOrderSwitchByUserIDs(ctx context.Context, userIDs []uint) (map[uint]int, error) {
	result := make(map[uint]int, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	profiles, err := s.profileRepo.FindByUserIDs(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("query agent profiles: %w", err)
	}
	for _, profile := range profiles {
		result[profile.UserID] = profile.AcceptOrderSwitch
	}
	for _, userID := range userIDs {
		if _, ok := result[userID]; !ok {
			result[userID] = 0
		}
	}
	return result, nil
}

func (s *ticketMonitorService) buildDepartmentFilterSet(ctx context.Context, departmentIDs []uint) (map[uint]struct{}, error) {
	deptSet := make(map[uint]struct{})
	for _, rootID := range departmentIDs {
		if rootID == 0 {
			continue
		}
		subIDs, err := s.collectDepartmentIDs(ctx, rootID)
		if err != nil {
			return nil, err
		}
		for _, id := range subIDs {
			deptSet[id] = struct{}{}
		}
	}
	return deptSet, nil
}

func (s *ticketMonitorService) collectDepartmentIDs(ctx context.Context, rootDepartmentID uint) ([]uint, error) {
	if rootDepartmentID == 0 {
		return nil, nil
	}

	departments, err := s.cachedDepartments(ctx)
	if err != nil {
		return nil, err
	}

	childrenByParent := make(map[uint][]uint, len(departments))
	departmentExists := false
	for _, department := range departments {
		if department.ID == rootDepartmentID {
			departmentExists = true
		}
		childrenByParent[department.ParentID] = append(childrenByParent[department.ParentID], department.ID)
	}
	if !departmentExists {
		return []uint{rootDepartmentID}, nil
	}

	result := make([]uint, 0, len(departments))
	queue := []uint{rootDepartmentID}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)
		queue = append(queue, childrenByParent[current]...)
	}
	return result, nil
}

func (s *ticketMonitorService) fetchClinkStatusBySeats(ctx context.Context, seats []ticketMonitorSeat) (map[string]string, error) {
	if len(seats) == 0 {
		return map[string]string{}, nil
	}

	cnos := make([]string, 0, len(seats))
	for _, seat := range seats {
		cnos = append(cnos, userCno(seat.ID))
	}

	items, err := fetchMonitorClinkAgentStatus(ctx, cnos)
	if err != nil {
		return nil, fmt.Errorf("fetch clink agent status: %w", err)
	}

	statusByCno := make(map[string]string, len(items))
	for _, item := range items {
		if item.Cno == "" {
			continue
		}
		statusByCno[normalizeMonitorCno(item.Cno)] = item.AgentStatus
	}
	return statusByCno, nil
}

func fetchMonitorClinkAgentStatus(ctx context.Context, cnos []string) ([]clinkcc.AgentStatusItem, error) {
	if len(cnos) == 0 {
		return nil, nil
	}

	client := clinkcc.GetClient()
	allItems := make([]clinkcc.AgentStatusItem, 0, len(cnos))
	for i := 0; i < len(cnos); i += ticketMonitorClinkBatchSize {
		end := i + ticketMonitorClinkBatchSize
		if end > len(cnos) {
			end = len(cnos)
		}
		batchItems, err := fetchMonitorClinkAgentStatusBatch(ctx, client, cnos[i:end])
		if err != nil {
			return nil, err
		}
		allItems = append(allItems, batchItems...)
	}
	return allItems, nil
}

func fetchMonitorClinkAgentStatusBatch(ctx context.Context, client *clinkcc.Client, cnos []string) ([]clinkcc.AgentStatusItem, error) {
	allItems := make([]clinkcc.AgentStatusItem, 0, len(cnos))
	offset := 0
	remoteTotal := 0

	for offset <= ticketMonitorClinkMaxOffset {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("fetch clink agent status: %w", err)
		}

		limit := ticketMonitorClinkPageLimit
		resp, err := client.AgentStatus(&clinkcc.AgentStatusRequest{
			Cnos:   cnos,
			Offset: &offset,
			Limit:  &limit,
		})
		if err != nil {
			return nil, fmt.Errorf("fetch clink agent status: %w", err)
		}
		if remoteTotal == 0 {
			remoteTotal = resp.TotalCount
		}
		allItems = append(allItems, resp.AgentStatus...)
		if len(resp.AgentStatus) < limit {
			break
		}
		offset += limit
		if remoteTotal > 0 && offset >= remoteTotal {
			break
		}
	}
	return allItems, nil
}

func normalizeMonitorCno(cno string) string {
	trimmed := strings.TrimSpace(cno)
	if trimmed == "" {
		return ""
	}
	numeric := strings.TrimLeft(trimmed, "0")
	if numeric == "" {
		return trimmed
	}
	id, err := strconv.ParseUint(numeric, 10, 64)
	if err != nil {
		return trimmed
	}
	if id <= ticketMonitorCnoPadMaxUserID {
		return fmt.Sprintf("%04d", id)
	}
	return numeric
}

func dayBounds(now time.Time) (time.Time, time.Time) {
	loc := now.Location()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 1)
	return start, end
}

func userCno(userID uint) string {
	return fmt.Sprintf("%04d", userID)
}

func calcChangePercent(current, previous int64) float64 {
	if previous == 0 {
		if current == 0 {
			return 0
		}
		return ticketMonitorChangePercentBase
	}
	return roundToOneDecimal(float64(current-previous) * ticketMonitorChangePercentBase / float64(previous))
}

func roundToOneDecimal(value float64) float64 {
	return math.Round(value*ticketMonitorDecimalRoundFactor) / ticketMonitorDecimalRoundFactor
}

func (s *ticketMonitorService) categoryLabelMap(ctx context.Context) (map[string]string, error) {
	items, err := s.dictRepo.ListByDictKey(ctx, ticketMonitorDictKeyCategoryL1)
	if err != nil {
		return nil, err
	}
	labels := make(map[string]string, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		labels[item.Value] = item.Label
	}
	return labels, nil
}

func buildDailyTrend(startDate, endDate time.Time, rows []dao.TicketMonitorDailyCategoryRow) []dto.TicketMonitorDailyCount {
	countByDate := make(map[string]int64, len(rows))
	for _, row := range rows {
		date := row.StatDate.Format("2006-01-02")
		countByDate[date] += row.Count
	}

	result := make([]dto.TicketMonitorDailyCount, 0, ticketMonitorTrendDays)
	for current := startDate; !current.After(endDate); current = current.AddDate(0, 0, 1) {
		date := current.Format("2006-01-02")
		result = append(result, dto.TicketMonitorDailyCount{
			Date:  date,
			Count: countByDate[date],
		})
	}
	return result
}

func buildCategoryDistribution(todayStart time.Time, rows []dao.TicketMonitorDailyCategoryRow, categoryLabels map[string]string) []dto.TicketMonitorCategoryCount {
	today := todayStart.Format("2006-01-02")
	aggregated := make(map[string]int64)
	for _, row := range rows {
		if row.StatDate.Format("2006-01-02") != today {
			continue
		}
		key := row.Category1
		if key == "" {
			key = "_empty"
		}
		aggregated[key] += row.Count
	}

	var total int64
	for _, count := range aggregated {
		total += count
	}

	result := make([]dto.TicketMonitorCategoryCount, 0, len(aggregated))
	for category1, count := range aggregated {
		displayCategory1 := category1
		if category1 == "_empty" {
			displayCategory1 = ""
		}
		categoryName := displayCategory1
		if label, ok := categoryLabels[displayCategory1]; ok && label != "" {
			categoryName = label
		}
		percentage := float64(0)
		if total > 0 {
			percentage = roundToOneDecimal(float64(count) * 100 / float64(total))
		}
		result = append(result, dto.TicketMonitorCategoryCount{
			Category1:    displayCategory1,
			CategoryName: categoryName,
			Count:        count,
			Percentage:   percentage,
		})
	}

	sortCategoryDistribution(result)
	return result
}

func sortCategoryDistribution(items []dto.TicketMonitorCategoryCount) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})
}

func normalizeMonitorAgentStatus(clinkStatus string) string {
	status, _ := monitorAgentStatusMeta(clinkStatus)
	return status
}

//nolint:goconst
func monitorAgentStatusMeta(clinkStatus string) (status string, label string) {
	normalized := strings.TrimSpace(clinkStatus)
	if normalized == "" {
		return ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline
	}

	upper := strings.ToUpper(normalized)
	switch upper {
	case ticketMonitorClinkStatusIdle:
		return ticketMonitorStatusOnline, ticketMonitorStatusLabelOnline
	case ticketMonitorClinkStatusOffline:
		return ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline
	case ticketMonitorClinkStatusBusy, ticketMonitorClinkStatusPause, "WRAPUP", "CALLING", "RINGING":
		return ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy
	}

	switch normalized {
	case "空闲":
		return ticketMonitorStatusOnline, ticketMonitorStatusLabelOnline
	case "离线":
		return ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline
	case "忙碌", "置忙", "整理":
		return ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy
	}

	busyKeywords := []string{"忙碌", "置忙", "整理", "呼叫", "响铃", "通话", "振铃"}
	for _, keyword := range busyKeywords {
		if strings.Contains(normalized, keyword) {
			return ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy
		}
	}
	if strings.Contains(normalized, "空闲") {
		return ticketMonitorStatusOnline, ticketMonitorStatusLabelOnline
	}

	return ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline
}
