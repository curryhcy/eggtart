//go:build !cgo
// +build !cgo

package facecheck

import (
	"context"
	"errors"
)

// HasFaceBytes 在 !cgo 环境下不可用（不请求下游）。
func HasFaceBytes(ctx context.Context, img []byte) (bool, int, error) {
	_ = ctx
	_ = img
	return false, 0, errors.New("face detect requires cgo (gcc)")
}

// CompareBytesWithURL 在 !cgo 环境下不可用（不请求下游）。
func CompareBytesWithURL(ctx context.Context, imgBytes []byte, imageURL string) (*CompareResult, error) {
	_ = ctx
	_ = imgBytes
	_ = imageURL
	return nil, errors.New("face compare requires cgo (gcc)")
}

// CompareUploadRemote 在 !cgo 环境下不可用（不请求下游）。
func CompareUploadRemote(ctx context.Context, img1, img2 []byte) (*CompareResult, error) {
	_ = ctx
	_ = img1
	_ = img2
	return nil, errors.New("face compare requires cgo (gcc)")
}

// CompareURLRemote 在 !cgo 环境下不可用（不请求下游）。
func CompareURLRemote(ctx context.Context, imageURL1, imageURL2 string) (*CompareResult, error) {
	_ = ctx
	_ = imageURL1
	_ = imageURL2
	return nil, errors.New("face compare requires cgo (gcc)")
}

