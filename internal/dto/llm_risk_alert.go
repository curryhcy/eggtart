package dto

type LLMRiskHit struct {
	Tag   string `json:"tag"`
	Count int64  `json:"count"`
}

type LLMRiskAlertListReq struct {
	Page         int    `form:"page" binding:"omitempty,min=1"`
	PageSize     int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
	DepartmentID uint   `form:"departmentId" binding:"omitempty,min=1"`
	StartTime    string `form:"startTime"`
	EndTime      string `form:"endTime"`
	SeatName     string `form:"seatName"`
	RiskTag      string `form:"riskTag"`
}

type LLMRiskAlertItem struct {
	ID             uint64       `json:"id"`
	MainUniqueID   string       `json:"mainUniqueId"`
	IncomingTime   string       `json:"incomingTime"`
	SeatID         uint64       `json:"seatId"`
	SeatName       string       `json:"seatName"`
	DepartmentID   uint         `json:"departmentId"`
	DepartmentName string       `json:"departmentName"`
	RiskHits       []LLMRiskHit `json:"riskHits"`
	TriggerRule    string       `json:"triggerRule"`
	CustomerPhone  string       `json:"customerPhone"`
	AlertContent   string       `json:"alertContent"`
	CreatedAt      string       `json:"createdAt"`
}
