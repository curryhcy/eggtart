package req

// 话单回调请求结构体
type TiCallBackReq struct {
	// 企业ID
	EnterpriseId int64 `json:"cdr_enterprise_id"` // 企业ID

	// 通话ID
	MainUniqueId    string `json:"cdr_main_unique_id"`    // 通话ID
	RequestUniqueId string `json:"cdr_request_unique_id"` // 请求ID

	// 客户信息
	CustomerNumber        string `json:"cdr_customer_number"`         // 客户号码
	CustomerNumberEncrypt string `json:"cdr_customer_number_encrypt"` // 客户加密号码
	CustomerAreaCode      string `json:"cdr_customer_area_code"`      // 客户号码区号
	CustomerNumberType    string `json:"cdr_customer_number_type"`    // 客户号码类型
	CustomerProvince      string `json:"cdr_customer_province"`       // 客户省份
	CustomerCity          string `json:"cdr_customer_city"`           // 客户城市

	// 呼叫信息
	Status      string `json:"cdr_status"`       // 呼叫状态
	CallType    string `json:"cdr_call_type"`    // 呼叫类型，1：呼入，4：外呼
	NumberTrunk string `json:"cdr_number_trunk"` // 目的码
	Hotline     string `json:"cdr_hotline"`      // 热线号码
	Queue       string `json:"cdr_queue"`        // 队列号

	// 座席信息
	Cno         string `json:"cdr_cno"`          // 座席号
	CalleeCno   string `json:"cdr_callee_cno"`   // 来电挂机推送座席号
	AgentNumber string `json:"cdr_agent_number"` // 座席号码

	// 外显信息
	Clid                   string `json:"cdr_clid"`                  // 座席侧外显
	PreviewOutcallLeftClid string `json:"preview_outcall_left_clid"` // 客户侧外显

	// 时间信息
	StartTime     int64 `json:"cdr_start_time"`      // 开始时间
	BridgeTime    int64 `json:"cdr_bridge_time"`     // 接通时间/桥接时间
	AnswerTime    int64 `json:"cdr_answer_time"`     // 应答时间
	JoinQueueTime int64 `json:"cdr_join_queue_time"` // 加入队列时间
	EndTime       int64 `json:"cdr_end_time"`        // 结束时间

	// 录音和结束信息
	RecordFile1 string `json:"cdr_record_file_1"` // 录音文件地址/录音文件
	EndReason   string `json:"cdr_end_reason"`    // 结束原因/挂机原因
}
