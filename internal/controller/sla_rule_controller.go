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

type SlaRuleController struct {
	slaRuleService service.SlaRuleService
}

func NewSlaRuleController() *SlaRuleController {
	return &SlaRuleController{
		slaRuleService: service.GetSlaRuleService(),
	}
}

func (c *SlaRuleController) List(ctx *gin.Context) {
	var req dto.SlaRuleListReq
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
	list, total, err := c.slaRuleService.List(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "SlaRule List failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.PageResp[dto.SlaRuleListItem]{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}))
}

func (c *SlaRuleController) Detail(ctx *gin.Context) {
	id, err := strconv.ParseUint(strings.TrimSpace(ctx.Query("id")), 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效ID"))
		return
	}
	data, err := c.slaRuleService.GetByID(ctx.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "SlaRule Detail failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询规则详情失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

func (c *SlaRuleController) Create(ctx *gin.Context) {
	var req dto.SlaRuleCreateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	data, err := c.slaRuleService.Create(ctx.Request.Context(), req, ctx.GetUint("user_id"))
	if err != nil {
		logger.Errorf(ctx, "SlaRule Create failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

func (c *SlaRuleController) Update(ctx *gin.Context) {
	var req dto.SlaRuleUpdateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.ID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "id 不能为空"))
		return
	}
	data, err := c.slaRuleService.Update(ctx.Request.Context(), req, ctx.GetUint("user_id"))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "SlaRule Update failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

func (c *SlaRuleController) ChangeStatus(ctx *gin.Context) {
	var req dto.SlaRuleChangeStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	data, err := c.slaRuleService.ChangeStatus(ctx.Request.Context(), req, ctx.GetUint("user_id"))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "规则不存在"))
			return
		}
		logger.Errorf(ctx, "SlaRule ChangeStatus failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(data))
}

func (c *SlaRuleController) SwapPriority(ctx *gin.Context) {
	var req dto.SlaRuleSwapPriorityReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.slaRuleService.SwapPriority(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		logger.Errorf(ctx, "SlaRule SwapPriority failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *SlaRuleController) ConditionOptions(ctx *gin.Context) {
	resp, err := c.slaRuleService.ConditionOptions(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, "SlaRule ConditionOptions failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询 SLA 条件选项失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
