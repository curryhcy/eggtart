package dto

// AgentProfileReq 坐席档案请求
type AgentProfileReq struct {
	UserID               uint `json:"user_id" binding:"required"` // 用户ID
	AcceptOrderSwitch    int  `json:"accept_order_switch"`        // 接单开关 0=关闭 1=开启
	MaxUnfinishedTickets int  `json:"max_unfinished_tickets"`     // 单人未完结工单上限
	EmergencyPriority    int  `json:"emergency_priority"`         // 紧急程度优先级 1=普通 2=高 3=紧急
	DailyMaxTickets      int  `json:"daily_max_tickets"`          // 每日接单上限
	AutoAssignEnabled    int  `json:"auto_assign_enabled"`        // 自动分配开关 0=关闭 1=开启
}

// AgentProfileResp 坐席档案响应
type AgentProfileResp struct {
	ID                   uint   `json:"id"`
	UserID               uint   `json:"user_id"`               // 用户ID
	Username             string `json:"username"`              // 用户名
	Nickname             string `json:"nickname"`              // 昵称
	AcceptOrderSwitch    int    `json:"accept_order_switch"`   // 接单开关 0=关闭 1=开启
	MaxUnfinishedTickets int    `json:"max_unfinished_tickets"` // 单人未完结工单上限
	EmergencyPriority    int    `json:"emergency_priority"`    // 紧急程度优先级 1=普通 2=高 3=紧急
	DailyMaxTickets      int    `json:"daily_max_tickets"`     // 每日接单上限
	AutoAssignEnabled    int    `json:"auto_assign_enabled"`   // 自动分配开关 0=关闭 1=开启
	CreatedAt            string `json:"created_at"`
	UpdatedAt            string `json:"updated_at"`
}

// AgentProfileQueryReq 坐席档案查询请求
type AgentProfileQueryReq struct {
	PageReq
	UserID    uint   `form:"user_id"`    // 用户ID
	Username  string `form:"username"`   // 用户名
	Nickname  string `form:"nickname"`   // 昵称
	AcceptOrderSwitch int `form:"accept_order_switch"` // 接单开关筛选
}

// AgentProfileListResp 坐席档案列表响应
type AgentProfileListResp struct {
	List  []AgentProfileResp `json:"list"`
	Total int64              `json:"total"`
}

// AgentProfileUpdateReq 坐席档案更新请求
type AgentProfileUpdateReq struct {
	UserID               uint `json:"user_id" binding:"required"` // 用户ID
	AcceptOrderSwitch    *int `json:"accept_order_switch"`        // 接单开关 0=关闭 1=开启
	MaxUnfinishedTickets *int `json:"max_unfinished_tickets"`     // 单人未完结工单上限
	EmergencyPriority    *int `json:"emergency_priority"`         // 紧急程度优先级 1=普通 2=高 3=紧急
	DailyMaxTickets      *int `json:"daily_max_tickets"`          // 每日接单上限
	AutoAssignEnabled    *int `json:"auto_assign_enabled"`        // 自动分配开关 0=关闭 1=开启
}
