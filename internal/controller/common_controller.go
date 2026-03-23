package controller

import (
	"eggtart-backend/pkg/errno"
	"net/http"
	"strconv"

	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/logger"
	cos "eggtart-backend/pkg/oss"

	"github.com/gin-gonic/gin"
)

// CommonController 通用接口控制器
type CommonController struct {
}

// NewCommonController 创建通用接口控制器
func NewCommonController() *CommonController {
	return &CommonController{}
}

// UploadFile 通用文件上传接口
// 表单参数:
//   - file: 文件 (required)
//   - fileType: 文件类型 (optional)，可选值：image-图片, audio-音频, video-视频, document-文档, other-其他，默认other
//   - bizId: 业务ID (optional)，用于生成文件路径
//   - bizType: 业务类型 (optional)，如 ticket, record, user 等，默认default
func (c *CommonController) UploadFile(ctx *gin.Context) {
	// 获取上传的文件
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

	// 获取文件类型
	fileType := ctx.PostForm("fileType")
	if fileType == "" {
		fileType = "other"
	}

	// 获取业务ID（可选）
	var bizID uint64
	bizIDStr := ctx.PostForm("bizId")
	if bizIDStr != "" {
		bizID, _ = strconv.ParseUint(bizIDStr, 10, 64)
	}

	// 获取业务类型（可选）
	bizType := ctx.PostForm("bizType")
	if bizType == "" {
		bizType = "default"
	}

	// 检查文件类型
	contentType := header.Header.Get("Content-Type")
	if !isAllowedFileType(contentType, fileType) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "不支持的文件类型"))
		return
	}

	// 检查文件大小 (最大100MB)
	const maxFileSize = 100 * 1024 * 1024
	if header.Size > maxFileSize {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "文件大小不能超过100MB"))
		return
	}

	// 上传到COS
	client := cos.GetClient()
	if client == nil {
		logger.Errorf(nil, "COS客户端未初始化")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "文件上传服务暂不可用"))
		return
	}

	fileURL, fileName, err := client.UploadFile(file, header, fileType, bizType, bizID)
	if err != nil {
		logger.Errorf(nil, "上传文件失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "上传文件失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.UploadFileResp{
		FileURL:  fileURL,
		FileName: fileName,
		FileType: fileType,
		FileSize: header.Size,
	}))
}

// isAllowedFileType 检查是否为允许的文件类型
func isAllowedFileType(contentType string, fileType string) bool {
	switch fileType {
	case "image":
		allowedTypes := []string{
			"image/jpeg",
			"image/jpg",
			"image/png",
			"image/gif",
			"image/webp",
			"image/bmp",
			"image/svg+xml",
		}
		for _, t := range allowedTypes {
			if contentType == t {
				return true
			}
		}
		return false
	case "audio":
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
			"application/octet-stream",
		}
		for _, t := range allowedTypes {
			if contentType == t {
				return true
			}
		}
		return false
	case "video":
		allowedTypes := []string{
			"video/mp4",
			"video/mpeg",
			"video/quicktime",
			"video/x-msvideo",
			"video/webm",
			"video/ogg",
		}
		for _, t := range allowedTypes {
			if contentType == t {
				return true
			}
		}
		return false
	case "document":
		allowedTypes := []string{
			"application/pdf",
			"application/msword",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.ms-excel",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			"application/vnd.ms-powerpoint",
			"application/vnd.openxmlformats-officedocument.presentationml.presentation",
			"text/plain",
			"text/csv",
			"application/zip",
			"application/x-zip-compressed",
			"application/x-rar-compressed",
			"application/octet-stream",
		}
		for _, t := range allowedTypes {
			if contentType == t {
				return true
			}
		}
		return false
	case "other":
		// 其他类型允许所有
		return true
	default:
		return false
	}
}
