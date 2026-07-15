package cos

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"eggtart-backend/pkg/client/httptrace"
	"eggtart-backend/pkg/logger"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// COS常量配置
const (
	cosBaseURL   = "https://assets-1312649216.cos.ap-nanjing.myqcloud.com"
	cosSecretID  = "REDACTED_TENCENT_SECRET_ID"
	cosSecretKey = "REDACTED_TENCENT_SECRET_KEY"

	uploadRecordingFromBytesTimeout = 20 * time.Second
)

// Client COS客户端
type Client struct {
	bucketURL string
	secretID  string
	secretKey string
}

var ossClient *Client

// InitCOS 初始化COS客户端
func InitCOS() error {
	ossClient = &Client{
		bucketURL: cosBaseURL,
		secretID:  cosSecretID,
		secretKey: cosSecretKey,
	}

	logger.Infof(nil, "COS客户端初始化成功")
	return nil
}

// GetClient 获取COS客户端
func GetClient() *Client {
	return ossClient
}

// newCOSClient 创建COS客户端
func (c *Client) newCOSClient() (*cos.Client, error) {
	u, err := url.Parse(c.bucketURL)
	if err != nil {
		return nil, fmt.Errorf("解析COS地址失败: %w", err)
	}

	b := &cos.BaseURL{BucketURL: u}
	client := cos.NewClient(b, &http.Client{
		Transport: httptrace.WrapTransport("tencentyun_cos", &cos.AuthorizationTransport{
			SecretID:  c.secretID,
			SecretKey: c.secretKey,
		}),
	})

	return client, nil
}

// UploadFile 通用文件上传
// 参数:
//   - file: 上传的文件
//   - header: 文件头信息
//   - fileType: 文件类型 (image, audio, video, document, other)
//   - bizType: 业务类型
//   - bizID: 业务ID，用于生成路径
//
// 返回:
//   - fileURL: 文件访问URL
//   - fileName: 文件名
//   - err: 错误信息
func (c *Client) UploadFile(ctx context.Context, file multipart.File, header *multipart.FileHeader, fileType, bizType string, bizID uint64) (string, string, error) {
	if c == nil {
		return "", "", fmt.Errorf("COS客户端未初始化")
	}
	if ctx == nil {
		return "", "", fmt.Errorf("COS上传: context 不能为空")
	}

	client, err := c.newCOSClient()
	if err != nil {
		return "", "", err
	}

	// 生成文件路径: {fileType}/{bizType}/2026/03/18/BIZID_时间戳.扩展名
	now := time.Now()
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = getDefaultExt(fileType)
	}

	var fileName string
	if bizID > 0 {
		fileName = fmt.Sprintf("%d_%d%s", bizID, now.UnixMilli(), ext)
	} else {
		fileName = fmt.Sprintf("%d%s", now.UnixMilli(), ext)
	}
	objectKey := fmt.Sprintf("%s/%s/%d/%02d/%02d/%s", fileType, bizType, now.Year(), now.Month(), now.Day(), fileName)

	// 上传文件
	_, err = client.Object.Put(ctx, objectKey, file, nil)
	if err != nil {
		return "", "", fmt.Errorf("上传文件到COS失败: %w", err)
	}

	// 生成访问URL
	fileURL := fmt.Sprintf("%s/%s", c.bucketURL, objectKey)

	logger.Infof(nil, "文件上传成功: %s", objectKey)
	return fileURL, header.Filename, nil
}

// getDefaultExt 根据文件类型获取默认扩展名
func getDefaultExt(fileType string) string {
	switch fileType {
	case "image":
		return ".jpg"
	case "audio":
		return ".mp3"
	case "video":
		return ".mp4"
	case "document":
		return ".pdf"
	default:
		return ""
	}
}

// UploadFileFromBytes 从字节数组上传文件到COS（支持自定义 header 信息）
func (c *Client) UploadFileFromBytes(ctx context.Context, data []byte, header *multipart.FileHeader, fileType, bizType string, bizID uint64) (string, string, error) {
	if c == nil {
		return "", "", fmt.Errorf("COS客户端未初始化")
	}

	client, err := c.newCOSClient()
	if err != nil {
		return "", "", err
	}

	now := time.Now()
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = getDefaultExt(fileType)
	}

	var fileName string
	if bizID > 0 {
		fileName = fmt.Sprintf("%d_%d%s", bizID, now.UnixMilli(), ext)
	} else {
		fileName = fmt.Sprintf("%d%s", now.UnixMilli(), ext)
	}
	objectKey := fmt.Sprintf("%s/%s/%d/%02d/%02d/%s", fileType, bizType, now.Year(), now.Month(), now.Day(), fileName)

	_, err = client.Object.Put(ctx, objectKey, bytes.NewReader(data), nil)
	if err != nil {
		return "", "", fmt.Errorf("上传文件到COS失败: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", c.bucketURL, objectKey)
	logger.Infof(nil, "文件上传成功: %s", objectKey)
	return fileURL, header.Filename, nil
}

// UploadRecording 上传录音文件（已废弃，请使用 UploadFile）
// 参数:
//   - file: 上传的文件
//   - ticketID: 工单ID，用于生成路径
//
// 返回:
//   - fileURL: 文件访问URL
//   - fileName: 文件名
//   - err: 错误信息
//
// Deprecated: 请使用 UploadFile 方法
func (c *Client) UploadRecording(ctx context.Context, file multipart.File, header *multipart.FileHeader, ticketID uint64) (string, string, error) {
	return c.UploadFile(ctx, file, header, "audio", "ticket", ticketID)
}

// UploadRecordingFromBytes 从字节数组上传录音文件
func (c *Client) UploadRecordingFromBytes(data []byte, originalName string, fileName string, ticketID uint64) (string, string, error) {
	if c == nil {
		return "", "", fmt.Errorf("COS客户端未初始化")
	}

	client, err := c.newCOSClient()
	if err != nil {
		return "", "", err
	}

	// 生成文件路径
	now := time.Now()

	objectKey := fmt.Sprintf("recordings/%d/%02d/%02d/%s", now.Year(), now.Month(), now.Day(), fileName)

	ctx, cancel := context.WithTimeout(context.Background(), uploadRecordingFromBytesTimeout)
	defer cancel()

	// 上传文件
	_, err = client.Object.Put(ctx, objectKey, bytes.NewReader(data), nil)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", "", fmt.Errorf("上传文件到COS超时(>%s): %w", uploadRecordingFromBytesTimeout, err)
		}
		return "", "", fmt.Errorf("上传文件到COS失败: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", c.bucketURL, objectKey)
	logger.Infof(nil, "录音文件上传成功: %s", objectKey)
	return fileURL, originalName, nil
}

// UploadFromBytes 从字节数组上传文件到COS
func (c *Client) UploadFromBytes(ctx context.Context, data []byte, objectKey string, contentType string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("COS客户端未初始化")
	}
	client, err := c.newCOSClient()
	if err != nil {
		return "", err
	}

	opt := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: contentType,
		},
	}
	_, err = client.Object.Put(ctx, objectKey, bytes.NewReader(data), opt)
	if err != nil {
		return "", fmt.Errorf("上传文件到COS失败: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", c.bucketURL, objectKey)
	logger.Infof(nil, "文件上传成功: %s", objectKey)
	return fileURL, nil
}

// DeleteFile 删除COS文件
func (c *Client) DeleteFile(fileURL string) error {
	if c == nil {
		return fmt.Errorf("COS客户端未初始化")
	}

	client, err := c.newCOSClient()
	if err != nil {
		return err
	}

	// 从URL中提取objectKey
	objectKey := strings.TrimPrefix(fileURL, c.bucketURL+"/")
	if objectKey == fileURL {
		return fmt.Errorf("无效的文件URL")
	}

	_, err = client.Object.Delete(context.Background(), objectKey, nil)
	if err != nil {
		return fmt.Errorf("删除COS文件失败: %w", err)
	}

	logger.Infof(nil, "COS文件删除成功: %s", objectKey)
	return nil
}

// detectFileInfo 根据文件内容与扩展名检测文件分类及 Content-Type。
// 优先读取前 512 字节做内容嗅探；若结果为 application/octet-stream，则回退到扩展名映射。
func detectFileInfo(fileBytes []byte, fileName string) (fileType, contentType string) {
	sample := fileBytes
	captureSize := 512
	if len(sample) > captureSize {
		sample = sample[:captureSize]
	}

	contentType = http.DetectContentType(sample)
	if contentType == "application/octet-stream" {
		if ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(fileName))); ct != "" {
			contentType = ct
		}
	}

	switch {
	case strings.HasPrefix(contentType, "image/"):
		fileType = "image"
	case strings.HasPrefix(contentType, "audio/"):
		fileType = "audio"
	case strings.HasPrefix(contentType, "video/"):
		fileType = "video"
	case strings.HasPrefix(contentType, "application/pdf"),
		strings.HasPrefix(contentType, "application/msword"),
		strings.Contains(contentType, "officedocument"),
		strings.HasPrefix(contentType, "text/"):
		fileType = "document"
	default:
		fileType = "other"
	}
	return fileType, contentType
}

// UploadFileWithContentType 上传文件到COS并自动设置 Content-Type，支持通过链接直接预览。
// fileName 为前端指定的原始文件名；为空时回退到 header.Filename。
// 返回 fileURL、原始文件名、文件分类、contentType、错误。
func (c *Client) UploadFileWithContentType(ctx context.Context, fileBytes []byte, header *multipart.FileHeader, fileName, bizType string, bizID uint64) (string, string, string, string, error) {
	if c == nil {
		return "", "", "", "", fmt.Errorf("COS客户端未初始化")
	}

	client, err := c.newCOSClient()
	if err != nil {
		return "", "", "", "", err
	}

	if fileName == "" {
		if header == nil {
			return "", "", "", "", fmt.Errorf("文件名称不能为空")
		}
		fileName = header.Filename
	}

	fileType, contentType := detectFileInfo(fileBytes, fileName)

	now := time.Now()
	ext := filepath.Ext(fileName)
	if ext == "" {
		ext = getDefaultExt(fileType)
	}

	var objectFileName string
	if bizID > 0 {
		objectFileName = fmt.Sprintf("%d_%d%s", bizID, now.UnixMilli(), ext)
	} else {
		objectFileName = fmt.Sprintf("%d%s", now.UnixMilli(), ext)
	}
	objectKey := fmt.Sprintf("%s/%s/%d/%02d/%02d/%s", fileType, bizType, now.Year(), now.Month(), now.Day(), objectFileName)

	opt := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: contentType,
		},
	}

	_, err = client.Object.Put(ctx, objectKey, bytes.NewReader(fileBytes), opt)
	if err != nil {
		return "", "", "", "", fmt.Errorf("上传文件到COS失败: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", c.bucketURL, objectKey)
	logger.Infof(nil, "文件上传成功: %s contentType=%s", objectKey, contentType)
	return fileURL, fileName, fileType, contentType, nil
}
