package httptrace

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"eggtart-backend/pkg/logger"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	prev := log.Logger
	log.Logger = zerolog.New(buf)
	t.Cleanup(func() {
		log.Logger = prev
	})
	return buf
}

func TestWrapClientLogsSuccessfulResponse(t *testing.T) {
	buf := captureLogs(t)
	client := WrapClient("demo", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       http.NoBody,
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	})

	ctx := logger.WithTraceID(context.Background(), "trace-1")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.com/api/demo?token=secret", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_ = resp.Body.Close()

	logLine := buf.String()
	for _, want := range []string{
		`"event":"third_party_http_call"`,
		`"provider":"demo"`,
		`"method":"GET"`,
		`"host":"example.com"`,
		`"path":"/api/demo"`,
		`"status_code":200`,
		`"success":true`,
		`"trace_id":"trace-1"`,
	} {
		if !strings.Contains(logLine, want) {
			t.Fatalf("log missing %s: %s", want, logLine)
		}
	}
	if strings.Contains(logLine, "token=secret") {
		t.Fatalf("log should not include raw query: %s", logLine)
	}
	if !strings.Contains(logLine, `"duration_ms":`) {
		t.Fatalf("log missing duration_ms: %s", logLine)
	}
	if strings.Contains(logLine, `"duration_ms":0`) {
		t.Fatalf("duration_ms should be positive: %s", logLine)
	}
}

func TestWrapClientLogsNetworkError(t *testing.T) {
	buf := captureLogs(t)
	client := WrapClient("demo", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		}),
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/api/demo", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	_, err = client.Do(req)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "third-party http request failed") {
		t.Fatalf("error missing wrapper context: %v", err)
	}
	if !strings.Contains(err.Error(), "dial failed") {
		t.Fatalf("error missing original cause: %v", err)
	}

	logLine := buf.String()
	for _, want := range []string{
		`"event":"third_party_http_call"`,
		`"provider":"demo"`,
		`"method":"POST"`,
		`"status_code":0`,
		`"success":false`,
		`"error":"dial failed"`,
	} {
		if !strings.Contains(logLine, want) {
			t.Fatalf("log missing %s: %s", want, logLine)
		}
	}
}

func TestWrapClientPreservesExistingTransport(t *testing.T) {
	called := false
	client := WrapClient("demo", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			called = true
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       http.NoBody,
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	})

	req, err := http.NewRequest(http.MethodGet, "https://example.com/ping", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_ = resp.Body.Close()
	if !called {
		t.Fatal("custom transport was not called")
	}
}
