package controller

import (
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/middleware"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"

	"github.com/gin-gonic/gin"
)

// TicketMonitorController 工单监控看板控制器。
type TicketMonitorController struct {
	monitorService service.TicketMonitorService
}

// NewTicketMonitorController 创建工单监控看板控制器。
func NewTicketMonitorController() *TicketMonitorController {
	return &TicketMonitorController{
		monitorService: service.GetTicketMonitorService(),
	}
}

// GetDashboard 获取工单监控看板汇总数据。
func (c *TicketMonitorController) GetDashboard(ctx *gin.Context) {
	currentUserID := middleware.GetUserID(ctx)
	resp, err := c.monitorService.GetDashboard(ctx.Request.Context(), currentUserID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ListAgents 获取座席监控详情列表。
func (c *TicketMonitorController) ListAgents(ctx *gin.Context) {
	var req dto.TicketMonitorAgentListQuery
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.monitorService.ListAgents(ctx.Request.Context(), middleware.GetUserID(ctx), req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
