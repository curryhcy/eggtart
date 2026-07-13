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

type DepartmentController struct {
	departmentService        service.DepartmentService
	departmentLoginIPService service.DepartmentLoginIPService
}

func NewDepartmentController() *DepartmentController {
	return &DepartmentController{
		departmentService:        service.GetDepartmentService(),
		departmentLoginIPService: service.NewDepartmentLoginIPService(),
	}
}

// GetDepartments 获取所有部门
func (c *DepartmentController) GetDepartments(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	departments, err := c.departmentService.FindAll(reqCtx)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取部门列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(departments))
}

// GetDepartmentByID 根据ID获取部门
func (c *DepartmentController) GetDepartmentByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的部门ID"))
		return
	}
	reqCtx := ctx.Request.Context()
	department, err := c.departmentService.FindByID(reqCtx, uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse(errno.ErrCodeNotFound, "部门不存在"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(department))
}

// CreateDepartment 创建部门
func (c *DepartmentController) CreateDepartment(ctx *gin.Context) {
	var department model.Department
	if err := ctx.ShouldBindJSON(&department); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	if err := c.departmentService.Create(reqCtx, &department); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "创建部门失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(department))
}

// UpdateDepartment 更新部门
func (c *DepartmentController) UpdateDepartment(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的部门ID"))
		return
	}
	var department model.Department
	if err := ctx.ShouldBindJSON(&department); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	department.ID = uint(id)
	reqCtx := ctx.Request.Context()
	if err := c.departmentService.Update(reqCtx, &department); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "更新部门失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(department))
}

// DeleteDepartment 删除部门
func (c *DepartmentController) DeleteDepartment(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的部门ID"))
		return
	}
	reqCtx := ctx.Request.Context()
	if err := c.departmentService.Delete(reqCtx, uint(id)); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "删除部门失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// GetDepartmentLoginIPs returns the exact login IP list configured for one department.
func (c *DepartmentController) GetDepartmentLoginIPs(ctx *gin.Context) {
	departmentID, ok := parseDepartmentID(ctx)
	if !ok {
		return
	}
	reqCtx := ctx.Request.Context()
	if _, err := c.departmentService.FindByID(reqCtx, departmentID); err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse(errno.ErrCodeNotFound, "部门不存在"))
		return
	}
	config, err := c.departmentLoginIPService.Get(reqCtx, departmentID)
	if err != nil {
		logger.Errorf(ctx, "查询部门登录IP配置失败: department_id=%d err=%v", departmentID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取部门登录IP配置失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(config))
}

// UpdateDepartmentLoginIPs creates or replaces one department's exact login IP list.
func (c *DepartmentController) UpdateDepartmentLoginIPs(ctx *gin.Context) {
	departmentID, ok := parseDepartmentID(ctx)
	if !ok {
		return
	}
	var req dto.DepartmentLoginIPRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	if _, err := c.departmentService.FindByID(reqCtx, departmentID); err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse(errno.ErrCodeNotFound, "部门不存在"))
		return
	}
	normalizedIPList, err := service.NormalizeDepartmentLoginIPList(req.IPList)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}
	config, err := c.departmentLoginIPService.Save(reqCtx, departmentID, normalizedIPList)
	if err != nil {
		logger.Errorf(ctx, "保存部门登录IP配置失败: department_id=%d err=%v", departmentID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "保存部门登录IP配置失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(config))
}

func parseDepartmentID(ctx *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的部门ID"))
		return 0, false
	}
	return uint(id), true
}
