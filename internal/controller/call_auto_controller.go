package controller

import (
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

type CallAutoController struct {
	callAutoService service.CallAutoService
}

func NewCallAutoController() *CallAutoController {
	return &CallAutoController{callAutoService: service.GetCallAutoService()}
}

// StartAutoTask 启动自动外呼任务。
func (c *CallAutoController) StartAutoTask(ctx *gin.Context) {
	var req dto.CallAutoTaskOperateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.callAutoService.StartAutoTask(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "启动自动外呼任务失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// StopAutoTask 结束自动外呼任务。
func (c *CallAutoController) StopAutoTask(ctx *gin.Context) {
	var req dto.CallAutoTaskOperateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.callAutoService.StopAutoTask(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "结束自动外呼任务失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// PauseAutoTask 暂停自动外呼任务。
func (c *CallAutoController) PauseAutoTask(ctx *gin.Context) {
	var req dto.CallAutoTaskPauseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.callAutoService.PauseAutoTask(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "暂停自动外呼任务失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ImportAutoTaskFileTel 导入自动外呼任务号码。
func (c *CallAutoController) ImportAutoTaskFileTel(ctx *gin.Context) {
	var req dto.CallAutoImportTaskFileTelRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.callAutoService.ImportAutoTaskFileTel(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "导入自动外呼任务号码失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAutoTaskFile 获取任务批次信息。
func (c *CallAutoController) GetAutoTaskFile(ctx *gin.Context) {
	var req dto.CallAutoGetTaskFileRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.callAutoService.GetAutoTaskFile(ctx.Request.Context(), &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取任务批次信息失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
