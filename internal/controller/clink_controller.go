//nolint:all
package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type ClinkController struct {
	clinkService service.ClinkService
	userService  service.UserService
}

func NewClinkController() *ClinkController {
	return &ClinkController{
		clinkService: service.GetClinkService(),
		userService:  service.GetUserService(),
	}
}

// GetAuthToken 获取clink鉴权令牌
func (cc *ClinkController) GetAuthToken(ctx *gin.Context) {
	var req dto.GetClinkAuthTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.GetAuthToken(reqCtx, &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取鉴权令牌失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAgentToken 获取clink座席令牌
func (cc *ClinkController) GetAgentToken(ctx *gin.Context) {
	var req dto.GetClinkAgentTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.GetAgentToken(reqCtx, &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席令牌失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ListQueues 获取队列列表
func (cc *ClinkController) ListQueues(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.ListQueues(reqCtx)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetQueueStatus 获取队列状态
func (cc *ClinkController) GetQueueStatus(ctx *gin.Context) {
	var req dto.ClinkQueueStatusQuery
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.StatusScope == nil || *req.StatusScope == "" {
		defaultScope := "all"
		req.StatusScope = &defaultScope
	}
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.GetQueueStatus(reqCtx, &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列状态失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetStatNewQueue 新队列统计
func (cc *ClinkController) GetStatNewQueue(ctx *gin.Context) {
	var req dto.ClinkStatNewQueueRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	// Always derive date from server time; client does not send it.
	req.Date = time.Now().Format("20060102")
	if req.StatisticMethod == nil {
		// Default statistic method per spec when client omits it.
		defaultMethod := 2
		req.StatisticMethod = &defaultMethod
	}
	qnos := make([]string, 0, len(req.Cnos))
	if len(req.Cnos) > 0 {
		qnos = append(qnos, req.Cnos...)
	}
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.StatNewQueue(reqCtx, &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列统计失败"))
		return
	}

	if len(qnos) == 0 {
		for _, row := range resp.StatNewQueue {
			if row.Qno != "" {
				qnos = append(qnos, row.Qno)
			}
		}
	}

	if len(qnos) > 0 {
		statusScope := "all"
		queueResp, queueErr := cc.clinkService.GetQueueStatus(reqCtx, &dto.ClinkQueueStatusQuery{
			Qnos:        qnos,
			StatusScope: &statusScope,
		})
		if queueErr != nil {
			logger.Errorf(ctx, queueErr.Error())
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列状态失败"))
			return
		}

		queueParamsByQno := make(map[string]*dto.QueueParams, len(queueResp.QueueStatus))
		for _, item := range queueResp.QueueStatus {
			if item.Qno == "" || item.QueueParams == nil {
				continue
			}
			qp := &dto.QueueParams{}
			if item.QueueParams.MaxWait != nil {
				qp.MaxWait = *item.QueueParams.MaxWait
			}
			if item.QueueParams.AvailableCount != nil {
				qp.AvailableCount = *item.QueueParams.AvailableCount
			}
			if item.QueueParams.IdleCount != nil {
				qp.IdleCount = *item.QueueParams.IdleCount
			}
			if item.QueueParams.Completed != nil {
				qp.Completed = *item.QueueParams.Completed
			}
			if item.QueueParams.Abandoned != nil {
				qp.Abandoned = *item.QueueParams.Abandoned
			}
			if item.QueueParams.Calls != nil {
				qp.Calls = *item.QueueParams.Calls
			}
			if item.QueueParams.ServiceLevel != nil {
				qp.ServiceLevel = *item.QueueParams.ServiceLevel
			}
			if item.QueueParams.ServiceLevelPerf != "" {
				qp.ServiceLevelPerf = item.QueueParams.ServiceLevelPerf
			}
			if item.QueueParams.Weight != nil {
				qp.Weight = *item.QueueParams.Weight
			}
			if item.QueueParams.Strategy != nil {
				qp.Strategy = *item.QueueParams.Strategy
			}
			if item.QueueParams.QueueTimeout != nil {
				qp.QueueTimeout = *item.QueueParams.QueueTimeout
			}
			if item.QueueParams.MemberTimeout != nil {
				qp.MemberTimeout = *item.QueueParams.MemberTimeout
			}
			queueParamsByQno[item.Qno] = qp
		}

		queueAgentCountByQno := make(map[string]*dto.QueueParams, len(queueResp.QueueStatus))
		for _, item := range queueResp.QueueStatus {
			if item.Qno == "" {
				continue
			}
			if _, ok := queueAgentCountByQno[item.Qno]; !ok {
				queueAgentCountByQno[item.Qno] = &dto.QueueParams{}
			}
			for _, agent := range item.AgentStatus {
				switch agent.AgentStatus {
				case "BUSY":
					queueAgentCountByQno[item.Qno].CallingCount++
				case "PAUSE":
					queueAgentCountByQno[item.Qno].PauseCount++
				case "IDLE":
					queueAgentCountByQno[item.Qno].Idle1Count++
				}
			}
		}

		for i := range resp.StatNewQueue {
			if params, ok := queueParamsByQno[resp.StatNewQueue[i].Qno]; ok {
				if agentCounts, ok := queueAgentCountByQno[resp.StatNewQueue[i].Qno]; ok {
					params.CallingCount = agentCounts.CallingCount
					params.PauseCount = agentCounts.PauseCount
					params.Idle1Count = agentCounts.Idle1Count
				}
				resp.StatNewQueue[i].QueueParams = params
			}
		}
	}

	all := dto.StatNewQueueReport{QueueParams: &dto.QueueParams{}}
	for _, item := range resp.StatNewQueue {
		all.TelEnterCount += item.TelEnterCount
		all.TelAnsweredCount += item.TelAnsweredCount
		if item.QueueParams != nil {
			all.QueueParams.CallingCount += item.QueueParams.CallingCount
			all.QueueParams.PauseCount += item.QueueParams.PauseCount
			all.QueueParams.IdleCount += item.QueueParams.IdleCount
			all.QueueParams.Completed += item.QueueParams.Completed
			all.QueueParams.Abandoned += item.QueueParams.Abandoned
			all.QueueParams.Calls += item.QueueParams.Calls
		}
	}
	if all.TelEnterCount > 0 {
		rate := float64(all.TelAnsweredCount) * 100 / float64(all.TelEnterCount)
		all.TelAnsweredRate = math.Round(rate*100) / 100
	}
	resp.AllStatNewQueue = all

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAgentStatus 获取座席状态
func (cc *ClinkController) GetAgentStatus(ctx *gin.Context) {
	var req dto.ClinkAgentStatusQuery
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "��求参数错误"))
		return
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
	logger.Infof(ctx, "GetAgentStatus request: pageNum=%d pageSize=%d", pageNum, pageSize)

	userID, exists := ctx.Get("user_id")
	if !exists {
		logger.Infof(ctx, "GetAgentStatus unauthorized: missing user_id")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	user, err := cc.userService.FindByID(ctx.Request.Context(), userID.(uint)) //nolint:forcetypeassert
	if err != nil {
		logger.Errorf(ctx, "GetAgentStatus user not found: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "用户不存在"))
		return
	}
	logger.Infof(ctx, "GetAgentStatus user: id=%d department_id=%d", user.ID, user.DepartmentID)
	if user.DepartmentID == 0 {
		logger.Infof(ctx, "GetAgentStatus no department, return empty")
		ctx.JSON(http.StatusOK, dto.SuccessResponse(clinkcc.AgentStatusResponse{AgentStatus: []clinkcc.AgentStatusItem{}, PageNumber: pageNum, PageSize: pageSize, TotalCount: 0}))
		return
	}

	deptIDs := []uint{user.DepartmentID}
	useDeptCount := user.DepartmentID != 1
	deptTotalCount := int64(0)
	if useDeptCount {
		totalCount, err := cc.userService.GetUserCountByDepartments(ctx.Request.Context(), deptIDs)
		if err != nil {
			logger.Errorf(ctx, "GetAgentStatus count by department failed: %v", err)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "按部门统计坐席失败"))
			return
		}
		deptTotalCount = totalCount
		logger.Infof(ctx, "GetAgentStatus dept total count=%d", deptTotalCount)
	}

	if user.DepartmentID == 1 {
		queuesResp, err := cc.clinkService.ListQueues(ctx.Request.Context())
		if err != nil {
			logger.Errorf(ctx, "GetAgentStatus list queues failed: %v", err)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列列表失败"))
			return
		}
		qnos := make([]string, 0, len(queuesResp.Queues))
		for _, queue := range queuesResp.Queues {
			if queue.QNo != "" {
				qnos = append(qnos, queue.QNo)
			}
		}
		logger.Infof(ctx, "GetAgentStatus department=1 using qnos count=%d", len(qnos))
		if len(qnos) == 0 {
			ctx.JSON(http.StatusOK, dto.SuccessResponse(clinkcc.AgentStatusResponse{AgentStatus: []clinkcc.AgentStatusItem{}, PageNumber: pageNum, PageSize: pageSize, TotalCount: 0}))
			return
		}
		req.Qnos = qnos
		req.Cnos = nil
	} else {
		userIDs, err := cc.userService.GetUserIDsByDepartmentsAll(ctx.Request.Context(), deptIDs)
		if err != nil {
			logger.Errorf(ctx, "GetAgentStatus users by department failed: %v", err)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "按部门查询坐席失败"))
			return
		}
		logger.Infof(ctx, "GetAgentStatus department=%d users count=%d", user.DepartmentID, len(userIDs))
		if len(userIDs) == 0 {
			ctx.JSON(http.StatusOK, dto.SuccessResponse(clinkcc.AgentStatusResponse{AgentStatus: []clinkcc.AgentStatusItem{}, PageNumber: pageNum, PageSize: pageSize, TotalCount: int(deptTotalCount)}))
			return
		}
		cnos := make([]string, 0, len(userIDs))
		for _, id := range userIDs {
			cnos = append(cnos, fmt.Sprintf("%04d", id))
		}
		req.Cnos = cnos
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
	logger.Infof(ctx, "GetAgentStatus local pagination: start=%d end=%d fetchStart=%d", start, end, fetchStart)
	if fetchStart > thirdPartyOffset {
		totalCount := 0
		if useDeptCount {
			totalCount = int(deptTotalCount)
		}
		logger.Infof(ctx, "GetAgentStatus fetchStart exceeds limit, return empty")
		ctx.JSON(http.StatusOK, dto.SuccessResponse(clinkcc.AgentStatusResponse{AgentStatus: []clinkcc.AgentStatusItem{}, PageNumber: pageNum, PageSize: pageSize, TotalCount: totalCount}))
		return
	}

	var (
		allItems    []clinkcc.AgentStatusItem
		remoteTotal int
		requestID   string
	)
	offset := fetchStart
	needed := end - fetchStart
	logger.Infof(ctx, "GetAgentStatus fetch window: offset=%d needed=%d", offset, needed)
	for len(allItems) < needed && offset <= thirdPartyOffset {
		limit := thirdPartyLimit
		req.Offset = &offset
		req.Limit = &limit
		logger.Infof(ctx, "GetAgentStatus call clink: offset=%d limit=%d", offset, limit)
		resp, err := cc.clinkService.GetAgentStatus(ctx.Request.Context(), &req)
		if err != nil {
			logger.Errorf(ctx, "GetAgentStatus clink call failed: %v", err)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席状态失败"))
			return
		}
		if requestID == "" {
			requestID = resp.RequestID
			remoteTotal = resp.TotalCount
		}
		logger.Infof(ctx, "GetAgentStatus clink page: items=%d remoteTotal=%d", len(resp.AgentStatus), remoteTotal)
		allItems = append(allItems, resp.AgentStatus...)
		if len(resp.AgentStatus) < limit {
			break
		}
		offset += limit
		if remoteTotal > 0 && offset >= remoteTotal {
			break
		}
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
	logger.Infof(ctx, "GetAgentStatus slice: startIndex=%d endIndex=%d pageItems=%d", startIndex, endIndex, len(pageItems))

	totalCount := remoteTotal
	if totalCount == 0 && len(allItems) > 0 {
		totalCount = fetchStart + len(allItems)
	}
	if useDeptCount {
		totalCount = int(deptTotalCount)
	}
	logger.Infof(ctx, "GetAgentStatus response: totalCount=%d pageNum=%d pageSize=%d", totalCount, pageNum, pageSize)

	ctx.JSON(http.StatusOK, dto.SuccessResponse(clinkcc.AgentStatusResponse{
		RequestID:   requestID,
		AgentStatus: pageItems,
		PageNumber:  pageNum,
		PageSize:    pageSize,
		TotalCount:  totalCount,
	}))
}
