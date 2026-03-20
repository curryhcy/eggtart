package controller

import (
	"net/http"
	"strconv"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"

	"github.com/gin-gonic/gin"
)

// AgentProfileController 坐席档案控制器
type AgentProfileController struct {
	agentProfileService service.AgentProfileService
}

// NewAgentProfileController 创建坐席档案控制器
func NewAgentProfileController() *AgentProfileController {
	return &AgentProfileController{
		agentProfileService: service.GetAgentProfileService(),
	}
}

// GetByUserID 根据用户ID获取坐席档案
// @Summary 获取坐席档案
// @Description 根据用户ID获取坐席档案信息
// @Tags 坐席档案
// @Accept json
// @Produce json
// @Param user_id query int true "用户ID"
// @Success 200 {object} dto.Response{data=dto.AgentProfileResp}
// @Router /api/agent-profile [get]
func (c *AgentProfileController) GetByUserID(ctx *gin.Context) {
	userIDStr := ctx.Query("user_id")
	if userIDStr == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户ID不能为空"))
		return
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户ID格式错误"))
		return
	}

	resp, err := c.agentProfileService.GetByUserID(ctx, uint(userID))
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// List 获取坐席档案列表
// @Summary 坐席档案列表
// @Description 获取坐席档案列表，支持分页和筛选
// @Tags 坐席档案
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Param user_id query int false "用户ID"
// @Param username query string false "用户名"
// @Param nickname query string false "昵称"
// @Param accept_order_switch query int false "接单开关 0=关闭 1=开启"
// @Success 200 {object} dto.Response{data=dto.AgentProfileListResp}
// @Router /api/agent-profile/list [get]
func (c *AgentProfileController) List(ctx *gin.Context) {
	var req dto.AgentProfileQueryReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	resp, err := c.agentProfileService.List(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// CreateOrUpdate 创建或更新坐席档案
// @Summary 更新坐席档案
// @Description 创建或更新坐席档案信息
// @Tags 坐席档案
// @Accept json
// @Produce json
// @Param request body dto.AgentProfileUpdateReq true "更新请求"
// @Success 200 {object} dto.Response
// @Router /api/agent-profile [put]
func (c *AgentProfileController) CreateOrUpdate(ctx *gin.Context) {
	var req dto.AgentProfileUpdateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 获取当前用户ID
	operatorID := ctx.GetUint("user_id")

	if err := c.agentProfileService.CreateOrUpdate(ctx, req, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// BatchUpdate 批量更新坐席档案
// @Summary 批量更新坐席档案
// @Description 批量更新多个用户的坐席档案
// @Tags 坐席档案
// @Accept json
// @Produce json
// @Param request body dto.BatchAgentProfileUpdateReq true "批量更新请求"
// @Success 200 {object} dto.Response
// @Router /api/agent-profile/batch [put]
func (c *AgentProfileController) BatchUpdate(ctx *gin.Context) {
	var req struct {
		UserIDs []uint `json:"user_ids" binding:"required"`
		dto.AgentProfileUpdateReq
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 获取当前用户ID
	operatorID := ctx.GetUint("user_id")

	if err := c.agentProfileService.BatchUpdate(ctx, req.UserIDs, req.AgentProfileUpdateReq, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// GetMyProfile 获取当前用户的坐席档案
// @Summary 获取我的坐席档案
// @Description 获取当前登录用户的坐席档案
// @Tags 坐席档案
// @Accept json
// @Produce json
// @Success 200 {object} dto.Response{data=dto.AgentProfileResp}
// @Router /api/agent-profile/me [get]
func (c *AgentProfileController) GetMyProfile(ctx *gin.Context) {
	userID := ctx.GetUint("user_id")
	if userID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}

	resp, err := c.agentProfileService.GetByUserID(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// UpdateMyProfile 更新当前用户的坐席档案
// @Summary 更新我的坐席档案
// @Description 更新当前登录用户的坐席档案
// @Tags 坐席档案
// @Accept json
// @Produce json
// @Param request body dto.AgentProfileUpdateReq true "更新请求"
// @Success 200 {object} dto.Response
// @Router /api/agent-profile/me [put]
func (c *AgentProfileController) UpdateMyProfile(ctx *gin.Context) {
	userID := ctx.GetUint("user_id")
	if userID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}

	var req dto.AgentProfileUpdateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	req.UserID = userID

	if err := c.agentProfileService.CreateOrUpdate(ctx, req, userID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
