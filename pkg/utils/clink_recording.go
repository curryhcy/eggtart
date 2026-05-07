package utils

import (
	"context"
	"errors"
	"strings"

	"eggtart-backend/pkg/client/clinkcc"
)

// GetRecordFileURLByMainID 根据 MainID(mainUniqueId) 获取录音 URL
// 默认返回 mp3（不传 recordSide），recordType=record，download=1
//
//nolint:mnd // 包含业务常量，如RecordSide和Timeout
func GetRecordFileURLByMainID(ctx context.Context, mainID string) (string, error) {
	_ = ctx // 当前 clink client 不接收 context，先保留入参以便后续扩展

	mid := strings.TrimSpace(mainID)
	if mid == "" {
		return "", errors.New("mainID is required")
	}

	client := clinkcc.GetClient()
	if client == nil {
		return "", errors.New("clink client not initialized")
	}

	recordType := "record"
	download := 1

	resp, err := client.DescribeRecordFileURL(&clinkcc.DescribeRecordFileURLRequest{
		MainUniqueID: mid,
		RecordSide:   3,
		RecordType:   &recordType,
		Timeout:      86400,
		Download:     &download,
	})
	if err != nil {
		return "", err
	}

	url := strings.TrimSpace(resp.RecordFileURL)
	if url == "" {
		return "", errors.New("empty recordFileUrl")
	}
	return url, nil
}
