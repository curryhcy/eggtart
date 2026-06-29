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

	"eggtart-backend/pkg/client/httptrace"
	"eggtart-backend/pkg/client/milkteaapi"
)

const (
	sendTemplateAPI = "https://sapi.tianjinzhaofa.cn/v1/external_sms/send_template"
	apiSuccessCode  = 0

	defaultSendPlatform    = "zhutong"
	defaultSMSSignature    = "华民保"
	resetTemplateID        = 264
	outboundFailTemplateID = 295
	defaultBusinessScene   = 57
	handUpBusinessScene    = 50
	apiPassword            = "CWFy!8gwH@j$PYSr!w96d&OKsFwUcPGWly1lqhuF32d2bpJkhO$Bp2O51OYZHy&k"
	StrategyId             = 132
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
	StrategyId    int     `json:"strategy_id"`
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

// SendOutboundFailFollowupSMS 发送外呼失败回访短信，模板变量为 policyholder_name 和 sex。
func SendOutboundFailFollowupSMS(ctx context.Context, phoneNumber, policyholderName, sex string) (string, error) {
	phone := strings.TrimSpace(phoneNumber)
	if phone == "" {
		return "", fmt.Errorf("SendOutboundFailFollowupSMS phone_number is required")
	}

	milkteaClient := milkteaapi.NewClient("", nil)
	signResp, err := milkteaClient.LatestSMSSignature(ctx, phone)
	if err != nil {
		return "", fmt.Errorf("SendOutboundFailFollowupSMS get latest sms signature failed: %w", err)
	}
	smsSignature := ""
	if signResp != nil {
		smsSignature = strings.TrimSpace(signResp.Body.SMSSignature)
	}
	if smsSignature == "" {
		return "", fmt.Errorf("SendOutboundFailFollowupSMS latest sms signature is empty")
	}

	name := strings.TrimSpace(policyholderName)
	if name == "" {
		return "", fmt.Errorf("SendOutboundFailFollowupSMS policyholder_name is required")
	}
	sexValue := strings.TrimSpace(sex)
	if sexValue == "" {
		return "", fmt.Errorf("SendOutboundFailFollowupSMS sex is required")
	}

	req := SendTemplateReq{
		SendPlatform:  defaultSendPlatform,
		SMSSignature:  smsSignature,
		TemplateID:    outboundFailTemplateID,
		PhoneNumber:   phone,
		BusinessScene: handUpBusinessScene,
		StrategyId:    StrategyId,
		Params: []Param{
			{Key: "policyholder_name", Value: name},
			{Key: "sex", Value: sexValue},
		},
		Password: apiPassword,
	}
	return SendTemplate(ctx, req)
}

// SendTemplate 发送模板短信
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

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 8*time.Second) //nolint:mnd
		defer cancel()
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, sendTemplateAPI, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	log.Printf("SendTemplate request method=%s url=%s header=%v payload=%s", httpReq.Method, httpReq.URL.String(), httpReq.Header, string(payload))

	httpResp, err := httptrace.NewClient("sms", 0).Do(httpReq)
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
