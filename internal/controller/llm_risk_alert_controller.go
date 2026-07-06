package controller

import (
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type LLMRiskAlertController struct{}

func NewLLMRiskAlertController() *LLMRiskAlertController { return &LLMRiskAlertController{} }

func (c *LLMRiskAlertController) List(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}
	var req dto.LLMRiskAlertListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := service.GetLLMRiskAlertService().List(ctx.Request.Context(), claims.UserID, req)
	if err != nil {
		logger.Errorf(ctx, "查询外溢风险预警失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
