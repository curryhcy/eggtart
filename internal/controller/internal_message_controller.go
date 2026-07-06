package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const internalMessageStreamPushInterval = 5 * time.Second

// InternalMessageController 站内信轮询控制器
type InternalMessageController struct {
	svc               service.InternalMessageService
	departmentService service.DepartmentService
}

func NewInternalMessageController() *InternalMessageController {
	return &InternalMessageController{
		svc:               service.GetInternalMessageService(),
		departmentService: service.GetDepartmentService(),
	}
}

// Poll 轮询+心跳+领取待播报消息
func (c *InternalMessageController) Poll(ctx *gin.Context) {
	totalStart := time.Now()
	defer func() {
		logger.Infof(ctx, "InternalMessage Poll controller timing: total_ms=%d", time.Since(totalStart).Milliseconds())
	}()

	claimsStart := time.Now()
	claims, err := utils.ParseClaimsFromGin(ctx)
	claimsCost := time.Since(claimsStart)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	bindStart := time.Now()
	var req dto.InternalMessagePollReq
	if err := ctx.ShouldBindJSON(&req); err != nil && err != io.EOF {
		logger.Errorf(ctx, "InternalMessage Poll 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	bindCost := time.Since(bindStart)

	asyncStart := time.Now()
	c.svc.RecordPollLoginAsync(uint64(claims.UserID), claims.Username, ctx.ClientIP(), time.Now())
	asyncCost := time.Since(asyncStart)

	serviceStart := time.Now()
	resp, err := c.svc.Poll(ctx.Request.Context(), uint64(claims.UserID), req)
	serviceCost := time.Since(serviceStart)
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

	responseStart := time.Now()
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
	responseCost := time.Since(responseStart)

	logger.Infof(ctx,
		"InternalMessage Poll controller step timing: claims_ms=%d bind_ms=%d async_trigger_ms=%d service_ms=%d response_ms=%d items=%d",
		claimsCost.Milliseconds(),
		bindCost.Milliseconds(),
		asyncCost.Milliseconds(),
		serviceCost.Milliseconds(),
		responseCost.Milliseconds(),
		len(resp.Items),
	)
}

// Stream 登录后建立的站内信流式通知连接。
func (c *InternalMessageController) Stream(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	flusher, ok := ctx.Writer.(http.Flusher)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "当前连接不支持流式传输"))
		return
	}

	//if err := http.NewResponseController(ctx.Writer).SetWriteDeadline(time.Time{}); err != nil {
	//	logger.Errorf(ctx, "InternalMessage Stream clear write deadline failed: %v", err)
	//}

	ctx.Writer.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("X-Accel-Buffering", "no")
	ctx.Status(http.StatusOK)

	ctx.SSEvent("connected", dto.SuccessResponse(gin.H{
		"online":     true,
		"serverTime": time.Now().Format("2006-01-02 15:04:05"),
	}))
	flusher.Flush()

	streamCtx := ctx.Request.Context()
	pushTicker := time.NewTicker(internalMessageStreamPushInterval)
	defer pushTicker.Stop()

	events, unsubscribe := service.GetNotificationStreamHub().Subscribe(uint64(claims.UserID))
	defer unsubscribe()

	for {
		select {
		case <-streamCtx.Done():
			logger.Infof(ctx, "InternalMessage Stream closed: user_id=%d", claims.UserID)
			return
		case event := <-events:
			ctx.SSEvent(event.Type, dto.SuccessResponse(gin.H{
				"type":      event.Type,
				"data":      event.Data,
				"createdAt": event.CreatedAt,
			}))
			flusher.Flush()
		case <-pushTicker.C:
			ctx.SSEvent("heartbeat", dto.SuccessResponse(gin.H{
				"type":       "heartbeat",
				"online":     true,
				"serverTime": time.Now().Format("2006-01-02 15:04:05"),
			}))
			flusher.Flush()
		}
	}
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

// AckAll 将当前登录人的全部未读站内信标记为已读。
func (c *InternalMessageController) AckAll(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}
	count, err := c.svc.AckAll(ctx.Request.Context(), uint64(claims.UserID))
	if err != nil {
		logger.Errorf(ctx, "InternalMessage AckAll 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "全部标记已读失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.InternalMessageAckAllResp{AcknowledgedCount: count}))
}

// ListMessages 当前用户播报消息分页列表（支持未读tab）
func (c *InternalMessageController) ListMessages(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}
	var req dto.InternalMessageListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.Errorf(ctx, "InternalMessage ListMessages 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, svcErr := c.svc.ListUserMessages(ctx.Request.Context(), uint64(claims.UserID), req)
	if svcErr != nil {
		logger.Errorf(ctx, "InternalMessage ListMessages 失败: %v", svcErr)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询站内信列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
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

	resp, err := c.svc.MockBroadcast(ctx.Request.Context(), uint64(claims.UserID), req)
	if err != nil {
		logger.Errorf(ctx, "InternalMessage MockBroadcast 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "创建测试广播失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// OpenNotifyByMainID 开放接口：按 mainId 给对应坐席发送通知
func (c *InternalMessageController) OpenNotifyByMainID(ctx *gin.Context) {
	var req dto.InternalMessageOpenNotifyReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "InternalMessage OpenNotifyByMainID 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	if err := c.svc.OpenNotifyByMainID(ctx.Request.Context(), req); err != nil {
		logger.Errorf(ctx, "InternalMessage OpenNotifyByMainID 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// GetBroadcastConfigs 自定义播报列表
func (c *InternalMessageController) GetBroadcastConfigs(ctx *gin.Context) {
	var req dto.InternalMessageBroadcastConfigListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.Errorf(ctx, "InternalMessage GetBroadcastConfigs 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := c.svc.ListBroadcastConfigs(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "InternalMessage GetBroadcastConfigs 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetBroadcastConfigByID 自定义播报详情
func (c *InternalMessageController) GetBroadcastConfigByID(ctx *gin.Context) {
	id, err := strconv.ParseUint(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的ID"))
		return
	}
	resp, svcErr := c.svc.GetBroadcastConfigByID(ctx.Request.Context(), id)
	if svcErr != nil {
		logger.Errorf(ctx, "InternalMessage GetBroadcastConfigByID 失败: %v", svcErr)
		if errors.Is(svcErr, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "播报配置不存在"))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, svcErr.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// CreateBroadcastConfig 新增自定义播报
func (c *InternalMessageController) CreateBroadcastConfig(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}
	var req dto.InternalMessageBroadcastConfigUpsertReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "InternalMessage CreateBroadcastConfig 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, svcErr := c.svc.CreateBroadcastConfig(ctx.Request.Context(), uint64(claims.UserID), req)
	if svcErr != nil {
		logger.Errorf(ctx, "InternalMessage CreateBroadcastConfig 失败: %v", svcErr)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, svcErr.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// UpdateBroadcastConfig 编辑自定义播报
func (c *InternalMessageController) UpdateBroadcastConfig(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}
	id, parseErr := strconv.ParseUint(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if parseErr != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的ID"))
		return
	}
	var req dto.InternalMessageBroadcastConfigUpsertReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "InternalMessage UpdateBroadcastConfig 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, svcErr := c.svc.UpdateBroadcastConfig(ctx.Request.Context(), id, uint64(claims.UserID), req)
	if svcErr != nil {
		logger.Errorf(ctx, "InternalMessage UpdateBroadcastConfig 失败: %v", svcErr)
		if errors.Is(svcErr, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "播报配置不存在"))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, svcErr.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// UpdateBroadcastConfigStatus 更新自定义播报启用状态
func (c *InternalMessageController) UpdateBroadcastConfigStatus(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}
	id, parseErr := strconv.ParseUint(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if parseErr != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的ID"))
		return
	}
	var req dto.InternalMessageBroadcastConfigStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "InternalMessage UpdateBroadcastConfigStatus 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if svcErr := c.svc.UpdateBroadcastConfigStatus(ctx.Request.Context(), id, uint64(claims.UserID), req.IsEnabled); svcErr != nil {
		logger.Errorf(ctx, "InternalMessage UpdateBroadcastConfigStatus 失败: %v", svcErr)
		if errors.Is(svcErr, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "播报配置不存在"))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, svcErr.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// DeleteBroadcastConfig 删除自定义播报
func (c *InternalMessageController) DeleteBroadcastConfig(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}
	id, parseErr := strconv.ParseUint(strings.TrimSpace(ctx.Param("id")), 10, 64)
	if parseErr != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的ID"))
		return
	}
	if svcErr := c.svc.DeleteBroadcastConfig(ctx.Request.Context(), id, uint64(claims.UserID)); svcErr != nil {
		logger.Errorf(ctx, "InternalMessage DeleteBroadcastConfig 失败: %v", svcErr)
		if errors.Is(svcErr, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "播报配置不存在"))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, svcErr.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// GetBroadcastDepartmentTree 获取自定义播报可选部门树
func (c *InternalMessageController) GetBroadcastDepartmentTree(ctx *gin.Context) {
	departments, err := c.departmentService.FindAll(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, "InternalMessage GetBroadcastDepartmentTree 失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取部门树失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(departments))
}
