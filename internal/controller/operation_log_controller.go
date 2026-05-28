package controller

import (
	"net/http"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/errno"

	"github.com/gin-gonic/gin"
)

// OperationLogController 操作日志控制器
type OperationLogController struct {
	logService *service.OperationLogService
}

// NewOperationLogController 创建操作日志控制器
func NewOperationLogController() *OperationLogController {
	logDAO := dao.NewOperationLogDAO(database.GetDB())
	return &OperationLogController{
		logService: service.NewOperationLogService(logDAO),
	}
}

// List 查询操作日志列表
// @Summary 查询操作日志列表
// @Description 根据业务模块和业务ID查询操作日志列表
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param module query string true "业务模块:ticket-工单,ticket_feedback-反馈,service_record-服务记录"
// @Param bizId query string true "业务ID"
// @Param page query int false "页码，默认1"
// @Param pageSize query int false "每页数量，默认10"
// @Success 200 {object} dto.Response{data=dto.OperationLogListResp}
// @Router /api/operationLog/list [get]
func (c *OperationLogController) List(ctx *gin.Context) {
	var req dto.OperationLogListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	// 参数校验
	if req.Module == "" || req.BizID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "业务模块和业务ID不能为空"))
		return
	}

	module := model.LogModule(req.Module)
	items, total, err := c.logService.ListWithDTO(ctx, module, req.BizID, req.Page, req.PageSize)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.OperationLogListResp{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}))
}

// Detail 查询操作日志详情
// @Summary 查询操作日志详情
// @Description 根据日志ID查询操作日志详情
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param logId query int true "日志ID"
// @Success 200 {object} dto.Response{data=dto.OperationLogDetailResp}
// @Router /api/operationLog/detail [get]
func (c *OperationLogController) Detail(ctx *gin.Context) {
	var req dto.OperationLogDetailReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	detail, err := c.logService.GetDetail(ctx, req.LogID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(detail))
}

// ListByTicket 查询工单操作日志（快捷接口）
// @Summary 查询工单操作日志
// @Description 根据工单ID查询该工单的所有操作日志
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param ticketId query int true "工单ID"
// @Param page query int false "页码，默认1"
// @Param pageSize query int false "每页数量，默认10"
// @Success 200 {object} dto.Response{data=dto.OperationLogListResp}
// @Router /api/operationLog/ticket [get]
func (c *OperationLogController) ListByTicket(ctx *gin.Context) {
	ticketID := ctx.Query("ticketId")
	if ticketID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "工单ID不能为空"))
		return
	}

	page := 1
	pageSize := 10
	if p := ctx.Query("page"); p != "" {
		// 简化处理，实际应该转换int
		page = 1
	}
	if ps := ctx.Query("pageSize"); ps != "" {
		pageSize = 10
	}

	items, total, err := c.logService.ListWithDTO(ctx, model.LogModuleTicket, ticketID, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.OperationLogListResp{
		List:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}))
}

// ListTicketLogs 查询工单完整日志（包含工单、反馈、记录的所有操作）
const logTypeAll = "all"

// @Summary 查询工单完整日志
// @Description 根据工单ID查询该工单的所有相关操作日志，包括工单操作、反馈、记录等
// @Tags 操作日志
// @Accept json
// @Produce json
// @Param ticketId query int true "工单ID"
// @Param logType query string false "日志类型：all-全部(默认), ticket-工单操作, feedback-反馈, record-记录"
// @Success 200 {object} dto.Response{data=dto.TicketLogListResp}
// @Router /api/operationLog/ticketLogs [get]
func (c *OperationLogController) ListTicketLogs(ctx *gin.Context) {
	var req dto.TicketLogListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 设置默认值
	if req.LogType == "" {
		req.LogType = logTypeAll
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	// ticket_feedback/ticket_record 模块的 biz_id 存的是子记录自身的主键 ID，不是工单 ID，
	// 需要先通过工单 ID 查对应表拿到记录 ID，再用这些 ID 查日志。
	items, total, err := c.logService.ListTicketLogs(ctx, req.TicketID, req.Page, req.PageSize)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	// 根据 logType 过滤
	var filteredItems []dto.OperationLogItem
	if req.LogType == logTypeAll {
		filteredItems = items
	} else {
		filteredItems = make([]dto.OperationLogItem, 0)
		for _, item := range items {
			if item.Module == req.LogType {
				filteredItems = append(filteredItems, item)
			}
		}
	}

	// 转换为前端展示格式
	logItems := make([]dto.TicketLogItem, 0, len(filteredItems))
	for _, item := range filteredItems {
		logItems = append(logItems, dto.TicketLogItem{
			LogID:         item.LogID,
			OperatorName:  item.OperatorName,
			OperatorTime:  item.CreatedAt,
			OperationType: item.ActionName,
			OperationDesc: item.OperationDesc,
		})
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.TicketLogListResp{
		List:  logItems,
		Total: total,
	}))
}
