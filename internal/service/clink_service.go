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
	"time"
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
	// 座席状态统计
	StatClientStatus(ctx context.Context, req *dto.ClinkStatClientStatusRequest) (*dto.StatClientStatusResponse, error)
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
	// 查询人力状态
	GetAgentStatusDetailV2(ctx context.Context, departmentIDs []uint, qnos []string) (*dto.AgentStatusDetailSummaryResponse, error)
	// 查询外呼记录列表
	ListCdrOb(ctx context.Context, req *dto.ClinkListCdrObRequest) (*dto.ClinkListCdrObResponse, error)
	// 查询呼入记录列表（按坐席）
	ListCdrIbAgent(ctx context.Context, req *dto.ClinkListCdrIbAgentRequest) (*clinkcc.ListCdrIbAgentResponse, error)
	// 查询机器人话单详情
	DetailCdrIntelligentAgent(ctx context.Context, mainUniqueID string) (*clinkcc.DetailCdrIntelligentAgentResponse, error)
}

type clinkService struct {
	userRepoOnce         sync.Once
	userReadRepoOnce     sync.Once
	departmentRepoOnce   sync.Once
	roleRepoOnce         sync.Once
	statClientRepoOnce   sync.Once
	taskCallRepoOnce     sync.Once
	taskCallReadRepoOnce sync.Once
	aiDetailRepoOnce     sync.Once
	cdrIbAgentRepoOnce   sync.Once
	userRepo             dao.UserRepository
	userReadRepo         dao.UserRepository
	departmentRepo       dao.DepartmentRepository
	roleRepo             dao.RoleRepository
	statClientRepo       dao.StatClientRepository
	taskCallRepo         dao.TaskCallRepository
	taskCallReadRepo     dao.TaskCallRepository
	taskCallAIDetailRepo dao.TaskCallAIDetailRepository
	cdrIbAgentRepo       dao.ClinkCdrIbAgentDetailRepository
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

func (s *clinkService) getUserReadRepo() dao.UserRepository {
	s.userReadRepoOnce.Do(func() {
		s.userReadRepo = dao.NewUserRepository(database.GetReadDB())
	})
	return s.userReadRepo
}

func (s *clinkService) getRoleRepo() dao.RoleRepository {
	s.roleRepoOnce.Do(func() {
		s.roleRepo = dao.NewRoleRepository(database.GetDB())
	})
	return s.roleRepo
}

func (s *clinkService) getDepartmentRepo() dao.DepartmentRepository {
	s.departmentRepoOnce.Do(func() {
		s.departmentRepo = dao.NewDepartmentRepository(database.GetReadDB())
	})
	return s.departmentRepo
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

func (s *clinkService) getTaskCallReadRepo() dao.TaskCallRepository {
	s.taskCallReadRepoOnce.Do(func() {
		s.taskCallReadRepo = dao.NewTaskCallRepository(database.GetReadDB())
	})
	return s.taskCallReadRepo
}

func (s *clinkService) getTaskCallAIDetailRepo() dao.TaskCallAIDetailRepository {
	s.aiDetailRepoOnce.Do(func() {
		s.taskCallAIDetailRepo = dao.NewTaskCallAIDetailRepository(database.GetDB())
	})
	return s.taskCallAIDetailRepo
}

func (s *clinkService) getCdrIbAgentRepo() dao.ClinkCdrIbAgentDetailRepository {
	s.cdrIbAgentRepoOnce.Do(func() {
		s.cdrIbAgentRepo = dao.NewClinkCdrIbAgentDetailRepository(database.GetDB())
	})
	return s.cdrIbAgentRepo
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

func (s *clinkService) StatClientStatus(ctx context.Context, req *dto.ClinkStatClientStatusRequest) (*dto.StatClientStatusResponse, error) {
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.StatClientStatus(&clinkcc.StatClientStatusRequest{
		Date:      req.Date,
		Fields:    req.Fields,
		StartHour: req.StartHour,
		EndHour:   req.EndHour,
	})
	if err != nil {
		return nil, fmt.Errorf("stat clink client status: %w", err)
	}

	return &dto.StatClientStatusResponse{
		RequestID:        resp.RequestID,
		StatClientStatus: resp.StatClientStatus,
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
		if !isIdleAgentStatus(strings.TrimSpace(item.AgentStatus)) {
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

func isIdleAgentStatus(status string) bool {
	return status == "空闲" || strings.EqualFold(status, "IDLE")
}

func (s *clinkService) GetAgentStatus(ctx context.Context, req *dto.ClinkAgentStatusQuery) (*dto.AgentStatusResponse, error) {
	logger.InfofCtxf(ctx, "GetAgentStatus start")
	if req == nil {
		logger.InfofCtxf(ctx, "GetAgentStatus request is nil, use default query")
		req = &dto.ClinkAgentStatusQuery{}
	}
	const (
		defaultPageNum         = 1
		defaultPageSize        = 10
		thirdPartyLimit        = 100
		thirdPartyOffset       = 10000
		thirdPartyCnoBatchSize = 300
	)

	pageNum := defaultPageNum
	if req.PageNum != nil && *req.PageNum > 0 {
		pageNum = *req.PageNum
	}
	pageSize := defaultPageSize
	if req.PageSize != nil && *req.PageSize > 0 {
		pageSize = *req.PageSize
	}
	logger.InfofCtxf(ctx,
		"GetAgentStatus normalized paging: current_user_id=%d page_num=%d page_size=%d departments=%d cnos=%d qnos=%d agent_status=%d status_details=%d pause_types=%d",
		req.CurrentUserID,
		pageNum,
		pageSize,
		len(req.Departments),
		len(req.Cnos),
		len(req.Qnos),
		len(req.AgentStatus),
		len(req.AgentStatusDetails),
		len(req.PauseTypes),
	)

	if req.CurrentUserID == 0 {
		logger.ErrorfCtxf(ctx, "GetAgentStatus invalid current user id")
		return nil, fmt.Errorf("get clink agent status: current user id is required")
	}

	userService := GetUserService()
	currentUser, err := userService.FindByID(ctx, req.CurrentUserID)
	if err != nil {
		logger.ErrorfCtxf(ctx, "GetAgentStatus query current user failed: user_id=%d err=%v", req.CurrentUserID, err)
		return nil, fmt.Errorf("get clink agent status user: %w", err)
	}
	logger.InfofCtxf(ctx, "GetAgentStatus query current user success: user_id=%d department_id=%d", currentUser.ID, currentUser.DepartmentID)
	hasExplicitTargets := len(req.Cnos) > 0 || len(req.Qnos) > 0
	if currentUser.DepartmentID == 0 && !hasExplicitTargets {
		logger.InfofCtxf(ctx, "GetAgentStatus user has no department, return empty result: user_id=%d", currentUser.ID)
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
			logger.InfofCtxf(ctx, "GetAgentStatus departments filter is empty after cleanup, return empty result")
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
			logger.ErrorfCtxf(ctx, "GetAgentStatus count users by departments failed: department_count=%d err=%v", len(deptIDs), err)
			return nil, fmt.Errorf("count agent status users by department: %w", err)
		}
		logger.InfofCtxf(ctx, "GetAgentStatus count users by departments success: department_count=%d user_count=%d", len(deptIDs), deptTotalCount)
	}

	if hasDepartmentsFilter {
		logger.InfofCtxf(ctx, "GetAgentStatus use departments filter mode: department_count=%d", len(deptIDs))
		if len(req.Cnos) == 0 {
			userIDs, err := userService.GetUserIDsByDepartmentsAll(ctx, deptIDs)
			if err != nil {
				logger.ErrorfCtxf(ctx, "GetAgentStatus list users by departments failed: department_count=%d err=%v", len(deptIDs), err)
				return nil, fmt.Errorf("list users for agent status by department: %w", err)
			}
			if len(userIDs) == 0 {
				logger.InfofCtxf(ctx, "GetAgentStatus no users in departments, return empty result: department_count=%d", len(deptIDs))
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
			logger.InfofCtxf(ctx, "GetAgentStatus built cnos from departments: cno_count=%d", len(req.Cnos))
		}
		req.Qnos = nil
	} else if currentUser.DepartmentID == 1 && len(req.Cnos) == 0 {
		logger.InfofCtxf(ctx, "GetAgentStatus use admin queue mode")
		queuesResp, err := s.ListQueues(ctx)
		if err != nil {
			logger.ErrorfCtxf(ctx, "GetAgentStatus list queues failed: err=%v", err)
			return nil, fmt.Errorf("list queues for agent status: %w", err)
		}
		qnos := make([]string, 0, len(queuesResp.Queues))
		for _, queue := range queuesResp.Queues {
			if queue.QNo != "" {
				qnos = append(qnos, queue.QNo)
			}
		}
		if len(qnos) == 0 {
			logger.InfofCtxf(ctx, "GetAgentStatus no queues found, return empty result")
			return &dto.AgentStatusResponse{
				AgentStatus: []dto.AgentStatusItem{},
				PageNumber:  pageNum,
				PageSize:    pageSize,
				TotalCount:  0,
			}, nil
		}
		req.Qnos = qnos
		req.Cnos = nil
		logger.InfofCtxf(ctx, "GetAgentStatus built qnos from all queues: qno_count=%d", len(req.Qnos))
	} else {
		logger.InfofCtxf(ctx, "GetAgentStatus use department scoped mode: department_count=%d", len(deptIDs))
		if len(req.Cnos) == 0 {
			userIDs, err := userService.GetUserIDsByDepartmentsAll(ctx, deptIDs)
			if err != nil {
				logger.ErrorfCtxf(ctx, "GetAgentStatus list users by department failed: department_count=%d err=%v", len(deptIDs), err)
				return nil, fmt.Errorf("list users for agent status by department: %w", err)
			}
			if len(userIDs) == 0 {
				logger.InfofCtxf(ctx, "GetAgentStatus no users for department scope, return empty result: department_count=%d", len(deptIDs))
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
			logger.InfofCtxf(ctx, "GetAgentStatus built cnos for department scope: cno_count=%d", len(req.Cnos))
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
	logger.InfofCtxf(ctx, "GetAgentStatus fetch start out of third-party window: fetch_start=%d third_party_offset=%d", fetchStart, thirdPartyOffset)

	if fetchStart > thirdPartyOffset {
		logger.InfofCtxf(ctx, "GetAgentStatus fetch start out of third-party window: fetch_start=%d third_party_offset=%d", fetchStart, thirdPartyOffset)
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
	logger.InfofCtxf(ctx, "GetAgentStatus prepare fetch window: start=%d end=%d fetch_start=%d need=%d candidate_cnos=%d", start, end, fetchStart, end-fetchStart, len(candidateCnos))
	var (
		allItems    []clinkcc.AgentStatusItem
		pageItems   []clinkcc.AgentStatusItem
		remoteTotal int
		requestID   string
		users       []model.User
		fetchErr    error
		userErr     error
	)
	useCnoBatchQuery := len(req.Cnos) > thirdPartyCnoBatchSize

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if useCnoBatchQuery {
			requestID, remoteTotal, pageItems, fetchErr = s.fetchAgentStatusByCnoBatches(req, start, pageSize, thirdPartyLimit, thirdPartyOffset, thirdPartyCnoBatchSize)
			return
		}
		requestID, remoteTotal, allItems, fetchErr = s.fetchAgentStatusPageWindow(req, fetchStart, end-fetchStart, thirdPartyLimit, thirdPartyOffset)
	}()

	if len(candidateCnos) > 0 {
		wg.Add(1)
		go func(cnos []string) {
			defer wg.Done()
			users, userErr = s.getUserReadRepo().FindByCnos(ctx, cnos)
		}(candidateCnos)
	}
	wg.Wait()

	if fetchErr != nil {
		logger.ErrorfCtxf(ctx, "GetAgentStatus fetch third-party agent status failed: err=%v", fetchErr)
		return nil, fetchErr
	}
	if userErr != nil {
		logger.ErrorfCtxf(ctx, "GetAgentStatus preload users by cnos failed: cno_count=%d err=%v", len(candidateCnos), userErr)
		return nil, fmt.Errorf("query users by cnos: %w", userErr)
	}

	if !useCnoBatchQuery {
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
		pageItems = allItems[startIndex:endIndex]
	}

	if len(candidateCnos) == 0 {
		pageCnos := make([]string, 0, len(pageItems))
		for _, item := range pageItems {
			if item.Cno != "" {
				pageCnos = append(pageCnos, item.Cno)
			}
		}
		if len(pageCnos) > 0 {
			users, err = s.getUserReadRepo().FindByCnos(ctx, pageCnos)
			if err != nil {
				logger.ErrorfCtxf(ctx, "GetAgentStatus query users by page cnos failed: cno_count=%d err=%v", len(pageCnos), err)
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
		logger.ErrorfCtxf(ctx, "GetAgentStatus query in-call ai quality inspection count failed: page_item_count=%d err=%v", len(pageItems), err)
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
	logger.InfofCtxf(ctx, "GetAgentStatus success: request_id=%s remote_total=%d page_item_count=%d page_num=%d page_size=%d", requestID, remoteTotal, len(enrichedItems), pageNum, pageSize)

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

	repo := s.getTaskCallReadRepo()
	mainIDByCno := make(map[string]string, len(items))
	mainIDs := make([]string, 0, len(items))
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
		mainIDByCno[item.Cno] = mainID
		mainIDs = append(mainIDs, mainID)
	}

	countByMainID, err := repo.CountLLMAnalysisResultsByMainIDs(ctx, mainIDs)
	if err != nil {
		return nil, fmt.Errorf("count llm analysis results by main_ids: %w", err)
	}

	for cno, mainID := range mainIDByCno {
		countByCno[cno] = countByMainID[mainID]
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
	logger.Infof(nil, "fetchAgentStatusPageWindow start: fetch_start=%d needed=%d limit=%d max_offset=%d cnos=%d qnos=%d", fetchStart, needed, thirdPartyLimit, thirdPartyOffset, len(req.Cnos), len(req.Qnos))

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
			logger.Errorf(nil, "fetchAgentStatusPageWindow request failed: offset=%d limit=%d err=%v", offset, limit, err)
			return "", 0, nil, fmt.Errorf("get clink agent status: %w", err)
		}
		logger.Infof(nil, "fetchAgentStatusPageWindow request success: request_id=%s offset=%d limit=%d returned=%d total=%d", resp.RequestID, offset, limit, len(resp.AgentStatus), resp.TotalCount)
		if requestID == "" {
			requestID = resp.RequestID
			remoteTotal = resp.TotalCount
		}
		allItems = append(allItems, resp.AgentStatus...)
		if len(resp.AgentStatus) < limit {
			logger.Infof(nil, "fetchAgentStatusPageWindow stop by short page: returned=%d limit=%d", len(resp.AgentStatus), limit)
			break
		}
		offset += limit
		if remoteTotal > 0 && offset >= remoteTotal {
			logger.Infof(nil, "fetchAgentStatusPageWindow stop by total count: next_offset=%d remote_total=%d", offset, remoteTotal)
			break
		}
	}
	logger.Infof(nil, "fetchAgentStatusPageWindow done: request_id=%s remote_total=%d collected=%d", requestID, remoteTotal, len(allItems))

	return requestID, remoteTotal, allItems, nil
}

func (s *clinkService) fetchAgentStatusByCnoBatches(req *dto.ClinkAgentStatusQuery, start, pageSize, thirdPartyLimit, thirdPartyOffset, batchSize int) (string, int, []clinkcc.AgentStatusItem, error) {
	if len(req.Cnos) == 0 {
		requestID, remoteTotal, allItems, err := s.fetchAgentStatusPageWindow(req, 0, start+pageSize, thirdPartyLimit, thirdPartyOffset)
		if err != nil {
			return "", 0, nil, err
		}
		if start >= len(allItems) {
			return requestID, remoteTotal, []clinkcc.AgentStatusItem{}, nil
		}
		end := start + pageSize
		if end > len(allItems) {
			end = len(allItems)
		}
		return requestID, remoteTotal, allItems[start:end], nil
	}

	totalCount := 0
	requestID := ""
	pageItems := make([]clinkcc.AgentStatusItem, 0, pageSize)
	globalStart := start
	globalEnd := start + pageSize
	if globalEnd < globalStart {
		globalEnd = globalStart
	}
	currentBase := 0

	for i := 0; i < len(req.Cnos); i += batchSize {
		j := i + batchSize
		if j > len(req.Cnos) {
			j = len(req.Cnos)
		}

		batchReq := *req
		batchReq.Cnos = req.Cnos[i:j]
		batchRequestID, batchTotal, batchItems, err := s.fetchAgentStatusPageWindow(&batchReq, 0, thirdPartyOffset+thirdPartyLimit, thirdPartyLimit, thirdPartyOffset)
		if err != nil {
			return "", 0, nil, err
		}
		if requestID == "" {
			requestID = batchRequestID
		}

		batchStart := currentBase
		batchEnd := currentBase + batchTotal
		totalCount += batchTotal

		if len(pageItems) < pageSize {
			overlapStart := maxInt(globalStart, batchStart)
			overlapEnd := minInt(globalEnd, batchEnd)
			if overlapEnd > overlapStart {
				localStart := overlapStart - batchStart
				localEnd := overlapEnd - batchStart
				if localStart < 0 {
					localStart = 0
				}
				if localEnd > len(batchItems) {
					localEnd = len(batchItems)
				}
				if localStart < localEnd {
					pageItems = append(pageItems, batchItems[localStart:localEnd]...)
				}
			}
		}

		currentBase = batchEnd
	}

	return requestID, totalCount, pageItems, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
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

// GetAgentStatusDetailV2 查询指定部门下所有坐席电话条状态详情。
func (s *clinkService) GetAgentStatusDetailV2(ctx context.Context, departmentIDs []uint, qnos []string) (*dto.AgentStatusDetailSummaryResponse, error) {
	if len(departmentIDs) == 0 {
		return nil, fmt.Errorf("get agent status detail: department ids are required")
	}

	const (
		defaultOffset = 0
		defaultLimit  = 100
		cnoBatchSize  = 100
	)

	cleanQnos := make([]string, 0, len(qnos))
	for _, qno := range qnos {
		qno = strings.TrimSpace(qno)
		if qno == "" {
			continue
		}
		cleanQnos = append(cleanQnos, qno)
	}

	users, err := s.getUserReadRepo().FindEnableByDepartmentIDs(ctx, departmentIDs, cleanQnos)
	if err != nil {
		return nil, fmt.Errorf("get agent status detail users by departments: %w", err)
	}
	allEnabledUsers, err := s.getUserReadRepo().FindEnableByDepartmentIDs(ctx, departmentIDs, nil)
	if err != nil {
		return nil, fmt.Errorf("get agent status detail total users by departments: %w", err)
	}
	totalUsersByDepartment := make(map[uint]int)
	for _, user := range allEnabledUsers {
		totalUsersByDepartment[user.DepartmentID]++
	}
	if len(users) == 0 {
		return &dto.AgentStatusDetailSummaryResponse{
			List: []dto.AgentStatusDetailDepartmentGroup{},
			Categories: []dto.AgentStatusDetailCategory{
				{StatusDetails: "在线坐席", Count: 0},
				{StatusDetails: "通话", Count: 0},
				{StatusDetails: "置忙", Count: 0},
				{StatusDetails: "餐点", Count: 0},
				{StatusDetails: "空闲", Count: 0},
				{StatusDetails: "培训", Count: 0},
			},
			Total: 0,
		}, nil
	}

	sort.SliceStable(users, func(i, j int) bool {
		return users[i].ID < users[j].ID
	})
	cnoList := make([]string, 0, len(users))
	usersCountByDepartment := make(map[uint]int)
	for _, user := range users {
		cnoList = append(cnoList, userIDToCno(user.ID))
		usersCountByDepartment[user.DepartmentID]++
	}
	cnoToDepartmentID := make(map[string]uint, len(users))
	cnoToNickname := make(map[string]string, len(users))
	for _, user := range users {
		cno := userIDToCno(user.ID)
		cnoToDepartmentID[cno] = user.DepartmentID
		cnoToNickname[cno] = strings.TrimSpace(user.Nickname)
	}

	clinkccClient := clinkcc.GetClient()
	if clinkccClient == nil {
		return nil, fmt.Errorf("clink client not initialized")
	}

	allItems := make([]clinkcc.AgentStatusItem, 0, len(cnoList))
	for i := 0; i < len(cnoList); i += cnoBatchSize {
		j := i + cnoBatchSize
		if j > len(cnoList) {
			j = len(cnoList)
		}
		batchCnos := cnoList[i:j]

		requestOffset := defaultOffset
		requestLimit := defaultLimit
		resp, reqErr := clinkccClient.AgentStatus(&clinkcc.AgentStatusRequest{
			Cnos:   batchCnos,
			Offset: &requestOffset,
			Limit:  &requestLimit,
		})
		if reqErr != nil {
			return nil, fmt.Errorf("get agent status from clink: %w", reqErr)
		}
		allItems = append(allItems, resp.AgentStatus...)
	}

	itemByCno := make(map[string]clinkcc.AgentStatusItem, len(allItems))
	for _, item := range allItems {
		itemByCno[strings.TrimSpace(item.Cno)] = item
	}

	result := make([]dto.AgentStatusDetail, 0, len(users))
	resultByDepartment := make(map[uint][]dto.AgentStatusDetail)
	for _, cno := range cnoList {
		item, ok := itemByCno[cno]
		if !ok {
			continue
		}
		departmentID := cnoToDepartmentID[cno]
		bindType := 0
		if item.BindType != nil {
			bindType = *item.BindType
		}
		detail := dto.AgentStatusDetail{
			DepartmentID:  departmentID,
			Cno:           item.Cno,
			Name:          item.ClientName,
			Nickname:      cnoToNickname[cno],
			BindType:      bindType,
			BindTel:       item.BindTel,
			Status:        item.AgentStatus,
			StatusDetails: item.AgentStatusDetail,
		}
		result = append(result, detail)
		resultByDepartment[departmentID] = append(resultByDepartment[departmentID], detail)
	}

	groupDepartmentIDs := make([]uint, 0, len(usersCountByDepartment))
	for departmentID := range usersCountByDepartment {
		groupDepartmentIDs = append(groupDepartmentIDs, departmentID)
	}
	sort.SliceStable(groupDepartmentIDs, func(i, j int) bool {
		return groupDepartmentIDs[i] < groupDepartmentIDs[j]
	})

	groupedList := make([]dto.AgentStatusDetailDepartmentGroup, 0, len(groupDepartmentIDs))
	departments, err := s.getDepartmentRepo().FindByIDs(ctx, groupDepartmentIDs)
	if err != nil {
		return nil, fmt.Errorf("get agent status detail departments by ids: %w", err)
	}
	departmentNameByID := make(map[uint]string, len(departments))
	for _, department := range departments {
		departmentNameByID[department.ID] = strings.TrimSpace(department.Name)
	}
	for _, departmentID := range groupDepartmentIDs {
		details := resultByDepartment[departmentID]
		onlineSeats := 0
		availableSeats := 0
		inCallCount := 0
		busyCount := 0
		mealCount := 0
		trainingCount := 0
		for _, detail := range details {
			statusDetails := strings.TrimSpace(detail.StatusDetails)
			if statusDetails != "" && statusDetails != "离线" {
				onlineSeats++
			}
			switch statusDetails {
			case "空闲":
				availableSeats++
			case "呼入通话", "外呼通话":
				inCallCount++
			case "置忙":
				busyCount++
			case "餐点":
				mealCount++
			case "培训":
				trainingCount++
			}
		}
		groupedList = append(groupedList, dto.AgentStatusDetailDepartmentGroup{
			DepartmentID:   departmentID,
			DepartmentName: departmentNameByID[departmentID],
			List:           details,
			Count:          len(details),
			TotalUsers:     totalUsersByDepartment[departmentID],
			OnlineSeats:    onlineSeats,
			AvailableSeats: availableSeats,
			InCallCount:    inCallCount,
			BusyCount:      busyCount,
			MealCount:      mealCount,
			TrainingCount:  trainingCount,
		})
	}

	countByCategory := map[string]int{
		"在线坐席": 0,
		"通话":   0,
		"置忙":   0,
		"餐点":   0,
		"空闲":   0,
		"培训":   0,
	}
	for _, item := range result {
		statusDetails := strings.TrimSpace(item.StatusDetails)
		if statusDetails != "" && statusDetails != "离线" {
			countByCategory["在线坐席"]++
		}
		switch statusDetails {
		case "呼入通话", "外呼通话":
			countByCategory["通话"]++
		case "置忙":
			countByCategory["置忙"]++
		case "餐点":
			countByCategory["餐点"]++
		case "空闲":
			countByCategory["空闲"]++
		case "培训":
			countByCategory["培训"]++
		}
	}

	categories := []dto.AgentStatusDetailCategory{
		{StatusDetails: "在线坐席", Count: countByCategory["在线坐席"]},
		{StatusDetails: "通话", Count: countByCategory["通话"]},
		{StatusDetails: "置忙", Count: countByCategory["置忙"]},
		{StatusDetails: "餐点", Count: countByCategory["餐点"]},
		{StatusDetails: "空闲", Count: countByCategory["空闲"]},
		{StatusDetails: "培训", Count: countByCategory["培训"]},
	}

	return &dto.AgentStatusDetailSummaryResponse{
		List:       groupedList,
		Categories: categories,
		Total:      len(result),
	}, nil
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

func (s *clinkService) ListCdrIbAgent(ctx context.Context, req *dto.ClinkListCdrIbAgentRequest) (*clinkcc.ListCdrIbAgentResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("list cdr ib agent: request is nil")
	}
	logger.InfofCtxf(ctx,
		"ListCdrIbAgent start: offset=%d limit=%d main_unique_id=%s start_time=%d end_time=%d",
		req.Offset, req.Limit, strings.TrimSpace(req.MainUniqueID), req.StartTime, req.StartTimeEnd,
	)
	clinkccClient := clinkcc.GetClient()
	resp, err := clinkccClient.ListCdrIbAgent(&clinkcc.ListCdrIbAgentRequest{
		Offset:       &req.Offset,
		Limit:        &req.Limit,
		MainUniqueID: req.MainUniqueID,
		StartTime:    &req.StartTime,
		StartTimeEnd: &req.StartTimeEnd,
	})
	if err != nil {
		logger.ErrorfCtxf(ctx, "ListCdrIbAgent request failed: main_unique_id=%s err=%v", strings.TrimSpace(req.MainUniqueID), err)
		return nil, fmt.Errorf("list clink cdr ib agent: %w", err)
	}
	logger.InfofCtxf(ctx,
		"ListCdrIbAgent request success: request_id=%s page_number=%d page_size=%d total_count=%d items=%d",
		strings.TrimSpace(resp.RequestID), resp.PageNumber, resp.PageSize, resp.TotalCount, len(resp.CdrIbAgent),
	)

	logger.InfofCtxf(ctx, "ListCdrIbAgent save start: request_id=%s items=%d", strings.TrimSpace(resp.RequestID), len(resp.CdrIbAgent))
	if err := s.saveCdrIbAgentDetails(ctx, resp); err != nil {
		logger.ErrorfCtxf(ctx, "ListCdrIbAgent save failed: request_id=%s err=%v", strings.TrimSpace(resp.RequestID), err)
		return nil, err
	}
	logger.InfofCtxf(ctx, "ListCdrIbAgent save success: request_id=%s items=%d", strings.TrimSpace(resp.RequestID), len(resp.CdrIbAgent))
	return resp, nil
}

func (s *clinkService) saveCdrIbAgentDetails(ctx context.Context, resp *clinkcc.ListCdrIbAgentResponse) error {
	if resp == nil || len(resp.CdrIbAgent) == 0 {
		return nil
	}

	rows := make([]model.ClinkCdrIbAgentDetail, 0, len(resp.CdrIbAgent))
	for _, item := range resp.CdrIbAgent {
		row := model.ClinkCdrIbAgentDetail{
			UniqueID:              getMapString(item, "uniqueId"),
			MainUniqueID:          getMapString(item, "mainUniqueId"),
			Qno:                   getMapString(item, "qno"),
			Qname:                 getMapString(item, "qname"),
			Cno:                   getMapString(item, "cno"),
			ClientName:            getMapString(item, "clientName"),
			ClientNumber:          getMapString(item, "clientNumber"),
			ClientNumberAreaCode:  getMapString(item, "clientNumberAreaCode"),
			ClientNumberRegion:    getMapString(item, "clientNumberRegion"),
			BridgeStatus:          getMapString(item, "bridgeStatus"),
			BridgeStatusDetail:    getMapString(item, "bridgeStatusDetail"),
			SipCauseDesc:          getMapString(item, "sipCauseDesc"),
			OnHookSource:          getMapString(item, "onHookSource"),
			AgentAnswerInTime:     getMapInt(item, "agentAnswerInTime"),
			DetailCallType:        getMapString(item, "detailCallType"),
			CallID:                getMapString(item, "callId"),
			WebrtcCallID:          getMapString(item, "webrtcCallId"),
			RecordFile:            getMapString(item, "recordFile"),
			StartTime:             toDateTimePtr(getMapInt64(item, "startTime")),
			RingTime:              toDateTimePtr(getMapInt64(item, "ringTime")),
			IbRingingDuration:     getMapInt(item, "ibRingingDuration"),
			AnswerTime:            toDateTimePtr(getMapInt64(item, "answerTime")),
			OffhookTime:           toDateTimePtr(getMapInt64(item, "offhookTime")),
			SayVoiceDuration:      getMapInt(item, "sayVoiceDuration"),
			IvrName:               getMapString(item, "ivrName"),
			EndTime:               toDateTimePtr(getMapInt64(item, "endTime")),
			BridgeDuration:        getMapInt(item, "bridgeDuration"),
			CustomerNumber:        getMapString(item, "customerNumber"),
			CustomerNumberEncrypt: getMapString(item, "customerNumberEncrypt"),
			CustomerProvince:      getMapString(item, "customerProvince"),
			CustomerCity:          getMapString(item, "customerCity"),
			DisplayNumber:         getMapString(item, "displayNumber"),
			DisplayNumberAreaCode: getMapString(item, "displayNumberAreaCode"),
			DisplayNumberRegion:   getMapString(item, "displayNumberRegion"),
			Hotline:               getMapString(item, "hotline"),
			HotlineName:           getMapString(item, "hotlineName"),
			Remember:              getMapString(item, "remember"),
			BindType:              getMapInt(item, "bindType"),
		}
		if strings.TrimSpace(row.UniqueID) == "" {
			continue
		}
		rows = append(rows, row)
	}

	if err := s.getCdrIbAgentRepo().BatchUpsert(ctx, rows); err != nil {
		return fmt.Errorf("save cdr ib agent details failed: err=%w", err)
	}
	return nil
}

func getMapString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", val))
	}
}

func getMapInt64(m map[string]any, key string) int64 {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch val := v.(type) {
	case int:
		return int64(val)
	case int8:
		return int64(val)
	case int16:
		return int64(val)
	case int32:
		return int64(val)
	case int64:
		return val
	case uint:
		return int64(val)
	case uint8:
		return int64(val)
	case uint16:
		return int64(val)
	case uint32:
		return int64(val)
	case uint64:
		return int64(val)
	case float32:
		return int64(val)
	case float64:
		return int64(val)
	case json.Number:
		i, err := val.Int64()
		if err != nil {
			return 0
		}
		return i
	case string:
		if strings.TrimSpace(val) == "" {
			return 0
		}
		var i int64
		_, err := fmt.Sscanf(strings.TrimSpace(val), "%d", &i)
		if err != nil {
			return 0
		}
		return i
	default:
		return 0
	}
}

func getMapInt(m map[string]any, key string) int {
	return int(getMapInt64(m, key))
}

func toDateTimePtr(ts int64) *time.Time {
	if ts <= 0 {
		return nil
	}
	t := time.Unix(ts, 0)
	return &t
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
