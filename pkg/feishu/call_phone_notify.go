package feishu

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	callPhoneNotifyAppID     = "cli_a9822b0e161bd01c"
	callPhoneNotifyAppSecret = "53rLSdCHAijWaoHCuzbxrg0M3S4zTCcW"
	feishuAPIBaseURL         = "https://open.feishu.cn/open-apis"
	callPhoneNotifyTimeout   = 10 * time.Second
)

// SendCallPhoneMessageToBotChats 向当前机器人加入的所有群发送号码分配消息。
func SendCallPhoneMessageToBotChats(ctx context.Context, agentID uint, callPhone, realPhone string) error {
	client := &callPhoneNotifyClient{
		httpClient: &http.Client{Timeout: callPhoneNotifyTimeout},
	}
	token, err := client.tenantAccessToken(ctx)
	if err != nil {
		return fmt.Errorf("get tenant access token: %w", err)
	}
	chatIDs, err := client.listBotChatIDs(ctx, token)
	if err != nil {
		return fmt.Errorf("list bot chats: %w", err)
	}
	if len(chatIDs) == 0 {
		return fmt.Errorf("bot has not joined any chat")
	}

	message := fmt.Sprintf(
		"号码分配通知\n坐席ID：%d\n拨打手机号：%s\n呼叫手机号：%s",
		agentID,
		realPhone,
		callPhone,
	)
	var failed []string
	for _, chatID := range chatIDs {
		if err := client.sendText(ctx, token, chatID, message); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", chatID, err))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("send message failed: %s", strings.Join(failed, "; "))
	}
	return nil
}

type callPhoneNotifyClient struct {
	httpClient *http.Client
	baseURL    string
}

func (c *callPhoneNotifyClient) tenantAccessToken(ctx context.Context) (string, error) {
	var resp struct {
		Code              int    `json:"code"`
		Msg               string `json:"msg"`
		TenantAccessToken string `json:"tenant_access_token"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/auth/v3/tenant_access_token/internal", "", map[string]string{
		"app_id":     callPhoneNotifyAppID,
		"app_secret": callPhoneNotifyAppSecret,
	}, &resp); err != nil {
		return "", err
	}
	if resp.Code != 0 || resp.TenantAccessToken == "" {
		return "", fmt.Errorf("code=%d msg=%s", resp.Code, resp.Msg)
	}
	return resp.TenantAccessToken, nil
}

func (c *callPhoneNotifyClient) listBotChatIDs(ctx context.Context, token string) ([]string, error) {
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
			return nil, fmt.Errorf("code=%d msg=%s", resp.Code, resp.Msg)
		}
		for _, item := range resp.Data.Items {
			if item.ChatID != "" {
				chatIDs = append(chatIDs, item.ChatID)
			}
		}
		if !resp.Data.HasMore || resp.Data.PageToken == "" {
			return chatIDs, nil
		}
		pageToken = resp.Data.PageToken
	}
}

func (c *callPhoneNotifyClient) sendText(ctx context.Context, token, chatID, text string) error {
	content, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return err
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
		return fmt.Errorf("code=%d msg=%s", resp.Code, resp.Msg)
	}
	return nil
}

func (c *callPhoneNotifyClient) doJSON(ctx context.Context, method, path, token string, body, out any) error {
	var requestBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		requestBody = bytes.NewReader(payload)
	}
	baseURL := c.baseURL
	if baseURL == "" {
		baseURL = feishuAPIBaseURL
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, requestBody)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send Feishu HTTP request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("HTTP %s: %s", resp.Status, string(responseBody))
	}
	if err := json.Unmarshal(responseBody, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
