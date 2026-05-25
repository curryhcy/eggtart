package dto

import "encoding/json"

type DepartmentSettlementPolicyCreateRequest struct {
	DepartmentID   uint            `json:"department_id" binding:"required,gt=0"`
	PolicyName     string          `json:"policy_name"`
	SettlementMode int             `json:"settlement_mode" binding:"required,oneof=1 2 3"`
	PolicyJSON     json.RawMessage `json:"policy_json" binding:"required"`
	EffectiveStart string          `json:"effective_start" binding:"required"`
	EffectiveEnd   string          `json:"effective_end"`
	Status         *int            `json:"status"`
	Remark         string          `json:"remark"`
	ChangeReason   string          `json:"change_reason"`
	OperatorID     uint            `json:"-"`
	OperatorName   string          `json:"-"`
}

type DepartmentSettlementPolicyUpdateRequest struct {
	PolicyName     string          `json:"policy_name"`
	SettlementMode int             `json:"settlement_mode" binding:"required,oneof=1 2 3"`
	PolicyJSON     json.RawMessage `json:"policy_json" binding:"required"`
	EffectiveStart string          `json:"effective_start" binding:"required"`
	EffectiveEnd   string          `json:"effective_end"`
	Status         *int            `json:"status"`
	Remark         string          `json:"remark"`
	ChangeReason   string          `json:"change_reason"`
	OperatorID     uint            `json:"-"`
	OperatorName   string          `json:"-"`
}

type DepartmentSettlementPolicyListRequest struct {
	PageReq
	DepartmentID uint `form:"department_id" json:"department_id"`
	Status       *int `form:"status" json:"status"`
}

type DepartmentSettlementPolicyItem struct {
	ID             uint            `json:"id"`
	DepartmentID   uint            `json:"department_id"`
	PolicyName     string          `json:"policy_name"`
	SettlementMode int             `json:"settlement_mode"`
	PolicyJSON     json.RawMessage `json:"policy_json"`
	EffectiveStart string          `json:"effective_start"`
	EffectiveEnd   string          `json:"effective_end,omitempty"`
	Status         int             `json:"status"`
	VersionNo      int             `json:"version_no"`
	Remark         string          `json:"remark"`
	CreatedBy      uint            `json:"created_by"`
	CreatedByName  string          `json:"created_by_name"`
	UpdatedBy      uint            `json:"updated_by"`
	UpdatedByName  string          `json:"updated_by_name"`
	CreatedAt      string          `json:"created_at"`
	UpdatedAt      string          `json:"updated_at"`
}

type DepartmentSettlementPolicyLogListRequest struct {
	PageReq
}

type DepartmentSettlementPolicyLogItem struct {
	ID           uint            `json:"id"`
	PolicyID     uint            `json:"policy_id"`
	DepartmentID uint            `json:"department_id"`
	OpType       int             `json:"op_type"`
	BeforeJSON   json.RawMessage `json:"before_json,omitempty"`
	AfterJSON    json.RawMessage `json:"after_json,omitempty"`
	ChangeReason string          `json:"change_reason"`
	OperatorID   uint            `json:"operator_id"`
	OperatorName string          `json:"operator_name"`
	TraceID      string          `json:"trace_id"`
	OperatedAt   string          `json:"operated_at"`
}
