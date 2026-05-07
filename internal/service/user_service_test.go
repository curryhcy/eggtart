package service

import (
	"context"
	"eggtart-backend/internal/dto"
	cos "eggtart-backend/pkg/oss"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestUploadFailedExcel_NoFailedRows 没有失败行时返回空
func TestUploadFailedExcel_NoFailedRows(t *testing.T) {
	svc := &userService{}
	items := []dto.UserBatchImportItem{
		{RowNum: 1, Username: "zhangsan", Phone: "13800138001", FailedReason: ""},
	}
	url := svc.uploadFailedExcel(context.Background(), items)
	assert.Empty(t, url, "没有失败行时应返回空字符串")
}

// TestUploadFailedExcel_COSClientNil COS客户端未初始化时返回空
func TestUploadFailedExcel_COSClientNil(t *testing.T) {
	svc := &userService{}
	items := []dto.UserBatchImportItem{
		{RowNum: 2, Username: "lisi", Phone: "13800138002", FailedReason: "用户名已存在"},
	}
	url := svc.uploadFailedExcel(context.Background(), items)
	assert.Empty(t, url, "COS客户端未初始化时应返回空字符串")
	t.Logf("COS client nil test: url=%q (expected empty)", url)
}

// TestUploadFailedExcel_WithCOSInit COS初始化后应该返回URL
func TestUploadFailedExcel_WithCOSInit(t *testing.T) {
	// 初始化COS（硬编码了SecretID/SecretKey，会上传到腾讯云）
	err := cos.InitCOS()
	if err != nil {
		t.Skipf("COS初始化失败，跳过测试: %v", err)
	}

	svc := &userService{}
	items := []dto.UserBatchImportItem{
		{RowNum: 3, Username: "wangwu", Phone: "13800138003", FailedReason: "部门不存在"},
	}
	url := svc.uploadFailedExcel(context.Background(), items)
	t.Logf("COS init test: url=%q", url)
	// 注意：如果COS配置有效，这里应该返回非空URL；如果配置无效，返回空
	// 此测试用于实际debug，可根据url是否为空判断问题所在
}
