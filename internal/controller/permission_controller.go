package controller

import (
	"lighthouse-backend/internal/dto"
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/service"
	"lighthouse-backend/pkg/logger"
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
	permissions, err := c.permissionService.FindAll()
	if err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "获取权限列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permissions))
}

// GetPermissionByID 根据ID获取权限
func (c *PermissionController) GetPermissionByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的权限ID"))
		return
	}
	permission, err := c.permissionService.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(404, "权限不存在"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permission))
}

// CreatePermission 创建权限
func (c *PermissionController) CreatePermission(ctx *gin.Context) {
	var permission model.Permission
	if err := ctx.ShouldBindJSON(&permission); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "请求参数错误"))
		return
	}
	if err := c.permissionService.Create(&permission); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "创建权限失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permission))
}

// UpdatePermission 更新权限
func (c *PermissionController) UpdatePermission(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的权限ID"))
		return
	}
	var permission model.Permission
	if err := ctx.ShouldBindJSON(&permission); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "请求参数错误"))
		return
	}
	permission.ID = uint(id)
	if err := c.permissionService.Update(&permission); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "更新权限失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(permission))
}

// DeletePermission 删除权限
func (c *PermissionController) DeletePermission(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的权限ID"))
		return
	}
	if err := c.permissionService.Delete(uint(id)); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "删除权限失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
