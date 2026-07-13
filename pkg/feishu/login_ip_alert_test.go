package feishu

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatLoginIPAlertMessage(t *testing.T) {
	t.Parallel()
	require.Equal(t,
		"登入账号：alice\n坐席姓名：张三\n异常IP地址：203.0.113.8\nIP归属地：广东省 深圳市\n部门：客服一部\n角色：客服、班组长",
		FormatLoginIPAlertMessage(LoginIPAlert{
			Username: "alice", AgentName: "张三", IPAddress: "203.0.113.8",
			IPAddressLocation: "广东省 深圳市", DepartmentName: "客服一部",
			RoleNames: []string{"客服", " ", "班组长"},
		}),
	)
	require.Equal(t,
		"登入账号：bob\n坐席姓名：无\n异常IP地址：2001:db8::1\nIP归属地：未知\n部门：客服二部\n角色：无",
		FormatLoginIPAlertMessage(LoginIPAlert{
			Username: "bob", IPAddress: "2001:db8::1", DepartmentName: "客服二部",
		}),
	)
}

func TestLoginIPAlertClientSendsAllChatsAndCaches(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	tokenCalls := 0
	chatCalls := 0
	messages := make([]map[string]string, 0)
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/auth/v3/tenant_access_token/internal":
			tokenCalls++
			return jsonHTTPResponse(`{"code":0,"tenant_access_token":"token","expire":7200}`), nil
		case "/im/v1/chats":
			chatCalls++
			require.Equal(t, "Bearer token", r.Header.Get("Authorization"))
			return jsonHTTPResponse(`{"code":0,"data":{"items":[{"chat_id":"chat-1"},{"chat_id":"chat-2"}],"has_more":false}}`), nil
		case "/im/v1/messages":
			var body map[string]string
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			messages = append(messages, body)
			return jsonHTTPResponse(`{"code":0,"msg":"success"}`), nil
		default:
			return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("not found"))}, nil
		}
	})}

	client := newLoginIPAlertClient("app", "secret", "https://feishu.test", httpClient)
	alert := LoginIPAlert{
		Username: "alice", AgentName: "张三", IPAddress: "203.0.113.8",
		DepartmentName: "客服部", RoleNames: []string{"客服"},
	}
	require.NoError(t, client.Send(context.Background(), alert))
	require.NoError(t, client.Send(context.Background(), alert))

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, tokenCalls)
	require.Equal(t, 1, chatCalls)
	require.Len(t, messages, 4)
	for _, message := range messages {
		require.Equal(t, "text", message["msg_type"])
		var content map[string]string
		require.NoError(t, json.Unmarshal([]byte(message["content"]), &content))
		require.Equal(t, FormatLoginIPAlertMessage(alert), content["text"])
	}
}

func TestLoginIPAlertClientFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		transport roundTripFunc
	}{
		{
			name: "token failure",
			transport: func(_ *http.Request) (*http.Response, error) {
				return jsonHTTPResponse(`{"code":999,"msg":"token failed"}`), nil
			},
		},
		{
			name: "chat list failure",
			transport: func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/auth/v3/tenant_access_token/internal" {
					return jsonHTTPResponse(`{"code":0,"tenant_access_token":"token","expire":7200}`), nil
				}
				return jsonHTTPResponse(`{"code":998,"msg":"list failed"}`), nil
			},
		},
		{
			name: "message failure",
			transport: func(r *http.Request) (*http.Response, error) {
				switch r.URL.Path {
				case "/auth/v3/tenant_access_token/internal":
					return jsonHTTPResponse(`{"code":0,"tenant_access_token":"token","expire":7200}`), nil
				case "/im/v1/chats":
					return jsonHTTPResponse(`{"code":0,"data":{"items":[{"chat_id":"chat-1"}]}}`), nil
				default:
					return jsonHTTPResponse(`{"code":997,"msg":"send failed"}`), nil
				}
			},
		},
		{
			name: "timeout",
			transport: func(_ *http.Request) (*http.Response, error) {
				return nil, context.DeadlineExceeded
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			httpClient := &http.Client{Transport: test.transport}
			client := newLoginIPAlertClient("app", "secret", "https://feishu.test", httpClient)
			require.Error(t, client.Send(context.Background(), LoginIPAlert{Username: "alice"}))
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonHTTPResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
