package milkteaapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultBaseURL                    = "https://growth.tianjinzhaofa.cn"
	defaultLoginPath                  = "/api/api/zhichi_login"
	defaultGetCustomerInfoPath        = "/api/vip/insurance/get_customer_info"
	defaultGetCustomerRiskPath        = "/api/vip/insurance/get_customer_risk"
	defaultGetComplaintPath           = "/api/vip/complaint/index"
	defaultFindPaymentsPath           = "/api/vip/insurance/find_payments"
	defaultInsuranceIndexPath         = "/api/vip/insurance/index"
	defaultCustomerSMSPath            = "/api/vip/sms_send_record/customer_sms_record"
	defaultInsuranceBlockUserSavePath = "/api/vip/insurance_block_user/save"
	defaultRequestTimeout             = 8 * time.Second
)

// Client 奶茶第三方接口客户端
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient 构建客户端，baseURL 为空时使用默认域名
func NewClient(baseURL string, httpClient *http.Client) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultRequestTimeout}
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTPClient: httpClient}
}

// Login 调用第三方登录接口，获取 token
func (c *Client) Login(ctx context.Context, agentEmail string) (*SupportLoginBody, error) {
	if strings.TrimSpace(agentEmail) == "" {
		return nil, errors.New("agent_email is required")
	}

	reqBody := SupportLoginRequest{AgentEmail: agentEmail, ProductTag: 2}
	var resp SupportLoginResponse
	if err := c.doPostJSON(ctx, defaultLoginPath, "", reqBody, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("support login failed: code=%d message=%s", resp.Code, resp.Message)
	}
	if strings.TrimSpace(resp.Body.Token) == "" {
		return nil, errors.New("support login returned empty token")
	}
	return &resp.Body, nil
}

// LoginWithURL 调用指定完整地址登录（用于测试或临时切换）
func (c *Client) LoginWithURL(ctx context.Context, endpointURL, agentEmail string) (*SupportLoginBody, error) {
	if strings.TrimSpace(endpointURL) == "" {
		return nil, errors.New("endpoint url is required")
	}
	if strings.TrimSpace(agentEmail) == "" {
		return nil, errors.New("agent_email is required")
	}

	reqBody := SupportLoginRequest{AgentEmail: agentEmail, ProductTag: 2}
	var resp SupportLoginResponse
	if err := c.doPostJSON(ctx, endpointURL, "", reqBody, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("support login failed: code=%d message=%s", resp.Code, resp.Message)
	}
	if strings.TrimSpace(resp.Body.Token) == "" {
		return nil, errors.New("support login returned empty token")
	}
	return &resp.Body, nil
}

// GetCustomerInfo 查询客户信息
func (c *Client) GetCustomerInfo(ctx context.Context, bearerToken string, req GetCustomerInfoRequest) (*GetCustomerInfoBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	var resp GetCustomerInfoResponse
	if err := c.doPostJSON(ctx, defaultGetCustomerInfoPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("get customer info failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// GetCustomerRisk 查询客户风险等级
func (c *Client) GetCustomerRisk(ctx context.Context, bearerToken, phone string) (string, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return "", errors.New("bearer token is required")
	}
	if strings.TrimSpace(phone) == "" {
		return "", errors.New("phone is required")
	}

	var resp GetCustomerRiskResponse
	if err := c.doPostJSON(ctx, defaultGetCustomerRiskPath, bearerToken, GetCustomerRiskRequest{Phone: phone}, &resp); err != nil {
		return "", err
	}
	if resp.Code != 0 {
		return "", fmt.Errorf("get customer risk failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return strings.TrimSpace(resp.Body), nil
}

// GetComplaintIndex 查询投诉信息（按手机号）
func (c *Client) GetComplaintIndex(ctx context.Context, bearerToken, phone string) (*ComplaintInfoBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(phone) == "" {
		return nil, errors.New("phone is required")
	}

	query := url.Values{}
	query.Set("phone", phone)
	pathWithQuery := defaultGetComplaintPath + "?" + query.Encode()

	var resp GetComplaintIndexResponse
	if err := c.doGetJSON(ctx, pathWithQuery, bearerToken, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("get complaint info failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// FindPayments 查询订单信息
func (c *Client) FindPayments(ctx context.Context, bearerToken string, req FindPaymentsRequest) (*FindPaymentsBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	if req.Current <= 0 {
		req.Current = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 50
	}

	var resp FindPaymentsResponse
	if err := c.doPostJSON(ctx, defaultFindPaymentsPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("find payments failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// InsuranceIndex 查询保单信息
func (c *Client) InsuranceIndex(ctx context.Context, bearerToken string, req InsuranceIndexRequest) (*InsuranceIndexBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	if req.Current <= 0 {
		req.Current = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 50
	}

	var resp InsuranceIndexResponse
	if err := c.doPostJSON(ctx, defaultInsuranceIndexPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("insurance index failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// CustomerSMSRecord 查询客户短信记录
func (c *Client) CustomerSMSRecord(ctx context.Context, bearerToken string, req CustomerSMSRecordRequest) (*CustomerSMSRecordBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	var resp CustomerSMSRecordResponse
	if err := c.doPostJSON(ctx, defaultCustomerSMSPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("customer sms record failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// InsuranceBlockUserSave 保存保险屏蔽用户
func (c *Client) InsuranceBlockUserSave(ctx context.Context, bearerToken string, req InsuranceBlockUserSaveRequest) (*InsuranceBlockUserSaveResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.ShieldType) == "" {
		return nil, errors.New("shieldType is required")
	}

	var resp InsuranceBlockUserSaveResponse
	if err := c.doPostJSON(ctx, defaultInsuranceBlockUserSavePath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("insurance block user save failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp, nil
}

func (c *Client) doPostJSON(ctx context.Context, pathOrURL, bearerToken string, reqBody any, respObj any) error {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request failed: %w", err)
	}

	requestCtx := ctx
	if requestCtx == nil {
		requestCtx = context.Background()
	}
	if _, hasDeadline := requestCtx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		requestCtx, cancel = context.WithTimeout(requestCtx, defaultRequestTimeout)
		defer cancel()
	}

	targetURL := pathOrURL
	if !strings.HasPrefix(pathOrURL, "http://") && !strings.HasPrefix(pathOrURL, "https://") {
		targetURL = c.BaseURL + ensureLeadingSlash(pathOrURL)
	}

	httpReq, err := http.NewRequestWithContext(requestCtx, http.MethodPost, targetURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(bearerToken) != "" {
		httpReq.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	httpResp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	respBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("read response failed: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return fmt.Errorf("request http status=%d body=%s", httpResp.StatusCode, string(respBytes))
	}
	if err := json.Unmarshal(respBytes, respObj); err != nil {
		return fmt.Errorf("unmarshal response failed: %w", err)
	}
	return nil
}

func (c *Client) doGetJSON(ctx context.Context, pathOrURL, bearerToken string, respObj any) error {
	requestCtx := ctx
	if requestCtx == nil {
		requestCtx = context.Background()
	}
	if _, hasDeadline := requestCtx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		requestCtx, cancel = context.WithTimeout(requestCtx, defaultRequestTimeout)
		defer cancel()
	}

	targetURL := pathOrURL
	if !strings.HasPrefix(pathOrURL, "http://") && !strings.HasPrefix(pathOrURL, "https://") {
		targetURL = c.BaseURL + ensureLeadingSlash(pathOrURL)
	}

	httpReq, err := http.NewRequestWithContext(requestCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return fmt.Errorf("build request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(bearerToken) != "" {
		httpReq.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	httpResp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	respBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return fmt.Errorf("read response failed: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return fmt.Errorf("request http status=%d body=%s", httpResp.StatusCode, string(respBytes))
	}
	if err := json.Unmarshal(respBytes, respObj); err != nil {
		return fmt.Errorf("unmarshal response failed: %w", err)
	}
	return nil
}

func ensureLeadingSlash(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	return "/" + path
}
