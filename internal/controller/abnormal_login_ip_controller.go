package controller

import (
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

type AbnormalLoginIPController struct {
	service service.AbnormalLoginIPService
}

func NewAbnormalLoginIPController() *AbnormalLoginIPController {
	return &AbnormalLoginIPController{service: service.GetAbnormalLoginIPService()}
}

func (c *AbnormalLoginIPController) List(ctx *gin.Context) {
	var req dto.AbnormalLoginIPListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := c.service.List(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "查询异常登录IP记录失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询异常登录IP记录失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
