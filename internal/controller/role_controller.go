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
	reqCtx := ctx.Request.Context()
	roles, err := c.roleService.FindAll(reqCtx)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取角色列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(roles))
}

// GetRoleByID 根据ID获取角色
func (c *RoleController) GetRoleByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的角色ID"))
		return
	}
	reqCtx := ctx.Request.Context()
	role, err := c.roleService.FindByID(reqCtx, uint(id))
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "角色不存在"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(role))
}

// CreateRole 创建角色
func (c *RoleController) CreateRole(ctx *gin.Context) {
	var role dto.CreateRoleRequest
	if err := ctx.ShouldBindJSON(&role); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	if err := c.roleService.Create(reqCtx, role); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "创建角色失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(role))
}

// UpdateRole 更新角色
func (c *RoleController) UpdateRole(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的角色ID"))
		return
	}
	var role dto.UpdateRoleRequest
	if err := ctx.ShouldBindJSON(&role); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	role.ID = int(id)
	reqCtx := ctx.Request.Context()
	if err := c.roleService.Update(reqCtx, role); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "更新角色失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(role))
}

// DeleteRole 删除角色
func (c *RoleController) DeleteRole(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的角色ID"))
		return
	}
	reqCtx := ctx.Request.Context()
	if err := c.roleService.Delete(reqCtx, uint(id)); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "删除角色失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
