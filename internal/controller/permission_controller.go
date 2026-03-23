package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PermissionController struct {
	permissionService service.PermissionService
}

func NewPermissionController() *PermissionController {
	return &PermissionController{
		permissionService: service.GetPermissionService(),
	}
}

// GetPermissions 获取所有权限
func (c *PermissionController) GetPermissions(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	permissions, err := c.permissionService.FindAll(reqCtx)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取权限列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permissions))
}

// GetPermissionByID 根据ID获取权限
func (c *PermissionController) GetPermissionByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的权限ID"))
		return
	}
	reqCtx := ctx.Request.Context()
	permission, err := c.permissionService.FindByID(reqCtx, uint(id))
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "权限不存在"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permission))
}

// CreatePermission 创建权限
func (c *PermissionController) CreatePermission(ctx *gin.Context) {
	var permission model.Permission
	if err := ctx.ShouldBindJSON(&permission); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	if err := c.permissionService.Create(reqCtx, &permission); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "创建权限失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permission))
}

// UpdatePermission 更新权限
func (c *PermissionController) UpdatePermission(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的权限ID"))
		return
	}
	var permission model.Permission
	if err := ctx.ShouldBindJSON(&permission); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	permission.ID = uint(id)
	reqCtx := ctx.Request.Context()
	if err := c.permissionService.Update(reqCtx, &permission); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "更新权限失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permission))
}

// DeletePermission 删除权限
func (c *PermissionController) DeletePermission(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的权限ID"))
		return
	}
	reqCtx := ctx.Request.Context()
	if err := c.permissionService.Delete(reqCtx, uint(id)); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "删除权限失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
