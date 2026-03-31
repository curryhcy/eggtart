package controller

import (
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"

	"github.com/gin-gonic/gin"
)

// TicketRecordController 工单记录控制器
type TicketRecordController struct {
	recordService service.TicketRecordService
}

// NewTicketRecordController 创建工单记录控制器
func NewTicketRecordController() *TicketRecordController {
	return &TicketRecordController{
		recordService: service.GetTicketRecordService(),
	}
}

// buildLogContext 构建日志上下文
func (c *TicketRecordController) buildLogContext(ctx *gin.Context) *gormplugin.LogContext {
	return &gormplugin.LogContext{
		OperatorID:    uint64(ctx.GetUint("user_id")),
		OperatorName:  ctx.GetString("username"),
		IPAddress:     ctx.ClientIP(),
		UserAgent:     ctx.Request.UserAgent(),
		RequestURL:    ctx.Request.URL.Path,
		RequestMethod: ctx.Request.Method,
	}
}

// Create 创建工单记录
func (c *TicketRecordController) Create(ctx *gin.Context) {
	var req dto.CreateTicketRecordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.recordService.Create(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// List 工单记录列表
func (c *TicketRecordController) List(ctx *gin.Context) {
	var req dto.TicketRecordListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.recordService.List(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Update 更新工单记录
func (c *TicketRecordController) Update(ctx *gin.Context) {
	var req dto.UpdateTicketRecordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.recordService.Update(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Delete 删除工单记录
func (c *TicketRecordController) Delete(ctx *gin.Context) {
	var req dto.DeleteTicketRecordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.recordService.Delete(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
