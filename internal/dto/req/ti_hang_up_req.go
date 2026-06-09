package req

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// 话单回调请求结构体
type TiCallHangUpReq struct {
	// 企业ID - 实际数据是字符串
	EnterpriseId string `json:"cdr_enterprise_id"` // 企业ID

	CallBackType string `json:"call_back_type"` // 1外呼挂机推送

	// 渠道类型 - 用于区分工单外呼
	ChannalType string `json:"channal_type"` // work_order_outcall 表示工单外呼

	// 扩展参数 - JSON字符串，包含ticket_record_id等
	ExtendParams string `json:"extend_params"` // 扩展参数，如: {"ticket_record_id":123}

	// 通话ID
	MainUniqueId    string `json:"cdr_main_unique_id"`    // 通话ID
	RequestUniqueId string `json:"cdr_request_unique_id"` // 请求ID
	CallId          string `json:"cdr_callid"`            // 呼叫ID（从实际数据中添加）

	// 客户信息
	CustomerNumber        string `json:"cdr_customer_number"`         // 客户号码
	CustomerNumberEncrypt string `json:"cdr_customer_number_encrypt"` // 客户加密号码
	CustomerAreaCode      string `json:"cdr_customer_area_code"`      // 客户号码区号
	CustomerNumberType    string `json:"cdr_customer_number_type"`    // 客户号码类型
	CustomerProvince      string `json:"cdr_customer_province"`       // 客户省份
	CustomerCity          string `json:"cdr_customer_city"`           // 客户城市
	CustCalleeClid        string `json:"cust_callee_clid"`            // 从实际数据中添加

	// 呼叫信息
	Status      int    `json:"cdr_status"`       // 呼叫状态（实际数据是"33"）
	CallType    string `json:"cdr_call_type"`    // 呼叫类型，1：呼入，4：外呼（实际数据是"4"）
	NumberTrunk string `json:"cdr_number_trunk"` // 目的码
	Hotline     string `json:"cdr_hotline"`      // 热线号码
	Queue       string `json:"cdr_queue"`        // 队列号

	// 座席信息
	Cno         string `json:"cdr_cno"`          // 座席号（实际数据是"0001"）
	CalleeCno   string `json:"cdr_callee_cno"`   // 来电挂机推送座席号
	AgentNumber string `json:"cdr_agent_number"` // 座席号码（实际数据是"1001"）

	// 外显信息
	Clid                   string `json:"cdr_clid"`                  // 座席侧外显（实际数据是"02138279315"）
	PreviewOutcallLeftClid string `json:"preview_outcall_left_clid"` // 客户侧外显

	// 时间信息 - 根据实际数据，时间字段是字符串类型的时间戳
	StartTime     string `json:"cdr_start_time"`      // 开始时间（实际数据是"1772002517"）
	BridgeTime    string `json:"cdr_bridge_time"`     // 接通时间/桥接时间（实际数据是"1772002524"）
	AnswerTime    string `json:"cdr_answer_time"`     // 应答时间（实际数据是"1772002519"）
	JoinQueueTime string `json:"cdr_join_queue_time"` // 加入队列时间
	EndTime       string `json:"cdr_end_time"`        // 结束时间（实际数据是"1772002530"）

	// 录音和结束信息
	RecordFile1 string `json:"cdr_record_file_1"` // 录音文件地址/录音文件（实际数据是"8014636-20260225145517-01012345678-1001--record-medias_8-1772002517.61353"）
	EndReason   string `json:"cdr_end_reason"`    // 结束原因/挂机原因（实际数据是"1001"）
}

// UnmarshalJSON 兼容 cdr_status 既可能是字符串也可能是数字，并统一转换为 int。
func (r *TiCallHangUpReq) UnmarshalJSON(data []byte) error {
	type alias TiCallHangUpReq
	aux := &struct {
		Status json.RawMessage `json:"cdr_status"`
		*alias
	}{
		alias: (*alias)(r),
	}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	if len(aux.Status) == 0 || string(aux.Status) == "null" {
		r.Status = 0
		return nil
	}

	var statusInt int
	if err := json.Unmarshal(aux.Status, &statusInt); err == nil {
		r.Status = statusInt
		return nil
	}

	var statusStr string
	if err := json.Unmarshal(aux.Status, &statusStr); err == nil {
		statusInt, convErr := strconv.Atoi(statusStr)
		if convErr != nil {
			return fmt.Errorf("invalid cdr_status %q: %w", statusStr, convErr)
		}
		r.Status = statusInt
		return nil
	}

	return fmt.Errorf("invalid cdr_status type: %s", string(aux.Status))
}
