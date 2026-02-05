package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TaskCallController struct {
	taskCallService *service.TaskCallService
}

func NewTaskCallController(taskCallService *service.TaskCallService) *TaskCallController {
	return &TaskCallController{
		taskCallService: taskCallService,
	}
}

func (c TaskCallController) AddTaskCall(ctx *gin.Context) {
	logger.Info(ctx, "AddTaskRecordCall start1")

	var callRecordData model.TiCallRecord
	if err := ctx.ShouldBindJSON(&callRecordData); err != nil {
		logger.Error(ctx, err.Error())
		//_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	logger.Info(ctx, "AddTaskRecordCall start2")

	c.taskCallService.AddTaskRecordCall(ctx, callRecordData)
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

}

func (c TaskCallController) TiCallBack(context *gin.Context) {

}
