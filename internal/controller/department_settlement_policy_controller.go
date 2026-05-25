package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DepartmentSettlementPolicyController struct {
	service service.DepartmentSettlementPolicyService
}

func NewDepartmentSettlementPolicyController() *DepartmentSettlementPolicyController {
	return &DepartmentSettlementPolicyController{service: service.GetDepartmentSettlementPolicyService()}
}

func (c *DepartmentSettlementPolicyController) Create(ctx *gin.Context) {
	var req dto.DepartmentSettlementPolicyCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.OperatorID = currentUserID(ctx)
	req.OperatorName = currentUsername(ctx)

	resp, err := c.service.Create(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *DepartmentSettlementPolicyController) List(ctx *gin.Context) {
	var req dto.DepartmentSettlementPolicyListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.List(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取结算策略列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *DepartmentSettlementPolicyController) Detail(ctx *gin.Context) {
	id, ok := parseUintIDParam(ctx, "id")
	if !ok {
		return
	}

	resp, err := c.service.GetByID(ctx.Request.Context(), id)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "结算策略不存在"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *DepartmentSettlementPolicyController) Update(ctx *gin.Context) {
	id, ok := parseUintIDParam(ctx, "id")
	if !ok {
		return
	}

	var req dto.DepartmentSettlementPolicyUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.OperatorID = currentUserID(ctx)
	req.OperatorName = currentUsername(ctx)

	resp, err := c.service.Update(ctx.Request.Context(), id, req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *DepartmentSettlementPolicyController) Delete(ctx *gin.Context) {
	id, ok := parseUintIDParam(ctx, "id")
	if !ok {
		return
	}

	err := c.service.Delete(ctx.Request.Context(), id, currentUserID(ctx), currentUsername(ctx))
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "删除结算策略失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *DepartmentSettlementPolicyController) ListLogs(ctx *gin.Context) {
	id, ok := parseUintIDParam(ctx, "id")
	if !ok {
		return
	}

	var req dto.DepartmentSettlementPolicyLogListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.ListLogsByPolicyID(ctx.Request.Context(), id, req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取策略日志失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func parseUintIDParam(ctx *gin.Context, name string) (uint, bool) {
	idStr := ctx.Param(name)
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的ID"))
		return 0, false
	}
	return uint(id), true
}

func currentUserID(ctx *gin.Context) uint {
	if v, ok := ctx.Get("user_id"); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}

func currentUsername(ctx *gin.Context) string {
	if v, ok := ctx.Get("username"); ok {
		if name, ok := v.(string); ok {
			return name
		}
	}
	return ""
}
