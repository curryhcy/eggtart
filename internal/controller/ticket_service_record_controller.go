package controller

import (
	"net/http"
	"strconv"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	cos "eggtart-backend/pkg/oss"

	"github.com/gin-gonic/gin"
)

// TicketServiceRecordController 工单服务记录控制器
type TicketServiceRecordController struct {
	recordService service.TicketServiceRecordService
}

// NewTicketServiceRecordController 创建工单服务记录控制器
func NewTicketServiceRecordController() *TicketServiceRecordController {
	return &TicketServiceRecordController{
		recordService: service.GetTicketServiceRecordService(),
	}
}

// buildLogContext 构建日志上下文
func (c *TicketServiceRecordController) buildLogContext(ctx *gin.Context) *gormplugin.LogContext {
	return &gormplugin.LogContext{
		OperatorID:    uint64(ctx.GetUint("user_id")),
		OperatorName:  ctx.GetString("username"),
		IPAddress:     ctx.ClientIP(),
		UserAgent:     ctx.Request.UserAgent(),
		RequestURL:    ctx.Request.URL.Path,
		RequestMethod: ctx.Request.Method,
	}
}

// Create 创建服务记录
func (c *TicketServiceRecordController) Create(ctx *gin.Context) {
	var req dto.CreateServiceRecordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx, logCtx)

	resp, err := c.recordService.Create(contextWithLog, req, operator, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// List 服务记录列表
func (c *TicketServiceRecordController) List(ctx *gin.Context) {
	var req dto.ServiceRecordListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	resp, err := c.recordService.List(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Update 更新服务记录
func (c *TicketServiceRecordController) Update(ctx *gin.Context) {
	var req dto.UpdateServiceRecordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx, logCtx)

	if err := c.recordService.Update(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// Delete 删除服务记录
func (c *TicketServiceRecordController) Delete(ctx *gin.Context) {
	var req dto.DeleteServiceRecordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, err.Error()))
		return
	}

	operator := ctx.GetString("username")
	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx, logCtx)

	if err := c.recordService.Delete(contextWithLog, req, operator, operatorID); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// UploadRecording 上传录音文件
// 表单参数:
//   - file: 录音文件 (required)
//   - ticketId: 工单ID (required)
func (c *TicketServiceRecordController) UploadRecording(ctx *gin.Context) {
	// 获取上传的文件
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "请上传文件"))
		return
	}
	defer file.Close()

	// 获取工单ID
	ticketIDStr := ctx.PostForm("ticketId")
	if ticketIDStr == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "工单ID不能为空"))
		return
	}

	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "无效的工单ID"))
		return
	}

	// 检查文件类型
	contentType := header.Header.Get("Content-Type")
	if !isAllowedAudioType(contentType) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "不支持的文件类型，仅支持音频文件"))
		return
	}

	// 检查文件大小 (最大50MB)
	const maxFileSize = 50 * 1024 * 1024
	if header.Size > maxFileSize {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(400, "文件大小不能超过50MB"))
		return
	}

	// 上传到COS
	client := cos.GetClient()
	if client == nil {
		logger.Error(nil, "COS客户端未初始化")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "文件上传服务暂不可用"))
		return
	}

	fileURL, fileName, err := client.UploadRecording(file, header, ticketID)
	if err != nil {
		logger.Error(nil, "上传录音文件失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "上传文件失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.UploadRecordingResp{
		FileURL:  fileURL,
		FileName: fileName,
	}))
}

// isAllowedAudioType 检查是否为允许的音频文件类型
func isAllowedAudioType(contentType string) bool {
	allowedTypes := []string{
		"audio/mpeg",
		"audio/mp3",
		"audio/wav",
		"audio/wave",
		"audio/x-wav",
		"audio/ogg",
		"audio/aac",
		"audio/mp4",
		"audio/m4a",
		"application/octet-stream", // 有些浏览器上传时可能使用这个类型
	}

	for _, t := range allowedTypes {
		if contentType == t {
			return true
		}
	}
	return false
}
