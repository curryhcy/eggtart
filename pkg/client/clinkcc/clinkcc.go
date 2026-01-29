package clinkcc

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"lighthouse-backend/pkg/logger"
	"log"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

type Client struct {
	AccessKeyId     string
	AccessKeySecret string
	BaseURL         string
	HttpClient      *http.Client
}

// 单例
var (
	once   sync.Once
	client *Client
)

// 初始化全局 Client
func Init(accessKeyId, accessKeySecret, baseURL string) {
	once.Do(func() {
		client = &Client{
			AccessKeyId:     accessKeyId,
			AccessKeySecret: accessKeySecret,
			BaseURL:         baseURL,
			HttpClient:      &http.Client{Timeout: 10 * time.Second},
		}
	})
}

// 获取全局 Client
func GetClient() *Client {
	if client == nil {
		logger.Error(nil, "Client not initialized. Call Init() first.").Send()
	}
	return client
}

// 错误返回
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	ReqID   string `json:"requestId"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Clink API error: code=%s, message=%s, requestId=%s", e.Code, e.Message, e.ReqID)
}

// 公共参数
func (c *Client) buildCommonParams(expiresSec int64) url.Values {
	params := url.Values{}
	params.Set("AccessKeyId", c.AccessKeyId)
	params.Set("Expires", strconv.FormatInt(expiresSec, 10))

	// 生成 UTC 时间，Clink API 要求的 Timestamp
	// tsUTC := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	tsUTC := time.Now().UTC().Add(-5 * time.Second).Format("2006-01-02T15:04:05Z")
	params.Set("Timestamp", tsUTC)

	return params
}

// 签名
func (c *Client) sign(params url.Values, method, path string) string {
	baseString := method + "api-sh.clink.cn" + path + "?" + params.Encode()
	mac := hmac.New(sha1.New, []byte(c.AccessKeySecret))
	mac.Write([]byte(baseString))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// POST 调用
func (c *Client) doPost(path string, bizBody any, respObj any) error {
	common := c.buildCommonParams(60)
	bodyBytes, err := json.Marshal(bizBody)
	if err != nil {
		return err
	}
	common.Set("Signature", c.sign(common, "POST", path))
	fullUrl := c.BaseURL + path + "?" + common.Encode()

	// ✅ 新增这一行日志
	log.Printf("[Clink][POST] url=%s body=%s", fullUrl, string(bodyBytes))

	req, err := http.NewRequest("POST", fullUrl, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// ✅ 打印响应
	log.Printf("[Clink][POST] response=%s", string(respBytes))
	var errResp struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestId string `json:"requestId"`
	}
	if err := json.Unmarshal(respBytes, &errResp); err == nil && errResp.Code != "" {
		return &APIError{Code: errResp.Code, Message: errResp.Message, ReqID: errResp.RequestId}
	}

	if err := json.Unmarshal(respBytes, respObj); err != nil {
		return err
	}
	return nil
}

// get调用
func (c *Client) doGet(path string, reqObj any, respObj any) error {
	common := c.buildCommonParams(60)
	reqValues := url.Values{}
	reqBytes, err := json.Marshal(reqObj)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(reqBytes, &reqValues); err != nil {
		return err
	}
	maps.Copy(common, reqValues)
	common.Set("Signature", c.sign(common, "GET", path))
	fullUrl := c.BaseURL + path + "?" + common.Encode()
	req, err := http.NewRequest("GET", fullUrl, nil)
	if err != nil {
		return err
	}
	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var errResp struct {
		RequestId string `json:"requestId"`
		Error     struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &errResp); err == nil && errResp.Error.Code != "" {
		return &APIError{Code: errResp.Error.Code, Message: errResp.Error.Message, ReqID: errResp.RequestId}
	}
	if err := json.Unmarshal(respBytes, respObj); err != nil {
		return err
	}
	return nil

}

func (c *Client) CreateClient(req *CreateClientRequest) (*CreateClientResponse, error) {
	var resp CreateClientResponse
	if err := c.doPost("/cc/create_client", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 列表座席
func (c *Client) ListClients(req *ListClientsRequest) (*ListClientsResponse, error) {
	var resp ListClientsResponse
	if err := c.doGet("/cc/list_clients", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取authToken
func (c *Client) GetAuthToken(req *GetAuthTokenRequest) (*GetAuthTokenResponse, error) {
	var resp GetAuthTokenResponse
	if err := c.doPost("/cc/ws_auth_token", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取agentToken
func (c *Client) GetAgentToken(req *GetAgentTokenRequest) (*GetAgentTokenResponse, error) {
	var resp GetAgentTokenResponse
	if err := c.doPost("/cc/ws_agent_token", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
