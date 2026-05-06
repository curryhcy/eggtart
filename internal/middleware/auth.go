package middleware

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT 认证中间件
//
//nolint:mnd
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 中获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "请先登录"))
			c.Abort()
			return
		}

		// 验证 token 格式：Bearer <token>
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 格式错误"))
			c.Abort()
			return
		}

		// 解析 token
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或已过期"))
			c.Abort()
			return
		}

		// 验证 token 是否存在于 Redis
		rdb := database.GetRedis()
		val, err := rdb.Get(c, claims.Username).Result()
		if err != nil || val == "" {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或已过期"))
			c.Abort()
			return
		}
		// 如果token不匹配
		if val != parts[1] {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或已过期"))
			c.Abort()
			return
		}

		// 将用户信息存入 gin 上下文,并把 claims 写入 request context 供 service 层使用
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), utils.ClaimsContextKey{}, claims))
		c.Next()
	}
}

// GetUserID 从上下文中获取用户ID
func GetUserID(c *gin.Context) uint {
	if userID, exists := c.Get("user_id"); exists {
		return userID.(uint) //nolint:forcetypeassert
	}
	return 0
}

// GetUsername 从上下文中获取用户名
func GetUsername(c *gin.Context) string {
	if username, exists := c.Get("username"); exists {
		return username.(string) //nolint:forcetypeassert
	}
	return ""
}
