package dto

import "encoding/json"

type DepartmentSettlementPolicyCreateRequest struct {
	DepartmentIDs  []uint          `json:"department_ids"`
	SupplierName   string          `json:"supplier_name"`
	SettlementMode int             `json:"settlement_mode"`
	MonthlySalary  *float64        `json:"monthly_salary"`
	DailySalary    *float64        `json:"daily_salary"`
	HourlySalary   *float64        `json:"hourly_salary"`
	SupplierJSON   json.RawMessage `json:"supplier_json" `
	EffectiveStart string          `json:"effective_start" binding:"required"`
	EffectiveEnd   string          `json:"effective_end"`
	Status         *int            `json:"status"`
	Remark         string          `json:"remark"`
	ChangeReason   string          `json:"change_reason"`
	OperatorID     uint            `json:"-"`
	OperatorName   string          `json:"-"`
}

type DepartmentSettlementPolicyUpdateRequest struct {
	DepartmentIDs  []uint          `json:"department_ids"`
	SupplierName   string          `json:"supplier_name"`
	SettlementMode int             `json:"settlement_mode" `
	MonthlySalary  *float64        `json:"monthly_salary"`
	DailySalary    *float64        `json:"daily_salary"`
	HourlySalary   *float64        `json:"hourly_salary"`
	SupplierJSON   json.RawMessage `json:"supplier_json" `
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
	DepartmentIDs []uint `form:"department_ids" json:"department_ids"`
	Status        *int   `form:"status" json:"status"`
}

type DepartmentSettlementPolicyItem struct {
	ID              uint            `json:"id"`
	DepartmentIDs   []uint          `json:"department_ids"`
	DepartmentNames []string        `json:"department_names"`
	SupplierName    string          `json:"supplier_name"`
	SettlementMode  int             `json:"settlement_mode"`
	MonthlySalary   *float64        `json:"monthly_salary,omitempty"`
	DailySalary     *float64        `json:"daily_salary,omitempty"`
	HourlySalary    *float64        `json:"hourly_salary,omitempty"`
	SupplierJSON    json.RawMessage `json:"supplier_json"`
	EffectiveStart  string          `json:"effective_start"`
	EffectiveEnd    string          `json:"effective_end,omitempty"`
	Status          int             `json:"status"`
	VersionNo       int             `json:"version_no"`
	Remark          string          `json:"remark"`
	CreatedBy       uint            `json:"created_by"`
	CreatedByName   string          `json:"created_by_name"`
	UpdatedBy       uint            `json:"updated_by"`
	UpdatedByName   string          `json:"updated_by_name"`
	CreatedAt       string          `json:"created_at"`
	UpdatedAt       string          `json:"updated_at"`
}

type DepartmentSettlementPolicyLogListRequest struct {
	PageReq
}

type DepartmentSettlementPolicyLogItem struct {
	ID            uint            `json:"id"`
	SettlementID  uint            `json:"settlement_id"`
	DepartmentIDs []uint          `json:"department_ids"`
	OpType        int             `json:"op_type"`
	BeforeJSON    json.RawMessage `json:"before_json,omitempty"`
	AfterJSON     json.RawMessage `json:"after_json,omitempty"`
	ChangeReason  string          `json:"change_reason"`
	OperatorID    uint            `json:"operator_id"`
	OperatorName  string          `json:"operator_name"`
	TraceID       string          `json:"trace_id"`
	OperatedAt    string          `json:"operated_at"`
}
