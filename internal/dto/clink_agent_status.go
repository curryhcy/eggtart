package dto

import (
	"eggtart-backend/pkg/client/clinkcc"
	"time"
)

type ClinkAgentStatusQuery struct {
	Qnos               []string `json:"qnos"`
	Cnos               []string `json:"cnos"`
	AgentStatus        []string `json:"agentStatus"`
	AgentStatusDetails []string `json:"agentStatusDetails"`
	PauseTypes         []int    `json:"pauseTypes"`
	Departments        []int    `json:"departments"`
	PageNum            *int     `json:"page"`
	PageSize           *int     `json:"pageSize"`
	Offset             *int     `json:"-"`
	Limit              *int     `json:"-"`
	CurrentUserID      uint     `json:"-"`
}

// AgentStatusResponse 座席状态响应。
type AgentStatusResponse struct {
	RequestID   string            `json:"requestId"`
	AgentStatus []AgentStatusItem `json:"list"`
	PageNumber  int               `json:"page"`
	PageSize    int               `json:"pageSize"`
	TotalCount  int               `json:"total"`
}

// AgentStatusItem 座席状态详情，附带匹配到的用户信息。
type AgentStatusItem struct {
	clinkcc.AgentStatusItem
	User                           *AgentStatusUser `json:"user,omitempty"`
	InCallAIQualityInspectionCount int64            `json:"inCallAIQualityInspectionCount"`
}

// AgentStatusUser is a sanitized user payload for agent status responses.
type AgentStatusUser struct {
	ID            uint      `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Username      string    `json:"username"`
	Nickname      string    `json:"nickname"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	DepartmentID  uint      `json:"department_id"`
	Status        int       `json:"status"`
	Qnos          []string  `json:"qnos"`
	SyncToMilkTea bool      `json:"sync_to_milk_tea"`
}
