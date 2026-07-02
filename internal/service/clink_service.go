//nolint:all
package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
)

type ClinkService interface {
	// 获取authToken
	GetAuthToken(ctx context.Context, req *dto.GetClinkAuthTokenRequest) (*dto.GetClinkAuthTokenResponse, error)
	// 获取agentToken
	GetAgentToken(ctx context.Context, req *dto.GetClinkAgentTokenRequest) (*dto.GetClinkAgentTokenResponse, error)
	// 获取队列列表
	ListQueues(ctx context.Context) (*clinkcc.ListQueuesResponse, error)
	// 获取 IVR 节点列表
	ListIVRNodes(ctx context.Context, req *dto.ClinkListIVRNodesRequest) (*dto.ClinkListIVRNodesResponse, error)
	// 获取队列状态
	GetQueueStatus(ctx context.Context, req *dto.ClinkQueueStatusQuery) (*clinkcc.QueueStatusResponse, error)
	// 查询队列可用坐席数
	GetQueueIdleCount(ctx context.Context, req *dto.ClinkQueueIdleCountQuery) (*dto.ClinkQueueIdleCountResponse, error)
	// 新队列统计
	StatNewQueue(ctx context.Context, req *dto.ClinkStatNewQueueRequest) (*dto.StatNewQueueResponse, error)
	// 座席统计并落库
	StatClient(ctx context.Context, req *dto.ClinkStatClientRequest) (*dto.StatClientResponse, error)
	// 创建坐席
	CreateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error)
	// 创建话机
	CreateExten(ctx context.Context, req *clinkcc.CreateExtenRequest) (*clinkcc.CreateExtenResponse, error)
	// 更新坐席
	UpdateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error)
	// 转接当前通话给当前部门空闲 yxgl 管理
	TransferToIdleManager(ctx context.Context, currentUserID uint) (*dto.TransferToIdleManagerResponse, error)
	// 查询座席状态
	GetAgentStatus(ctx context.Context, req *dto.ClinkAgentStatusQuery) (*dto.AgentStatusResponse, error)
	// 查询座席电话条状态
	GetAgentStatusDetail(ctx context.Context, cno string) (*dto.AgentStatusDetail, error)
	// 查询外呼记录列表
	ListCdrOb(ctx context.Context, req *dto.ClinkListCdrObRequest) (*dto.ClinkListCdrObResponse, error)
	// 查询机器人话单详情
	DetailCdrIntelligentAgent(ctx context.Context, mainUniqueID string) (*clinkcc.DetailCdrIntelligentAgentResponse, error)
}

type clinkService struct {
	userRepoOnce         sync.Once
	roleRepoOnce         sync.Once
	statClientRepoOnce   sync.Once
	taskCallRepoOnce     sync.Once
	aiDetailRepoOnce     sync.Once
	userRepo             dao.UserRepository
	roleRepo             dao.RoleRepository
	statClientRepo       dao.StatClientRepository
	taskCallRepo         dao.TaskCallRepository
	taskCallAIDetailRepo dao.TaskCallAIDetailRepository
}

var (
	clinkServiceInstance *clinkService
	clinkServiceOnce     sync.Once
)

func GetClinkService() ClinkService {
	clinkServiceOnce.Do(func() {
		clinkServiceInstance = &clinkService{}
	})
	return clinkServiceInstance
}

func (s *clinkService) getUserRepo() dao.UserRepository {
	s.userRepoOnce.Do(func() {
		s.userRepo = dao.NewUserRepository(database.GetDB())
	})
	return s.userRepo
}

func (s *clinkService) getRoleRepo() dao.RoleRepository {
	s.roleRepoOnce.Do(func() {
		s.roleRepo = dao.NewRoleRepository(database.GetDB())
	})
	return s.roleRepo
}

func (s *clinkService) getStatClientRepo() dao.StatClientRepository {
	s.statClientRepoOnce.Do(func() {
		s.statClientRepo = dao.NewStatClientRepository(database.GetDB())
	})
	return s.statClientRepo
}

func (s *clinkService) getTaskCallRepo() dao.TaskCallRepository {
	s.taskCallRepoOnce.Do(func() {
		s.taskCallRepo = dao.NewTaskCallRepository(database.GetDB())
	})
	return s.taskCallRepo
}

func (s *clinkService) getTaskCallAIDetailRepo() dao.TaskCallAIDetailRepository {
	s.aiDetailRepoOnce.Do(func() {
		s.taskCallAIDetailRepo = dao.NewTaskCallAIDetailRepository(database.GetDB())
	})
	return s.taskCallAIDetailRepo
}

func (s *clinkService) GetAuthToken(ctx context.Context, req *dto.GetClinkAuthTokenRequest) (*dto.GetClinkAuthTokenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.GetAuthToken(&clinkcc.GetAuthTokenRequest{
		Username: req.Username,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink auth token: %w", err)
	}
	return &dto.GetClinkAuthTokenResponse{
		RequestId: resp.RequestId,
		AuthToken: resp.AuthToken,
	}, nil
}

func (s *clinkService) GetAgentToken(ctx context.Context, req *dto.GetClinkAgentTokenRequest) (*dto.GetClinkAgentTokenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	res, err := s.GetAuthToken(ctx, &dto.GetClinkAuthTokenRequest{
		Username: "admin",
	})
	if err != nil {
		return nil, err
	}

	resp, err := clinkccClient.GetAgentToken(&clinkcc.GetAgentTokenRequest{
		Cno:       req.Cno,
		AuthToken: res.AuthToken,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink agent token: %w", err)
	}
	return &dto.GetClinkAgentTokenResponse{
		RequestId:  resp.RequestId,
		AgentToken: resp.AgentToken,
	}, nil
}

func (s *clinkService) ListQueues(ctx context.Context) (*clinkcc.ListQueuesResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.ListQueues()
	if err != nil {
		return nil, fmt.Errorf("list clink queues: %w", err)
	}
	return resp, nil
}

func (s *clinkService) ListIVRNodes(ctx context.Context, req *dto.ClinkListIVRNodesRequest) (*dto.ClinkListIVRNodesResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("list clink ivr nodes: request is nil")
	}
	ivrName := strings.TrimSpace(req.IVRName)
	if ivrName == "" {
		return nil, fmt.Errorf("list clink ivr nodes: ivrName is empty")
	}

	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.ListIVRNodes(&clinkcc.ListIVRNodesRequest{IVRName: ivrName})
	if err != nil {
		return nil, fmt.Errorf("list clink ivr nodes: %w", err)
	}
	return &dto.ClinkListIVRNodesResponse{
		RequestID: resp.RequestID,
		IVRNodes:  resp.IVRNodes,
	}, nil
}

func (s *clinkService) GetQueueStatus(ctx context.Context, req *dto.ClinkQueueStatusQuery) (*clinkcc.QueueStatusResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.QueueStatus(&clinkcc.QueueStatusRequest{
		Qnos:        req.Qnos,
		StatusScope: req.StatusScope,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink queue status: %w", err)
	}
	if respBytes, marshalErr := json.Marshal(resp); marshalErr == nil {
		logger.Infof(nil, "GetAgentStatus response=%s", string(respBytes))
	}
	return resp, nil
}

func (s *clinkService) GetQueueIdleCount(ctx context.Context, req *dto.ClinkQueueIdleCountQuery) (*dto.ClinkQueueIdleCountResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("get clink queue idle count: request is nil")
	}
	qno := strings.TrimSpace(req.Qno)
	if qno == "" {
		return nil, fmt.Errorf("get clink queue idle count: qno is empty")
	}

	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.QueueStatus(&clinkcc.QueueStatusRequest{Qnos: []string{qno}})
	if err != nil {
		return nil, fmt.Errorf("get clink queue idle count: %w", err)
	}

	idleCount := 0
	for _, item := range resp.QueueStatus {
		if item.Qno != "" && item.Qno != qno {
			continue
		}
		if item.QueueParams != nil && item.QueueParams.IdleCount != nil {
			idleCount = *item.QueueParams.IdleCount
		}
		break
	}

	return &dto.ClinkQueueIdleCountResponse{
		RequestID:    resp.RequestID,
		Qno:          qno,
		IdleCount:    idleCount,
		HasAvailable: idleCount > 0,
	}, nil
}

func (s *clinkService) StatNewQueue(ctx context.Context, req *dto.ClinkStatNewQueueRequest) (*dto.StatNewQueueResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.StatNewQueue(&clinkcc.StatNewQueueRequest{
		Date:            req.Date,
		Qnos:            req.Qnos,
		StatisticMethod: req.StatisticMethod,
	})
	if err != nil {
		return nil, fmt.Errorf("stat clink new queue: %w", err)
	}
	respBytes, err := json.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("stat clink new queue: marshal response: %w", err)
	}
	var mapped dto.StatNewQueueResponse
	if err := json.Unmarshal(respBytes, &mapped); err != nil {
		return nil, fmt.Errorf("stat clink new queue: unmarshal response: %w", err)
	}
	return &mapped, nil
}

func (s *clinkService) StatClient(ctx context.Context, req *dto.ClinkStatClientRequest) (*dto.StatClientResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.StatClient(&clinkcc.StatClientRequest{
		Date:            req.Date,
		DateEnd:         req.DateEnd,
		Cnos:            req.Cnos,
		StatisticMethod: req.StatisticMethod,
	})
	if err != nil {
		return nil, fmt.Errorf("stat clink client: %w", err)
	}

	if len(resp.StatClient) > 0 {
		if _, err := s.getStatClientRepo().BatchSave(ctx, resp.StatClient); err != nil {
			return nil, fmt.Errorf("stat clink client: save stat rows: %w", err)
		}
	}

	return &dto.StatClientResponse{
		RequestID:  resp.RequestID,
		StatClient: resp.StatClient,
	}, nil
}

func (s *clinkService) CreateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.CreateClient(req)
	if err != nil {
		return nil, fmt.Errorf("create clink client: %w", err)
	}
	return resp, nil
}

func (s *clinkService) CreateExten(ctx context.Context, req *clinkcc.CreateExtenRequest) (*clinkcc.CreateExtenResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.CreateExten(req)
	if err != nil {
		return nil, fmt.Errorf("create clink exten: %w", err)
	}
	return resp, nil
}

func (s *clinkService) UpdateClient(ctx context.Context, req *clinkcc.CreateClientRequest) (*clinkcc.CreateClientResponse, error) {
	clinkccClient := clinkcc.GetClient()
	return clinkccClient.UpdateClient(req)
}

func (s *clinkService) TransferToIdleManager(ctx context.Context, currentUserID uint) (*dto.TransferToIdleManagerResponse, error) {
	logger.InfofCtxf(ctx, "TransferToIdleManager service start: current_user_id=%d", currentUserID)
	if currentUserID == 0 {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager invalid current user id")
		return nil, fmt.Errorf("当前用户ID不能为空")
	}

	logger.InfofCtxf(ctx, "TransferToIdleManager query current user start: current_user_id=%d", currentUserID)
	currentUser, err := s.getUserRepo().FindByID(ctx, currentUserID)
	if err != nil {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager query current user failed: current_user_id=%d err=%v", currentUserID, err)
		return nil, fmt.Errorf("查询当前用户失败: %w", err)
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager query current user success: current_user_id=%d department_id=%d source_cno=%s", currentUser.ID, currentUser.DepartmentID, userIDToCno(currentUser.ID))
	if currentUser.DepartmentID == 0 {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager current user has no department: current_user_id=%d", currentUser.ID)
		return nil, fmt.Errorf("当前用户无部门")
	}

	const managerRoleCode = "yxgl"
	logger.InfofCtxf(ctx, "TransferToIdleManager query manager candidates start: department_id=%d role_code=%s", currentUser.DepartmentID, managerRoleCode)
	candidates, err := s.getRoleRepo().FindUsersByRoleCodeAndDepartmentID(ctx, managerRoleCode, currentUser.DepartmentID)
	if err != nil {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager query manager candidates failed: department_id=%d role_code=%s err=%v", currentUser.DepartmentID, managerRoleCode, err)
		return nil, fmt.Errorf("查询当前部门一线管理用户失败: %w", err)
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager query manager candidates success: department_id=%d role_code=%s candidate_count=%d", currentUser.DepartmentID, managerRoleCode, len(candidates))
	if len(candidates) == 0 {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager no manager candidates: department_id=%d role_code=%s", currentUser.DepartmentID, managerRoleCode)
		return nil, fmt.Errorf("当前部门无一线管理用户")
	}

	logger.InfofCtxf(ctx, "TransferToIdleManager sort manager candidates start: candidate_count=%d", len(candidates))
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].ID < candidates[j].ID
	})
	logger.InfofCtxf(ctx, "TransferToIdleManager sort manager candidates success: first_candidate_user_id=%d last_candidate_user_id=%d", candidates[0].ID, candidates[len(candidates)-1].ID)

	cnos := make([]string, 0, len(candidates))
	for _, user := range candidates {
		cnos = append(cnos, userIDToCno(user.ID))
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager build candidate cnos success: candidate_count=%d cno_count=%d", len(candidates), len(cnos))

	logger.InfofCtxf(ctx, "TransferToIdleManager get clink client start")
	clinkccClient := clinkcc.GetClient()
	if clinkccClient == nil {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager clink client not initialized")
		return nil, fmt.Errorf("clink client not initialized")
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager get clink client success")

	logger.InfofCtxf(ctx, "TransferToIdleManager query idle status start: cno_count=%d agent_status=IDLE", len(cnos))
	requestID, _, idleItems, err := s.fetchAgentStatusPageWindow(&dto.ClinkAgentStatusQuery{
		Cnos:        cnos,
		AgentStatus: []string{"IDLE"},
	}, 0, len(cnos), 100, 10000)
	if err != nil {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager query idle status failed: cno_count=%d err=%v", len(cnos), err)
		return nil, fmt.Errorf("查询一线管理坐席状态失败: %w", err)
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager query idle status success: request_id=%s idle_count=%d candidate_count=%d", requestID, len(idleItems), len(candidates))

	sourceCno := userIDToCno(currentUser.ID)
	logger.InfofCtxf(ctx, "TransferToIdleManager select idle manager start: source_cno=%s candidate_count=%d idle_count=%d", sourceCno, len(candidates), len(idleItems))
	manager, targetCno, ok := selectFirstIdleManager(candidates, idleItems, sourceCno)
	if !ok {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager no idle manager selected: source_cno=%s candidate_count=%d idle_count=%d", sourceCno, len(candidates), len(idleItems))
		return nil, fmt.Errorf("当前部门无空闲一线管理")
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager select idle manager success: source_cno=%s target_cno=%s manager_user_id=%d", sourceCno, targetCno, manager.ID)

	logger.InfofCtxf(ctx, "TransferToIdleManager call clink transfer start: source_cno=%s target_cno=%s transfer_type=1", sourceCno, targetCno)
	transferResp, err := clinkccClient.Transfer(&clinkcc.TransferRequest{
		Cno:            sourceCno,
		TransferType:   1,
		TransferNumber: targetCno,
	})
	if err != nil {
		logger.ErrorfCtxf(ctx, "TransferToIdleManager call clink transfer failed: source_cno=%s target_cno=%s err=%v", sourceCno, targetCno, err)
		return nil, fmt.Errorf("Clink 转接失败: %w", err)
	}
	if transferResp != nil && transferResp.RequestID != "" {
		requestID = transferResp.RequestID
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager call clink transfer success: source_cno=%s target_cno=%s request_id=%s", sourceCno, targetCno, requestID)

	resp := &dto.TransferToIdleManagerResponse{
		RequestID: requestID,
		SourceCno: sourceCno,
		TargetCno: targetCno,
		Manager:   toAgentStatusUser(manager),
	}
	logger.InfofCtxf(ctx, "TransferToIdleManager service success: current_user_id=%d source_cno=%s target_cno=%s manager_user_id=%d request_id=%s", currentUserID, resp.SourceCno, resp.TargetCno, manager.ID, resp.RequestID)
	return resp, nil
}

func userIDToCno(userID uint) string {
	return fmt.Sprintf("%04d", userID)
}

func selectFirstIdleManager(candidates []model.User, idleItems []clinkcc.AgentStatusItem, sourceCno string) (*model.User, string, bool) {
	idleByCno := make(map[string]struct{}, len(idleItems))
	for _, item := range idleItems {
		cno := strings.TrimSpace(item.Cno)
		if cno == "" {
			continue
		}
		if strings.TrimSpace(item.AgentStatus) != "空闲" {
			continue
		}
		idleByCno[cno] = struct{}{}
	}

	ordered := append([]model.User(nil), candidates...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].ID < ordered[j].ID
	})
	sourceCno = strings.TrimSpace(sourceCno)
	for i := range ordered {
		cno := userIDToCno(ordered[i].ID)
		if cno == sourceCno {
			continue
		}
		if _, ok := idleByCno[cno]; ok {
			return &ordered[i], cno, true
		}
	}
	return nil, "", false
}

func (s *clinkService) GetAgentStatus(ctx context.Context, req *dto.ClinkAgentStatusQuery) (*dto.AgentStatusResponse, error) {
	if req == nil {
		req = &dto.ClinkAgentStatusQuery{}
	}
	const (
		defaultPageNum   = 1
		defaultPageSize  = 10
		thirdPartyLimit  = 100
		thirdPartyOffset = 10000
	)

	pageNum := defaultPageNum
	if req.PageNum != nil && *req.PageNum > 0 {
		pageNum = *req.PageNum
	}
	pageSize := defaultPageSize
	if req.PageSize != nil && *req.PageSize > 0 {
		pageSize = *req.PageSize
	}

	if req.CurrentUserID == 0 {
		return nil, fmt.Errorf("get clink agent status: current user id is required")
	}

	userService := GetUserService()
	currentUser, err := userService.FindByID(ctx, req.CurrentUserID)
	if err != nil {
		return nil, fmt.Errorf("get clink agent status user: %w", err)
	}
	if currentUser.DepartmentID == 0 {
		return &dto.AgentStatusResponse{
			AgentStatus: []dto.AgentStatusItem{},
			PageNumber:  pageNum,
			PageSize:    pageSize,
			TotalCount:  0,
		}, nil
	}
	hasDepartmentsFilter := len(req.Departments) > 0
	deptIDs := []uint{currentUser.DepartmentID}
	if hasDepartmentsFilter {
		deptIDs = make([]uint, 0, len(req.Departments))
		for _, id := range req.Departments {
			if id > 0 {
				deptIDs = append(deptIDs, uint(id))
			}
		}
		if len(deptIDs) == 0 {
			return &dto.AgentStatusResponse{
				AgentStatus: []dto.AgentStatusItem{},
				PageNumber:  pageNum,
				PageSize:    pageSize,
				TotalCount:  0,
			}, nil
		}
	}
	useDeptCount := hasDepartmentsFilter || currentUser.DepartmentID != 1
	deptTotalCount := int64(0)
	if useDeptCount {
		deptTotalCount, err = userService.GetUserCountByDepartments(ctx, deptIDs)
		if err != nil {
			return nil, fmt.Errorf("count agent status users by department: %w", err)
		}
	}

	if hasDepartmentsFilter {
		if len(req.Cnos) == 0 {
			userIDs, err := userService.GetUserIDsByDepartmentsAll(ctx, deptIDs)
			if err != nil {
				return nil, fmt.Errorf("list users for agent status by department: %w", err)
			}
			if len(userIDs) == 0 {
				return &dto.AgentStatusResponse{
					AgentStatus: []dto.AgentStatusItem{},
					PageNumber:  pageNum,
					PageSize:    pageSize,
					TotalCount:  int(deptTotalCount),
				}, nil
			}
			cnos := make([]string, 0, len(userIDs))
			for _, id := range userIDs {
				cnos = append(cnos, fmt.Sprintf("%04d", id))
			}
			req.Cnos = cnos
		}
		req.Qnos = nil
	} else if currentUser.DepartmentID == 1 && len(req.Cnos) == 0 {
		queuesResp, err := s.ListQueues(ctx)
		if err != nil {
			return nil, fmt.Errorf("list queues for agent status: %w", err)
		}
		qnos := make([]string, 0, len(queuesResp.Queues))
		for _, queue := range queuesResp.Queues {
			if queue.QNo != "" {
				qnos = append(qnos, queue.QNo)
			}
		}
		if len(qnos) == 0 {
			return &dto.AgentStatusResponse{
				AgentStatus: []dto.AgentStatusItem{},
				PageNumber:  pageNum,
				PageSize:    pageSize,
				TotalCount:  0,
			}, nil
		}
		req.Qnos = qnos
		req.Cnos = nil
	} else {
		if len(req.Cnos) == 0 {
			userIDs, err := userService.GetUserIDsByDepartmentsAll(ctx, deptIDs)
			if err != nil {
				return nil, fmt.Errorf("list users for agent status by department: %w", err)
			}
			if len(userIDs) == 0 {
				return &dto.AgentStatusResponse{
					AgentStatus: []dto.AgentStatusItem{},
					PageNumber:  pageNum,
					PageSize:    pageSize,
					TotalCount:  int(deptTotalCount),
				}, nil
			}
			cnos := make([]string, 0, len(userIDs))
			for _, id := range userIDs {
				cnos = append(cnos, fmt.Sprintf("%04d", id))
			}
			req.Cnos = cnos
		}
		req.Qnos = nil
	}

	start := (pageNum - 1) * pageSize
	if start < 0 {
		start = 0
	}
	end := start + pageSize
	if pageSize < 0 {
		end = start
	}
	fetchStart := (start / thirdPartyLimit) * thirdPartyLimit
	if fetchStart > thirdPartyOffset {
		totalCount := 0
		if useDeptCount {
			totalCount = int(deptTotalCount)
		}
		return &dto.AgentStatusResponse{
			AgentStatus: []dto.AgentStatusItem{},
			PageNumber:  pageNum,
			PageSize:    pageSize,
			TotalCount:  totalCount,
		}, nil
	}

	candidateCnos := append([]string(nil), req.Cnos...)
	var (
		allItems    []clinkcc.AgentStatusItem
		remoteTotal int
		requestID   string
		users       []model.User
		fetchErr    error
		userErr     error
	)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		requestID, remoteTotal, allItems, fetchErr = s.fetchAgentStatusPageWindow(req, fetchStart, end-fetchStart, thirdPartyLimit, thirdPartyOffset)
	}()

	if len(candidateCnos) > 0 {
		wg.Add(1)
		go func(cnos []string) {
			defer wg.Done()
			users, userErr = s.getUserRepo().FindByCnos(ctx, cnos)
		}(candidateCnos)
	}
	wg.Wait()

	if fetchErr != nil {
		return nil, fetchErr
	}
	if userErr != nil {
		return nil, fmt.Errorf("query users by cnos: %w", userErr)
	}

	startIndex := start - fetchStart
	if startIndex < 0 {
		startIndex = 0
	}
	if startIndex > len(allItems) {
		startIndex = len(allItems)
	}
	endIndex := startIndex + pageSize
	if endIndex > len(allItems) {
		endIndex = len(allItems)
	}
	pageItems := allItems[startIndex:endIndex]

	if len(candidateCnos) == 0 {
		pageCnos := make([]string, 0, len(pageItems))
		for _, item := range pageItems {
			if item.Cno != "" {
				pageCnos = append(pageCnos, item.Cno)
			}
		}
		if len(pageCnos) > 0 {
			users, err = s.getUserRepo().FindByCnos(ctx, pageCnos)
			if err != nil {
				return nil, fmt.Errorf("query users by page cnos: %w", err)
			}
		}
	}

	userByCno := make(map[string]*dto.AgentStatusUser, len(users))
	for i := range users {
		cno := fmt.Sprintf("%04d", users[i].ID)
		userByCno[cno] = toAgentStatusUser(&users[i])
	}

	aiQualityInspectionCountByCno, err := s.getInCallAIQualityInspectionCountByCno(ctx, pageItems)
	if err != nil {
		return nil, err
	}

	enrichedItems := make([]dto.AgentStatusItem, 0, len(pageItems))
	for _, item := range pageItems {
		item.StateDurationDesc = formatStateDurationDesc(item.AgentStatus, int64(item.StateDuration))
		item.LoginDurationDesc = formatDurationHHMMSS(int64(item.LoginDuration))
		enrichedItems = append(enrichedItems, dto.AgentStatusItem{
			AgentStatusItem:                item,
			User:                           userByCno[item.Cno],
			InCallAIQualityInspectionCount: aiQualityInspectionCountByCno[item.Cno],
		})
	}

	totalCount := remoteTotal

	return &dto.AgentStatusResponse{
		RequestID:   requestID,
		AgentStatus: enrichedItems,
		PageNumber:  pageNum,
		PageSize:    pageSize,
		TotalCount:  totalCount,
	}, nil
}

func (s *clinkService) getInCallAIQualityInspectionCountByCno(ctx context.Context, items []clinkcc.AgentStatusItem) (map[string]int64, error) {
	countByCno := make(map[string]int64, len(items))
	if len(items) == 0 {
		return countByCno, nil
	}

	repo := s.getTaskCallRepo()
	for _, item := range items {
		if item.Cno == "" {
			continue
		}
		if _, exists := countByCno[item.Cno]; exists {
			continue
		}
		if item.AgentStatus != "通话" {
			countByCno[item.Cno] = 0
			continue
		}

		mainID, found, err := repo.FindLatestMainIDBySeatCode(ctx, item.Cno)
		if err != nil {
			return nil, fmt.Errorf("query latest main_id by cno %s: %w", item.Cno, err)
		}
		if !found {
			countByCno[item.Cno] = 0
			continue
		}

		count, err := repo.CountLLMAnalysisResultsByMainID(ctx, mainID)
		if err != nil {
			return nil, fmt.Errorf("count llm analysis results by main_id %s: %w", mainID, err)
		}
		countByCno[item.Cno] = count
	}
	return countByCno, nil
}

func formatStateDurationDesc(agentStatus string, stateDurationSeconds int64) string {
	return fmt.Sprintf("%s %s", agentStatus, formatDurationHHMMSS(stateDurationSeconds))
}

func formatDurationHHMMSS(durationSeconds int64) string {
	if durationSeconds < 0 {
		durationSeconds = 0
	}
	hours := durationSeconds / 3600
	minutes := (durationSeconds % 3600) / 60
	seconds := durationSeconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

func toAgentStatusUser(user *model.User) *dto.AgentStatusUser {
	if user == nil {
		return nil
	}
	return &dto.AgentStatusUser{
		ID:            user.ID,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
		Username:      user.Username,
		Nickname:      user.Nickname,
		Email:         user.Email,
		Phone:         user.Phone,
		DepartmentID:  user.DepartmentID,
		Status:        user.Status,
		Qnos:          user.Qnos,
		SyncToMilkTea: user.SyncToMilkTea,
	}
}

func (s *clinkService) fetchAgentStatusPageWindow(req *dto.ClinkAgentStatusQuery, fetchStart, needed, thirdPartyLimit, thirdPartyOffset int) (string, int, []clinkcc.AgentStatusItem, error) {
	clinkccClient := clinkcc.GetClient()
	allItems := make([]clinkcc.AgentStatusItem, 0, needed)
	requestID := ""
	remoteTotal := 0
	offset := fetchStart

	for len(allItems) < needed && offset <= thirdPartyOffset {
		limit := thirdPartyLimit
		resp, err := clinkccClient.AgentStatus(&clinkcc.AgentStatusRequest{
			Qnos:               req.Qnos,
			Cnos:               req.Cnos,
			AgentStatus:        req.AgentStatus,
			AgentStatusDetails: req.AgentStatusDetails,
			PauseTypes:         req.PauseTypes,
			Offset:             &offset,
			Limit:              &limit,
		})
		//logger.InfoJSON(nil, "fetchAgentStatusPageWindow request", resp)
		if err != nil {
			return "", 0, nil, fmt.Errorf("get clink agent status: %w", err)
		}
		if requestID == "" {
			requestID = resp.RequestID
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

	return requestID, remoteTotal, allItems, nil
}

// GetAgentStatusDetail 查询座席电话条状态详情
func (s *clinkService) GetAgentStatusDetail(ctx context.Context, cno string) (*dto.AgentStatusDetail, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.AgentStatusDetail(cno)
	if err != nil {
		return nil, fmt.Errorf("get agent status detail from clink: %w", err)
	}
	detail := resp.AgentStatusDetail

	// 将天润返回的信息转换为内部 DTO 格式
	result := &dto.AgentStatusDetail{
		EnterpriseID:  detail.EnterpriseID,
		Cno:           detail.Cno,
		Name:          detail.Name,
		LoginType:     detail.LoginType,
		BindType:      detail.BindType,
		BindTel:       detail.BindTel,
		Status:        detail.Status,
		StatusDetails: detail.StatusDetails,
	}

	return result, nil
}

func (s *clinkService) ListCdrOb(ctx context.Context, req *dto.ClinkListCdrObRequest) (*dto.ClinkListCdrObResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("list cdr ob: request is nil")
	}
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.ListCdrOb(&clinkcc.ListCdrObRequest{
		StartTime:    &req.StartTime,
		StartTimeEnd: &req.StartTimeEnd,
		Cnos:         req.Cnos,
	})
	if err != nil {
		return nil, fmt.Errorf("list clink cdr ob: %w", err)
	}
	return &dto.ClinkListCdrObResponse{
		RequestID:  resp.RequestID,
		PageNumber: resp.PageNumber,
		PageSize:   resp.PageSize,
		TotalCount: resp.TotalCount,
		ScrollID:   resp.ScrollID,
		CdrOb:      resp.CdrOb,
	}, nil
}

func (s *clinkService) DetailCdrIntelligentAgent(ctx context.Context, mainUniqueID string) (*clinkcc.DetailCdrIntelligentAgentResponse, error) {
	mainUniqueID = strings.TrimSpace(mainUniqueID)
	if mainUniqueID == "" {
		return nil, fmt.Errorf("detail cdr intelligent agent: mainUniqueId is empty")
	}

	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.DetailCdrIntelligentAgent(&clinkcc.DetailCdrIntelligentAgentRequest{MainUniqueID: mainUniqueID})
	if err != nil {
		return nil, fmt.Errorf("detail cdr intelligent agent from clink: %w", err)
	}

	if err := s.saveTaskCallAIDetails(ctx, mainUniqueID, resp); err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *clinkService) saveTaskCallAIDetails(ctx context.Context, mainUniqueID string, resp *clinkcc.DetailCdrIntelligentAgentResponse) error {
	if resp == nil || len(resp.CdrIntelligentAgentDetail) == 0 {
		return nil
	}

	rows := make([]model.TaskCallAIDetail, 0, len(resp.CdrIntelligentAgentDetail))
	for _, item := range resp.CdrIntelligentAgentDetail {
		mainID := strings.TrimSpace(item.MainUniqueID)
		if mainID == "" {
			mainID = mainUniqueID
		}

		row := model.TaskCallAIDetail{
			MainID:             mainID,
			RequestID:          strings.TrimSpace(resp.RequestID),
			CdrStartTime:       item.CdrStartTime,
			BridgeTime:         item.BridgeTime,
			EndTime:            item.EndTime,
			BridgeDuration:     item.BridgeDuration,
			BotName:            strings.TrimSpace(item.BotName),
			CustomerNumber:     strings.TrimSpace(item.CustomerNumber),
			CustomerNumberEnc:  strings.TrimSpace(item.CustomerNumberEnc),
			Status:             item.Status,
			StatusResult:       item.StatusResult,
			RoundCount:         item.Round,
			InterruptCount:     item.InterruptCount,
			Transfer:           item.Transfer,
			CallIntention:      strings.TrimSpace(item.CallIntention),
			FrequentIntention:  strings.TrimSpace(item.FrequentIntention),
			IntentionTag:       strings.TrimSpace(item.IntentionTag),
			Solve:              item.Solve,
			FirstIBStatus:      item.FirstIbStatus,
			FirstIBSolveStatus: item.FirstIbSolveStatus,
			TransferReason:     strings.TrimSpace(item.TransferReason),
			Info:               strings.TrimSpace(item.Info),
			VagentRecordFile:   strings.TrimSpace(item.VagentRecordFile),
			TaskID:             item.TaskID,
			TransferBridge:     item.TransferBridge,
			GreetingEnd:        item.GreetingEnd,
			EndFlow:            strings.TrimSpace(item.EndFlow),
			OnHookSource:       strings.TrimSpace(item.OnHookSource),
			ABTaskGroupName:    strings.TrimSpace(item.ABTaskGroupName),
			ReviewStatus:       item.ReviewStatus,
		}

		if userFieldBytes, err := json.Marshal(item.UserField); err == nil && string(userFieldBytes) != "null" {
			val := string(userFieldBytes)
			row.UserField = &val
		}
		if rasrBytes, err := json.Marshal(item.Rasr); err == nil && string(rasrBytes) != "null" {
			val := string(rasrBytes)
			row.Rasr = &val
		}
		if tagsBytes, err := json.Marshal(item.BusinessTagNames); err == nil && string(tagsBytes) != "null" {
			val := string(tagsBytes)
			row.BusinessTagNames = &val
		}

		rows = append(rows, row)
	}

	if err := s.getTaskCallAIDetailRepo().BatchCreate(ctx, rows); err != nil {
		return fmt.Errorf("save task call ai detail failed: main_id=%s err=%w", mainUniqueID, err)
	}

	return nil
}
