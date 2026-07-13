//nolint:all
package feishu

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"eggtart-backend/pkg/client/httptrace"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

var httpClient = httptrace.NewClient("feishu", 0)

var clientCacheByCredential sync.Map

// SendRobotWebHookMsg 飞书机器人消息
func SendRobotWebHookMsg(ctx context.Context, agent, msg string) error {
	var postData = map[string]interface{}{
		"msg_type": "text",
		"content": map[string]interface{}{
			"text": msg,
		},
	}
	postJson, err := json.Marshal(postData)
	if err != nil {
		return fmt.Errorf("SendRobotWebHookMsg json marshal fail %w", err)
	}

	return sendWebHookMsg(ctx, agent, postJson)
}

// SendRobotWebHookCardMarkdown 发送飞书机器人 interactive markdown 卡片消息
func SendRobotWebHookCardMarkdown(ctx context.Context, agent, title, markdown string) error {
	var postData = map[string]interface{}{
		"msg_type": "interactive",
		"card": map[string]any{
			"schema": "2.0",
			"header": map[string]any{
				"title": map[string]string{
					"tag":     "plain_text",
					"content": title,
				},
			},
			"body": map[string]any{
				"elements": []any{
					map[string]any{
						"tag": "div",
						"text": map[string]string{
							"content": markdown,
							"tag":     "lark_md",
						},
					},
				},
			},
		},
	}
	postJson, err := json.Marshal(postData)
	if err != nil {
		return fmt.Errorf("SendRobotWebHookCardMarkdown json marshal fail %w", err)
	}

	return sendWebHookMsg(ctx, agent, postJson)
}

// SendCardMarkdownByClient 通过飞书 API 发送 interactive markdown 卡片消息到指定群聊
func SendCardMarkdownByClient(ctx context.Context, client *lark.Client, chatID, title, markdown string) error {
	card := map[string]any{
		"schema": "2.0",
		"header": map[string]any{
			"title": map[string]string{
				"tag":     "plain_text",
				"content": title,
			},
		},
		"body": map[string]any{
			"elements": []any{
				map[string]any{
					"tag": "div",
					"text": map[string]string{
						"content": markdown,
						"tag":     "lark_md",
					},
				},
			},
		},
	}

	contentBytes, err := json.Marshal(card)
	if err != nil {
		return fmt.Errorf("SendCardMarkdownByClient marshal card: %w", err)
	}

	req := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType("chat_id").
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(chatID).
			MsgType("interactive").
			Content(string(contentBytes)).
			Build()).
		Build()

	resp, err := client.Im.V1.Message.Create(ctx, req)
	if err != nil {
		return fmt.Errorf("SendCardMarkdownByClient create message: %w", err)
	}
	if !resp.Success() {
		return fmt.Errorf("SendCardMarkdownByClient failed: code=%d, msg=%s", resp.Code, resp.Msg)
	}
	return nil
}

// SendCardMarkdownByAppCredential uses app credentials to send an interactive markdown card to a chat.
func SendCardMarkdownByAppCredential(ctx context.Context, appID, appSecret, chatID, title, markdown string) error {
	if appID == "" || appSecret == "" || chatID == "" {
		return fmt.Errorf("app credentials or chatID is empty")
	}

	client := getClientByCredential(appID, appSecret)
	return SendCardMarkdownByClient(ctx, client, chatID, title, markdown)
}

func getClientByCredential(appID, appSecret string) *lark.Client {
	key := appID + ":" + appSecret
	if v, ok := clientCacheByCredential.Load(key); ok {
		if client, typeOK := v.(*lark.Client); typeOK && client != nil {
			return client
		}
	}

	client := lark.NewClient(appID, appSecret, lark.WithEnableTokenCache(true))
	clientCacheByCredential.Store(key, client)
	return client
}

// PostElement 飞书富文本消息中的单个元素
type PostElement map[string]string

// NewPostText 创建文本元素
func NewPostText(text string) PostElement {
	return PostElement{"tag": "text", "text": text}
}

// NewPostLink 创建链接元素
func NewPostLink(text, href string) PostElement {
	return PostElement{"tag": "a", "text": text, "href": href}
}

// NewPostAt 创建@用户元素
func NewPostAt(userID string) PostElement {
	return PostElement{"tag": "at", "user_id": userID}
}

// PostContent 飞书富文本消息内容
type PostContent struct {
	Title   string          `json:"title,omitempty"`
	Content [][]PostElement `json:"content"`
}

// SendRobotWebHookPostMsg 发送飞书机器人富文本消息
func SendRobotWebHookPostMsg(ctx context.Context, agent string, post PostContent) error {
	var postData = map[string]interface{}{
		"msg_type": "post",
		"content": map[string]interface{}{
			"post": map[string]interface{}{
				"zh_cn": post,
			},
		},
	}
	postJSON, err := json.Marshal(postData)
	if err != nil {
		return fmt.Errorf("SendRobotWebHookPostMsg json marshal fail %w", err)
	}

	return sendWebHookMsg(ctx, agent, postJSON)
}

func sendWebHookMsg(ctx context.Context, url string, data []byte) error {
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(data))
	if err != nil {
		return fmt.Errorf("create HTTP request failed %w", err)
	}

	headers := map[string]string{
		"Content-Type": "application/json; charset=utf-8",
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send HTTP request failed %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("HTTP request failed: " + resp.Status)
	}

	var respBody sendWebHookResp

	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		return fmt.Errorf("decode response body failed %w", err)
	}

	if respBody.Code != 0 {
		return fmt.Errorf("send webhook failed, code: %d, message: %s", respBody.Code, respBody.Msg)
	}

	return nil
}

type sendWebHookResp struct {
	Code int    `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

type TokenData struct {
	TenantAccessToken string `json:"tenant_access_token"`
	Expire            int    `json:"expire"`
	ExpireTs          int    `json:"expire_ts"`
	Msg               string `json:"msg"`
}

type updateSpreadsheetsResp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// 根响应结构体（对应整个JSON）
type FeishuSheetValueResponse struct {
	Code int `json:"code"` // 响应码，0表示成功
	Data struct {
		Revision         int    `json:"revision"`         // 表格修订版本号
		SpreadsheetToken string `json:"spreadsheetToken"` // 表格唯一标识
		TotalCells       int    `json:"totalCells"`       // 总单元格数
		ValueRanges      []struct {
			MajorDimension string     `json:"majorDimension"` // 主要维度，如"ROWS"表示按行组织
			Range          string     `json:"range"`          // 数据范围，如"4aa9b0!A81513:B81514"
			Revision       int        `json:"revision"`       // 该范围数据的修订版本号
			Values         [][]string `json:"values"`         // 单元格数据，二维数组，null对应Go的nil
		} `json:"valueRanges"` // 数据范围列表
	} `json:"data"`
	Msg string `json:"msg"` // 响应信息，success表示成功
}

// 根响应结构体（对应整个JSON）
type FeishuSpreadMetaInfoResponse struct {
	Code int    `json:"code"` // 响应码，0表示成功
	Msg  string `json:"msg"`  // 响应信息，Success表示成功
	Data struct {
		Properties struct {
			Title      string `json:"title"`      // 表格标题
			OwnerUser  int    `json:"ownerUser"`  // 表格拥有者用户ID
			SheetCount int    `json:"sheetCount"` // 表格内sheet数量
			Revision   int    `json:"revision"`   // 表格修订版本号
		} `json:"properties"` // 表格基础属性
		Sheets []struct {
			SheetId        string     `json:"sheetId,omitempty"` // Sheet唯一标识（部分sheet对象有）
			Title          string     `json:"title"`             // Sheet标题
			Index          int        `json:"index"`             // Sheet排序索引
			RowCount       int        `json:"rowCount"`          // 行数
			ColumnCount    int        `json:"columnCount"`       // 列数
			FrozenColCount int        `json:"frozenColCount"`    // 冻结列数
			FrozenRowCount int        `json:"frozenRowCount"`    // 冻结行数
			Merges         []struct { // 合并单元格列表（部分sheet对象有）
				ColumnCount      int `json:"columnCount"`      // 合并列数
				RowCount         int `json:"rowCount"`         // 合并行数
				StartColumnIndex int `json:"startColumnIndex"` // 起始列索引
				StartRowIndex    int `json:"startRowIndex"`    // 起始行索引
			} `json:"merges,omitempty"`
			ProtectedRange []struct { // 保护范围列表（部分sheet对象有）
				Dimension struct {
					EndIndex       int    `json:"endIndex"`       // 结束索引
					MajorDimension string `json:"majorDimension"` // 主要维度（ROWS/COLUMNS）
					SheetId        string `json:"sheetId"`        // 所属SheetID
					StartIndex     int    `json:"startIndex"`     // 起始索引
				} `json:"dimension"`
				ProtectId string `json:"protectId"` // 保护范围ID
				SheetId   string `json:"sheetId"`   // 所属SheetID
				LockInfo  string `json:"lockInfo"`  // 锁定信息
			} `json:"protectedRange,omitempty"`
			BlockInfo struct { // 块信息（部分sheet对象有）
				BlockToken string `json:"blockToken"` // 块唯一标识
				BlockType  string `json:"blockType"`  // 块类型
			} `json:"blockInfo,omitempty"`
		} `json:"sheets"` // Sheet列表
		SpreadsheetToken string `json:"spreadsheetToken"` // 表格唯一标识
	} `json:"data"`
}

func getTenantAccessToken(redisCli *redis.Client, appID string, appSecret string) (string, error) {
	tokenPath := "tenant_access_token:" + appID

	val, err := redisCli.Get(context.Background(), tokenPath).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return "", errors.Wrap(err, "get access token from Redis failed")
	}

	var tokenData TokenData
	// NOTE: if token is not exist in Redis, val is empty string, json.Unmarshal will return error, so we need to check if val is empty string.
	_ = json.Unmarshal([]byte(val), &tokenData)

	if isTokenExpired(tokenData) {
		tokenData, err = refreshTenantAccessToken(appID, appSecret)
		if err != nil || tokenData.Msg != "ok" {
			return "", errors.Wrap(err, "refresh tenant access token failed")
		}

		tokenData.ExpireTs = int(time.Now().Unix()) + tokenData.Expire

		jsonData, err := json.Marshal(tokenData)
		if err != nil {
			return "", errors.Wrap(err, "marshal JSON failed")
		}

		if err := redisCli.Set(context.Background(), tokenPath, string(jsonData), 0).Err(); err != nil {
			return "", errors.Wrap(err, "set access token to Redis failed")
		}
	}

	return tokenData.TenantAccessToken, nil
}

func isTokenExpired(tokenData TokenData) bool {
	return tokenData.TenantAccessToken == "" || tokenData.ExpireTs-int(time.Now().Unix()) < 1800
}

func updateSpreadsheets(ctx context.Context, path string, body []byte, redis *redis.Client, appID string, appSecret string) error {
	token, err := getTenantAccessToken(redis, appID, appSecret) //nolint:contextcheck
	if err != nil {
		return errors.Wrap(err, "get tenant access token failed")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://open.feishu.cn/open-apis/"+path, bytes.NewBuffer(body))
	if err != nil {
		return errors.Wrap(err, "create HTTP request failed")
	}

	headers := map[string]string{
		"Authorization": "Bearer " + token,
		"Content-Type":  "application/json; charset=utf-8",
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)

	if err != nil {
		return errors.Wrap(err, "send HTTP request failed")
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("HTTP request failed: " + resp.Status)
	}

	var respBody updateSpreadsheetsResp

	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		return errors.Wrap(err, "decode response body failed")
	}

	const successCode = 0
	if respBody.Code != successCode {
		return fmt.Errorf("update spreadsheets error, code: %d, msg: %s", respBody.Code, respBody.Msg)
	}

	return nil
}

func refreshTenantAccessToken(appID string, appSecret string) (TokenData, error) {

	data := map[string]string{
		"app_id":     appID,
		"app_secret": appSecret,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return TokenData{}, errors.Wrap(err, "failed json.Marshal(data)")
	}

	headers := map[string]string{"Content-Type": "application/json"}

	respBody, err := sendHTTPRequest("POST", "auth/v3/tenant_access_token/internal", headers, jsonData)
	if err != nil {
		return TokenData{}, errors.Wrap(err, "send HTTP request failed")
	}

	var tokenData TokenData
	if err = json.Unmarshal(respBody, &tokenData); err != nil {
		return TokenData{}, errors.Wrap(err, "parse HTTP response body failed")
	}

	return tokenData, nil
}

func sendHTTPRequest(method string, path string, headers map[string]string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), method, "https://open.feishu.cn/open-apis/"+path, bytes.NewBuffer(body))
	if err != nil {
		return nil, errors.Wrap(err, "create HTTP request failed")
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "send HTTP request failed")
	}
	defer resp.Body.Close() // 确保 resp.Body 被关闭

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("HTTP request failed: " + resp.Status)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "read HTTP response body failed")
	}

	return respBody, nil
}

func GetSpreadsheets(ctx context.Context, docToken, sheetID string, redis *redis.Client, appID, appSecret, startPos, endPos string) (*FeishuSheetValueResponse, error) {
	//token, err := getTenantAccessToken(redis, appID, appSecret) //nolint:contextcheck
	//if err != nil {
	//	return nil, errors.Wrap(err, "get tenant access token failed")
	//}
	token := "t-g10429hdN237CCNJGNIO3OR6QI7SMXXFXBSS6NOS"
	path := fmt.Sprintf("https://open.feishu.cn/open-apis/sheets/v2/spreadsheets/%s/values_batch_get?ranges=%s!%s:%s&valueRenderOption=ToString&dateTimeRenderOption=FormattedString",
		docToken, sheetID, startPos, endPos)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, errors.Wrap(err, "create HTTP request failed")
	}

	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)

	if err != nil {
		return nil, errors.Wrap(err, "send HTTP request failed")
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("HTTP request failed: " + resp.Status)
	}

	var respBody FeishuSheetValueResponse

	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		return nil, errors.Wrap(err, "decode response body failed")
	}

	const successCode = 0
	if respBody.Code != successCode {
		return nil, fmt.Errorf("update spreadsheets error, code: %d, msg: %s", respBody.Code, respBody.Msg)
	}

	return &respBody, nil
}

func GetSpreadsheetMetaInfo(ctx context.Context, redis *redis.Client, appID, appSecret, docToken string) (*FeishuSpreadMetaInfoResponse, error) {
	//token, err := getTenantAccessToken(redis, appID, appSecret) //nolint:contextcheck
	//if err != nil {
	//	return nil, errors.Wrap(err, "get tenant access token failed")
	//}
	token := "t-g10429hdN237CCNJGNIO3OR6QI7SMXXFXBSS6NOS"
	path := fmt.Sprintf("https://open.feishu.cn/open-apis/sheets/v2/spreadsheets/%s/metainfo",
		docToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, errors.Wrap(err, "create HTTP request failed")
	}

	headers := map[string]string{
		"Authorization": "Bearer " + token,
		"Content-Type":  "application/json; charset=utf-8",
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := httpClient.Do(req)

	if err != nil {
		return nil, errors.Wrap(err, "send HTTP request failed")
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("HTTP request failed: " + resp.Status)
	}

	var respBody FeishuSpreadMetaInfoResponse

	err = json.NewDecoder(resp.Body).Decode(&respBody)
	if err != nil {
		return nil, errors.Wrap(err, "decode response body failed")
	}

	const successCode = 0
	if respBody.Code != successCode {
		return nil, fmt.Errorf("update spreadsheets error, code: %d, msg: %s", respBody.Code, respBody.Msg)
	}

	return &respBody, nil
}

// SendPostMessageByClient 使用 clientForZqh 发送富文本消息，返回 messageID
// receiveIDType 可选: open_id, user_id, union_id, chat_id, email
func SendPostMessageByClient(ctx context.Context, receiveIDType, receiveID string, post PostContent) (string, error) {
	content := map[string]interface{}{
		"zh_cn": post,
	}
	contentBytes, err := json.Marshal(content)
	if err != nil {
		return "", fmt.Errorf("marshal post content err: %w", err)
	}

	req := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType(receiveIDType).
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(receiveID).
			MsgType("post").
			Content(string(contentBytes)).
			Build()).
		Build()

	resp, err := clientForZqh.Im.V1.Message.Create(ctx, req)
	if err != nil {
		return "", fmt.Errorf("send post message by client err: %w", err)
	}
	if !resp.Success() {
		return "", fmt.Errorf("send post message by client failed: code=%d, msg=%s", resp.Code, resp.Msg)
	}
	if resp.Data == nil || resp.Data.MessageId == nil {
		return "", fmt.Errorf("send post message by client response data empty")
	}
	return *resp.Data.MessageId, nil
}

// UrgentPhoneMessageByClient 使用 clientForZqh 发送电话加急消息
// userIDType 可选: open_id, user_id, union_id
func UrgentPhoneMessageByClient(ctx context.Context, messageID string, userIDs []string, userIDType string) error {
	if messageID == "" {
		return fmt.Errorf("messageID cannot be empty")
	}
	if len(userIDs) == 0 {
		return fmt.Errorf("userIDs cannot be empty")
	}

	req := larkim.NewUrgentPhoneMessageReqBuilder().
		MessageId(messageID).
		UserIdType(userIDType).
		UrgentReceivers(larkim.NewUrgentReceiversBuilder().
			UserIdList(userIDs).
			Build()).
		Build()

	resp, err := clientForZqh.Im.V1.Message.UrgentPhone(ctx, req)
	if err != nil {
		return fmt.Errorf("urgent phone message by client err: %w", err)
	}
	if !resp.Success() {
		return fmt.Errorf("urgent phone message by client failed: code=%d, msg=%s", resp.Code, resp.Msg)
	}
	return nil
}

// UploadAudioToFeishuByClient 使用 clientForZqh 上传音频文件到飞书
// fileType 传 "opus" 即可（即使内容是 MP3）
func UploadAudioToFeishuByClient(ctx context.Context, fileName, fileType string, duration int, fileBytes []byte) (string, error) {
	bodyBuilder := larkim.NewCreateFileReqBodyBuilder().
		FileType(fileType).
		FileName(fileName).
		File(bytes.NewReader(fileBytes))

	if duration > 0 {
		bodyBuilder = bodyBuilder.Duration(duration)
	}

	req := larkim.NewCreateFileReqBuilder().
		Body(bodyBuilder.Build()).
		Build()

	resp, err := clientForZqh.Im.V1.File.Create(ctx, req)
	if err != nil {
		return "", fmt.Errorf("upload audio to feishu by client err: %w", err)
	}
	if !resp.Success() {
		return "", fmt.Errorf("upload audio to feishu by client failed: code=%d, msg=%s", resp.Code, resp.Msg)
	}
	if resp.Data == nil || resp.Data.FileKey == nil {
		return "", fmt.Errorf("upload audio to feishu by client response data empty")
	}
	return *resp.Data.FileKey, nil
}
