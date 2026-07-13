package milkteaapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"eggtart-backend/pkg/client/httptrace"
)

const (
	DefaultBaseURL                          = "https://growth.tianjinzhaofa.cn"
	defaultLoginPath                        = "/api/api/zhichi_login"
	defaultSaveSMSCallTaskPath              = "/api/api/zhichi/save_sms_call_task"
	defaultGetCustomerInfoPath              = "/api/vip/insurance/get_customer_info"
	defaultGetCustomerRiskPath              = "/api/vip/insurance/get_customer_risk"
	defaultGetCustomerRiskV2Path            = "/api/vip/insurance/get_customer_risk_v2"
	defaultGetComplaintPath                 = "/api/vip/complaint/index"
	defaultIndustryQueryPath                = "/api/vip/industry/query"
	defaultFindPaymentsPath                 = "/api/vip/insurance/find_payments"
	defaultInsuranceIndexPath               = "/api/vip/insurance/index"
	defaultCustomerSMSPath                  = "/api/vip/sms_send_record/customer_sms_record"
	defaultQuerySignPath                    = "/api/vip/sms_send_record/query_sign"
	defaultSMSignOptionsPath                = "/api/vip/sms_sign/options"
	defaultSMSTemplateSelfIndexPath         = "/api/vip/sms_template_self/index"
	defaultInsuranceBlockUserSavePath       = "/api/vip/insurance_block_user/save"
	defaultRequestTimeout                   = 8 * time.Second
	defaultSMSInsurancePlaceholderQueryPath = "/api/vip/sms_send_record/kf/insurance_placeholder_query"
	defaultSMSInsuranceSendPath             = "/api/vip/sms_send_record/kf/insurance_sms_send"
	defaultSMSSendExistPath                 = "/api/vip/sms_send_record/kf/query_sms_send_exist"
	defaultSmsSendBatchSavePath             = "/api/vip/sms_send_batch/save"
	defaultCreateUserPath                   = "/api/user/create"
	defaultBatchCreateUserPath              = "/api/user/batch_create"
	defaultIndexUserPath                    = "/api/user/index"
	defaultEditUserPath                     = "/api/user/edit"
	defaultGetInsuranceSignaturePath        = "/api/vip/sms_send_record/kf/get_insurance_signature"
	defaultGetLatestInsuranceSignaturePath  = "/api/vip/sms_send_record/kf/get_latest_insurance_signature"
	defaultMarkUserRiskTagPath              = "/api/api/eggtart/mark_user_risk_tag"
	defaultCreateUserRiskTagPath            = "/api/api/zhichi/create_user_risk_tag"
	defaultLatestUserRiskTagPath            = "/api/api/zhichi/latest_user_risk_tag"
	defaultLatestSMSSignaturePath           = "/api/api/eggtart/latest_sms_signature"
	defaultEggtartTicketReplyPath           = "/api/api/eggtart/ticket/reply"
	defaultUnsignByPhonePath                = "/api/api/eggtart/unsign_by_phone"
	defaultMarkFaceVerifyPassPath           = "/api/mark_face_verify_pass"
	defaultGetCallRecordsByPhonePath        = "/api/vip/zhichi/get_call_records_by_phone"
	defaultCallTranscriptDetailPath         = "/api/vip/quality_inspection/call_transcript/detail"
	defaultIncomingCallTrunkListPath        = "/api/vip/gigi_dynamic_config/incoming_call_trunk_list"
	defaultConfigByKeyPath                  = "/api/vip/gigi_dynamic_config/config_by_key"
	defaultAutoCallPhoneCategory            = "insurance"
	defaultAutoCallPhoneConfigKey           = "auto_call_phpne"
	defaultEggtartAIStreamPath              = "/api/vip/gigi_dynamic_config/eggtart_ai_stream"
	defaultGigiDynamicConfigGetPagePath     = "/api/vip/gigi_dynamic_config/index"
)

// Client 奶茶第三方接口客户端
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type smsCallTaskRequest struct {
	CallID         string `json:"callID"`
	CustomerNumber string `json:"customerNumber"`
	StartTime      int    `json:"startTime"`
	EndTime        int    `json:"endTime"`
	GatewayNumber  string `json:"gatewayNumber"`
	BusinessScene  int    `json:"businessScene"`
}

// NewClient 构建客户端，baseURL 为空时使用默认域名
func NewClient(baseURL string, httpClient *http.Client) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}
	if httpClient == nil {
		httpClient = httptrace.NewClient("milkteaapi", defaultRequestTimeout)
	} else {
		httpClient = httptrace.WrapClient("milkteaapi", httpClient)
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTPClient: httpClient}
}

// Login 调用第三方登录接口，获取 token
//
//nolint:mnd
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

// LoginWithURL 调用指定地址的登录接口，获取 token
//
//nolint:mnd // 包含业务常量，如ProductTag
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

// SaveSMSCallTask 执行自主退短信任务。
func (c *Client) SaveSMSCallTask(ctx context.Context, bearerToken, callID, customerNumber string, startTime, endTime int, gatewayNumber string, businessScene int) error {
	if strings.TrimSpace(bearerToken) == "" {
		return errors.New("bearer token is required")
	}
	if strings.TrimSpace(callID) == "" {
		return errors.New("callID is required")
	}
	if strings.TrimSpace(customerNumber) == "" {
		return errors.New("customerNumber is required")
	}
	if strings.TrimSpace(gatewayNumber) == "" {
		return errors.New("gatewayNumber is required")
	}
	if businessScene <= 0 {
		return errors.New("businessScene is required")
	}

	reqBody := smsCallTaskRequest{
		CallID:         callID,
		CustomerNumber: customerNumber,
		StartTime:      startTime,
		EndTime:        endTime,
		GatewayNumber:  gatewayNumber,
		BusinessScene:  businessScene,
	}
	log.Printf("SaveSMSCallTask reqBody=%+v", reqBody)
	return nil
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

// GetCustomerRiskV2 查询客户风险标签（v2）
func (c *Client) GetCustomerRiskV2(ctx context.Context, bearerToken, phone string) (*GetCustomerRiskV2Body, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(phone) == "" {
		return nil, errors.New("phone is required")
	}

	var resp GetCustomerRiskV2Response
	if err := c.doPostJSON(ctx, defaultGetCustomerRiskV2Path, bearerToken, GetCustomerRiskRequest{Phone: phone}, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("get customer risk v2 failed: code=%d message=%s", resp.Code, resp.Message)
	}
	body := resp.Body
	body.TagCode = strings.TrimSpace(body.TagCode)
	body.TagName = strings.TrimSpace(body.TagName)
	return &body, nil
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

// IndustryQuery 查询行业信息（按手机号）
func (c *Client) IndustryQuery(ctx context.Context, bearerToken, phone string) (*IndustryQueryBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(phone) == "" {
		return nil, errors.New("phone is required")
	}

	query := url.Values{}
	query.Set("phone", strings.TrimSpace(phone))
	pathWithQuery := defaultIndustryQueryPath + "?" + query.Encode()

	var resp IndustryQueryResponse
	if err := c.doGetJSON(ctx, pathWithQuery, bearerToken, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("industry query failed: code=%d message=%s", resp.Code, resp.Message)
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

// IncomingCallTrunkList 查询来电中继号码列表
func (c *Client) IncomingCallTrunkList(ctx context.Context, bearerToken string) ([]string, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	var resp IncomingCallTrunkListResponse
	if err := c.doGetJSON(ctx, defaultIncomingCallTrunkListPath, bearerToken, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("incoming call trunk list failed: code=%d message=%s", resp.Code, resp.Message)
	}
	if resp.Body == nil {
		return []string{}, nil
	}
	return resp.Body, nil
}

// AutoCallPhoneList 查询自动外呼号码列表。
func (c *Client) AutoCallPhoneList(ctx context.Context, bearerToken string) ([]string, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	query := url.Values{}
	query.Set("category", defaultAutoCallPhoneCategory)
	query.Set("config_key", defaultAutoCallPhoneConfigKey)
	pathWithQuery := defaultConfigByKeyPath + "?" + query.Encode()

	var resp ConfigByKeyResponse
	if err := c.doGetJSON(ctx, pathWithQuery, bearerToken, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("auto call phone list failed: code=%d message=%s", resp.Code, resp.Message)
	}
	if len(resp.Body) == 0 || string(resp.Body) == "null" {
		return []string{}, nil
	}

	var phones []string
	if err := json.Unmarshal(resp.Body, &phones); err == nil {
		return phones, nil
	}

	var item ConfigByKeyItem
	if err := json.Unmarshal(resp.Body, &item); err == nil {
		return parseConfigValueToPhoneList(item.ConfigValue)
	}

	var rawConfigValue string
	if err := json.Unmarshal(resp.Body, &rawConfigValue); err == nil {
		return parseConfigValueToPhoneList(rawConfigValue)
	}

	return nil, fmt.Errorf("auto call phone list failed: unexpected body format: %s", string(resp.Body))
}

func parseConfigValueToPhoneList(configValue string) ([]string, error) {
	configValue = strings.TrimSpace(configValue)
	if configValue == "" {
		return []string{}, nil
	}

	var phones []string
	if err := json.Unmarshal([]byte(configValue), &phones); err == nil {
		return phones, nil
	}

	parts := strings.Split(configValue, ",")
	phones = make([]string, 0, len(parts))
	for _, part := range parts {
		phone := strings.TrimSpace(part)
		if phone == "" {
			continue
		}
		phones = append(phones, phone)
	}
	if len(phones) > 0 {
		return phones, nil
	}

	return nil, fmt.Errorf("invalid config_value for auto call phone list: %s", configValue)
}

// EggtartAIStream 查询 Eggtart AI 流式服务动态配置。
func (c *Client) EggtartAIStream(ctx context.Context, bearerToken string) (any, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	var resp EggtartAIStreamResponse
	if err := c.doGetJSON(ctx, defaultEggtartAIStreamPath, bearerToken, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("eggtart ai stream failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return resp.Body, nil
}

// GigiDynamicConfigGetPage 查询动态配置列表（转发到奶茶 management-be-go /api/vip/gigi_dynamic_config/index）
func (c *Client) GigiDynamicConfigGetPage(ctx context.Context, bearerToken string, req GigiDynamicConfigGetPageRequest) (*GigiDynamicConfigGetPageBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if req.Current <= 0 {
		req.Current = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 50
	}

	var resp GigiDynamicConfigGetPageResponse
	if err := c.doPostJSON(ctx, defaultGigiDynamicConfigGetPagePath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("gigi dynamic config get page failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// QuerySign 查询短信签名
func (c *Client) QuerySign(ctx context.Context, bearerToken string, req QuerySignRequest) (*QuerySignBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.ProductNo) == "" {
		return nil, errors.New("product_no is required")
	}
	if req.PayScene <= 0 {
		return nil, errors.New("pay_scene is required")
	}

	var resp QuerySignResponse
	if err := c.doPostJSON(ctx, defaultQuerySignPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("query sign failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// SMSignOptions 查询短信签名选项
func (c *Client) SMSignOptions(ctx context.Context, bearerToken string, req SMSignOptionsRequest) ([]SMSignOptionDTO, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.Platform) == "" {
		return nil, errors.New("platform is required")
	}
	if req.ProductTag <= 0 {
		return nil, errors.New("product_tag is required")
	}

	var resp SMSignOptionsResponse
	if err := c.doPostJSON(ctx, defaultSMSignOptionsPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("sms sign options failed: code=%d message=%s", resp.Code, resp.Message)
	}
	if resp.Body == nil {
		return []SMSignOptionDTO{}, nil
	}
	return resp.Body, nil
}

// SMSTemplateSelfIndex 查询自建短信模板列表
func (c *Client) SMSTemplateSelfIndex(ctx context.Context, bearerToken string, req SMSTemplateSelfIndexRequest) (*SMSTemplateSelfIndexBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if req.ProductTag <= 0 {
		return nil, errors.New("productTag is required")
	}
	if req.PageSize <= 0 {
		req.PageSize = 1000
	}

	var resp SMSTemplateSelfIndexResponse
	if err := c.doPostJSON(ctx, defaultSMSTemplateSelfIndexPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("sms template self index failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// SMSInsurancePlaceholderQuery 查询短信占位符
func (c *Client) SMSInsurancePlaceholderQuery(ctx context.Context, bearerToken string, req SMSInsurancePlaceholderQueryRequest) (*SMSInsurancePlaceholderQueryBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.SMSSign) == "" {
		return nil, errors.New("sms_sign is required")
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.TemplateID <= 0 {
		return nil, errors.New("template_id is required")
	}

	var resp SMSInsurancePlaceholderQueryResponse
	if err := c.doPostJSON(ctx, defaultSMSInsurancePlaceholderQueryPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("sms insurance placeholder query failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// SMSInsuranceSend 发送保险短信
func (c *Client) SMSInsuranceSend(ctx context.Context, bearerToken string, req SMSInsuranceSendRequest) (*SMSInsuranceSendResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.SMSSign) == "" {
		return nil, errors.New("sms_sign is required")
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.TemplateID <= 0 {
		return nil, errors.New("template_id is required")
	}

	var resp SMSInsuranceSendResponse
	if err := c.doPostJSON(ctx, defaultSMSInsuranceSendPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("sms insurance send failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp, nil
}

// SMSSendExist 查询短信是否在10分钟/1天内发送过
func (c *Client) SMSSendExist(ctx context.Context, bearerToken string, req SMSSendExistRequest) (*SMSSendExistBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.TemplateID <= 0 {
		return nil, errors.New("template_id is required")
	}

	var resp SMSSendExistResponse
	if err := c.doPostJSON(ctx, defaultSMSSendExistPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("sms send exist query failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// SmsSendBatchSave 批量发送短信保存（转发到奶茶 management-be-go /api/vip/sms_send_batch/save）
func (c *Client) SmsSendBatchSave(ctx context.Context, bearerToken string, req SmsSendBatchSaveRequest) (*SmsSendBatchSaveResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name is required")
	}
	if len(req.PhoneNumbers) == 0 {
		return nil, errors.New("phone_numbers is required")
	}

	var resp SmsSendBatchSaveResponse
	if err := c.doPostJSON(ctx, defaultSmsSendBatchSavePath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("sms send batch save failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp, nil
}

func (c *Client) doPostJSON(ctx context.Context, pathOrURL, bearerToken string, reqBody any, respObj any) error {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshal request failed: %w", err)
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultRequestTimeout)
		defer cancel()
	}

	targetURL := pathOrURL
	if !strings.HasPrefix(pathOrURL, "http://") && !strings.HasPrefix(pathOrURL, "https://") {
		targetURL = c.BaseURL + ensureLeadingSlash(pathOrURL)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(payload))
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
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultRequestTimeout)
		defer cancel()
	}

	targetURL := pathOrURL
	if !strings.HasPrefix(pathOrURL, "http://") && !strings.HasPrefix(pathOrURL, "https://") {
		targetURL = c.BaseURL + ensureLeadingSlash(pathOrURL)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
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

// CreateUser 创建用户 (奶茶 management-be-go)
func (c *Client) CreateUser(ctx context.Context, bearerToken string, req CreateUserRequest) (*CreateUserResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name is required")
	}

	var resp CreateUserResponse
	if err := c.doPostJSON(ctx, defaultCreateUserPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("create milktea user failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp, nil
}

// BatchCreateUser 批量创建用户 (奶茶 management-be-go)
func (c *Client) BatchCreateUser(ctx context.Context, bearerToken string, req BatchCreateUserRequest) (*BatchCreateUserResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if len(req.Users) == 0 {
		return nil, errors.New("users list is required")
	}

	var resp BatchCreateUserResponse
	if err := c.doPostJSON(ctx, defaultBatchCreateUserPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("batch create milktea user failed: code=%d message=%s", resp.Code, resp.Message)
	}
	// Data.Failed > 0 属于业务部分失败，由调用方处理，不返回 error
	return &resp, nil
}

// IndexUser 查询用户列表 (奶茶 management-be-go)
func (c *Client) IndexUser(ctx context.Context, bearerToken string, req IndexUserRequest) (*IndexUserBody, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if req.Current <= 0 {
		req.Current = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 1000
	}

	var resp IndexUserResponse
	if err := c.doPostJSON(ctx, defaultIndexUserPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("index milktea user failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp.Body, nil
}

// EditUser 更新用户 (奶茶 management-be-go)
func (c *Client) EditUser(ctx context.Context, bearerToken string, req EditUserRequest) (*EditUserResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	if req.UserID <= 0 {
		return nil, errors.New("user_id is required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name is required")
	}

	var resp EditUserResponse
	if err := c.doPostJSON(ctx, defaultEditUserPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("edit milktea user failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp, nil
}

// GetInsuranceSignature 透传获取保险签名 (management-be-go /kf/get_insurance_signature)
func (c *Client) GetInsuranceSignature(ctx context.Context, bearerToken string, reqBody map[string]any) (map[string]any, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	var resp map[string]any
	if err := c.doPostJSON(ctx, defaultGetInsuranceSignaturePath, bearerToken, reqBody, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetLatestInsuranceSignature 透传获取最新保单对应签名 (management-be-go /kf/get_latest_insurance_signature)
func (c *Client) GetLatestInsuranceSignature(ctx context.Context, bearerToken string, reqBody any) (map[string]any, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}

	var resp map[string]any
	if err := c.doPostJSON(ctx, defaultGetLatestInsuranceSignaturePath, bearerToken, reqBody, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Client) MarkUserRiskTag(ctx context.Context, req MarkUserRiskTagRequest) (*MarkUserRiskTagResponse, error) {
	var resp MarkUserRiskTagResponse
	if err := c.doPostJSON(ctx, defaultMarkUserRiskTagPath, "", req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("mark user risk tag failed: code=%d message=%s", resp.Code, resp.Message)
	}

	return &resp, nil
}

// CreateUserRiskTag 创建用户风险标签。
func (c *Client) CreateUserRiskTag(ctx context.Context, bearerToken string, req CreateUserRiskTagRequest) (*CreateUserRiskTagResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	req.Phone = strings.TrimSpace(req.Phone)
	req.TagLevel = strings.TrimSpace(req.TagLevel)
	req.TagCode = strings.TrimSpace(req.TagCode)
	req.TagName = strings.TrimSpace(req.TagName)
	req.TagSource = strings.TrimSpace(req.TagSource)
	req.Remark = strings.TrimSpace(req.Remark)
	if req.Phone == "" {
		return nil, errors.New("phone is required")
	}
	if req.TagLevel == "" {
		return nil, errors.New("tag_level is required")
	}
	if req.TagCode == "" {
		return nil, errors.New("tag_code is required")
	}
	if req.TagName == "" {
		return nil, errors.New("tag_name is required")
	}
	if req.TagSource == "" {
		return nil, errors.New("tag_source is required")
	}

	var resp CreateUserRiskTagResponse
	if err := c.doPostJSON(ctx, defaultCreateUserRiskTagPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("create user risk tag failed: code=%d message=%s", resp.Code, resp.Message)
	}

	return &resp, nil
}

// LatestUserRiskTag 查询手机号最新风险标签。
func (c *Client) LatestUserRiskTag(ctx context.Context, phone string) (*LatestUserRiskTagResponse, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return nil, errors.New("phone is required")
	}

	var resp LatestUserRiskTagResponse
	if err := c.doPostJSON(ctx, defaultLatestUserRiskTagPath, "", LatestUserRiskTagRequest{Phone: phone}, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("latest user risk tag failed: code=%d message=%s", resp.Code, resp.Message)
	}

	return &resp, nil
}

// LatestSMSSignature 查询手机号最新短信签名。
func (c *Client) LatestSMSSignature(ctx context.Context, phone string) (*LatestSMSSignatureResponse, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return nil, errors.New("phone is required")
	}

	var resp LatestSMSSignatureResponse
	if err := c.doPostJSON(ctx, defaultLatestSMSSignaturePath, "", LatestSMSSignatureRequest{Phone: phone}, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("latest sms signature failed: code=%d message=%s", resp.Code, resp.Message)
	}

	return &resp, nil
}

// EggtartTicketReply 工单回复，调奶茶系统推送微信/飞书。
func (c *Client) EggtartTicketReply(ctx context.Context, req EggtartTicketReplyRequest) (*EggtartTicketReplyResponse, error) {
	var resp EggtartTicketReplyResponse
	if err := c.doPostJSON(ctx, defaultEggtartTicketReplyPath, "", req, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("eggtart ticket reply failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp, nil
}

// UnsignByPhone 按手机号发起解约。
func (c *Client) UnsignByPhone(ctx context.Context, bearerToken string, req UnsignByPhoneRequest) (*UnsignByPhoneResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	req.Phone = strings.TrimSpace(req.Phone)
	req.Remark = strings.TrimSpace(req.Remark)
	if req.Phone == "" {
		return nil, errors.New("phone is required")
	}
	if req.Remark == "" {
		return nil, errors.New("remark is required")
	}

	var resp UnsignByPhoneResponse
	if err := c.doPostJSON(ctx, defaultUnsignByPhonePath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MarkFaceVerifyPass 通知奶茶系统人脸验证通过
func (c *Client) MarkFaceVerifyPass(ctx context.Context, req MarkFaceVerifyPassRequest) (*MarkFaceVerifyPassResponse, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" {
		return nil, errors.New("email is required")
	}

	var resp MarkFaceVerifyPassResponse
	if err := c.doPostJSON(ctx, defaultMarkFaceVerifyPassPath, "", MarkFaceVerifyPassRequest{Email: email}, &resp); err != nil {
		return nil, err
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("mark face verify pass failed: code=%d message=%s", resp.Code, resp.Message)
	}
	return &resp, nil
}

// GetCallRecordsByPhone 查询手机号相关通话记录。
func (c *Client) GetCallRecordsByPhone(ctx context.Context, bearerToken string, req GetCallRecordsByPhoneRequest) (*GetCallRecordsByPhoneResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Phone == "" {
		return nil, errors.New("phone is required")
	}

	var resp GetCallRecordsByPhoneResponse
	if err := c.doPostJSON(ctx, defaultGetCallRecordsByPhonePath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCallTranscriptDetail 查询单通电话转写详情。
func (c *Client) GetCallTranscriptDetail(ctx context.Context, bearerToken string, req GetCallTranscriptDetailRequest) (*GetCallTranscriptDetailResponse, error) {
	if strings.TrimSpace(bearerToken) == "" {
		return nil, errors.New("bearer token is required")
	}
	req.Source = strings.TrimSpace(req.Source)
	req.CallID = strings.TrimSpace(req.CallID)
	if req.Source == "" {
		return nil, errors.New("source is required")
	}
	if req.CallID == "" {
		return nil, errors.New("call_id is required")
	}

	var resp GetCallTranscriptDetailResponse
	if err := c.doPostJSON(ctx, defaultCallTranscriptDetailPath, bearerToken, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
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
