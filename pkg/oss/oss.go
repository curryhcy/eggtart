package oss

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"eggtart-backend/pkg/config"
	"eggtart-backend/pkg/logger"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// Client COS客户端
type Client struct {
	bucketURL string
	secretID  string
	secretKey string
}

var ossClient *Client

// InitOSS 初始化COS客户端
func InitOSS() error {
	cfg := config.GlobalConfig.OSS
	if cfg.BaseURL == "" || cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" {
		logger.Info(nil, "COS配置不完整，跳过初始化")
		return nil
	}

	ossClient = &Client{
		bucketURL: cfg.BaseURL,
		secretID:  cfg.AccessKeyID,
		secretKey: cfg.AccessKeySecret,
	}

	logger.Info(nil, "COS客户端初始化成功")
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
		Transport: &cos.AuthorizationTransport{
			SecretID:  c.secretID,
			SecretKey: c.secretKey,
		},
	})

	return client, nil
}

// UploadRecording 上传录音文件
// 参数:
//   - file: 上传的文件
//   - ticketID: 工单ID，用于生成路径
// 返回:
//   - fileURL: 文件访问URL
//   - fileName: 文件名
//   - err: 错误信息
func (c *Client) UploadRecording(file multipart.File, header *multipart.FileHeader, ticketID uint64) (string, string, error) {
	if c == nil {
		return "", "", fmt.Errorf("COS客户端未初始化")
	}

	client, err := c.newCOSClient()
	if err != nil {
		return "", "", err
	}

	// 生成文件路径: recordings/2026/03/18/TICKETID_时间戳.扩展名
	now := time.Now()
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".mp3" // 默认扩展名
	}

	fileName := fmt.Sprintf("%d_%d%s", ticketID, now.UnixMilli(), ext)
	objectKey := fmt.Sprintf("recordings/%d/%02d/%02d/%s", now.Year(), now.Month(), now.Day(), fileName)

	// 上传文件
	_, err = client.Object.Put(context.Background(), objectKey, file, nil)
	if err != nil {
		return "", "", fmt.Errorf("上传文件到COS失败: %w", err)
	}

	// 生成访问URL
	fileURL := fmt.Sprintf("%s/%s", c.bucketURL, objectKey)

	logger.Info(nil, "录音文件上传成功: %s", objectKey)
	return fileURL, header.Filename, nil
}

// UploadRecordingFromBytes 从字节数组上传录音文件
func (c *Client) UploadRecordingFromBytes(data []byte, originalName string, ticketID uint64) (string, string, error) {
	if c == nil {
		return "", "", fmt.Errorf("COS客户端未初始化")
	}

	client, err := c.newCOSClient()
	if err != nil {
		return "", "", err
	}

	// 生成文件路径
	now := time.Now()
	ext := filepath.Ext(originalName)
	if ext == "" {
		ext = ".mp3"
	}

	fileName := fmt.Sprintf("%d_%d%s", ticketID, now.UnixMilli(), ext)
	objectKey := fmt.Sprintf("recordings/%d/%02d/%02d/%s", now.Year(), now.Month(), now.Day(), fileName)

	// 上传文件
	_, err = client.Object.Put(context.Background(), objectKey, strings.NewReader(string(data)), nil)
	if err != nil {
		return "", "", fmt.Errorf("上传文件到COS失败: %w", err)
	}

	fileURL := fmt.Sprintf("%s/%s", c.bucketURL, objectKey)
	logger.Info(nil, "录音文件上传成功: %s", objectKey)
	return fileURL, originalName, nil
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

	logger.Info(nil, "COS文件删除成功: %s", objectKey)
	return nil
}
