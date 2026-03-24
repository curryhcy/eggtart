package controller

import (
	"io"
	"net/http"
	"strings"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

// InternalMessageController 站内信轮询控制器
type InternalMessageController struct {
	svc service.InternalMessageService
}

func NewInternalMessageController() *InternalMessageController {
	return &InternalMessageController{svc: service.GetInternalMessageService()}
}

// Poll 轮询+心跳+领取待播报消息
func (c *InternalMessageController) Poll(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.InternalMessagePollReq
	if err := ctx.ShouldBindJSON(&req); err != nil && err != io.EOF {
		logger.Errorf(ctx, "InternalMessage Poll 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.svc.Poll(ctx.Request.Context(), uint64(claims.UserID), req)
	if err != nil {
		logger.Errorf(ctx, "InternalMessage Poll 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询站内信失败"))
		return
	}
	if resp == nil {
		resp = &dto.InternalMessagePollResp{Online: true, Items: []dto.InternalMessageItem{}}
	}
	if resp.Items == nil {
		resp.Items = []dto.InternalMessageItem{}
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Ack 播报确认
func (c *InternalMessageController) Ack(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.InternalMessageAckReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "InternalMessage Ack 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.DeliveryID = strings.TrimSpace(req.DeliveryID)
	if req.DeliveryID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "deliveryId 不能为空"))
		return
	}

	if err := c.svc.Ack(ctx.Request.Context(), uint64(claims.UserID), req.DeliveryID); err != nil {
		logger.Errorf(ctx, "InternalMessage Ack 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// MockBroadcast 创建一条 mock 广播消息用于联调测试
func (c *InternalMessageController) MockBroadcast(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.InternalMessageMockBroadcastReq
	if err := ctx.ShouldBindJSON(&req); err != nil && err != io.EOF {
		logger.Errorf(ctx, "InternalMessage MockBroadcast 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.svc.MockBroadcast(ctx.Request.Context(), uint64(claims.UserID), claims.Username, req)
	if err != nil {
		logger.Errorf(ctx, "InternalMessage MockBroadcast 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "创建测试广播失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
