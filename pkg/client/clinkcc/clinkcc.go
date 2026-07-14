package clinkcc

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/pkg/client/httptrace"
	"eggtart-backend/pkg/logger"
)

type Client struct {
	AccessKeyId     string
	AccessKeySecret string
	BaseURL         string
	HttpClient      *http.Client
}

const listQueuesLimit = 99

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
			HttpClient:      httptrace.NewClient("clinkcc", 10*time.Second), //nolint:mnd
		}
	})
}

// 获取全局 Client
func GetClient() *Client {
	if client == nil {
		logger.Errorf(nil, "Client not initialized. Call Init() first.")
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
	common := c.buildCommonParams(60) //nolint:mnd
	bodyBytes, err := json.Marshal(bizBody)
	if err != nil {
		return err
	}
	common.Set("Signature", c.sign(common, "POST", path))
	fullUrl := c.BaseURL + path + "?" + common.Encode()

	// ✅ 新增这一行日志
	log.Printf("[Clink][POST] url=%s body=%s", fullUrl, string(bodyBytes))

	req, err := http.NewRequest(http.MethodPost, fullUrl, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// ✅ 打印响应
	log.Printf("[Clink][POST] response=%s", string(respBytes))
	var errResp struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		RequestId string `json:"requestId"`
	}
	if err := json.Unmarshal(respBytes, &errResp); err == nil && errResp.Error.Code != "" {
		return &APIError{Code: errResp.Error.Code, Message: errResp.Error.Message, ReqID: errResp.RequestId}
	}

	if err := json.Unmarshal(respBytes, respObj); err != nil {
		return err
	}
	return nil
}

func (c *Client) doPostWithValues(path string, reqValues url.Values, respObj any) error {
	common := c.buildCommonParams(60) //nolint:mnd
	// Do NOT merge reqValues into common; only send common in URL, reqValues in body
	common.Set("Signature", c.sign(common, "POST", path))
	fullUrl := c.BaseURL + path + "?" + common.Encode()

	body := ""
	if reqValues != nil {
		body = reqValues.Encode()
	}
	log.Printf("[Clink][POST] url=%s body=%s", fullUrl, body)

	req, err := http.NewRequest(http.MethodPost, fullUrl, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	log.Printf("[Clink][POST] response=%s", string(respBytes))
	var errResp struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		RequestId string `json:"requestId"`
	}
	if err := json.Unmarshal(respBytes, &errResp); err == nil && errResp.Error.Code != "" {
		return &APIError{Code: errResp.Error.Code, Message: errResp.Error.Message, ReqID: errResp.RequestId}
	}

	if err := json.Unmarshal(respBytes, respObj); err != nil {
		return err
	}
	return nil
}

// get调用
func (c *Client) doGet(path string, reqObj any, respObj any) error {
	// 2️⃣ 结构体 -> url.Values
	reqValues := structToValues(reqObj)
	return c.doGetWithValues(path, reqValues, respObj)
}

func (c *Client) doGetWithValues(path string, reqValues url.Values, respObj any) error {
	// 1️⃣ 构建公共参数
	common := c.buildCommonParams(60) //nolint:mnd

	// 3️⃣ 合并公共参数
	for k, v := range reqValues {
		common[k] = v
	}

	// 4️⃣ 签名
	common.Set("Signature", c.sign(common, "GET", path))

	// 5️⃣ 拼接完整 URL
	fullUrl := c.BaseURL + path + "?" + common.Encode()
	log.Printf("[Clink][GET] url=%s", fullUrl)

	// 6️⃣ 发请求
	req, err := http.NewRequest(http.MethodGet, fullUrl, nil)
	if err != nil {
		return err
	}
	resp, err := c.HttpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// 7️⃣ 检查错误响应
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

	// 8️⃣ 成功响应
	if err := json.Unmarshal(respBytes, respObj); err != nil {
		return err
	}

	return nil
}

// -----------------------------
// 辅助函数：结构体 -> url.Values
func structToValues(reqObj any) url.Values {
	values := url.Values{}

	// 先 Marshal 成 map[string]interface{}
	b, _ := json.Marshal(reqObj)
	var m map[string]interface{}
	_ = json.Unmarshal(b, &m)

	// 转成 url.Values
	for k, v := range m {
		if v == nil {
			continue
		}
		switch typed := v.(type) {
		case []any:
			if len(typed) == 0 {
				continue
			}
			for _, item := range typed {
				if item == nil {
					continue
				}
				values.Add(k, fmt.Sprintf("%v", item))
			}
		case map[string]any:
			if len(typed) == 0 {
				continue
			}
			if b, err := json.Marshal(typed); err == nil {
				values.Set(k, string(b))
			}
		default:
			values.Set(k, fmt.Sprintf("%v", typed))
		}
	}

	return values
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

// Transfer 实时转接当前通话到指定座席
func (c *Client) Transfer(req *TransferRequest) (*TransferResponse, error) {
	var resp TransferResponse
	if err := c.doPost("/cc/transfer", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// StartAutoTask 启动自动外呼任务。
func (c *Client) StartAutoTask(req *AutoTaskRequest) (*AutoTaskResponse, error) {
	var resp AutoTaskResponse
	if err := c.doPost("/cc/start_auto_task", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// StopAutoTask 结束自动外呼任务。
func (c *Client) StopAutoTask(req *AutoTaskRequest) (*AutoTaskResponse, error) {
	var resp AutoTaskResponse
	if err := c.doPost("/cc/stop_auto_task", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// PauseAutoTask 暂停自动外呼任务。
func (c *Client) PauseAutoTask(req *AutoTaskRequest) (*AutoTaskResponse, error) {
	var resp AutoTaskResponse
	if err := c.doPost("/cc/pause_auto_task", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ImportAutoTaskFileTel 导入自动外呼任务号码。
func (c *Client) ImportAutoTaskFileTel(req *ImportAutoTaskFileTelRequest) (*ImportAutoTaskFileTelResponse, error) {
	var resp ImportAutoTaskFileTelResponse
	if err := c.doPost("/cc/import_auto_task_file_tel", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAutoTaskFile 获取任务批次信息。
func (c *Client) GetAutoTaskFile(req *GetAutoTaskFileRequest) (*GetAutoTaskFileResponse, error) {
	var resp GetAutoTaskFileResponse
	if err := c.doGet("/cc/get_auto_task_file", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取队列列表
func (c *Client) ListQueues() (*ListQueuesResponse, error) {
	var resp ListQueuesResponse
	req := struct {
		Limit int `json:"limit"`
	}{Limit: listQueuesLimit}
	if err := c.doGet("/cc/list_queues", &req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListIVRNodes 获取 IVR 节点列表。
func (c *Client) ListIVRNodes(req *ListIVRNodesRequest) (*ListIVRNodesResponse, error) {
	var resp ListIVRNodesResponse
	if err := c.doGet("/cc/list_ivr_nodes", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取队列状态
func (c *Client) QueueStatus(req *QueueStatusRequest) (*QueueStatusResponse, error) {
	var resp QueueStatusResponse
	reqValues := buildQueueStatusValues(req)
	if err := c.doGetWithValues("/cc/queue_status", reqValues, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 新队列统计
func (c *Client) StatNewQueue(req *StatNewQueueRequest) (*StatNewQueueResponse, error) {
	var resp StatNewQueueResponse
	reqValues := buildStatNewQueueValues(req)
	if err := c.doPostWithValues("/cc/stat_new_queue", reqValues, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 座席统计
func (c *Client) StatClient(req *StatClientRequest) (*StatClientResponse, error) {
	var resp StatClientResponse
	reqValues := buildStatClientValues(req)
	if err := c.doPostWithValues("/cc/stat_client", reqValues, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 座席状态统计
func (c *Client) StatClientStatus(req *StatClientStatusRequest) (*StatClientStatusResponse, error) {
	var resp StatClientStatusResponse
	reqValues := buildStatClientStatusValues(req)
	if err := c.doPostWithValues("/cc/stat_client_status", reqValues, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 新增话机
func (c *Client) CreateExten(req *CreateExtenRequest) (*CreateExtenResponse, error) {
	var resp CreateExtenResponse
	if err := c.doGet("/cc/create_exten", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 更新坐席
func (c *Client) UpdateClient(req *CreateClientRequest) (*CreateClientResponse, error) {
	var resp CreateClientResponse
	if err := c.doPost("/cc/update_client", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取录音URL
func (c *Client) DescribeRecordFileURL(req *DescribeRecordFileURLRequest) (*DescribeRecordFileURLResponse, error) {
	var resp DescribeRecordFileURLResponse
	if err := c.doGet("/cc/describe_record_file_url", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取呼入话单详情
func (c *Client) DetailCdrIb(req *DetailCdrIbRequest) (*DetailCdrIbResponse, error) {
	if reqBytes, err := json.Marshal(req); err == nil {
		log.Printf("[Clink][GET][DetailCdrIb] request=%s", string(reqBytes))
	}

	var resp DetailCdrIbResponse
	if err := c.doGet("/cc/detail_cdr_ib", req, &resp); err != nil {
		log.Printf("[Clink][GET][DetailCdrIb] error=%v", err)
		return nil, err
	}

	if respBytes, err := json.Marshal(resp); err == nil {
		log.Printf("[Clink][GET][DetailCdrIb] response=%s", string(respBytes))
	}

	return &resp, nil
}

// 获取外呼话单详情
func (c *Client) CdrObDetails(req *CdrObDetailsRequest) (*CdrObDetailsResponse, error) {
	var resp CdrObDetailsResponse
	if err := c.doGet("/cc/cdr_ob_details", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 获取座席状态
func (c *Client) AgentStatus(req *AgentStatusRequest) (*AgentStatusResponse, error) {
	var resp AgentStatusResponse
	reqValues := buildAgentStatusValues(req)
	if err := c.doGetWithValues("/cc/agent_status", reqValues, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func buildAgentStatusValues(req *AgentStatusRequest) url.Values {
	values := url.Values{}
	if req == nil {
		return values
	}
	if len(req.Qnos) > 0 {
		values.Set("qnos", strings.Join(req.Qnos, ","))
	}
	if len(req.Cnos) > 0 {
		values.Set("cnos", strings.Join(req.Cnos, ","))
	}
	if len(req.AgentStatus) > 0 {
		values.Set("agentStatus", strings.Join(req.AgentStatus, ","))
	}
	if len(req.AgentStatusDetails) > 0 {
		values.Set("agentStatusDetails", strings.Join(req.AgentStatusDetails, ","))
	}
	if len(req.PauseTypes) > 0 {
		parts := make([]string, 0, len(req.PauseTypes))
		for _, v := range req.PauseTypes {
			parts = append(parts, strconv.Itoa(v))
		}
		values.Set("pauseTypes", strings.Join(parts, ","))
	}
	if req.Offset != nil {
		values.Set("offset", strconv.Itoa(*req.Offset))
	}
	if req.Limit != nil {
		values.Set("limit", strconv.Itoa(*req.Limit))
	}
	return values
}

func buildQueueStatusValues(req *QueueStatusRequest) url.Values {
	values := url.Values{}
	if req == nil {
		return values
	}
	if len(req.Qnos) > 0 {
		values.Set("qnos", strings.Join(req.Qnos, ","))
	}
	if req.StatusScope != nil && *req.StatusScope != "" {
		values.Set("statusScope", *req.StatusScope)
	}
	return values
}

//func buildQueueIdleCountValues(req *QueueIdleCountRequest) url.Values {
//	values := url.Values{}
//	if req == nil {
//		return values
//	}
//	if strings.TrimSpace(req.Qno) != "" {
//		values.Set("qno", strings.TrimSpace(req.Qno))
//	}
//	return values
//}

func buildStatNewQueueValues(req *StatNewQueueRequest) url.Values {
	values := url.Values{}
	if req == nil {
		return values
	}
	if req.Date != "" {
		values.Set("date", req.Date)
	}
	if len(req.Cnos) > 0 {
		values.Set("cnos", strings.Join(req.Cnos, ","))
	}
	if len(req.Qnos) > 0 {
		values.Set("qnos", strings.Join(req.Qnos, ","))
	}
	if req.StatisticMethod != nil {
		values.Set("statisticMethod", strconv.Itoa(*req.StatisticMethod))
	}
	return values
}

func buildStatClientValues(req *StatClientRequest) url.Values {
	values := url.Values{}
	if req == nil {
		return values
	}
	if req.Date != "" {
		values.Set("date", req.Date)
	}
	if req.DateEnd != "" {
		values.Set("dateEnd", req.DateEnd)
	}
	if len(req.Cnos) > 0 {
		values.Set("cnos", strings.Join(req.Cnos, ","))
	}
	if req.StatisticMethod != nil {
		values.Set("statisticMethod", strconv.Itoa(*req.StatisticMethod))
	}
	return values
}

func buildStatClientStatusValues(req *StatClientStatusRequest) url.Values {
	values := url.Values{}
	if req == nil {
		return values
	}
	if req.Date != "" {
		values.Set("date", req.Date)
	}
	if len(req.Fields) > 0 {
		values.Set("fields", strings.Join(req.Fields, ","))
	}
	if req.StartHour != nil {
		values.Set("startHour", strconv.Itoa(*req.StartHour))
	}
	if req.EndHour != nil {
		values.Set("endHour", strconv.Itoa(*req.EndHour))
	}
	return values
}

func buildListCdrObValues(req *ListCdrObRequest) url.Values {
	values := url.Values{}
	if req == nil {
		return values
	}
	if req.StartTime != nil {
		values.Set("startTime", strconv.FormatInt(*req.StartTime, 10))
	}
	if req.StartTimeEnd != nil {
		values.Set("startTimeEnd", strconv.FormatInt(*req.StartTimeEnd, 10))
	}
	if len(req.Cnos) > 0 {
		values.Set("cnos", strings.Join(req.Cnos, ","))
	}
	return values
}

func buildListCdrIbAgentValues(req *ListCdrIbAgentRequest) url.Values {
	values := url.Values{}
	if req == nil {
		return values
	}
	if req.Offset != nil {
		values.Set("offset", strconv.Itoa(*req.Offset))
	}
	if req.Limit != nil {
		values.Set("limit", strconv.Itoa(*req.Limit))
	}
	if req.MainUniqueID != "" {
		values.Set("mainUniqueId", req.MainUniqueID)
	}
	if req.StartTime != nil {
		values.Set("startTime", strconv.FormatInt(*req.StartTime, 10))
	}
	if req.StartTimeEnd != nil {
		values.Set("startTimeEnd", strconv.FormatInt(*req.StartTimeEnd, 10))
	}
	return values
}

// AgentStatusDetail 查询单个座席电话条状态
func (c *Client) AgentStatusDetail(cno string) (*AgentStatusDetailResponse, error) {
	var resp AgentStatusDetailResponse
	values := url.Values{}
	if cno != "" {
		values.Set("cno", cno)
	}
	if err := c.doGetWithValues("/cc/agent_status_detail", values, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListCdrOb 查询外呼记录列表
func (c *Client) ListCdrOb(req *ListCdrObRequest) (*ListCdrObResponse, error) {
	var resp ListCdrObResponse
	values := buildListCdrObValues(req)
	if err := c.doGetWithValues("/cc/list_cdr_ob", values, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListCdrIbAgent 查询呼入记录列表（按坐席）
func (c *Client) ListCdrIbAgent(req *ListCdrIbAgentRequest) (*ListCdrIbAgentResponse, error) {
	var resp ListCdrIbAgentResponse
	values := buildListCdrIbAgentValues(req)
	if err := c.doGetWithValues("/cc/list_cdr_ib_agent", values, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DetailCdrIntelligentAgent 查询机器人话单详情
func (c *Client) DetailCdrIntelligentAgent(req *DetailCdrIntelligentAgentRequest) (*DetailCdrIntelligentAgentResponse, error) {
	var resp DetailCdrIntelligentAgentResponse
	if err := c.doGet("/cc/detail_cdr_intelligent_agent", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
