package dto

// WorkbenchCallSummary 简化的通话记录展示字段
type WorkbenchCallSummary struct {
	MainID         string `json:"mainId"`         // 主通话ID
	CallID         string `json:"callId"`         // 通话唯一标识
	TrunkNumber    string `json:"trunkNumber"`    // 进线中继号
	SkillGroup     string `json:"skillGroup"`     // 进线坐席技能组
	AgentName      string `json:"agentName"`      // 进线客服
	QueueWait      string `json:"queueWait"`      // 队列排队时长
	CallStatus     int    `json:"callStatus"`     // 通话状态，例如 "1未接通"、"2已接通"、"3通话中"
	CallStatusName string `json:"callStatusName"` // 通话状态，例如 "1未接通"、"2已接通"、"3通话中"
	CallType       int    `json:"callType"`       // 1-呼入，2-呼出"
	CallTypeName   string `json:"callTypeName"`   // 1-呼入，2-呼出"
	CustomerName   string `json:"customerName"`   // 客户姓名（可能多个）
	CustomerPhone  string `json:"customerPhone"`  // 客户手机号
	CallTime       string `json:"callTime"`       // 通话时间展示，例如 "2天前 11:45" 或 "2026-03-02 11:45"
	RealCallTime   string `json:"realCallTime"`   // 通话时间
	IsFavorite     bool   `json:"isFavorite"`     // 当前用户是否已收藏

	CustomerArea string `json:"customerArea"` // 地区
	//IvrValue      string `json:"ivrValue"`      // IVR
}
