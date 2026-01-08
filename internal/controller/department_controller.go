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

type DepartmentController struct {
	departmentService service.DepartmentService
}

func NewDepartmentController() *DepartmentController {
	return &DepartmentController{
		departmentService: service.GetDepartmentService(),
	}
}

// GetDepartments 获取所有部门
func (c *DepartmentController) GetDepartments(ctx *gin.Context) {
	departments, err := c.departmentService.FindAll()
	if err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "获取部门列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(departments))
}

// GetDepartmentByID 根据ID获取部门
func (c *DepartmentController) GetDepartmentByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的部门ID"))
		return
	}
	department, err := c.departmentService.FindByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse(404, "部门不存在"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(department))
}

// CreateDepartment 创建部门
func (c *DepartmentController) CreateDepartment(ctx *gin.Context) {
	var department model.Department
	if err := ctx.ShouldBindJSON(&department); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "请求参数错误"))
		return
	}
	if err := c.departmentService.Create(&department); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "创建部门失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(department))
}

// UpdateDepartment 更新部门
func (c *DepartmentController) UpdateDepartment(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的部门ID"))
		return
	}
	var department model.Department
	if err := ctx.ShouldBindJSON(&department); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "请求参数错误"))
		return
	}
	department.ID = uint(id)
	if err := c.departmentService.Update(&department); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "更新部门失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(department))
}

// DeleteDepartment 删除部门
func (c *DepartmentController) DeleteDepartment(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的部门ID"))
		return
	}
	if err := c.departmentService.Delete(uint(id)); err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "删除部门失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
