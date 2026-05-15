package controller

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CustomerServiceRuleController struct {
	ruleService service.CustomerServiceRuleService
}

func NewCustomerServiceRuleController() *CustomerServiceRuleController {
	return &CustomerServiceRuleController{
		ruleService: service.GetCustomerServiceRuleService(),
	}
}

// List 自动分单规则分页列表，支持名称搜索
func (c *CustomerServiceRuleController) List(ctx *gin.Context) {
	var req dto.CustomerServiceRuleListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		if err2 := ctx.ShouldBindJSON(&req); err2 != nil {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
			return
		}
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	list, total, err := c.ruleService.List(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "CustomerServiceRule List failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询规则列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.PageResp[dto.CustomerServiceRuleListItem]{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}))
}

// Detail 规则详情
func (c *CustomerServiceRuleController) Detail(ctx *gin.Context) {
	idStr := strings.TrimSpace(ctx.Query("id"))
	if idStr == "" {
		idStr = strings.TrimSpace(ctx.Param("id"))
	}
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效ID"))
		return
	}

	data, err := c.ruleService.GetByID(ctx.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "CustomerServiceRule Detail failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询规则详情失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

// Create 新增规则
func (c *CustomerServiceRuleController) Create(ctx *gin.Context) {
	var req dto.CustomerServiceRuleCreateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	data, err := c.ruleService.Create(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "CustomerServiceRule Create failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

// Update 编辑规则
func (c *CustomerServiceRuleController) Update(ctx *gin.Context) {
	var req dto.CustomerServiceRuleSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.ID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "id 不能为空"))
		return
	}
	data, err := c.ruleService.Update(ctx.Request.Context(), req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "CustomerServiceRule Update failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

// Delete 删除规则
func (c *CustomerServiceRuleController) Delete(ctx *gin.Context) {
	var req dto.CustomerServiceRuleDeleteReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.ID == 1 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "默认规则不能删除"))
		return
	}
	if err := c.ruleService.Delete(ctx.Request.Context(), req.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "CustomerServiceRule Delete failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// ChangeStatus 切换规则启用状态（0-禁用 1-启用）
func (c *CustomerServiceRuleController) ChangeStatus(ctx *gin.Context) {
	var req dto.CustomerServiceRuleChangeStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	data, err := c.ruleService.ChangeStatus(ctx.Request.Context(), req)
	if err != nil {
		if strings.Contains(err.Error(), "规则不存在") {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "CustomerServiceRule ChangeStatus failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

// Copy 复制规则
func (c *CustomerServiceRuleController) Copy(ctx *gin.Context) {
	var req dto.CustomerServiceRuleCopyReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	data, err := c.ruleService.Copy(ctx.Request.Context(), req.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "CustomerServiceRule Copy failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

// UpdatePriority 调整优先级；若传入的 priority 与表中 id=1 默认规则当前 priority 相同，则改为全表最大 priority+1（置底）
func (c *CustomerServiceRuleController) UpdatePriority(ctx *gin.Context) {
	var req dto.CustomerServiceRulePriorityReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ruleService.UpdatePriority(ctx.Request.Context(), req.ID, req.Priority); err != nil {
		logger.Errorf(ctx, "CustomerServiceRule UpdatePriority failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// BatchEnable 批量启用
func (c *CustomerServiceRuleController) BatchEnable(ctx *gin.Context) {
	var req dto.CustomerServiceRuleBatchActionReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ruleService.BatchEnable(ctx.Request.Context(), req.IDs); err != nil {
		logger.Errorf(ctx, "CustomerServiceRule BatchEnable failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// BatchDisable 批量禁用
func (c *CustomerServiceRuleController) BatchDisable(ctx *gin.Context) {
	var req dto.CustomerServiceRuleBatchActionReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ruleService.BatchDisable(ctx.Request.Context(), req.IDs); err != nil {
		logger.Errorf(ctx, "CustomerServiceRule BatchDisable failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// BatchDelete 批量删除
func (c *CustomerServiceRuleController) BatchDelete(ctx *gin.Context) {
	var req dto.CustomerServiceRuleBatchActionReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ruleService.BatchDelete(ctx.Request.Context(), req.IDs); err != nil {
		logger.Errorf(ctx, "CustomerServiceRule BatchDelete failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// DispatchUsers 获取分单可选用户列表（角色编码：secondLineSeat、exkfgl）；分页 page、pageSize；keyword 可选，模糊匹配用户名/昵称/手机号
func (c *CustomerServiceRuleController) DispatchUsers(ctx *gin.Context) {
	var req dto.CustomerServiceRuleDispatchUsersReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	items, total, err := c.ruleService.GetDispatchUsers(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "CustomerServiceRule DispatchUsers failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.PageResp[dto.UserSearchItem]{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}))
}
