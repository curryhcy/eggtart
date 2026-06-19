package httptrace

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"eggtart-backend/pkg/logger"

	"github.com/rs/zerolog/log"
)

const eventName = "third_party_http_call"

var excludedLogPaths = map[string]struct{}{
	"/cc/describe_record_file_url": {},
	"/cc/stat_client":              {},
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
		}
	}

	if !shouldSkipLogCollection(path) {
		event := log.Info()
		if !success {
			event = log.Error()
		}

		event = event.
			Str("event", eventName).
			Str("provider", t.provider).
			Str("method", method).
			Str("host", host).
			Str("path", path).
			Int("status_code", statusCode).
			Int64("duration_ms", durationMS).
			Bool("success", success)
		if traceID != "" {
			event = event.Str("trace_id", traceID)
		}
		if err != nil {
			event = event.Err(err)
		}
		event.Msg(eventName)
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
