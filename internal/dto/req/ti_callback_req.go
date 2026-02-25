package req

type TiCallBackReq struct {
	// 企业ID（多个来源合并）
	EnterpriseId int64 `json:"enterpriseId"` // 企业ID

	// 通话ID
	MainUniqueId    string `json:"mainUniqueId"`          // 主通话ID
	UniqueId        string `json:"uniqueId"`              // 从通话ID
	RequestUniqueId string `json:"cdr_request_unique_id"` // 请求ID

	// 客户信息
	CustomerNumber        string `json:"customerNumber"`              // 客户号码
	CustomerNumberEncrypt string `json:"cdr_customer_number_encrypt"` // 客户加密号码
	CustomerAreaCode      string `json:"customerAreaCode"`            // 客户号码区号
	CustomerNumberType    string `json:"cdr_customer_number_type"`    // 客户号码类型
	CustomerProvince      string `json:"customerProvince"`            // 客户省份
	CustomerCity          string `json:"customerCity"`                // 客户城市

	// 呼叫状态
	Status       string `json:"cdr_status"`   // 呼叫状态
	CallType     string `json:"callType"`     // 呼叫类型，1：呼入，4：外呼
	StatusResult string `json:"statusResult"` // 呼叫结果
	StatusRobot  string `json:"statusRobot"`  // 机器人接听状态
	OnHookSource string `json:"onHookSource"` // 挂断方

	// 号码信息
	Hotline                string `json:"hotline"`                   // 热线号码
	NumberTrunk            string `json:"numberTrunk"`               // 目的码
	Clid                   string `json:"cdr_clid"`                  // 座席侧外显
	PreviewOutcallLeftClid string `json:"preview_outcall_left_clid"` // 客户侧外显

	// 座席信息
	Cno          string `json:"cdr_cno"`          // 座席工号
	CalleeCno    string `json:"cdr_callee_cno"`   // 座席号
	AgentNumber  string `json:"cdr_agent_number"` // 座席号码
	FirstCallCno string `json:"firstCallCno"`     // 首呼座席
	ClientNumber string `json:"clientNumber"`     // 首呼座席电话

	// 队列信息
	Queue         string `json:"cdr_queue"`           // 队列号
	Qno           string `json:"qno"`                 // 队列号
	FirstCallQno  string `json:"firstCallQno"`        // 首呼队列
	JoinQueueTime int64  `json:"cdr_join_queue_time"` // 加入队列时间

	// 时间字段
	StartTime  int64 `json:"startTime"`  // 开始时间
	AnswerTime int64 `json:"answerTime"` // 应答时间
	BridgeTime int64 `json:"bridgeTime"` // 桥接时间
	EndTime    int64 `json:"endTime"`    // 结束时间

	// 录音和结束信息
	RecordFile  string `json:"recordFile"`        // 录音文件
	RecordFile1 string `json:"cdr_record_file_1"` // 录音文件地址
	EndReason   string `json:"endReason"`         // 结束原因
	IsHangup    *int   `json:"isHangup"`          // 是否挂断

	// 展示标签
	DisplayBusinessTag *int `json:"displayBusinessTag"` // 显示业务标签
	DisplayTicketTag   *int `json:"displayTicketTag"`   // 显示工单标签
}
