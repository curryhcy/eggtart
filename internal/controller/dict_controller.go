package controller

import (
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"

	"github.com/gin-gonic/gin"
)

// DictController 字典控制器
type DictController struct {
	dictService service.DictService
}

// NewDictController 创建字典控制器
func NewDictController() *DictController {
	return &DictController{
		dictService: service.GetDictService(),
	}
}

// TypeList 获取字典类型列表
func (c *DictController) TypeList(ctx *gin.Context) {
	resp, err := c.dictService.ListTypes(ctx)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Data 获取字典数据
func (c *DictController) Data(ctx *gin.Context) {
	var req dto.DictDataReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.dictService.GetDictData(ctx, req.DictKey, req.Group)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Cascade 获取级联字典
func (c *DictController) Cascade(ctx *gin.Context) {
	var req dto.DictCascadeReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.dictService.GetCascadeData(ctx, req.ParentKey, req.ChildKey)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
