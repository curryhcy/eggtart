package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MilkTeaController struct {
	service service.MilkTeaService
}

func NewMilkTeaController() *MilkTeaController {
	return &MilkTeaController{service: service.GetMilkTeaService()}
}

func (c *MilkTeaController) ListMenu(ctx *gin.Context) {
	menu, err := c.service.ListMenu(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取菜单失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(menu))
}

func (c *MilkTeaController) PlaceOrder(ctx *gin.Context) {
	var req dto.MilkTeaOrderRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := c.service.PlaceOrder(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "下单失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
