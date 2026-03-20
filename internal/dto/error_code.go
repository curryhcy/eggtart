package dto

import "eggtart-backend/pkg/errno"

// 兼容旧引用：错误码已迁移到 pkg/errno
const (
	ErrCodeBadRequest   = errno.ErrCodeBadRequest
	ErrCodeUnauthorized = errno.ErrCodeUnauthorized
	ErrCodeForbidden    = errno.ErrCodeForbidden
	ErrCodeNotFound     = errno.ErrCodeNotFound
	ErrCodeInternal     = errno.ErrCodeInternal
)
