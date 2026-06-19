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

	"eggtart-backend/pkg/client/httptrace"
	"eggtart-backend/pkg/config"
)

const (
	httpTimeout     = 30 * time.Second
	maxImageBytes   = 10 * 1024 * 1024
	formFieldPhoto1 = "photo_1"
	formFieldPhoto2 = "photo_2"
	formFieldFile   = "file"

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

func fetchImageBytes(ctx context.Context, imageURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("facecheck: build image request: %w", err)
	}
	client := httptrace.NewClient("facecheck", httpTimeout)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("facecheck: fetch image: %w", err)
	}
	defer closeHTTPBody(resp.Body)

	limit := int64(maxImageBytes) + compareReadSlackBytes
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("facecheck: read fetched image: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("facecheck: fetch image http %s", resp.Status)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("facecheck: fetched image is empty")
	}
	return body, nil
}

type compareEnvelope struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    CompareResult `json:"data"`
}

type detectData struct {
	HasFace  bool `json:"has_face"`
	NumFaces int  `json:"num_faces"`
}

type detectEnvelope struct {
	Code    int        `json:"code"`
	Message string     `json:"message"`
	Data    detectData `json:"data"`
}

// CompareBytesWithURL 将本地上传图片与 reference URL 指向的图片提交给人脸比对 HTTP 服务，解析 JSON 为 CompareResult。
// 约定：POST compare_url，multipart/form-data：文件字段 photo_1 与 photo_2。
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
	refBytes, err := fetchImageBytes(ctx, imageURL)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	part, err := mw.CreateFormFile(formFieldPhoto1, "photo_1.jpg")
	if err != nil {
		return nil, fmt.Errorf("facecheck compare: create form file: %w", err)
	}
	if _, err := part.Write(imgBytes); err != nil {
		return nil, fmt.Errorf("facecheck compare: write form file: %w", err)
	}
	part2, err := mw.CreateFormFile(formFieldPhoto2, "photo_2.jpg")
	if err != nil {
		return nil, fmt.Errorf("facecheck compare: create form file2: %w", err)
	}
	if _, err := part2.Write(refBytes); err != nil {
		return nil, fmt.Errorf("facecheck compare: write form file2: %w", err)
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("facecheck compare: close multipart: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if err != nil {
		return nil, fmt.Errorf("facecheck compare: new request: %w", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := httptrace.NewClient("facecheck", httpTimeout)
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

	var out compareEnvelope
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("facecheck compare: invalid json: %w", err)
	}
	if out.Code != http.StatusOK {
		return nil, fmt.Errorf("facecheck compare: code=%d message=%s", out.Code, out.Message)
	}
	return &out.Data, nil
}

// HasFaceBytes 调用人脸检测 HTTP：POST detect_url，multipart 文件字段 file。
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
	part, err := mw.CreateFormFile(formFieldFile, "detect.jpg")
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

	client := httptrace.NewClient("facecheck", httpTimeout)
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

	var out detectEnvelope
	if err := json.Unmarshal(body, &out); err != nil {
		return false, 0, fmt.Errorf("facecheck detect: invalid json: %w", err)
	}
	if out.Code != http.StatusOK {
		return false, 0, fmt.Errorf("facecheck detect: code=%d message=%s", out.Code, out.Message)
	}
	return out.Data.HasFace, out.Data.NumFaces, nil
}

func truncateForErr(b []byte) string {
	s := string(b)
	if len(s) > errSnippetMaxLen {
		return s[:errSnippetMaxLen] + "..."
	}
	return s
}
