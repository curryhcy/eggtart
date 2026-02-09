package dto

import "eggtart-backend/internal/model"

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token    string   `json:"token"`
	UserInfo UserInfo `json:"user_info"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type UserInfo struct {
	ID             uint               `json:"id"`
	Username       string             `json:"username"`
	Nickname       string             `json:"nickname"`
	Email          string             `json:"email"`
	Phone          string             `json:"phone"`
	DepartmentID   uint               `json:"department_id"`
	Status         int                `json:"status"`
	Permissions    []model.Permission `json:"permissions,omitempty"`
	DepartmentName string             `json:"department_name,omitempty"`
	Roles          []model.Role       `json:"roles,omitempty"`
}
