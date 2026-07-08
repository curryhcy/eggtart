package controller

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

// buildLogContext 构建日志上下文
func (c *TicketController) buildLogContext(ctx *gin.Context) *gormplugin.LogContext {
	return &gormplugin.LogContext{
		OperatorID:    uint64(ctx.GetUint("user_id")),
		OperatorName:  ctx.GetString("username"),
		IPAddress:     ctx.ClientIP(),
		UserAgent:     ctx.Request.UserAgent(),
		RequestURL:    ctx.Request.URL.Path,
		RequestMethod: ctx.Request.Method,
	}
}

// Create 创建工单
func (c *TicketController) Create(ctx *gin.Context) {
	var req dto.CreateTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 从上下文获取当前用户信息
	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.Create(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// CheckExist 查询工单是否存在
func (c *TicketController) CheckExist(ctx *gin.Context) {
	var req dto.CheckTicketExistReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.ticketService.CheckExist(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// List 工单列表
func (c *TicketController) List(ctx *gin.Context) {
	var req dto.TicketListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 获取当前用户信息
	userID := ctx.GetUint("user_id")
	username := ctx.GetString("username")

	resp, err := c.ticketService.List(ctx, req, userID, username)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Link 关联投保人
func (c *TicketController) Link(ctx *gin.Context) {
	var req dto.LinkTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Link(contextWithLog, req, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Unlink 解除关联投保人
func (c *TicketController) Unlink(ctx *gin.Context) {
	var req dto.UnlinkTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Unlink(contextWithLog, req, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Collect 收藏工单
func (c *TicketController) Collect(ctx *gin.Context) {
	var req dto.CollectTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Collect(contextWithLog, req, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Uncollect 取消收藏工单
func (c *TicketController) Uncollect(ctx *gin.Context) {
	var req dto.UncollectTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Uncollect(contextWithLog, req, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Export 导出工单列表
func (c *TicketController) Export(ctx *gin.Context) {
	var req dto.TicketListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 获取当前用户信息
	userID := ctx.GetUint("user_id")
	username := ctx.GetString("username")

	fileName, content, err := c.ticketService.ExportList(ctx, req, userID, username)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	escapedFileName := strings.ReplaceAll(url.QueryEscape(fileName), "+", "%20")
	ctx.Header("Content-Type", "text/csv; charset=utf-8")
	ctx.Header("Content-Disposition", "attachment; filename*=UTF-8''"+escapedFileName)
	ctx.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}

// Detail 工单详情
func (c *TicketController) Detail(ctx *gin.Context) {
	var req dto.TicketDetailReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.ticketService.Detail(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// DetailByMainID 根据主通话ID查询工单详情
func (c *TicketController) DetailByMainID(ctx *gin.Context) {
	var req dto.TicketDetailByMainIDReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}
	if req.MainID == "" {
		req.MainID = ctx.Query("main_id")
	}
	if req.MainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId不能为空"))
		return
	}

	resp, err := c.ticketService.DetailByMainID(ctx, req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Update 修改工单
func (c *TicketController) Update(ctx *gin.Context) {
	var req dto.UpdateTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Update(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Handover 交接工单
func (c *TicketController) Handover(ctx *gin.Context) {
	var req dto.HandoverTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.Handover(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Activate 激活工单
func (c *TicketController) Activate(ctx *gin.Context) {
	var req dto.ActivateTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.Activate(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Close 关闭工单
func (c *TicketController) Close(ctx *gin.Context) {
	var req dto.CloseTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.Close(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Suspend 挂起工单
func (c *TicketController) Suspend(ctx *gin.Context) {
	var req dto.SuspendTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.Suspend(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Unsuspend 解除挂起
func (c *TicketController) Unsuspend(ctx *gin.Context) {
	var req dto.UnsuspendTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.Unsuspend(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Resume 恢复工单
func (c *TicketController) Resume(ctx *gin.Context) {
	var req dto.ResumeTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Resume(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// AppendFeedback 追加反馈
func (c *TicketController) AppendFeedback(ctx *gin.Context) {
	var req dto.AppendFeedbackReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.AppendFeedback(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Urge 催单
func (c *TicketController) Urge(ctx *gin.Context) {
	var req dto.UrgeTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Urge(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Assign 分配工单
func (c *TicketController) Assign(ctx *gin.Context) {
	var req dto.AssignTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Assign(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// BatchAssign 批量分配工单
func (c *TicketController) BatchAssign(ctx *gin.Context) {
	var req dto.BatchAssignTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.BatchAssign(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// BatchAssignV2 批量分配工单（v2，支持多坐席平均分配）
func (c *TicketController) BatchAssignV2(ctx *gin.Context) {
	var req dto.BatchAssignV2TicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.ticketService.BatchAssignV2(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Transfer 转分配工单
func (c *TicketController) Transfer(ctx *gin.Context) {
	var req dto.TransferTicketReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.ticketService.Transfer(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// EggtartTicketReply eggtart 工单回复，调用 milktea 系统推送微信/飞书。
func (c *TicketController) EggtartTicketReply(ctx *gin.Context) {
	var req dto.EggtartTicketReplyReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.ticketService.EggtartTicketReply(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
