package controller

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

// TicketAttachmentController 工单附件控制器
type TicketAttachmentController struct {
	attachmentService service.TicketAttachmentService
}

// NewTicketAttachmentController 创建工单附件控制器
func NewTicketAttachmentController() *TicketAttachmentController {
	return &TicketAttachmentController{
		attachmentService: service.GetTicketAttachmentService(),
	}
}

// buildLogContext 构建日志上下文
func (c *TicketAttachmentController) buildLogContext(ctx *gin.Context) *gormplugin.LogContext {
	return &gormplugin.LogContext{
		OperatorID:    uint64(ctx.GetUint("user_id")),
		OperatorName:  ctx.GetString("username"),
		IPAddress:     ctx.ClientIP(),
		UserAgent:     ctx.Request.UserAgent(),
		RequestURL:    ctx.Request.URL.Path,
		RequestMethod: ctx.Request.Method,
	}
}

// Upload 上传文件并创建工单附件
// 表单参数:
//   - file: 文件 (required)
//   - ticketId: 工单ID (required)
//   - fileName: 原始文件名 (required)
func (c *TicketAttachmentController) Upload(ctx *gin.Context) {
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请上传文件"))
		return
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			logger.Errorf(nil, "关闭上传文件失败: %v", closeErr)
		}
	}()

	ticketIDStr := ctx.PostForm("ticketId")
	if ticketIDStr == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "ticketId 不能为空"))
		return
	}
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 64)
	if err != nil || ticketID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "ticketId 非法"))
		return
	}

	fileName := strings.TrimSpace(ctx.PostForm("fileName"))
	if fileName == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "fileName 不能为空"))
		return
	}

	const maxFileSize = service.MaxTicketAttachmentSize
	fileBytes, err := io.ReadAll(io.LimitReader(file, maxFileSize+1))
	if err != nil {
		logger.Errorf(nil, "读取上传文件失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "读取文件失败"))
		return
	}
	if int64(len(fileBytes)) > maxFileSize {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "单个附件大小不能超过20MB"))
		return
	}

	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.attachmentService.Upload(contextWithLog, fileBytes, header, fileName, ticketID, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// BatchUpload 批量上传文件并创建工单附件
// 表单参数:
//   - files: 文件列表 (required)，字段名相同可传多个
//   - ticketId: 工单ID (required)
//   - fileNames: 原始文件名列表 (required)，与 files 一一对应
func (c *TicketAttachmentController) BatchUpload(ctx *gin.Context) {
	form, err := ctx.MultipartForm()
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请使用 multipart/form-data 上传"))
		return
	}

	ticketIDStr := ctx.PostForm("ticketId")
	if ticketIDStr == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "ticketId 不能为空"))
		return
	}
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 64)
	if err != nil || ticketID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "ticketId 非法"))
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请上传文件"))
		return
	}

	fileNames := form.Value["fileNames"]
	if len(fileNames) != len(files) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "fileNames 数量与 files 不一致"))
		return
	}
	for i, name := range fileNames {
		fileNames[i] = strings.TrimSpace(name)
		if fileNames[i] == "" {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, fmt.Sprintf("第 %d 个 fileName 不能为空", i+1)))
			return
		}
	}

	const maxFileSize = service.MaxTicketAttachmentSize
	fileBytesList := make([][]byte, 0, len(files))
	for i, header := range files {
		f, err := header.Open()
		if err != nil {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, fmt.Sprintf("读取第 %d 个文件失败", i+1)))
			return
		}
		b, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
		_ = f.Close()
		if err != nil {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, fmt.Sprintf("读取第 %d 个文件失败", i+1)))
			return
		}
		if int64(len(b)) > maxFileSize {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, fmt.Sprintf("第 %d 个文件大小不能超过20MB", i+1)))
			return
		}
		fileBytesList = append(fileBytesList, b)
	}

	operatorID := uint64(ctx.GetUint("user_id"))

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	resp, err := c.attachmentService.BatchUpload(contextWithLog, fileBytesList, files, fileNames, ticketID, operatorID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// List 工单附件列表
func (c *TicketAttachmentController) List(ctx *gin.Context) {
	var req dto.TicketAttachmentListReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.attachmentService.List(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Delete 删除工单附件
func (c *TicketAttachmentController) Delete(ctx *gin.Context) {
	var req dto.DeleteTicketAttachmentReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	// 注入日志上下文
	logCtx := c.buildLogContext(ctx)
	contextWithLog := gormplugin.WithLogContext(ctx.Request.Context(), logCtx)

	if err := c.attachmentService.Delete(contextWithLog, req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
