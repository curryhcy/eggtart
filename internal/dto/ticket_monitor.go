package dto

// TicketMonitorDashboardResp 工单监控看板汇总响应。
type TicketMonitorDashboardResp struct {
	AgentSummary         TicketMonitorAgentSummaryKPI  `json:"agent_summary"`
	TicketSummary        TicketMonitorTicketSummaryKPI `json:"ticket_summary"`
	ProcessTrend         []TicketMonitorDailyCount     `json:"process_trend"`
	CategoryDistribution []TicketMonitorCategoryCount  `json:"category_distribution"`
}

// TicketMonitorAgentSummaryKPI 座席汇总 KPI。
type TicketMonitorAgentSummaryKPI struct {
	Total  int64 `json:"total"`
	Online int64 `json:"online"`
}

// TicketMonitorTicketSummaryKPI 工单汇总 KPI。
type TicketMonitorTicketSummaryKPI struct {
	TodayTotal       int64   `json:"today_total"`
	TodayTotalChange float64 `json:"today_total_change"`
	Unfinished       int64   `json:"unfinished"`
	AvgHandleMinutes float64 `json:"avg_handle_minutes"`
}

// TicketMonitorDailyCount 每日工单新建量。
type TicketMonitorDailyCount struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// TicketMonitorCategoryCount 分类分布项。
type TicketMonitorCategoryCount struct {
	Category1    string  `json:"category_1"`
	CategoryName string  `json:"category_name"`
	Count        int64   `json:"count"`
	Percentage   float64 `json:"percentage"`
}

// TicketMonitorAgentItem 座席监控详情项。
type TicketMonitorAgentItem struct {
	UserID            uint    `json:"user_id"`
	Nickname          string  `json:"nickname"`
	Cno               string  `json:"cno"`
	ClinkAgentStatus  string  `json:"clink_agent_status"`  // 天润原始状态，未命中为空
	AgentStatus       string  `json:"agent_status"`        // online/busy/offline
	AgentStatusLabel  string  `json:"agent_status_label"`  // Online/Busy/Offline
	TodayTotal        int64   `json:"today_total"`
	UnfinishedCount   int64   `json:"unfinished_count"`
	AvgHandleMinutes  float64 `json:"avg_handle_minutes"`
	AcceptOrderSwitch int     `json:"accept_order_switch"` // 0=关闭 1=开启
}

// TicketMonitorAgentListQuery 座席监控列表查询参数。
type TicketMonitorAgentListQuery struct {
	PageReq
	Name              string `form:"name" json:"name"`
	AgentStatus       string `form:"agentStatus" json:"agentStatus"`
	AcceptOrderSwitch *int   `form:"acceptOrderSwitch" json:"acceptOrderSwitch"` // 0=关闭 1=开启
	DepartmentIDs     []uint `form:"departmentIds" json:"departmentIds"`
}
