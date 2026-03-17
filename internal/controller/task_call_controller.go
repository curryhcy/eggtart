package controller

import (
	"bytes"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type TaskCallController struct {
}

func NewTaskCallController() *TaskCallController {
	return &TaskCallController{}
}

func (c TaskCallController) AddTaskCall(ctx *gin.Context) {
	logger.Info(ctx, "AddTaskRecordCall start")
	var callRecordData model.TiCallRecord
	if err := ctx.ShouldBindJSON(&callRecordData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	logger.InfoJSON(ctx, "AddTaskRecordCall request body", callRecordData)
	if err := service.GetTaskCallService().AddTaskRecordCall(ctx, callRecordData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

}

// TiCallBack 接收天润回调并处理
func (c TaskCallController) TiCallBack(ctx *gin.Context) {
	start := time.Now()
	logger.Info(ctx, "TiCallBack start")

	// 先读取原始请求体
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Error(ctx, "Failed to read request body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(500, "读取请求体失败"))
		return
	}

	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	logger.Info(ctx, "Received TiCallBack payload: %s", string(body))

	// 先解析出一个包含 call_back_type 的基础结构
	var base struct {
		//1外呼回调  4话单回调
		CallBackType string `json:"call_back_type"`
	}

	if err := json.Unmarshal(body, &base); err != nil {
		logger.Error(ctx, "Failed to parse call_back_type: %v, body: %s", err, string(body))
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(500, "解析消息类型失败"))
		return
	}

	logger.Info(ctx, "CallBackType: %s", base.CallBackType)

	// 根据 call_back_type 进行不同的处理
	switch base.CallBackType {
	// TODO : 目前先注释掉外呼挂机的处理逻辑，后续完善后再放开
	case "1": // 外呼挂机推送
		var hangUpData req.TiCallHangUpReq
		if err := json.Unmarshal(body, &hangUpData); err != nil {
			logger.Error(ctx, "Parse TiCallHangUpReq error: %v, body: %s", err, string(body))
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(500, "解析挂机数据失败"))
			return
		}

		logger.InfoJSON(ctx, "TiCallHangUp full payload", hangUpData)

		reqCtx := ctx.Request.Context()
		if err := service.GetTaskCallService().TiCallHangUpHandle(reqCtx, hangUpData); err != nil {
			logger.Error(ctx, "TiCallHangUp handle error: mainUniqueId=%s err=%v", hangUpData.MainUniqueId, err)
			ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(500, "处理外呼挂机数据失败"))
			return
		}

		duration := time.Since(start)
		logger.Info(ctx, "TiCallHangUp processed: mainUniqueId=%s duration=%s", hangUpData.MainUniqueId, duration.String())
	case "2":
		var hangUpData req.TiCallHangUpReq
		if err := json.Unmarshal(body, &hangUpData); err != nil {
			logger.Error(ctx, "Parse TiCallHangUpReq error: %v, body: %s", err, string(body))
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(500, "解析挂机数据失败"))
			return
		}

		logger.InfoJSON(ctx, "TiCallHangUp full payload", hangUpData)

		reqCtx := ctx.Request.Context()
		if err := service.GetTaskCallService().TiCallHangUpHandle(reqCtx, hangUpData); err != nil {
			logger.Error(ctx, "TiCallHangUp handle error: mainUniqueId=%s err=%v", hangUpData.MainUniqueId, err)
			ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(500, "处理挂机数据失败"))
			return
		}

		duration := time.Since(start)
		logger.Info(ctx, "TiCallHangUp processed: mainUniqueId=%s duration=%s", hangUpData.MainUniqueId, duration.String())

	default: // 话单推送
		var billData req.TiCallBackReq
		if err := json.Unmarshal(body, &billData); err != nil {
			logger.Error(ctx, "Parse TiCallBackReq error: %v, body: %s", err, string(body))
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(500, "解析话单数据失败"))
			return
		}

		logger.InfoJSON(ctx, "TiCallBack full payload", billData)

		reqCtx := ctx.Request.Context()
		if err := service.GetTaskCallService().TiCallBackHandle(reqCtx, billData); err != nil {
			logger.Error(ctx, "TiCallBack handle error: mainUniqueId=%s err=%v", billData.MainUniqueId, err)
			ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(500, "处理话单数据失败"))
			return
		}

		duration := time.Since(start)
		logger.Info(ctx, "TiCallBack processed: mainUniqueId=%s duration=%s", billData.MainUniqueId, duration.String())
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

//
//func (c TaskCallController) TiChildCallBack(context *gin.Context) {
//
//}
