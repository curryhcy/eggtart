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

type RoleController struct {
	roleService service.RoleService
}

func NewRoleController() *RoleController {
	return &RoleController{
		roleService: service.GetRoleService(),
	}
}

// GetRoles 获取所有角色
func (c *RoleController) GetRoles(ctx *gin.Context) {
	roles, err := c.roleService.FindAll()
	if err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "获取角色列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(roles))
}

// GetRoleByID 根据ID获取角色
func (c *RoleController) GetRoleByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的角色ID"))
		return
	}
	role, err := c.roleService.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(404, "角色不存在"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(role))
}

// CreateRole 创建角色
func (c *RoleController) CreateRole(ctx *gin.Context) {
	var role model.Role
	if err := ctx.ShouldBindJSON(&role); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "请求参数错误"))
		return
	}
	if err := c.roleService.Create(&role); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "创建角色失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(role))
}

// UpdateRole 更新角色
func (c *RoleController) UpdateRole(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的角色ID"))
		return
	}
	var role model.Role
	if err := ctx.ShouldBindJSON(&role); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "请求参数错误"))
		return
	}
	role.ID = uint(id)
	if err := c.roleService.Update(&role); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "更新角色失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(role))
}

// DeleteRole 删除角色
func (c *RoleController) DeleteRole(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的角色ID"))
		return
	}
	if err := c.roleService.Delete(uint(id)); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "删除角色失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
