package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// bodyLogWriter 用于捕获响应 body
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	_, _ = w.body.Write(b)           // 记录响应 body
	return w.ResponseWriter.Write(b) //nolint:wrapcheck // 接口方法实现
}

// FullLogger Gin 全链路日志中间件
// recordReqBody: 是否记录请求 body
// recordRespBody: 是否记录响应 body
func FullLogger(recordReqBody, recordRespBody bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成 trace_id
		traceID := uuid.New().String()
		c.Set("trace_id", traceID)
		ctxWithTrace := context.WithValue(c.Request.Context(), traceIDContextKey{}, traceID)
		c.Request = c.Request.WithContext(ctxWithTrace)

		// 安全读取请求 body
		var reqBodyStr string
		if recordReqBody && c.Request.Body != nil && c.Request.ContentLength < 2*1024*1024 {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			// 如果是合法 JSON，用 RawJSON 输出，否则用 string
			if json.Valid(bodyBytes) {
				reqBodyStr = string(bodyBytes)
			} else {
				reqBodyStr = string(bodyBytes)
			}
		}

		// 替换 ResponseWriter 捕获响应
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		start := time.Now()

		// 捕获 panic
		defer func() {
			if r := recover(); r != nil {
				log.Error().
					Str("trace_id", traceID).
					Str("path", c.Request.URL.Path).
					Str("method", c.Request.Method).
					Str("client_ip", c.ClientIP()).
					Interface("error", r).
					Str("stack", string(debug.Stack())).
					Msg("panic recovered")

				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()

		// 执行业务逻辑
		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()
		// 健康检查接口不记录日志
		if c.Request.URL.Path == "/" {
			return
		}

		// 记录响应 body
		var respBodyStr string
		if recordRespBody {
			respBodyStr = blw.body.String()
		}

		// 输出日志
		log.Info().
			Str("trace_id", traceID).
			Str("client_ip", c.ClientIP()).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Str("query", c.Request.URL.RawQuery).
			Interface("headers", c.Request.Header).
			Str("request_body", reqBodyStr).
			Int("status", statusCode).
			Str("response_body", respBodyStr).
			Dur("latency", latency).
			Str("user_agent", c.Request.UserAgent()).Send()
	}
}
