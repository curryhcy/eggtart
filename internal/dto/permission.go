package dto

import "eggtart-backend/internal/model"

// PermissionResponse 权限响应
type PermissionResponse struct {
	model.Permission
	Children []PermissionResponse `json:"children,omitempty"`
}
