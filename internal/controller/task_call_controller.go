package controller

import (
	"bytes"
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	listCdrIbAgentDefaultOffset = 0
	listCdrIbAgentDefaultLimit  = 10
	listCdrIbAgentDaysWindow    = -2
	listCdrIbAgentDelay         = 10 * time.Second
	listCdrIbAgentTimeout       = 15 * time.Second
)

type TaskCallController struct {
}

func NewTaskCallController() *TaskCallController {
	return &TaskCallController{}
}

const (
	callBackTypeHangUpOutbound = "1" // 外呼挂机推送
	callBackTypeHangUpGeneral  = "2" // 挂机推送（含风险标签异步更新）
	billCallTypeSkip           = 5   // 话单回调中需要直接跳过的 callType
)

func (c TaskCallController) AddTaskCall(ctx *gin.Context) {
	logger.Infof(ctx, "AddTaskRecordCall start")
	var callRecordData model.TiCallRecord
	if err := ctx.ShouldBindJSON(&callRecordData); err != nil {
		logger.Errorf(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	logger.InfoJSON(ctx, "AddTaskRecordCall request body", callRecordData)
	if err := service.GetTaskCallService().AddTaskRecordCall(ctx, callRecordData); err != nil {
		logger.Errorf(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// GetCallLossDetailList 查询呼损明细列表
func (c TaskCallController) GetCallLossDetailList(ctx *gin.Context) {
	var q dto.TaskCallLossDetailListReq
	if err := ctx.ShouldBindJSON(&q); err != nil {
		if err2 := ctx.ShouldBindQuery(&q); err2 != nil {
			logger.Errorf(ctx, "GetCallLossDetailList 参数解析失败: %v", err2)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
			return
		}
	}

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}

	list, total, err := service.GetTaskCallService().ListCallLossDetails(ctx.Request.Context(), q)
	if err != nil {
		logger.Errorf(ctx, "GetCallLossDetailList 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询呼损列表失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.PageResp[dto.TaskCallLossDetailItem]{
		List:     list,
		Total:    total,
		Page:     q.Page,
		PageSize: q.PageSize,
	}))
}

// GetMyCallLossDetailList 查询当前登录人负责的呼损明细列表
func (c TaskCallController) GetMyCallLossDetailList(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil || claims == nil {
		logger.Errorf(ctx, "GetMyCallLossDetailList 解析登录态失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var q dto.TaskCallLossDetailListReq
	if err := ctx.ShouldBindJSON(&q); err != nil {
		if err2 := ctx.ShouldBindQuery(&q); err2 != nil {
			logger.Errorf(ctx, "GetMyCallLossDetailList 参数解析失败: %v", err2)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
			return
		}
	}

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}

	list, total, err := service.GetTaskCallService().ListMyCallLossDetails(ctx.Request.Context(), claims.UserID, q)
	if err != nil {
		logger.Errorf(ctx, "GetMyCallLossDetailList 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询呼损列表失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.PageResp[dto.TaskCallLossDetailItem]{
		List:     list,
		Total:    total,
		Page:     q.Page,
		PageSize: q.PageSize,
	}))
}

// AssignCallLossDetails 批量分配呼损记录
func (c TaskCallController) AssignCallLossDetails(ctx *gin.Context) {
	var req dto.TaskCallLossAssignReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "AssignCallLossDetails 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := service.GetTaskCallService().AssignCallLossDetails(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "AssignCallLossDetails 处理失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// TiChildCallBack 接收子话单回调并落库
func (c TaskCallController) TiChildCallBack(ctx *gin.Context) {
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Errorf(ctx, "Failed to read request body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "读取请求体失败"))
		return
	}
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	logger.Infof(ctx, "Received TiChildCallBack payload: %s", string(body))

	var childData req.TiChildCallBackReq
	if err := json.Unmarshal(body, &childData); err != nil {
		logger.Errorf(ctx, "Parse TiChildCallBackReq error: %v, body: %s", err, string(body))
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "解析子话单数据失败"))
		return
	}

	if err := service.GetTaskCallService().TiChildCallBackHandle(ctx.Request.Context(), childData); err != nil {
		logger.Errorf(ctx, "TiChildCallBack handle error: mainUniqueId=%s err=%v", req.TiChildValueToString(childData.MainUniqueID), err)
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理子话单数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// InComingCallBack 接收来电推送回调
func (c TaskCallController) InComingCallBack(ctx *gin.Context) {
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Errorf(ctx, "Failed to read request body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "读取请求体失败"))
		return
	}
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	logger.Infof(ctx, "Received InComingCallBack payload: %s", string(body))

	var inData req.TiIncomingCallBackReq
	if err := json.Unmarshal(body, &inData); err != nil {
		logger.Errorf(ctx, "Parse TiIncomingCallBackReq error: %v, body: %s", err, string(body))
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "解析来电回调数据失败"))
		return
	}

	reqCtx := ctx.Request.Context()
	if err := service.GetTaskCallService().InComingCallBackHandle(reqCtx, inData); err != nil {
		logger.Errorf(ctx, "InComingCallBack handle error: mainId=%s err=%v", inData.GetMainID(), err)
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// TiCallBack 接收天润回调并处理
//
//nolint:all
func (c TaskCallController) TiCallBack(ctx *gin.Context) {
	start := time.Now()
	logger.Infof(ctx, "TiCallBack start")

	// 先读取原始请求体
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Errorf(ctx, "Failed to read request body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "读取请求体失败"))
		return
	}

	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	logger.Infof(ctx, "Received TiCallBack payload: %s", string(body))

	// 先解析出一个包含 call_back_type 的基础结构
	var base struct {
		//1外呼回调  4话单回调
		CallBackType string `json:"call_back_type"`
	}

	if err := json.Unmarshal(body, &base); err != nil {
		logger.Errorf(ctx, "Failed to parse call_back_type: %v, body: %s", err, string(body))
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "解析消息类型失败"))
		return
	}

	logger.Infof(ctx, "CallBackType: %s", base.CallBackType)

	// 根据 call_back_type 进行不同的处理
	switch base.CallBackType {
	case callBackTypeHangUpOutbound: // 外呼挂机推送
		var hangUpData req.TiCallHangUpReq
		if err := json.Unmarshal(body, &hangUpData); err != nil {
			logger.Errorf(ctx, "Parse TiCallHangUpReq error: %v, body: %s", err, string(body))
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "解析挂机数据失败"))
			return
		}

		logger.InfoJSON(ctx, "TiCallHangUp full payload", hangUpData)

		if hangUpData.CallType == "5" {
			reqCtx := ctx.Request.Context()
			if err := service.GetCallAutoService().TiCallHangUpInspectionHandle(reqCtx, hangUpData); err != nil {
				logger.Errorf(ctx, "TiCallHangUp inspection handle error: mainUniqueId=%s err=%v", hangUpData.MainUniqueId, err)
				ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理巡检挂机数据失败"))
				return
			}
			logger.Infof(ctx, "TiCallHangUp inspection processed: cdr_call_type=5 mainUniqueId=%s", hangUpData.MainUniqueId)
			ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
			return
		}

		reqCtx := ctx.Request.Context()
		if err := service.GetTaskCallService().TiCallHangUpHandle(reqCtx, hangUpData); err != nil {
			logger.Errorf(ctx, "TiCallHangUp handle error: mainUniqueId=%s err=%v", hangUpData.MainUniqueId, err)
			ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理外呼挂机数据失败"))
			return
		}
		service.GetTaskCallService().TryAsyncHandleOutboundFailSMS(hangUpData)
		duration := time.Since(start)
		logger.Infof(ctx, "TiCallHangUp processed: mainUniqueId=%s duration=%s", hangUpData.MainUniqueId, duration.String())
	case callBackTypeHangUpGeneral: // 呼入挂机推送
		var hangUpData req.TiCallHangUpReq
		if err := json.Unmarshal(body, &hangUpData); err != nil {
			logger.Errorf(ctx, "Parse TiCallHangUpReq error: %v, body: %s", err, string(body))
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "解析挂机数据失败"))
			return
		}
		if hangUpData.CallType == "5" {
			logger.Infof(ctx, "TiCallHangUp skipped: cdr_call_type=5 mainUniqueId=%s", hangUpData.MainUniqueId)
			ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
			return
		}

		logger.InfoJSON(ctx, "TiCallHangUp full payload", hangUpData)

		reqCtx := ctx.Request.Context()
		if err := service.GetTaskCallService().TiCallHangUpHandle(reqCtx, hangUpData); err != nil {
			logger.Errorf(ctx, "TiCallHangUp handle error: mainUniqueId=%s err=%v", hangUpData.MainUniqueId, err)
			ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理挂机数据失败"))
			return
		}
		duration := time.Since(start)
		logger.Infof(ctx, "TiCallHangUp processed: mainUniqueId=%s duration=%s", hangUpData.MainUniqueId, duration.String())

		service.GetTaskCallService().TryAsyncUpdateUserRiskTag(hangUpData)
		triggerAsyncListCdrIbAgent(reqCtx, hangUpData.MainUniqueId)

	default: // 话单推送
		var billData req.TiCallBackReq
		if err := json.Unmarshal(body, &billData); err != nil {
			logger.Errorf(ctx, "Parse TiCallBackReq error: %v, body: %s", err, string(body))
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "解析话单数据失败"))
			return
		}

		if billData.CallType == billCallTypeSkip {
			reqCtx := ctx.Request.Context()
			if err := service.GetCallAutoService().TiCallBackInspectionHandle(reqCtx, billData); err != nil {
				logger.Errorf(ctx, "TiCallBack inspection handle error: mainUniqueId=%s err=%v", billData.MainUniqueId, err)
				ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理巡检话单数据失败"))
				return
			}
			logger.Infof(ctx, "TiCallBack inspection processed: callType=%d mainUniqueId=%s", billCallTypeSkip, billData.MainUniqueId)
			ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
			return
		}

		logger.InfoJSON(ctx, "TiCallBack full payload", billData)

		reqCtx := ctx.Request.Context()
		if err := service.GetTaskCallService().TiCallBackHandle(reqCtx, billData); err != nil {
			logger.Errorf(ctx, "TiCallBack handle error: mainUniqueId=%s err=%v", billData.MainUniqueId, err)
			ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理话单数据失败"))
			return
		}
		service.GetTaskCallService().TryAsyncCreateCallLossRecord(billData)

		duration := time.Since(start)
		logger.Infof(ctx, "TiCallBack processed: mainUniqueId=%s duration=%s", billData.MainUniqueId, duration.String())
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

//nolint:contextcheck
func triggerAsyncListCdrIbAgent(parent context.Context, mainUniqueID string) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.ErrorfCtxf(context.Background(), "async ListCdrIbAgent panic recovered: mainUniqueId=%s panic=%v", strings.TrimSpace(mainUniqueID), r)
			}
		}()

		timer := time.NewTimer(listCdrIbAgentDelay)
		defer timer.Stop()
		<-timer.C

		mainUniqueID = strings.TrimSpace(mainUniqueID)
		if mainUniqueID == "" {
			logger.InfofCtxf(context.Background(), "async ListCdrIbAgent skipped: empty mainUniqueId")
			return
		}

		now := time.Now()
		start := now.AddDate(0, 0, listCdrIbAgentDaysWindow).Unix()
		end := now.Add(time.Hour).Unix()

		listReq := &dto.ClinkListCdrIbAgentRequest{
			Offset:       listCdrIbAgentDefaultOffset,
			Limit:        listCdrIbAgentDefaultLimit,
			MainUniqueID: mainUniqueID,
			StartTime:    start,
			StartTimeEnd: end,
		}

		bgCtx, cancel := context.WithTimeout(context.WithoutCancel(parent), listCdrIbAgentTimeout)
		defer cancel()

		if _, err := service.GetClinkService().ListCdrIbAgent(bgCtx, listReq); err != nil {
			logger.ErrorfCtxf(bgCtx, "async ListCdrIbAgent failed: mainUniqueId=%s start=%d end=%d err=%v", listReq.MainUniqueID, listReq.StartTime, listReq.StartTimeEnd, err)
			return
		}

		logger.InfofCtxf(bgCtx, "async ListCdrIbAgent success: mainUniqueId=%s offset=%d limit=%d start=%d end=%d", listReq.MainUniqueID, listReq.Offset, listReq.Limit, listReq.StartTime, listReq.StartTimeEnd)
	}()
}

// TiRealtimeTranscribeCallBack 接收天润实时转写回调并落库
func (c TaskCallController) TiRealtimeTranscribeCallBack(ctx *gin.Context) {
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Errorf(ctx, "Failed to read realtime transcribe callback body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "读取请求体失败"))
		return
	}
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	rawBody := string(body)
	logger.Infof(ctx, "Received TiRealtimeTranscribeCallBack payload: %s", rawBody)

	var callbackData req.TiRealtimeTranscribeCallBackReq
	if err := json.Unmarshal(body, &callbackData); err != nil {
		logger.Errorf(ctx, "Parse TiRealtimeTranscribeCallBackReq error: %v, body: %s", err, rawBody)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeBadRequest, "解析实时转写回调数据失败"))
		return
	}

	if err := service.GetTaskCallService().TiRealtimeTranscribeCallBackHandle(ctx.Request.Context(), callbackData, rawBody); err != nil {
		logger.Errorf(ctx, "TiRealtimeTranscribeCallBack handle error: mainUniqueId=%s sentenceId=%s err=%v", callbackData.GetMainUniqueID(), callbackData.GetSentenceID(), err)
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理实时转写回调数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// LLMAnalysis 接收 LLM 分析结果并落库
func (c TaskCallController) LLMAnalysis(ctx *gin.Context) {
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Errorf(ctx, "Failed to read LLM analysis body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "读取请求体失败"))
		return
	}
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	rawBody := string(body)
	logger.Infof(ctx, "Received LLMAnalysis payload: %s", rawBody)

	var analysisData req.LLMAnalysisRequest
	if err := json.Unmarshal(body, &analysisData); err != nil {
		logger.Errorf(ctx, "Parse LLMAnalysisRequest error: %v, body: %s", err, rawBody)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeBadRequest, "解析 LLM 分析结果失败"))
		return
	}

	if err := service.GetTaskCallService().LLMAnalysisHandle(ctx.Request.Context(), analysisData, rawBody); err != nil {
		logger.Errorf(ctx, "LLMAnalysis handle error: mainUniqueId=%s err=%v", analysisData.GetMainUniqueID(), err)
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理 LLM 分析结果失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// SaveLLMAnalysisHitResult 保存前端判定需要展示的 LLM 分析命中结果
func (c TaskCallController) SaveLLMAnalysisHitResult(ctx *gin.Context) {
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Errorf(ctx, "Failed to read LLM analysis hit result body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "读取请求体失败"))
		return
	}
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	rawBody := string(body)
	logger.Infof(ctx, "Received LLMAnalysisHitResult payload: %s", rawBody)

	var analysisData req.LLMAnalysisRequest
	if err := json.Unmarshal(body, &analysisData); err != nil {
		logger.Errorf(ctx, "Parse LLMAnalysisHitResult request error: %v, body: %s", err, rawBody)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeBadRequest, "解析 LLM 分析命中结果失败"))
		return
	}

	id, err := service.GetTaskCallService().SaveLLMAnalysisHitResult(ctx.Request.Context(), analysisData, rawBody)
	if err != nil {
		logger.Errorf(ctx, "SaveLLMAnalysisHitResult error: mainUniqueId=%s err=%v", analysisData.GetMainUniqueID(), err)
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "保存 LLM 分析命中结果失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]uint64{"id": id}))
}

// GetIncomingCallNumberTrunkByMainID 按 mainId 查询来电回调中继号
func (c TaskCallController) GetIncomingCallNumberTrunkByMainID(ctx *gin.Context) {
	mainID := strings.TrimSpace(ctx.Query("mainId"))
	if mainID == "" {
		mainID = strings.TrimSpace(ctx.Param("mainId"))
	}
	if mainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}

	resp, err := service.GetTaskCallService().GetIncomingCallNumberTrunkByMainID(ctx.Request.Context(), mainID)
	if err != nil {
		logger.Errorf(ctx, "GetIncomingCallNumberTrunkByMainID 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询 numberTrunk 失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCallDetailFromClinkByMainID 按 mainId 查询 Clink 呼入话单详情
func (c TaskCallController) GetCallDetailFromClinkByMainID(ctx *gin.Context) {
	mainID := strings.TrimSpace(ctx.Query("mainId"))
	if mainID == "" {
		mainID = strings.TrimSpace(ctx.Param("mainId"))
	}
	if mainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}

	resp, err := service.GetTaskCallService().GetCallDetailFromClinkByMainID(ctx.Request.Context(), mainID)
	if err != nil {
		logger.Errorf(ctx, "GetCallDetailFromClinkByMainID 查询失败: mainId=%s err=%v", mainID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询 callDetail 失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetOutboundCallDetailFromClinkByMainID 按 mainId 查询 Clink 外呼话单详情
func (c TaskCallController) GetOutboundCallDetailFromClinkByMainID(ctx *gin.Context) {
	mainID := strings.TrimSpace(ctx.Query("mainId"))
	if mainID == "" {
		mainID = strings.TrimSpace(ctx.Param("mainId"))
	}
	if mainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}

	resp, err := service.GetTaskCallService().GetOutboundCallDetailFromClinkByMainID(ctx.Request.Context(), mainID)
	if err != nil {
		logger.Errorf(ctx, "GetOutboundCallDetailFromClinkByMainID 查询失败: mainId=%s err=%v", mainID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询 outbound callDetail 失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetRealtimeTranscribeByCno 根据 cno 轮询最新通话的实时转写记录
func (c TaskCallController) GetRealtimeTranscribeByCno(ctx *gin.Context) {
	cno := ctx.Query("cno")
	if cno == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "cno 不能为空"))
		return
	}

	resp, err := service.GetTaskCallService().GetRealtimeTranscribeByCno(ctx.Request.Context(), cno)
	if err != nil {
		logger.Errorf(ctx, "GetRealtimeTranscribeByCno 查询失败: cno=%s err=%v", cno, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询实时转写记录失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// StartRealtimeTranscribeRawCleanup 异步触发实时转写原始表清理任务
func (c TaskCallController) StartRealtimeTranscribeRawCleanup(ctx *gin.Context) {
	var req dto.RealtimeTranscribeRawCleanupStartReq
	if err := ctx.ShouldBindJSON(&req); err != nil && err != io.EOF {
		logger.Errorf(ctx, "StartRealtimeTranscribeRawCleanup 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := service.GetTaskCallService().StartRealtimeTranscribeRawCleanup(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "StartRealtimeTranscribeRawCleanup 启动失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// StopRealtimeTranscribeRawCleanup 停止实时转写原始表清理任务
func (c TaskCallController) StopRealtimeTranscribeRawCleanup(ctx *gin.Context) {
	resp, err := service.GetTaskCallService().StopRealtimeTranscribeRawCleanup(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, "StopRealtimeTranscribeRawCleanup 停止失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetRealtimeTranscribeRawCleanupStatus 查询实时转写原始表清理任务状态
func (c TaskCallController) GetRealtimeTranscribeRawCleanupStatus(ctx *gin.Context) {
	resp := service.GetTaskCallService().GetRealtimeTranscribeRawCleanupStatus(ctx.Request.Context())
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// RetryUploadFailedRecordings 手动触发重试上传失败录音任务
func (c TaskCallController) RetryUploadFailedRecordings(ctx *gin.Context) {
	service.GetTaskCallJobService().RetryUploadFailedRecordings(ctx.Request.Context())
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
