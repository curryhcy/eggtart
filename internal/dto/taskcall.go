package dto

import "eggtart-backend/internal/model"

// BusyResponse 当 Code == "BUSY" 时返回的结构体
type BusyResponse struct {
	CustomerName  string `json:"customerName"`
	CustomerPhone string `json:"customerPhone"`
	CustomerArea  string `json:"customerArea"`
	CallTime      string `json:"callTime"` // 格式化后的时间，例如 "11:45"
}

// IncomingCallNumberTrunkResp 按 mainId 查询来电回调中继号返回
type IncomingCallNumberTrunkResp struct {
	MainID      string `json:"mainId"`
	NumberTrunk string `json:"numberTrunk"`
}

// TaskCallLossDetailListReq 呼损列表查询参数
type TaskCallLossDetailListReq struct {
	Page           int      `form:"page" json:"page"`
	PageSize       int      `form:"pageSize" json:"pageSize"`
	CustomerNumber string   `form:"customerNumber" json:"customerNumber"`
	MainUniqueID   string   `form:"mainUniqueId" json:"mainUniqueId"`
	DepartCode     string   `form:"departCode" json:"departCode"`
	StatusResult   []string `form:"statusResult" json:"statusResult"`
	Hotline        string   `form:"hotline" json:"hotline"`
	SeatName       string   `form:"seatName" json:"seatName"`
	FirstCallQno   []string `form:"firstCallQno" json:"firstCallQno"`
	StartTimeFrom  string   `form:"startTimeFrom" json:"startTimeFrom"`
	StartTimeTo    string   `form:"startTimeTo" json:"startTimeTo"`
	HandleStatus   []int    `form:"handleStatus" json:"handleStatus"`
}

// TaskCallLossDetailItem 呼损列表项
type TaskCallLossDetailItem struct {
	ID             uint64 `json:"id"`
	MainUniqueID   string `json:"mainUniqueId"`
	DepartCode     string `json:"departCode"`
	CustomerNumber string `json:"customerNumber"`
	Hotline        string `json:"hotline"`
	InboundIVR     string `json:"inboundIvr"`
	StatusResult   string `json:"statusResult"`
	CallStartTime  string `json:"callStartTime"`
	HandleSeconds  int    `json:"handleSeconds"`
	HandleSecondsS int    `json:"handle_seconds"`
	HandleTimeText string `json:"handleSecondsText"`
	FirstCallQname string `json:"firstCallQname"`
	FirstCallCname string `json:"firstCallCname"`
	FirstCallCno   string `json:"firstCallCno"`
	CallMissCount  int    `json:"callMissCount"`
	HandleStatus   int    `json:"handleStatus"`
	FollowMethod   string `json:"followMethod"`
	SeatName       string `json:"seatName"`
	Remark         string `json:"remark"`
}

type TaskCallLossAssignRule struct {
	SeatID   int    `json:"seatId"`
	SeatName string `json:"seatName"`
	Count    int    `json:"count"`
}

type TaskCallLossAssignReq struct {
	AllSelected bool                      `json:"allSelected"`
	Query       TaskCallLossDetailListReq `json:"query"`
	SelectedIDs []uint64                  `json:"selectedIds"`
	AssignRules []TaskCallLossAssignRule  `json:"assignRules"`
}

type TaskCallLossAssignRuleResult struct {
	SeatID         string `json:"seatId"`
	SeatName       string `json:"seatName"`
	RequestedCount int    `json:"requestedCount"`
	AssignedCount  int    `json:"assignedCount"`
}

type TaskCallLossAssignResp struct {
	TotalTarget     int                            `json:"totalTarget"`
	AssignedCount   int                            `json:"assignedCount"`
	UnassignedCount int                            `json:"unassignedCount"`
	RuleResults     []TaskCallLossAssignRuleResult `json:"ruleResults"`
}

// RealtimeTranscribeItem 实时转写单条记录
type RealtimeTranscribeItem struct {
	ID                     uint64                   `json:"id"`
	MainUniqueID           string                   `json:"mainUniqueId"`
	UniqueID               string                   `json:"uniqueId"`
	SentenceID             string                   `json:"sentenceId"`
	SentenceIndex          *int                     `json:"sentenceIndex"`
	SentenceBeginTimestamp *int64                   `json:"sentenceBeginTimestamp"`
	MonitorSide            *int                     `json:"monitorSide"`
	Finish                 *int                     `json:"finish"`
	Cno                    string                   `json:"cno"`
	Text                   string                   `json:"text"`
	BeginTime              *int                     `json:"beginTime"`
	EndTime                *int                     `json:"endTime"`
	SentenceType           string                   `json:"sentenceType"`
	CreatedAt              string                   `json:"createdAt"`
	LLMAnalysisResult      *model.LLMAnalysisResult `json:"llmAnalysisResult"`
}

// RealtimeTranscribeResp 实时转写轮询响应
type RealtimeTranscribeResp struct {
	MainID string                   `json:"mainId"`
	List   []RealtimeTranscribeItem `json:"list"`
}
