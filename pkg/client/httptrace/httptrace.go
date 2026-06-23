package httptrace

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"eggtart-backend/pkg/logger"

	"github.com/rs/zerolog/log"
)

const eventName = "third_party_http_call"

const maxLoggedBodyBytes = 64 * 1024

var excludedLogPaths = map[string]struct{}{
	"/cc/describe_record_file_url": {},
	"/cc/stat_client":              {},
}

var sensitiveParamNames = []string{
	"authorization",
	"access_token",
	"app_secret",
	"bearer_token",
	"password",
	"secret",
	"token",
}

type transport struct {
	provider string
	base     http.RoundTripper
}

// WrapClient returns a shallow copy of client with its Transport wrapped for
// structured third-party HTTP call logging. The original client is not mutated.
func WrapClient(provider string, client *http.Client) *http.Client {
	if client == nil {
		return NewClient(provider, 0)
	}

	wrapped := *client
	wrapped.Transport = WrapTransport(provider, client.Transport)
	return &wrapped
}

// NewClient creates an HTTP client with third-party HTTP call logging enabled.
func NewClient(provider string, timeout time.Duration) *http.Client {
	client := &http.Client{}
	if timeout > 0 {
		client.Timeout = timeout
	}
	return WrapClient(provider, client)
}

// WrapTransport wraps base for structured third-party HTTP call logging.
func WrapTransport(provider string, base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	if _, ok := base.(*transport); ok {
		return base
	}
	return &transport{provider: normalizeProvider(provider), base: base}
}

func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	requestBody, requestBodyTruncated := captureRequestBody(req)
	resp, err := t.base.RoundTrip(req)
	duration := time.Since(start)
	durationMS := duration.Milliseconds()
	if duration > 0 && durationMS == 0 {
		durationMS = 1
	}

	statusCode := 0
	if resp != nil {
		statusCode = resp.StatusCode
	}

	success := err == nil && statusCode >= http.StatusOK && statusCode < http.StatusBadRequest

	path := ""
	host := ""
	method := ""
	query := ""
	traceID := ""
	if req != nil {
		method = req.Method
		traceID = logger.TraceIDFromContext(req.Context())
		if req.URL != nil {
			host = req.URL.Host
			path = req.URL.EscapedPath()
			if path == "" {
				path = "/"
			}
			query = sanitizeQuery(req.URL.Query())
		}
	}

	if !shouldSkipLogCollection(path) {
		if err != nil {
			logHTTPCall(httpCallLog{
				Provider:             t.provider,
				Method:               method,
				Host:                 host,
				Path:                 path,
				Query:                query,
				RequestBody:          requestBody,
				RequestBodyTruncated: requestBodyTruncated,
				StatusCode:           statusCode,
				DurationMS:           durationMS,
				Success:              success,
				TraceID:              traceID,
				Err:                  err,
			})
		} else if resp != nil {
			resp.Body = &loggingReadCloser{
				ReadCloser: resp.Body,
				meta: responseLogMeta{
					provider:             t.provider,
					method:               method,
					host:                 host,
					path:                 path,
					query:                query,
					requestBody:          requestBody,
					requestBodyTruncated: requestBodyTruncated,
					statusCode:           statusCode,
					durationMS:           durationMS,
					success:              success,
					traceID:              traceID,
					contentType:          resp.Header.Get("Content-Type"),
				},
				buf:                   &bytes.Buffer{},
				remainingCaptureBytes: maxLoggedBodyBytes,
			}
		} else {
			logHTTPCall(httpCallLog{
				Provider:             t.provider,
				Method:               method,
				Host:                 host,
				Path:                 path,
				Query:                query,
				RequestBody:          requestBody,
				RequestBodyTruncated: requestBodyTruncated,
				StatusCode:           statusCode,
				DurationMS:           durationMS,
				Success:              success,
				TraceID:              traceID,
			})
		}
	}

	if req != nil && !shouldSkipLogCollection(path) {
		maybeAlert(req.Context(), AlertEvent{
			Provider:   t.provider,
			Method:     method,
			Host:       host,
			Path:       path,
			StatusCode: statusCode,
			DurationMS: durationMS,
			Success:    success,
			TraceID:    traceID,
			OccurredAt: start,
		})
	}

	if err != nil {
		return resp, fmt.Errorf("third-party http request failed: provider=%s method=%s host=%s path=%s: %w", t.provider, method, host, path, err)
	}
	return resp, nil
}

type httpCallLog struct {
	Provider              string
	Method                string
	Host                  string
	Path                  string
	Query                 string
	RequestBody           string
	RequestBodyTruncated  bool
	ResponseBody          string
	ResponseBodyTruncated bool
	StatusCode            int
	DurationMS            int64
	Success               bool
	TraceID               string
	Err                   error
}

func logHTTPCall(entry httpCallLog) {
	event := log.Info()
	if !entry.Success {
		event = log.Error()
	}

	event = event.
		Str("event", eventName).
		Str("provider", entry.Provider).
		Str("method", entry.Method).
		Str("host", entry.Host).
		Str("path", entry.Path).
		Int("status_code", entry.StatusCode).
		Int64("duration_ms", entry.DurationMS).
		Bool("success", entry.Success)
	if entry.Query != "" {
		event = event.Str("request_query", entry.Query)
	}
	if entry.RequestBody != "" {
		event = event.Str("request_body", entry.RequestBody)
	}
	if entry.RequestBodyTruncated {
		event = event.Bool("request_body_truncated", true)
	}
	if entry.ResponseBody != "" {
		event = event.Str("response_body", entry.ResponseBody)
	}
	if entry.ResponseBodyTruncated {
		event = event.Bool("response_body_truncated", true)
	}
	if entry.TraceID != "" {
		event = event.Str("trace_id", entry.TraceID)
	}
	if entry.Err != nil {
		event = event.Err(entry.Err)
	}
	event.Msg(eventName)
}

type responseLogMeta struct {
	provider             string
	method               string
	host                 string
	path                 string
	query                string
	requestBody          string
	requestBodyTruncated bool
	statusCode           int
	durationMS           int64
	success              bool
	traceID              string
	contentType          string
}

type loggingReadCloser struct {
	io.ReadCloser
	meta                  responseLogMeta
	buf                   *bytes.Buffer
	remainingCaptureBytes int
	truncated             bool
	once                  sync.Once
}

func (r *loggingReadCloser) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	if n > 0 && shouldCaptureBody(r.meta.contentType) {
		if n > r.remainingCaptureBytes {
			r.buf.Write(p[:r.remainingCaptureBytes])
			r.remainingCaptureBytes = 0
			r.truncated = true
		} else {
			r.buf.Write(p[:n])
			r.remainingCaptureBytes -= n
		}
	}
	if err == io.EOF {
		r.log()
		return n, io.EOF
	}
	if err != nil {
		return n, fmt.Errorf("read third-party response body: %w", err)
	}
	return n, nil
}

func (r *loggingReadCloser) Close() error {
	err := r.ReadCloser.Close()
	r.log()
	if err != nil {
		return fmt.Errorf("close third-party response body: %w", err)
	}
	return nil
}

func (r *loggingReadCloser) log() {
	r.once.Do(func() {
		logHTTPCall(httpCallLog{
			Provider:              r.meta.provider,
			Method:                r.meta.method,
			Host:                  r.meta.host,
			Path:                  r.meta.path,
			Query:                 r.meta.query,
			RequestBody:           r.meta.requestBody,
			RequestBodyTruncated:  r.meta.requestBodyTruncated,
			ResponseBody:          sanitizeBody(r.buf.String(), r.meta.contentType),
			ResponseBodyTruncated: r.truncated,
			StatusCode:            r.meta.statusCode,
			DurationMS:            r.meta.durationMS,
			Success:               r.meta.success,
			TraceID:               r.meta.traceID,
		})
	})
}

func captureRequestBody(req *http.Request) (string, bool) {
	if req == nil || req.Body == nil || req.Body == http.NoBody || !shouldCaptureBody(req.Header.Get("Content-Type")) {
		return "", false
	}
	if req.ContentLength < 0 || req.ContentLength > maxLoggedBodyBytes {
		return "", req.ContentLength > maxLoggedBodyBytes
	}

	payload, err := io.ReadAll(req.Body)
	if err != nil {
		return "", false
	}
	_ = req.Body.Close()
	req.Body = io.NopCloser(bytes.NewReader(payload))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(payload)), nil
	}
	return sanitizeBody(string(payload), req.Header.Get("Content-Type")), false
}

func shouldCaptureBody(contentType string) bool {
	if contentType == "" {
		return false
	}
	contentType = strings.ToLower(contentType)
	return strings.Contains(contentType, "json") ||
		strings.Contains(contentType, "text/") ||
		strings.Contains(contentType, "application/x-www-form-urlencoded")
}

func sanitizeQuery(values url.Values) string {
	if len(values) == 0 {
		return ""
	}
	safe := make(url.Values, len(values))
	for key, value := range values {
		if isSensitiveParam(key) {
			safe[key] = []string{"***"}
			continue
		}
		safe[key] = append([]string(nil), value...)
	}
	return safe.Encode()
}

func sanitizeBody(body, contentType string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	if strings.Contains(strings.ToLower(contentType), "application/x-www-form-urlencoded") {
		values, err := url.ParseQuery(body)
		if err == nil {
			return sanitizeQuery(values)
		}
	}

	var data any
	if err := json.Unmarshal([]byte(body), &data); err == nil {
		data = sanitizeJSON(data)
		payload, marshalErr := json.Marshal(data)
		if marshalErr == nil {
			return string(payload)
		}
	}
	return body
}

func sanitizeJSON(v any) any {
	switch value := v.(type) {
	case map[string]any:
		for key, item := range value {
			if isSensitiveParam(key) {
				value[key] = "***"
				continue
			}
			value[key] = sanitizeJSON(item)
		}
		return value
	case []any:
		for i, item := range value {
			value[i] = sanitizeJSON(item)
		}
		return value
	default:
		return value
	}
}

func isSensitiveParam(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, keyword := range sensitiveParamNames {
		if strings.Contains(name, keyword) {
			return true
		}
	}
	return false
}

func normalizeProvider(provider string) string {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return "unknown"
	}
	return provider
}

func shouldSkipLogCollection(path string) bool {
	_, ok := excludedLogPaths[path]
	return ok
}
