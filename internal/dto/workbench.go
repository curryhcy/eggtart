package dto

import "eggtart-backend/internal/model"

// WorkbenchCallQuery 查询通话记录参数
type WorkbenchCallQuery struct {
	PageReq
	CustomerPhone string `form:"customerPhone" json:"customerPhone"`
	CallStatus    int    `form:"callStatus" json:"callStatus"` // 过滤通话状态
	StartTime     int64  `form:"startTime" json:"startTime"`   // unix秒
	EndTime       int64  `form:"endTime" json:"endTime"`       // unix秒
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
