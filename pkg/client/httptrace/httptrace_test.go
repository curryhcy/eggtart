package httptrace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"eggtart-backend/pkg/config"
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

func TestWrapClientLogsRequestAndResponseParams(t *testing.T) {
	buf := captureLogs(t)
	client := WrapClient("demo", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			reqBody, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("read request body: %v", err)
			}
			if !strings.Contains(string(reqBody), `"name":"alice"`) {
				t.Fatalf("request body was not preserved: %s", string(reqBody))
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"code":0,"token":"secret","data":{"ok":true}}`)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Request:    req,
			}, nil
		}),
	})

	req, err := http.NewRequest(
		http.MethodPost,
		"https://example.com/api/demo?token=secret&page=1",
		strings.NewReader(`{"name":"alice","password":"secret"}`),
	)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	logLine := buf.String()
	for _, want := range []string{
		`"request_query":"page=1&token=%2A%2A%2A"`,
		`"request_body":"{\"name\":\"alice\",\"password\":\"***\"}"`,
		`"response_body":"{\"code\":0,\"data\":{\"ok\":true},\"token\":\"***\"}"`,
	} {
		if !strings.Contains(logLine, want) {
			t.Fatalf("log missing %s: %s", want, logLine)
		}
	}
	if strings.Contains(logLine, "token=secret") || strings.Contains(logLine, `"password":"secret"`) {
		t.Fatalf("log should redact sensitive params: %s", logLine)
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

type fakeAlerter struct {
	ch    chan AlertEvent
	calls atomic.Int64
}

func (f *fakeAlerter) Alert(ctx context.Context, event AlertEvent) error {
	f.calls.Add(1)
	select {
	case f.ch <- event:
	default:
	}
	return nil
}

func configureAlertTest(t *testing.T, timeoutMS int64) *fakeAlerter {
	t.Helper()
	resetAlertStateForTest()
	prevCfg := config.GlobalConfig
	alerter := &fakeAlerter{ch: make(chan AlertEvent, 10)}
	alertState.Lock()
	alertState.alerter = alerter
	alertState.now = time.Now
	alertState.Unlock()
	config.GlobalConfig = &config.Config{
		ThirdPartyAlert: config.ThirdPartyAlertConfig{
			Enabled:         true,
			TimeoutMS:       timeoutMS,
			CooldownSeconds: 300,
			Feishu:          config.ThirdPartyAlertFeishu{AppID: "app", AppSecret: "secret"},
		},
	}
	t.Cleanup(func() {
		config.GlobalConfig = prevCfg
		resetAlertStateForTest()
	})
	return alerter
}

func TestAlertTriggeredWhenDurationExceedsThreshold(t *testing.T) {
	alerter := configureAlertTest(t, 1)
	client := WrapClient("demo", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			time.Sleep(2 * time.Millisecond)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       http.NoBody,
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	})

	req, err := http.NewRequest(http.MethodGet, "https://example.com/slow", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_ = resp.Body.Close()

	select {
	case event := <-alerter.ch:
		if event.Provider != "demo" || event.Path != "/slow" || event.DurationMS < 1 {
			t.Fatalf("unexpected alert event: %+v", event)
		}
	case <-time.After(time.Second):
		t.Fatal("expected alert")
	}
}

func TestAlertNotTriggeredBelowThreshold(t *testing.T) {
	alerter := configureAlertTest(t, 999999)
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

	req, err := http.NewRequest(http.MethodGet, "https://example.com/fast", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_ = resp.Body.Close()

	select {
	case event := <-alerter.ch:
		t.Fatalf("unexpected alert event: %+v", event)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestAlertCooldownSuppressesDuplicateProviderPath(t *testing.T) {
	alerter := configureAlertTest(t, 1)
	client := WrapClient("demo", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			time.Sleep(2 * time.Millisecond)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       http.NoBody,
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	})

	for i := 0; i < 2; i++ {
		req, err := http.NewRequest(http.MethodGet, "https://example.com/slow", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("do request: %v", err)
		}
		_ = resp.Body.Close()
	}

	select {
	case <-alerter.ch:
	case <-time.After(time.Second):
		t.Fatal("expected first alert")
	}
	select {
	case event := <-alerter.ch:
		t.Fatalf("unexpected duplicate alert: %+v", event)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestAlertSkipsFeishuAlertProvider(t *testing.T) {
	alerter := configureAlertTest(t, 1)
	client := WrapClient("feishu_alert", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			time.Sleep(2 * time.Millisecond)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       http.NoBody,
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	})

	req, err := http.NewRequest(http.MethodGet, "https://open.feishu.cn/open-apis/im/v1/chats", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_ = resp.Body.Close()

	select {
	case event := <-alerter.ch:
		t.Fatalf("unexpected alert event: %+v", event)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestExcludedPathSkipsLogAndAlert(t *testing.T) {
	buf := captureLogs(t)
	alerter := configureAlertTest(t, 1)
	client := WrapClient("demo", &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			time.Sleep(2 * time.Millisecond)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       http.NoBody,
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	})

	req, err := http.NewRequest(http.MethodGet, "https://example.com/cc/stat_client", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_ = resp.Body.Close()

	if got := buf.String(); strings.Contains(got, `"event":"third_party_http_call"`) {
		t.Fatalf("excluded path should not be logged: %s", got)
	}

	select {
	case event := <-alerter.ch:
		t.Fatalf("excluded path should not alert: %+v", event)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestFeishuAlertClientSendsToJoinedChatsAndCachesTokenAndChats(t *testing.T) {
	var tokenCalls atomic.Int64
	var chatCalls atomic.Int64
	var sentMu sync.Mutex
	var sentChats []string

	client := newFeishuAlertClient("app", "secret", time.Minute)
	client.baseURL = "https://feishu.test"
	client.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var body any
		switch r.URL.Path {
		case "/auth/v3/tenant_access_token/internal":
			tokenCalls.Add(1)
			body = map[string]any{
				"code":                0,
				"msg":                 "ok",
				"tenant_access_token": "t-test",
				"expire":              7200,
			}
		case "/im/v1/chats":
			chatCalls.Add(1)
			if r.Header.Get("Authorization") != "Bearer t-test" {
				t.Fatalf("missing auth header: %s", r.Header.Get("Authorization"))
			}
			if r.URL.Query().Get("page_token") == "" {
				body = map[string]any{
					"code": 0,
					"msg":  "ok",
					"data": map[string]any{
						"items":      []map[string]string{{"chat_id": "oc_1"}},
						"has_more":   true,
						"page_token": "p2",
					},
				}
			} else {
				body = map[string]any{
					"code": 0,
					"msg":  "ok",
					"data": map[string]any{
						"items":    []map[string]string{{"chat_id": "oc_2"}},
						"has_more": false,
					},
				}
			}
		case "/im/v1/messages":
			if r.URL.Query().Get("receive_id_type") != "chat_id" {
				t.Fatalf("unexpected receive_id_type: %s", r.URL.RawQuery)
			}
			reqBody, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			var payload struct {
				ReceiveID string `json:"receive_id"`
				MsgType   string `json:"msg_type"`
				Content   string `json:"content"`
			}
			if err := json.Unmarshal(reqBody, &payload); err != nil {
				t.Fatalf("decode message body: %v body=%s", err, string(reqBody))
			}
			if payload.MsgType != "text" || !strings.Contains(payload.Content, "三方接口超时告警") {
				t.Fatalf("unexpected message payload: %+v", payload)
			}
			sentMu.Lock()
			sentChats = append(sentChats, payload.ReceiveID)
			sentMu.Unlock()
			body = map[string]any{"code": 0, "msg": "ok"}
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(payload)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	})}
	if err := client.Alert(context.Background(), AlertEvent{
		Provider:   "demo",
		Method:     http.MethodGet,
		Host:       "example.com",
		Path:       "/slow",
		StatusCode: http.StatusOK,
		DurationMS: 3000,
		Success:    true,
		TraceID:    "trace-1",
		OccurredAt: time.Unix(100, 0),
	}); err != nil {
		t.Fatalf("alert failed: %v", err)
	}
	if err := client.Alert(context.Background(), AlertEvent{
		Provider:   "demo",
		Method:     http.MethodGet,
		Host:       "example.com",
		Path:       "/slow",
		StatusCode: http.StatusOK,
		DurationMS: 3001,
		Success:    true,
		TraceID:    "trace-2",
		OccurredAt: time.Unix(101, 0),
	}); err != nil {
		t.Fatalf("second alert failed: %v", err)
	}

	if tokenCalls.Load() != 1 {
		t.Fatalf("token should be cached, got calls=%d", tokenCalls.Load())
	}
	if chatCalls.Load() != 2 {
		t.Fatalf("chat list should be cached, got calls=%d", chatCalls.Load())
	}
	sentMu.Lock()
	defer sentMu.Unlock()
	if got, want := strings.Join(sentChats, ","), "oc_1,oc_2,oc_1,oc_2"; got != want {
		t.Fatalf("unexpected sent chats: got %s want %s", got, want)
	}
}

func TestFeishuAlertClientReturnsTokenError(t *testing.T) {
	client := newFeishuAlertClient("app", "secret", time.Minute)
	client.baseURL = "https://feishu.test"
	client.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		payload, err := json.Marshal(map[string]any{"code": 999, "msg": "bad app"})
		if err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(payload)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	})}
	err := client.Alert(context.Background(), AlertEvent{Provider: "demo", DurationMS: 3000})
	if err == nil || !strings.Contains(err.Error(), "tenant_access_token") {
		t.Fatalf("expected token error, got %v", err)
	}
}

func TestFeishuAlertClientReturnsChatListError(t *testing.T) {
	client := newFeishuAlertClient("app", "secret", time.Minute)
	client.baseURL = "https://feishu.test"
	client.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var body map[string]any
		if r.URL.Path == "/auth/v3/tenant_access_token/internal" {
			body = map[string]any{"code": 0, "msg": "ok", "tenant_access_token": "t-test", "expire": 7200}
		} else {
			body = map[string]any{"code": 999, "msg": "no permission"}
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(payload)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	})}

	err := client.Alert(context.Background(), AlertEvent{Provider: "demo", DurationMS: 3000})
	if err == nil || !strings.Contains(err.Error(), "list bot chats") {
		t.Fatalf("expected chat list error, got %v", err)
	}
}

func TestFeishuAlertClientReturnsMessageError(t *testing.T) {
	client := newFeishuAlertClient("app", "secret", time.Minute)
	client.baseURL = "https://feishu.test"
	client.client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var body map[string]any
		switch r.URL.Path {
		case "/auth/v3/tenant_access_token/internal":
			body = map[string]any{"code": 0, "msg": "ok", "tenant_access_token": "t-test", "expire": 7200}
		case "/im/v1/chats":
			body = map[string]any{
				"code": 0,
				"msg":  "ok",
				"data": map[string]any{
					"items":    []map[string]string{{"chat_id": "oc_1"}},
					"has_more": false,
				},
			}
		default:
			body = map[string]any{"code": 999, "msg": "send failed"}
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(bytes.NewReader(payload)),
			Header:     make(http.Header),
			Request:    r,
		}, nil
	})}

	err := client.Alert(context.Background(), AlertEvent{Provider: "demo", DurationMS: 3000})
	if err == nil || !strings.Contains(err.Error(), "send alert message failed") {
		t.Fatalf("expected message error, got %v", err)
	}
}

func TestManualFeishuAlertRealAddress(t *testing.T) {
	if os.Getenv("FEISHU_ALERT_INTEGRATION") != "send-real" {
		t.Skip("set FEISHU_ALERT_INTEGRATION=send-real to send a real Feishu alert")
	}

	client := newFeishuAlertClient(
		"cli_aaa5050014fa1bee",
		"K35PFcbZ6QUkCONlnFfqkXaaIc2DzQTI",
		0,
	)
	if err := client.Alert(context.Background(), AlertEvent{
		Provider:   "manual_test",
		Method:     http.MethodPost,
		Host:       "growth.tianjinzhaofa.cn",
		Path:       "/manual/feishu-alert-test1",
		StatusCode: http.StatusOK,
		DurationMS: 3000,
		Success:    true,
		TraceID:    "manual-feishu-alert-test1",
		OccurredAt: time.Now(),
	}); err != nil {
		t.Fatalf("send real feishu alert: %v", err)
	}
}
