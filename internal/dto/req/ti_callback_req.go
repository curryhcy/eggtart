package req

// 话单回调请求结构体
type TiCallBackReq struct {
	// 原有字段
	MainUniqueId     string `json:"mainUniqueId"`     // 主通话ID
	UniqueId         string `json:"uniqueId"`         // 从通话ID
	EnterpriseId     int    `json:"enterpriseId"`     // 企业ID
	CallType         int    `json:"callType"`         // 呼叫类型
	StartTime        int    `json:"startTime"`        // 开始时间 (时间戳)
	AnswerTime       int    `json:"answerTime"`       // 应答时间 (时间戳)
	BridgeTime       int    `json:"bridgeTime"`       // 桥接时间 (时间戳)
	EndTime          int    `json:"endTime"`          // 结束时间 (时间戳)
	CustomerNumber   string `json:"customerNumber"`   // 客户号码
	CustomerAreaCode string `json:"customerAreaCode"` // 客户号码区号
	CustomerProvince string `json:"customerProvince"` // 客户省份
	CustomerCity     string `json:"customerCity"`     // 客户城市
	Hotline          string `json:"hotline"`          // 热线号码
	NumberTrunk      string `json:"numberTrunk"`      // 目的码
	RecordFile       string `json:"recordFile"`       // 录音文件
	Qno              string `json:"qno"`              // 队列号
	StatusResult     int    `json:"statusResult"`     // 呼叫结果
	OnHookSource     int    `json:"onHookSource"`     // 挂断方
	StatusRobot      int    `json:"statusRobot"`      // 机器人接听状态
	FirstCallCno     string `json:"firstCallCno"`     // 首呼座席
	ClientNumber     string `json:"clientNumber"`     // 首呼座席电话
	FirstCallQno     string `json:"firstCallQno"`     // 首呼队列
	CallBackType     string `json:"call_back_type"`   // 3主话单推送

	// 新增字段
	CdrCustomerAreaCode string `json:"cdr_customer_area_code"` // 客户号码所属区号
	CdrStatus           int    `json:"cdr_status"`             // 呼叫状态（兼容 number/string 混传）
	CdrStartTime        string `json:"cdr_start_time"`         // 呼叫开始时间
	CdrEndTime          string `json:"cdr_end_time"`           // 通话结束时间
	CdrAnswerTime       string `json:"cdr_answer_time"`        // 系统接听时间
	CdrClid             string `json:"cdr_clid"`               // 客户侧外显号
	CdrCno              string `json:"cdr_cno"`                // 座席工号
	CdrMainUniqueId     string `json:"cdr_main_unique_id"`     // 主通道唯一标识
}
