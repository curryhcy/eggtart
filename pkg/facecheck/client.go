package facecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"eggtart-backend/pkg/config"
)

const (
	httpTimeout    = 30 * time.Second
	maxImageBytes  = 10 * 1024 * 1024
	formFieldImage = "image"
	formFieldURL   = "image_url"

	compareReadSlackBytes  = 1024
	detectMaxResponseBytes = 1024 * 1024
	errSnippetMaxLen       = 512
)

func faceCompareURL() string {
	if config.GlobalConfig == nil {
		return ""
	}
	return strings.TrimSpace(config.GlobalConfig.FaceCheck.CompareURL)
}

func faceDetectURL() string {
	if config.GlobalConfig == nil {
		return ""
	}
	return strings.TrimSpace(config.GlobalConfig.FaceCheck.DetectURL)
}

func closeHTTPBody(rc io.ReadCloser) {
	if err := rc.Close(); err != nil {
		log.Printf("facecheck: close response body: %v", err)
	}
}

// CompareBytesWithURL 将本地上传图片与 reference URL 指向的图片提交给人脸比对 HTTP 服务，解析 JSON 为 CompareResult。
// 约定：POST compare_url，multipart/form-data：文件字段 image，文本字段 image_url（参考图完整 URL）。
func CompareBytesWithURL(ctx context.Context, imgBytes []byte, imageURL string) (*CompareResult, error) {
	endpoint := faceCompareURL()
	if endpoint == "" {
		return nil, fmt.Errorf("facecheck: compare_url is not configured")
	}
	imageURL = strings.TrimSpace(imageURL)
	if imageURL == "" {
		return nil, fmt.Errorf("facecheck: empty reference image url")
	}
	if len(imgBytes) == 0 {
		return nil, fmt.Errorf("facecheck: empty upload image")
	}
	if int64(len(imgBytes)) > maxImageBytes {
		return nil, fmt.Errorf("facecheck: upload image too large")
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile(formFieldImage, "upload.jpg")
	if err != nil {
		return nil, fmt.Errorf("facecheck compare: create form file: %w", err)
	}
	if _, err := part.Write(imgBytes); err != nil {
		return nil, fmt.Errorf("facecheck compare: write form file: %w", err)
	}
	if err := mw.WriteField(formFieldURL, imageURL); err != nil {
		return nil, fmt.Errorf("facecheck compare: write field: %w", err)
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("facecheck compare: close multipart: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if err != nil {
		return nil, fmt.Errorf("facecheck compare: new request: %w", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("facecheck compare: http do: %w", err)
	}
	defer closeHTTPBody(resp.Body)

	limit := int64(maxImageBytes) + compareReadSlackBytes
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("facecheck compare: read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("facecheck compare: http %s: %s", resp.Status, truncateForErr(body))
	}

	var out CompareResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("facecheck compare: invalid json: %w", err)
	}
	return &out, nil
}

// detectResponse 与人脸检测服务约定的最小响应
type detectResponse struct {
	OK        bool `json:"ok"`
	NumFaces  int  `json:"num_faces"`
	NumFaces1 int  `json:"num_faces_1"`
}

func (d detectResponse) faceCount() int {
	if d.NumFaces > 0 {
		return d.NumFaces
	}
	return d.NumFaces1
}

// HasFaceBytes 调用人脸检测 HTTP：POST detect_url，multipart 文件字段 image。
func HasFaceBytes(ctx context.Context, img []byte) (bool, int, error) {
	endpoint := faceDetectURL()
	if endpoint == "" {
		return false, 0, fmt.Errorf("facecheck: detect_url is not configured")
	}
	if len(img) == 0 {
		return false, 0, fmt.Errorf("facecheck: empty image bytes")
	}
	if int64(len(img)) > maxImageBytes {
		return false, 0, fmt.Errorf("facecheck: image too large")
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile(formFieldImage, "upload.jpg")
	if err != nil {
		return false, 0, fmt.Errorf("facecheck detect: create form file: %w", err)
	}
	if _, err := part.Write(img); err != nil {
		return false, 0, fmt.Errorf("facecheck detect: write form file: %w", err)
	}
	if err := mw.Close(); err != nil {
		return false, 0, fmt.Errorf("facecheck detect: close multipart: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if err != nil {
		return false, 0, fmt.Errorf("facecheck detect: new request: %w", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return false, 0, fmt.Errorf("facecheck detect: http do: %w", err)
	}
	defer closeHTTPBody(resp.Body)

	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(detectMaxResponseBytes)))
	if err != nil {
		return false, 0, fmt.Errorf("facecheck detect: read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, 0, fmt.Errorf("facecheck detect: http %s: %s", resp.Status, truncateForErr(body))
	}

	var out detectResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return false, 0, fmt.Errorf("facecheck detect: invalid json: %w", err)
	}
	if !out.OK {
		n := out.faceCount()
		return false, n, nil
	}
	n := out.faceCount()
	return n > 0, n, nil
}

func truncateForErr(b []byte) string {
	s := string(b)
	if len(s) > errSnippetMaxLen {
		return s[:errSnippetMaxLen] + "..."
	}
	return s
}
