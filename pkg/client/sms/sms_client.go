package sms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"strings"
	"time"
)

const (
	sendTemplateAPI = "https://sapi.tianjinzhaofa.cn/v1/external_sms/send_template"
	apiSuccessCode  = 0

	defaultSendPlatform  = "dahan"
	defaultSMSSignature  = "华民保"
	resetTemplateID      = 264
	defaultBusinessScene = 57
	apiPassword          = "CWFy!8gwH@j$PYSr!w96d&OKsFwUcPGWly1lqhuF32d2bpJkhO$Bp2O51OYZHy&k"
)

// Param 模板变量
type Param struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// SendTemplateReq 善信模板短信发送请求
type SendTemplateReq struct {
	SendPlatform  string  `json:"send_platform"`
	SMSSignature  string  `json:"sms_signature"`
	TemplateID    int     `json:"template_id"`
	PhoneNumber   string  `json:"phone_number"`
	BusinessScene int     `json:"business_scene"`
	Params        []Param `json:"params"`
	Password      string  `json:"password"`
}

// SendTemplateResp 善信模板短信发送响应
type SendTemplateResp struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	Message string `json:"message"`
	MsgID   uint64 `json:"msg_id"`
}

func (r SendTemplateResp) textMessage() string {
	if strings.TrimSpace(r.Msg) != "" {
		return r.Msg
	}
	return r.Message
}

// SendPasswordResetSMS 发送密码重置短信，模板变量固定为 vfcode
func SendPasswordResetSMS(ctx context.Context, phoneNumber, vfcode string) (string, error) {
	req := SendTemplateReq{
		SendPlatform:  defaultSendPlatform,
		SMSSignature:  defaultSMSSignature,
		TemplateID:    resetTemplateID,
		PhoneNumber:   strings.TrimSpace(phoneNumber),
		BusinessScene: defaultBusinessScene,
		Params:        []Param{{Key: "vfcode", Value: vfcode}},
		Password:      apiPassword,
	}
	return SendTemplate(ctx, req)
}

// SendTemplate 发送善信模板短信
func SendTemplate(ctx context.Context, req SendTemplateReq) (string, error) {
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return "", fmt.Errorf("phone_number is required")
	}
	if req.TemplateID <= 0 {
		return "", fmt.Errorf("template_id is required")
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal send template request failed: %w", err)
	}

	requestCtx := ctx
	if requestCtx == nil {
		requestCtx = context.Background()
	}
	if _, hasDeadline := requestCtx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		requestCtx, cancel = context.WithTimeout(requestCtx, 8*time.Second)
		defer cancel()
	}

	httpReq, err := http.NewRequestWithContext(requestCtx, http.MethodPost, sendTemplateAPI, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	log.Printf("SendTemplate request method=%s url=%s header=%v payload=%s", httpReq.Method, httpReq.URL.String(), httpReq.Header, string(payload))

	httpResp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	respDump, dumpErr := httputil.DumpResponse(httpResp, false)
	if dumpErr != nil {
		log.Printf("SendTemplate dump response failed: %v", dumpErr)
	} else {
		log.Printf("SendTemplate http response:\n%s", string(respDump))
	}
	log.Printf("SendTemplate http status=%d", httpResp.StatusCode)

	respBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return "", fmt.Errorf("read response failed: %w", err)
	}
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return "", fmt.Errorf("request http status=%d body=%s", httpResp.StatusCode, string(respBytes))
	}

	var resp SendTemplateResp
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return "", fmt.Errorf("unmarshal response failed: %w", err)
	}
	if resp.Code != apiSuccessCode {
		return "", fmt.Errorf("api response error, code=%d msg=%s", resp.Code, resp.textMessage())
	}
	return fmt.Sprintf("%d", resp.MsgID), nil
}
