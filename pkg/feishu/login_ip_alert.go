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
	"sync"
	"time"
)

const (
	loginIPAlertAppID       = "cli_aade2ff196785cd3"
	loginIPAlertAppSecret   = "FYjrS17x5h4TCMr76PlSzblbBeXupAHB"
	loginIPAlertTimeout     = 8 * time.Second
	loginIPAlertChatCache   = 10 * time.Minute
	loginIPAlertTokenLeeway = time.Minute
)

// LoginIPAlert contains the fields delivered for an abnormal login IP.
type LoginIPAlert struct {
	Username          string
	AgentName         string
	IPAddress         string
	IPAddressLocation string
	DepartmentName    string
	RoleNames         []string
}

var defaultLoginIPAlertClient = newLoginIPAlertClient(
	loginIPAlertAppID,
	loginIPAlertAppSecret,
	feishuAPIBaseURL,
	&http.Client{Timeout: loginIPAlertTimeout},
)

// SendLoginIPAlertToBotChats sends an abnormal login IP message to every chat joined by the bot.
func SendLoginIPAlertToBotChats(ctx context.Context, alert LoginIPAlert) error {
	return defaultLoginIPAlertClient.Send(ctx, alert)
}

func FormatLoginIPAlertMessage(alert LoginIPAlert) string {
	agentName := strings.TrimSpace(alert.AgentName)
	if agentName == "" {
		agentName = "无"
	}
	ipAddressLocation := strings.TrimSpace(alert.IPAddressLocation)
	if ipAddressLocation == "" {
		ipAddressLocation = "未知"
	}
	roleNames := make([]string, 0, len(alert.RoleNames))
	for _, roleName := range alert.RoleNames {
		if roleName = strings.TrimSpace(roleName); roleName != "" {
			roleNames = append(roleNames, roleName)
		}
	}
	roles := "无"
	if len(roleNames) > 0 {
		roles = strings.Join(roleNames, "、")
	}
	return fmt.Sprintf(
		"登入账号：%s\n坐席姓名：%s\n异常IP地址：%s\nIP归属地：%s\n部门：%s\n角色：%s",
		alert.Username,
		agentName,
		alert.IPAddress,
		ipAddressLocation,
		alert.DepartmentName,
		roles,
	)
}

type loginIPAlertClient struct {
	appID      string
	appSecret  string
	baseURL    string
	httpClient *http.Client
	now        func() time.Time

	mu             sync.Mutex
	token          string
	tokenExpiresAt time.Time
	chatIDs        []string
	chatExpiresAt  time.Time
}

func newLoginIPAlertClient(appID, appSecret, baseURL string, httpClient *http.Client) *loginIPAlertClient {
	return &loginIPAlertClient{
		appID:      appID,
		appSecret:  appSecret,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
		now:        time.Now,
	}
}

func (c *loginIPAlertClient) Send(ctx context.Context, alert LoginIPAlert) error {
	token, err := c.tenantAccessToken(ctx)
	if err != nil {
		return fmt.Errorf("获取tenant token失败: %w", err)
	}
	chatIDs, err := c.listBotChatIDs(ctx, token)
	if err != nil {
		return fmt.Errorf("查询机器人群聊失败: %w", err)
	}
	if len(chatIDs) == 0 {
		return fmt.Errorf("机器人未加入任何群聊")
	}

	message := FormatLoginIPAlertMessage(alert)
	failed := make([]string, 0)
	for _, chatID := range chatIDs {
		if err := c.sendText(ctx, token, chatID, message); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", chatID, err))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("发送飞书登录IP告警失败: %s", strings.Join(failed, "; "))
	}
	return nil
}

func (c *loginIPAlertClient) tenantAccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && c.now().Add(loginIPAlertTokenLeeway).Before(c.tokenExpiresAt) {
		return c.token, nil
	}

	var response struct {
		Code              int    `json:"code"`
		Msg               string `json:"msg"`
		TenantAccessToken string `json:"tenant_access_token"`
		Expire            int    `json:"expire"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/auth/v3/tenant_access_token/internal", "", map[string]string{
		"app_id":     c.appID,
		"app_secret": c.appSecret,
	}, &response); err != nil {
		return "", err
	}
	if response.Code != 0 || strings.TrimSpace(response.TenantAccessToken) == "" {
		return "", fmt.Errorf("code=%d msg=%s", response.Code, response.Msg)
	}
	c.token = response.TenantAccessToken
	c.tokenExpiresAt = c.now().Add(time.Duration(response.Expire) * time.Second)
	return c.token, nil
}

func (c *loginIPAlertClient) listBotChatIDs(ctx context.Context, token string) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.chatIDs != nil && c.now().Before(c.chatExpiresAt) {
		return append([]string(nil), c.chatIDs...), nil
	}

	chatIDs := make([]string, 0)
	pageToken := ""
	for {
		path := "/im/v1/chats?page_size=100"
		if pageToken != "" {
			path += "&page_token=" + url.QueryEscape(pageToken)
		}
		var response struct {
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
		if err := c.doJSON(ctx, http.MethodGet, path, token, nil, &response); err != nil {
			return nil, err
		}
		if response.Code != 0 {
			return nil, fmt.Errorf("code=%d msg=%s", response.Code, response.Msg)
		}
		for _, item := range response.Data.Items {
			if chatID := strings.TrimSpace(item.ChatID); chatID != "" {
				chatIDs = append(chatIDs, chatID)
			}
		}
		if !response.Data.HasMore || response.Data.PageToken == "" {
			break
		}
		pageToken = response.Data.PageToken
	}
	c.chatIDs = append([]string(nil), chatIDs...)
	c.chatExpiresAt = c.now().Add(loginIPAlertChatCache)
	return chatIDs, nil
}

func (c *loginIPAlertClient) sendText(ctx context.Context, token, chatID, text string) error {
	content, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return err
	}
	var response struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/im/v1/messages?receive_id_type=chat_id", token, map[string]string{
		"receive_id": chatID,
		"msg_type":   "text",
		"content":    string(content),
	}, &response); err != nil {
		return err
	}
	if response.Code != 0 {
		return fmt.Errorf("code=%d msg=%s", response.Code, response.Msg)
	}
	return nil
}

func (c *loginIPAlertClient) doJSON(ctx context.Context, method, path, token string, body, out any) error {
	var requestBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		requestBody = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, requestBody)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("发送飞书HTTP请求失败: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("HTTP %s: %s", response.Status, string(responseBody))
	}
	if err := json.Unmarshal(responseBody, out); err != nil {
		return fmt.Errorf("解析飞书响应失败: %w", err)
	}
	return nil
}
