package dto

import "eggtart-backend/internal/model"

// WorkbenchCallQuery 查询通话记录参数
type WorkbenchCallQuery struct {
	PageReq
	CustomerPhone string `form:"customerPhone" json:"customerPhone"`
	CallStatus    int    `form:"callStatus" json:"callStatus"` // 过滤通话状态
	StartTime     string `form:"startTime" json:"startTime"`   // 格式: 2006-01-02 15:04:05
	EndTime       string `form:"endTime" json:"endTime"`       // 格式: 2006-01-02 15:04:05
}

// WorkbenchCallItem 前端展示的通话记录项
type WorkbenchCallItem struct {
	model.TaskCall
}

// WorkbenchAgentInfo 座席信息（简要）
type WorkbenchAgentInfo struct {
	LastCallTime int64  `json:"lastCallTime"` // unix秒
	LastCallID   string `json:"lastCallId"`
	Status       string `json:"status"`
}

// WorkbenchFindPaymentsRequest 查询订单参数
type WorkbenchFindPaymentsRequest struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Current            int     `json:"current"`
	Page               int     `json:"page"`
	PageSize           int     `json:"pageSize"`
	Total              int     `json:"total"`
}

// WorkbenchFindPaymentsResponse 查询订单返回体（映射后的分页结构）
type WorkbenchFindPaymentsResponse struct {
	List     []map[string]any `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

// WorkbenchInsuranceIndexRequest 查询保单参数
type WorkbenchInsuranceIndexRequest struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderName   *string `json:"policyholder_name"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Status             *int    `json:"status"`
	Current            int     `json:"current"`
	PageSize           int     `json:"pageSize"`
	Total              int     `json:"total"`
}

// WorkbenchInsuranceIndexResponse 查询保单返回体（映射后的分页结构）
type WorkbenchInsuranceIndexResponse struct {
	List     []map[string]any `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

// WorkbenchCallHistoryRequest 按 callId 或手机号查询该手机号通话历史
// paramNum: 可能是 callId，也可能是手机号
type WorkbenchCallHistoryRequest struct {
	ParamNum string `json:"paramNum"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

// WorkbenchCallHistoryItem 通话历史展示项
// 部分字段先按固定值返回，后续可按业务数据补齐
type WorkbenchCallHistoryItem struct {
	CallTypeName         string `json:"callTypeName"`         // 呼叫类型
	CallType             int    `json:"callType"`             // 呼叫类型
	CallTime             string `json:"callTime"`             // 通话时间
	CallDuration         int    `json:"callDuration"`         // 通话时长 HH:MM:SS
	AnswerStatus         string `json:"answerStatus"`         // 接听状态
	IncomingPhone        string `json:"incomingPhone"`        // 来电手机号
	AnswerSeat           string `json:"answerSeat"`           // 接听坐席
	TransferSeat         string `json:"transferSeat"`         // 转接坐席
	CustomerPhone        string `json:"customerPhone"`        // 客户手机号
	CallID               string `json:"callId"`               // 通话编号
	MainID               string `json:"mainId"`               // 主通话编号
	Map3Url              string `json:"map3Url"`              // 通话录音URL
	SummaryClassifyNames string `json:"summaryClassifyNames"` // 服务分类
	SummaryTemplateName  string `json:"summaryTemplateName"`  // 服务模板
	Remark               string `json:"remark"`               // 备注
}

// WorkbenchCustomerInfoQuery 客户信息查询参数（转发第三方保单接口）
type WorkbenchCustomerInfoQuery struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderName   *string `json:"policyholder_name"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Status             *int    `json:"status"`
}

// WorkbenchCustomerSMSRecordRequest 查询短信记录参数
type WorkbenchCustomerSMSRecordRequest struct {
	PhoneNumber string `json:"phone_number"`
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
}

// WorkbenchCustomerSMSRecordItem 单条短信记录
type WorkbenchCustomerSMSRecordItem struct {
	ID                int64  `json:"id"`
	PhoneNumber       string `json:"phone_number"`
	CustomerName      string `json:"customer_name"`
	RecordType        string `json:"record_type"`
	SendFormattedTime string `json:"send_formatted_time"`
	SMSContent        string `json:"sms_content"`
	TemplateName      string `json:"template_name"`
	Sender            string `json:"sender"`
	SMSSignature      string `json:"sms_signature"`
	SMSType           string `json:"sms_type"`
	SMSTypeName       string `json:"sms_type_name"`
	SendStatus        int    `json:"send_status"`
	SendStatusName    string `json:"send_status_name"`
	SendPlatform      string `json:"send_platform"`
	SendPlatformName  string `json:"send_platform_name"`
	SendTime          string `json:"send_time"`
	BusinessScene     int    `json:"business_scene"`
	BusinessSceneName string `json:"business_scene_name"`
	Carrier           string `json:"carrier"`
	IsRetry           string `json:"isRetry"`
	ReceiveTime       string `json:"receive_time"`
	SenderTypeCN      string `json:"sender_type_cn"`
	ReplyTime         string `json:"reply_time"`
}

// WorkbenchCustomerSMSRecordResponse 短信记录分页结果
type WorkbenchCustomerSMSRecordResponse struct {
	PhoneNumber string                           `json:"phone_number"`
	Total       int64                            `json:"total"`
	SendCount   int64                            `json:"send_count"`
	ReplyCount  int64                            `json:"reply_count"`
	Page        int                              `json:"page"`
	PageSize    int                              `json:"page_size"`
	TotalPages  int                              `json:"total_pages"`
	HasNext     bool                             `json:"has_next"`
	Records     []WorkbenchCustomerSMSRecordItem `json:"records"`
}

// WorkbenchInsuranceBlockUserSaveRequest 屏蔽用户保存请求
// shieldType: phone_number / id_card
type WorkbenchInsuranceBlockUserSaveRequest struct {
	ID          int64    `json:"id"`
	ShieldType  string   `json:"shieldType"`
	PhoneNumber []string `json:"phone_number"`
	IDCard      []string `json:"id_card"`
	BlockTypes  []int    `json:"block_types"`
	Remark      string   `json:"remark"`
}

// WorkbenchInsuranceBlockUserSaveResponse 屏蔽用户保存结果
type WorkbenchInsuranceBlockUserSaveResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
