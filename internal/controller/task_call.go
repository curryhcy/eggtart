package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"net/http"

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
	reqCtx := ctx.Request.Context()
	if err := service.GetTaskCallService().AddTaskRecordCall(reqCtx, callRecordData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

}

func (c TaskCallController) TiCallBack(ctx *gin.Context) {
	logger.Info(ctx, "TiCallBack start")
	var callBackData req.TiCallBackReq
	if err := ctx.ShouldBindJSON(&callBackData); err != nil {
		logger.Error(ctx, "TiCallBack 参数解析失败: %s", err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	logger.InfoJSON(ctx, "TiCallBack request body", callBackData)
	reqCtx := ctx.Request.Context()
	if err := service.GetTaskCallService().TiCallBackHandle(reqCtx, callBackData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

}
