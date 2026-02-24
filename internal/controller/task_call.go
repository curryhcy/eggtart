package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TaskCallController struct {
}

func NewTaskCallController() *TaskCallController {
	return &TaskCallController{}
}

func (c TaskCallController) AddTaskCall(ctx *gin.Context) {
	logger.Info(ctx, "AddTaskRecordCall start1")
	var callRecordData model.TiCallRecord
	if err := ctx.ShouldBindJSON(&callRecordData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	logger.Info(ctx, "AddTaskRecordCall start2")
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
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	// 打印请求体内容
	logger.Info(ctx, fmt.Sprintf("TiCallBack request body: %+v", callBackData))

	reqCtx := ctx.Request.Context()
	if err := service.GetTaskCallService().TiCallBackHandle(reqCtx, callBackData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

}
