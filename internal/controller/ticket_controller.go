package controller

import (
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// TicketController 工单控制器
type TicketController struct {
	ticketService service.TicketService
}

// NewTicketController 创建工单控制器
func NewTicketController() *TicketController {
	return &TicketController{
		ticketService: service.GetTicketService(),
	}
}

// Create 创建工单
func (c *TicketController) Create(ctx *gin.Context) {
	var req dto.CreateTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	// 从上下文获取当前用户信息
	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	resp, err := c.ticketService.Create(ctx, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// CheckExist 查询工单是否存在
func (c *TicketController) CheckExist(ctx *gin.Context) {
	var req dto.CheckTicketExistReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	resp, err := c.ticketService.CheckExist(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// List 工单列表
func (c *TicketController) List(ctx *gin.Context) {
	var req dto.TicketListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	resp, err := c.ticketService.List(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Detail 工单详情
func (c *TicketController) Detail(ctx *gin.Context) {
	var req dto.TicketDetailReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	resp, err := c.ticketService.Detail(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Update 修改工单
func (c *TicketController) Update(ctx *gin.Context) {
	var req dto.UpdateTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")

	if err := c.ticketService.Update(ctx, req, operator); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Close 关闭工单
func (c *TicketController) Close(ctx *gin.Context) {
	var req dto.CloseTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	if err := c.ticketService.Close(ctx, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Suspend 挂起工单
func (c *TicketController) Suspend(ctx *gin.Context) {
	var req dto.SuspendTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	if err := c.ticketService.Suspend(ctx, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Unsuspend 解除挂起
func (c *TicketController) Unsuspend(ctx *gin.Context) {
	var req dto.UnsuspendTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	if err := c.ticketService.Unsuspend(ctx, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Resume 恢复工单
func (c *TicketController) Resume(ctx *gin.Context) {
	var req dto.ResumeTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	if err := c.ticketService.Resume(ctx, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// AppendFeedback 追加反馈
func (c *TicketController) AppendFeedback(ctx *gin.Context) {
	var req dto.AppendFeedbackReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	if err := c.ticketService.AppendFeedback(ctx, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Assign 分配工单
func (c *TicketController) Assign(ctx *gin.Context) {
	var req dto.AssignTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	if err := c.ticketService.Assign(ctx, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// BatchAssign 批量分配工单
func (c *TicketController) BatchAssign(ctx *gin.Context) {
	var req dto.BatchAssignTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	resp, err := c.ticketService.BatchAssign(ctx, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Transfer 转分配工单
func (c *TicketController) Transfer(ctx *gin.Context) {
	var req dto.TransferTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	if err := c.ticketService.Transfer(ctx, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
