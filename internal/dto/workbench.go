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
	TradeNo  string `json:"trade_no"`
	Current  int    `json:"current"`
	PageSize int    `json:"pageSize"`
	Total    int    `json:"total"`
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
