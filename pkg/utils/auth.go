package utils

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
)

// ParseTokenFromHeader 从 gin.Context 的 Authorization header 中解析 token 并返回 Claims
// Header 格式要求: "Authorization: Bearer <token>"
func ParseTokenFromHeader(c *gin.Context) (*Claims, error) {
	if c == nil {
		return nil, errors.New("missing context")
	}
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return nil, errors.New("missing Authorization header")
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, errors.New("invalid auth header")
	}
	token := parts[1]
	claims, err := ParseToken(token)
	if err != nil {
		return nil, err
	}
	return claims, nil
}
