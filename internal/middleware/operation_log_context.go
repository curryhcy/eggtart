package middleware

import (
	"eggtart-backend/internal/pkg/gormplugin"

	"github.com/gin-gonic/gin"
)

// OperationLogContext injects operation log context into request context.
func OperationLogContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		logCtx := &gormplugin.LogContext{
			OperatorID:    uint64(GetUserID(c)),
			OperatorName:  GetUsername(c),
			IPAddress:     c.ClientIP(),
			UserAgent:     c.Request.UserAgent(),
			RequestURL:    c.Request.URL.Path,
			RequestMethod: c.Request.Method,
		}

		c.Request = c.Request.WithContext(gormplugin.WithLogContext(c.Request.Context(), logCtx))
		c.Next()
	}
}
