package feishuopen

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"eggtart-backend/pkg/client/httptrace"
)

const (
	defaultBaseURL     = "https://open.feishu.cn/open-apis"
	defaultHTTPTimeout = 15 * time.Second
	bitableBatchSize   = 100
	maxRetries         = 3
)

type Client struct {
	appID      string
	appSecret  string
	baseURL    string
	httpClient *http.Client

	mu       sync.Mutex
	token    string
	tokenExp time.Time
}

type Option func(*Client)

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httptrace.WrapClient("feishuopen", httpClient)
		}
	}
}

func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if baseURL != "" {
			c.baseURL = baseURL
		}
	}
}

func NewClient(appID, appSecret string, opts ...Option) *Client {
	c := &Client{
		appID:      appID,
		appSecret:  appSecret,
		baseURL:    defaultBaseURL,
		httpClient: httptrace.NewClient("feishuopen", defaultHTTPTimeout),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type WikiNode struct {
	ObjType  string `json:"obj_type"`
	ObjToken string `json:"obj_token"`
}

type ChatInfo struct {
	ChatID string `json:"chat_id"`
	Name   string `json:"name"`
}

type Message struct {
	MessageID  string      `json:"message_id"`
	MsgType    string      `json:"msg_type"`
	CreateTime string      `json:"create_time"`
	Body       MessageBody `json:"body"`
	Sender     Sender      `json:"sender"`
}

type MessageBody struct {
	Content string `json:"content"`
}

type Sender struct {
	ID string `json:"id"`
}

func (c *Client) WikiNode(ctx context.Context, nodeToken string) (*WikiNode, error) {
	var resp struct {
		Node WikiNode `json:"node"`
	}
	if err := c.do(ctx, http.MethodGet, "/wiki/v2/spaces/get_node", url.Values{"token": []string{nodeToken}}, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Node, nil
}

func (c *Client) ChatInfo(ctx context.Context, chatID string) (*ChatInfo, error) {
	var resp ChatInfo
	if err := c.do(ctx, http.MethodGet, "/im/v1/chats/"+url.PathEscape(chatID), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListMessages(ctx context.Context, chatID string, startTS, endTS int64) ([]Message, error) {
	var out []Message
	var pageToken string
	for {
		params := url.Values{
			"container_id_type": []string{"chat"},
			"container_id":      []string{chatID},
			"start_time":        []string{strconv.FormatInt(startTS, 10)},
			"end_time":          []string{strconv.FormatInt(endTS, 10)},
			"sort_type":         []string{"ByCreateTimeAsc"},
			"page_size":         []string{"50"},
		}
		if pageToken != "" {
			params.Set("page_token", pageToken)
		}

		var resp struct {
			Items     []Message `json:"items"`
			HasMore   bool      `json:"has_more"`
			PageToken string    `json:"page_token"`
		}
		if err := c.do(ctx, http.MethodGet, "/im/v1/messages", params, nil, &resp); err != nil {
			return nil, err
		}
		out = append(out, resp.Items...)
		if !resp.HasMore {
			break
		}
		pageToken = resp.PageToken
		if pageToken == "" {
			break
		}
	}
	return out, nil
}

func (c *Client) BitableBatchCreate(ctx context.Context, appToken, tableID string, records []map[string]any) error {
	for i := 0; i < len(records); i += bitableBatchSize {
		end := i + bitableBatchSize
		if end > len(records) {
			end = len(records)
		}
		chunk := records[i:end]
		payload := struct {
			Records []struct {
				Fields map[string]any `json:"fields"`
			} `json:"records"`
		}{Records: make([]struct {
			Fields map[string]any `json:"fields"`
		}, 0, len(chunk))}
		for _, fields := range chunk {
			payload.Records = append(payload.Records, struct {
				Fields map[string]any `json:"fields"`
			}{Fields: fields})
		}
		path := fmt.Sprintf("/bitable/v1/apps/%s/tables/%s/records/batch_create", url.PathEscape(appToken), url.PathEscape(tableID))
		if err := c.do(ctx, http.MethodPost, path, nil, payload, nil); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) tenantAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.token != "" && time.Now().Before(c.tokenExp.Add(-60*time.Second)) {
		token := c.token
		c.mu.Unlock()
		return token, nil
	}
	c.mu.Unlock()

	var resp struct {
		TenantAccessToken string `json:"tenant_access_token"`
		Expire            int    `json:"expire"`
	}
	err := c.doWithoutAuth(ctx, http.MethodPost, "/auth/v3/tenant_access_token/internal", nil, map[string]string{
		"app_id":     c.appID,
		"app_secret": c.appSecret,
	}, &resp)
	if err != nil {
		return "", err
	}
	if resp.TenantAccessToken == "" {
		return "", fmt.Errorf("feishu returned empty tenant_access_token")
	}

	c.mu.Lock()
	c.token = resp.TenantAccessToken
	c.tokenExp = time.Now().Add(time.Duration(resp.Expire) * time.Second)
	c.mu.Unlock()
	return resp.TenantAccessToken, nil
}

func (c *Client) resetToken() {
	c.mu.Lock()
	c.token = ""
	c.tokenExp = time.Time{}
	c.mu.Unlock()
}

func (c *Client) do(ctx context.Context, method, path string, params url.Values, body any, data any) error {
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		token, err := c.tenantAccessToken(ctx)
		if err != nil {
			return err
		}
		err = c.doRequest(ctx, method, path, params, body, data, token)
		if err == nil {
			return nil
		}
		if feishuErr, ok := err.(*apiError); ok && (feishuErr.Code == 99991663 || feishuErr.Code == 99991661) {
			c.resetToken()
		}
		lastErr = err
		if attempt < maxRetries-1 {
			time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
		}
	}
	return lastErr
}

func (c *Client) doWithoutAuth(ctx context.Context, method, path string, params url.Values, body any, data any) error {
	return c.doRequest(ctx, method, path, params, body, data, "")
}

func (c *Client) doRequest(ctx context.Context, method, path string, params url.Values, body any, data any, token string) error {
	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal feishu request body: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	reqURL := c.baseURL + path
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return fmt.Errorf("create feishu request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send feishu request: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read feishu response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("feishu http status %s: %s", resp.Status, string(respBody))
	}

	var envelope struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(respBody, &envelope); err != nil {
		return fmt.Errorf("decode feishu response: %w", err)
	}
	if envelope.Code != 0 {
		return &apiError{Code: envelope.Code, Msg: envelope.Msg}
	}
	if data != nil {
		payload := envelope.Data
		if len(payload) == 0 {
			payload = respBody
		}
		if err := json.Unmarshal(payload, data); err != nil {
			return fmt.Errorf("decode feishu response data: %w", err)
		}
	}
	return nil
}

type apiError struct {
	Code int
	Msg  string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("feishu api error: code=%d msg=%s", e.Code, e.Msg)
}
