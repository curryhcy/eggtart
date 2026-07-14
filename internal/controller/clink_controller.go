//nolint:all
package controller

import (
	"eggtart-backend/internal/dto"
	taskreq "eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type ClinkController struct {
	clinkService service.ClinkService
}

// GetStatClient 座席统计并同步入库
func (cc *ClinkController) GetStatClient(ctx *gin.Context) {
	var req dto.ClinkStatClientRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	req.NormalizeStatisticMethod()
	if req.StatisticMethod == nil {
		defaultMethod := 2
		req.StatisticMethod = &defaultMethod
	}

	req.Date = strings.TrimSpace(req.Date)
	req.DateEnd = strings.TrimSpace(req.DateEnd)
	if req.Date == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "date不能为空"))
		return
	}
	if _, err := time.Parse("20060102", req.Date); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "date格式错误，需为yyyyMMdd"))
		return
	}
	if req.DateEnd != "" {
		if _, err := time.Parse("20060102", req.DateEnd); err != nil {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "dateEnd格式错误，需为yyyyMMdd"))
			return
		}
	}

	resp, err := cc.clinkService.StatClient(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席统计失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetStatClientStatus 座席状态统计
func (cc *ClinkController) GetStatClientStatus(ctx *gin.Context) {
	var req dto.ClinkStatClientStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	req.Date = strings.TrimSpace(req.Date)
	if req.Date == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "date不能为空"))
		return
	}
	if _, err := time.Parse("20060102", req.Date); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "date格式错误，需为yyyyMMdd"))
		return
	}

	if req.StartHour != nil && (*req.StartHour < 0 || *req.StartHour > 24) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "startHour范围错误，需为0-24"))
		return
	}
	if req.EndHour != nil && (*req.EndHour < 0 || *req.EndHour > 24) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "endHour范围错误，需为0-24"))
		return
	}
	if req.StartHour != nil && req.EndHour != nil && *req.StartHour > *req.EndHour {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "startHour不能大于endHour"))
		return
	}

	if len(req.Fields) > 0 {
		cleanFields := make([]string, 0, len(req.Fields))
		for _, field := range req.Fields {
			field = strings.TrimSpace(field)
			if field == "" {
				continue
			}
			cleanFields = append(cleanFields, field)
		}
		req.Fields = cleanFields
	}

	resp, err := cc.clinkService.StatClientStatus(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席状态统计失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func NewClinkController() *ClinkController {
	return &ClinkController{
		clinkService: service.GetClinkService(),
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

func (cc *ClinkController) TransferToIdleManager(ctx *gin.Context) {
	logger.Infof(ctx, "TransferToIdleManager controller start")
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil || claims == nil || claims.UserID == 0 {
		logger.Errorf(ctx, "TransferToIdleManager parse claims failed: err=%v claims_nil=%t", err, claims == nil)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "用户信息无效"))
		return
	}
	logger.Infof(ctx, "TransferToIdleManager claims parsed: user_id=%d username=%s", claims.UserID, claims.Username)

	resp, err := cc.clinkService.TransferToIdleManager(ctx.Request.Context(), claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "TransferToIdleManager service failed: user_id=%d err=%v", claims.UserID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	logger.Infof(ctx, "TransferToIdleManager controller success: user_id=%d source_cno=%s target_cno=%s request_id=%s", claims.UserID, resp.SourceCno, resp.TargetCno, resp.RequestID)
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
	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.ClinkListQueuesResponse{
		RequestID: resp.RequestID,
		List:      resp.Queues,
		Page:      resp.PageNumber,
		PageSize:  resp.PageSize,
		Total:     resp.TotalCount,
	}))
}

// ListIVRNodes 获取 IVR 节点列表
func (cc *ClinkController) ListIVRNodes(ctx *gin.Context) {
	const ivrName = "一线升二线队列导航"

	resp, err := cc.clinkService.ListIVRNodes(ctx.Request.Context(), &dto.ClinkListIVRNodesRequest{
		IVRName: ivrName,
	})
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取IVR节点列表失败"))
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

// GetQueueIdleCount 查询队列可用坐席数
func (cc *ClinkController) GetQueueIdleCount(ctx *gin.Context) {
	var req dto.ClinkQueueIdleCountQuery
	if err := ctx.ShouldBind(&req); err != nil {
		logger.Errorf(ctx, "%v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.Qno = strings.TrimSpace(req.Qno)
	if req.Qno == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "qno不能为空"))
		return
	}

	resp, err := cc.clinkService.GetQueueIdleCount(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, "%v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列可用坐席数失败"))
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
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.StatNewQueue(reqCtx, &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列统计失败"))
		return
	}

	if len(req.Qnos) > 0 {
		statusScope := "all"
		queueResp, queueErr := cc.clinkService.GetQueueStatus(reqCtx, &dto.ClinkQueueStatusQuery{
			Qnos:        req.Qnos,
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

// ListCdrOb 查询外呼记录列表
// GET /api/v1/clinkcc/listCdrOb?startTime=1708398399&startTimeEnd=1708398999&cnos=0001,0002
func (cc *ClinkController) ListCdrOb(ctx *gin.Context) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()
	end := now.Unix()

	if raw := strings.TrimSpace(ctx.Query("startTime")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "startTime 参数错误"))
			return
		}
		start = v
	}
	if raw := strings.TrimSpace(ctx.Query("startTimeEnd")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "startTimeEnd 参数错误"))
			return
		}
		end = v
	}
	if end < start {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "startTimeEnd 不能小于 startTime"))
		return
	}
	if time.Unix(end, 0).After(time.Unix(start, 0).AddDate(0, 1, 0)) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "开始时间和结束时间跨度不能超过一个月"))
		return
	}

	cnosRaw := make([]string, 0)
	if q := strings.TrimSpace(ctx.Query("cnos")); q != "" {
		cnosRaw = append(cnosRaw, strings.Split(q, ",")...)
	}
	for _, item := range ctx.QueryArray("cnos") {
		cnosRaw = append(cnosRaw, strings.Split(item, ",")...)
	}
	cnos := make([]string, 0, len(cnosRaw))
	seen := make(map[string]struct{}, len(cnosRaw))
	for _, cno := range cnosRaw {
		cno = strings.TrimSpace(cno)
		if cno == "" {
			continue
		}
		if _, ok := seen[cno]; ok {
			continue
		}
		seen[cno] = struct{}{}
		cnos = append(cnos, cno)
	}

	resp, err := cc.clinkService.ListCdrOb(ctx.Request.Context(), &dto.ClinkListCdrObRequest{
		StartTime:    start,
		StartTimeEnd: end,
		Cnos:         cnos,
	})
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询外呼记录失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ListCdrIbAgent 查询呼入记录列表
func (cc *ClinkController) ListCdrIbAgent(ctx *gin.Context) {
	type listCdrIbAgentRequest struct {
		Offset       *int   `json:"offset"`
		Limit        *int   `json:"limit"`
		MainUniqueID string `json:"mainUniqueId"`
		StartTime    *int64 `json:"startTime"`
		StartTimeEnd *int64 `json:"startTimeEnd"`
	}

	offset := 0
	limit := 10

	now := time.Now()
	start := now.AddDate(0, 0, -30).Unix()
	end := now.Unix()

	var reqBody listCdrIbAgentRequest
	if err := ctx.ShouldBindJSON(&reqBody); err != nil && err != io.EOF {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if reqBody.Offset != nil {
		if *reqBody.Offset < 0 {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "offset 参数错误"))
			return
		}
		offset = *reqBody.Offset
	}
	if reqBody.Limit != nil {
		if *reqBody.Limit <= 0 {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "limit 参数错误"))
			return
		}
		limit = *reqBody.Limit
	}
	if reqBody.StartTime != nil {
		start = *reqBody.StartTime
	}
	if reqBody.StartTimeEnd != nil {
		end = *reqBody.StartTimeEnd
	}
	if end < start {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "startTimeEnd 不能小于 startTime"))
		return
	}

	mainUniqueID := strings.TrimSpace(reqBody.MainUniqueID)
	resp, err := cc.clinkService.ListCdrIbAgent(ctx.Request.Context(), &dto.ClinkListCdrIbAgentRequest{
		Offset:       offset,
		Limit:        limit,
		MainUniqueID: mainUniqueID,
		StartTime:    start,
		StartTimeEnd: end,
	})
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询呼入记录失败"))
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

// GetAgentStatusRaw 直接调用 clink AgentStatus 接口。
func (cc *ClinkController) GetAgentStatusRaw(ctx *gin.Context) {
	var req clinkcc.AgentStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	clinkccClient := clinkcc.GetClient()
	if clinkccClient == nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "clink client not initialized"))
		return
	}

	resp, err := clinkccClient.AgentStatus(&req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席状态失败"))
		return
	}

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
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	currentUserID, ok := userID.(uint)
	if !ok {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	req.CurrentUserID = currentUserID
	resp, err := cc.clinkService.GetAgentStatus(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席状态失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAgentStatusDetail 查询座席电话条状态
func (cc *ClinkController) GetAgentStatusDetail(ctx *gin.Context) {
	cno := ctx.Query("cno")
	if cno == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "座席号不能为空"))
		return
	}

	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.GetAgentStatusDetail(reqCtx, cno)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席状态失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAgentStatusDetail 查询座席电话条状态
func (cc *ClinkController) GetAgentStatusDetailV2(ctx *gin.Context) {
	var req struct {
		DepartmentIDs []uint   `json:"departmentIds"`
		Qnos          []string `json:"qnos"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if len(req.DepartmentIDs) == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "departmentIds不能为空"))
		return
	}
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.GetAgentStatusDetailV2(reqCtx, req.DepartmentIDs, req.Qnos)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席状态失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetDetailCdrIntelligentAgent 查询机器人话单详情
// GET /api/v1/test/detailCdrIntelligentAgent?mainUniqueId=xxx
func (cc *ClinkController) GetDetailCdrIntelligentAgent(ctx *gin.Context) {
	mainUniqueID := strings.TrimSpace(ctx.Query("mainUniqueId"))
	if mainUniqueID == "" {
		mainUniqueID = strings.TrimSpace(ctx.Query("mainId"))
	}
	if mainUniqueID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainUniqueId 不能为空"))
		return
	}

	resp, err := cc.clinkService.DetailCdrIntelligentAgent(ctx.Request.Context(), mainUniqueID)
	if err != nil {
		logger.Errorf(ctx, "GetDetailCdrIntelligentAgent failed: mainUniqueId=%s err=%v", mainUniqueID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询机器人话单详情失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// TriggerOutboundFailSMSTest 异步触发“外呼失败发短信”前置判断逻辑（测试路由）。
func (cc *ClinkController) TriggerOutboundFailSMSTest(ctx *gin.Context) {
	var body taskreq.TiCallHangUpReq
	if err := ctx.ShouldBindJSON(&body); err != nil {
		logger.Errorf(ctx, "TriggerOutboundFailSMSTest bind body failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	service.GetTaskCallService().TryAsyncHandleOutboundFailSMS(body)
	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]string{"message": "triggered"}))
}

// GetLatestSMSSignatureTest 调用三方接口查询手机号最新短信签名。
func (cc *ClinkController) GetLatestSMSSignatureTest(ctx *gin.Context) {
	var req milkteaapi.LatestSMSSignatureRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetLatestSMSSignatureTest bind body failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	client := milkteaapi.NewClient("", nil)
	resp, err := client.LatestSMSSignature(ctx.Request.Context(), req.Phone)
	if err != nil {
		logger.Errorf(ctx, "GetLatestSMSSignatureTest request failed: phone=%s err=%v", req.Phone, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询最新短信签名失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp.Body))
}
