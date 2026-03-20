package middleware

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// PermissionMiddleware 权限验证中间件
func PermissionMiddleware(requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户ID
		userID := GetUserID(c)
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
			c.Abort()
			return
		}

		// 获取用户的所有角色
		reqCtx := c.Request.Context()
		userRoleService := service.GetUserRoleService()
		roles, err := userRoleService.GetUserRoles(reqCtx, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户角色失败"))
			c.Abort()
			return
		}

		// 获取所有角色的权限
		rolePermissionService := service.GetRolePermissionService()
		hasPermission := false

		for _, role := range roles {
			permissions, err := rolePermissionService.GetRolePermissions(reqCtx, role.ID)
			if err != nil {
				continue
			}

			// 检查是否有所需权限
			for _, perm := range permissions {
				if perm.Code == requiredPermission || perm.Code == "*" {
					hasPermission = true
					break
				}
			}

			if hasPermission {
				break
			}
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, dto.ErrorResponse(errno.ErrCodeForbidden, "没有权限访问该资源"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RoleMiddleware 角色验证中间件
func RoleMiddleware(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户ID
		userID := GetUserID(c)
		if userID == 0 {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
			c.Abort()
			return
		}

		// 获取用户的所有角色
		reqCtx := c.Request.Context()
		userRoleService := service.GetUserRoleService()
		roles, err := userRoleService.GetUserRoles(reqCtx, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户角色失败"))
			c.Abort()
			return
		}

		// 检查是否有所需角色
		hasRole := false
		for _, role := range roles {
			for _, requiredRole := range requiredRoles {
				if strings.EqualFold(role.Code, requiredRole) {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			c.JSON(http.StatusForbidden, dto.ErrorResponse(errno.ErrCodeForbidden, "没有权限访问该资源"))
			c.Abort()
			return
		}

		c.Next()
	}
}
