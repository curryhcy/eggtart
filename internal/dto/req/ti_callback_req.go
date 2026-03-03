package req

// 话单回调请求结构体
type TiCallBackReq struct {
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
	StatusResult     string `json:"statusResult"`     // 呼叫结果
	OnHookSource     int    `json:"onHookSource"`     // 挂断方
	StatusRobot      string `json:"statusRobot"`      // 机器人接听状态
	FirstCallCno     string `json:"firstCallCno"`     // 首呼座席
	ClientNumber     string `json:"clientNumber"`     // 首呼座席电话
	FirstCallQno     string `json:"firstCallQno"`     // 首呼队列
	CallBackType     string `json:"call_back_type"`   // 3主话单推送
}
