package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ClinkController struct {
	clinkService service.ClinkService
}

func NewClinkController() *ClinkController {
	return &ClinkController{
		clinkService: service.GetClinkService(),
	}
}

// GetAuthToken 获取clink鉴权令牌
func (cc *ClinkController) GetAuthToken(ctx *gin.Context) {
	var req dto.GetClinkAuthTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.GetAuthToken(reqCtx, &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取鉴权令牌失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAgentToken 获取clink座席令牌
func (cc *ClinkController) GetAgentToken(ctx *gin.Context) {
	var req dto.GetClinkAgentTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.GetAgentToken(reqCtx, &req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取座席令牌失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ListQueues 获取队列列表
func (cc *ClinkController) ListQueues(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	resp, err := cc.clinkService.ListQueues(reqCtx)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取队列列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
