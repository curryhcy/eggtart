package httptrace

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const feishuOpenAPIBaseURL = "https://open.feishu.cn/open-apis"

type feishuAlertClient struct {
	appID     string
	appSecret string
	baseURL   string
	client    *http.Client

	mu             sync.Mutex
	token          string
	tokenExpiresAt time.Time
	chatIDs        []string
	chatExpiresAt  time.Time
	chatCache      time.Duration
}

func newFeishuAlertClient(appID, appSecret string, chatCache time.Duration) *feishuAlertClient {
	return &feishuAlertClient{
		appID:     appID,
		appSecret: appSecret,
		baseURL:   feishuOpenAPIBaseURL,
		client:    &http.Client{Timeout: alertSendTimeout},
		chatCache: chatCache,
	}
}

func (c *feishuAlertClient) Alert(ctx context.Context, event AlertEvent) error {
	token, err := c.tenantAccessToken(ctx)
	if err != nil {
		return err
	}
	chatIDs, err := c.botChatIDs(ctx, token)
	if err != nil {
		return err
	}
	if len(chatIDs) == 0 {
		return fmt.Errorf("feishu alert: bot joined chat list is empty")
	}

	var errs []string
	for _, chatID := range chatIDs {
		if err := c.sendTextMessage(ctx, token, chatID, formatAlertText(event)); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", chatID, err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("feishu alert send failed: %s", strings.Join(errs, "; "))
	}
	return nil
}

func (c *feishuAlertClient) tenantAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.token != "" && time.Now().Before(c.tokenExpiresAt.Add(-60*time.Second)) {
		token := c.token
		c.mu.Unlock()
		return token, nil
	}
	c.mu.Unlock()

	var resp struct {
		Code              int    `json:"code"`
		Msg               string `json:"msg"`
		TenantAccessToken string `json:"tenant_access_token"`
		Expire            int    `json:"expire"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/auth/v3/tenant_access_token/internal", "", map[string]string{
		"app_id":     c.appID,
		"app_secret": c.appSecret,
	}, &resp); err != nil {
		return "", err
	}
	if resp.Code != 0 {
		return "", fmt.Errorf("feishu tenant_access_token failed: code=%d msg=%s", resp.Code, resp.Msg)
	}
	if strings.TrimSpace(resp.TenantAccessToken) == "" {
		return "", fmt.Errorf("feishu tenant_access_token is empty")
	}

	c.mu.Lock()
	c.token = resp.TenantAccessToken
	c.tokenExpiresAt = time.Now().Add(time.Duration(resp.Expire) * time.Second)
	c.mu.Unlock()
	return resp.TenantAccessToken, nil
}

func (c *feishuAlertClient) botChatIDs(ctx context.Context, token string) ([]string, error) {
	c.mu.Lock()
	if len(c.chatIDs) > 0 && time.Now().Before(c.chatExpiresAt) {
		chatIDs := append([]string(nil), c.chatIDs...)
		c.mu.Unlock()
		return chatIDs, nil
	}
	c.mu.Unlock()

	var chatIDs []string
	pageToken := ""
	for {
		path := "/im/v1/chats?page_size=100"
		if pageToken != "" {
			path += "&page_token=" + url.QueryEscape(pageToken)
		}
		var resp struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
			Data struct {
				Items []struct {
					ChatID string `json:"chat_id"`
				} `json:"items"`
				HasMore   bool   `json:"has_more"`
				PageToken string `json:"page_token"`
			} `json:"data"`
		}
		if err := c.doJSON(ctx, http.MethodGet, path, token, nil, &resp); err != nil {
			return nil, err
		}
		if resp.Code != 0 {
			return nil, fmt.Errorf("feishu list bot chats failed: code=%d msg=%s", resp.Code, resp.Msg)
		}
		for _, item := range resp.Data.Items {
			if strings.TrimSpace(item.ChatID) != "" {
				chatIDs = append(chatIDs, item.ChatID)
			}
		}
		if !resp.Data.HasMore || resp.Data.PageToken == "" {
			break
		}
		pageToken = resp.Data.PageToken
	}

	c.mu.Lock()
	c.chatIDs = append([]string(nil), chatIDs...)
	c.chatExpiresAt = time.Now().Add(c.chatCache)
	c.mu.Unlock()
	return chatIDs, nil
}

func (c *feishuAlertClient) sendTextMessage(ctx context.Context, token, chatID, text string) error {
	content, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return fmt.Errorf("marshal feishu alert content: %w", err)
	}
	var resp struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/im/v1/messages?receive_id_type=chat_id", token, map[string]string{
		"receive_id": chatID,
		"msg_type":   "text",
		"content":    string(content),
	}, &resp); err != nil {
		return err
	}
	if resp.Code != 0 {
		return fmt.Errorf("feishu send alert message failed: chat_id=%s code=%d msg=%s", chatID, resp.Code, resp.Msg)
	}
	return nil
}

func (c *feishuAlertClient) doJSON(ctx context.Context, method, path, token string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal feishu alert request: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("create feishu alert request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("send feishu alert request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read feishu alert response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("feishu alert http status=%s body=%s", resp.Status, truncateAlertBody(respBody))
	}
	if out != nil {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode feishu alert response: %w", err)
		}
	}
	return nil
}

func formatAlertText(event AlertEvent) string {
	return fmt.Sprintf(
		"三方接口超时告警\nprovider: %s\nmethod: %s\nhost: %s\npath: %s\nstatus_code: %d\nduration_ms: %d\nsuccess: %v\ntrace_id: %s\ntime: %s",
		event.Provider,
		event.Method,
		event.Host,
		event.Path,
		event.StatusCode,
		event.DurationMS,
		event.Success,
		event.TraceID,
		event.OccurredAt.Format(time.RFC3339),
	)
}

func truncateAlertBody(body []byte) string {
	const maxAlertBodyBytes = 512
	s := string(body)
	if len(s) > maxAlertBodyBytes {
		return s[:maxAlertBodyBytes] + "..."
	}
	return s
}
