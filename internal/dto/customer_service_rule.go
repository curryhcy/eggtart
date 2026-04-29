package dto

import "encoding/json"

type CustomerServiceRuleSaveReq struct {
	ID                uint            `json:"id,omitempty"`
	RuleName          string          `json:"ruleName" binding:"required"`
	Priority          int             `json:"priority"`
	Status            *int8           `json:"status,omitempty"`
	ConditionRelation int8            `json:"conditionRelation" binding:"oneof=0 1"`
	Conditions        json.RawMessage `json:"conditions,omitempty"`
	DispatchType      int8            `json:"dispatchType" binding:"required,oneof=0 1 2 3 4"`
	TargetUserID      string          `json:"targetUserId,omitempty"`
}

type CustomerServiceRuleCreateReq struct {
	RuleName          string          `json:"ruleName" binding:"required"`
	Priority          int             `json:"priority"`
	Status            *int8           `json:"status,omitempty"`
	ConditionRelation int8            `json:"conditionRelation" binding:"oneof=0 1"`
	Conditions        json.RawMessage `json:"conditions,omitempty"`
	DispatchType      int8            `json:"dispatchType" binding:"required,oneof=1 2 3 4"`
	TargetUserID      string          `json:"targetUserId,omitempty"`
}

type CustomerServiceRuleListReq struct {
	PageReq
	RuleName string `form:"ruleName" json:"ruleName"`
	Status   *int8  `form:"status" json:"status"`
}

type CustomerServiceRuleDetailResp struct {
	ID                uint            `json:"id"`
	RuleName          string          `json:"ruleName"`
	Priority          int             `json:"priority"`
	Status            int8            `json:"status"`
	ConditionRelation int8            `json:"conditionRelation"`
	Conditions        json.RawMessage `json:"conditions,omitempty"`
	DispatchType      int8            `json:"dispatchType"`
	TargetUserID      string          `json:"targetUserId"`
	CreatedAt         string          `json:"createdAt"`
	UpdatedAt         string          `json:"updatedAt"`
}

type CustomerServiceRuleListItem = CustomerServiceRuleDetailResp

type CustomerServiceRuleDeleteReq struct {
	ID uint `json:"id" binding:"required"`
}

type CustomerServiceRuleCopyReq struct {
	ID uint `json:"id" binding:"required"`
}

type CustomerServiceRulePriorityReq struct {
	ID       uint `json:"id" binding:"required"`
	Priority int  `json:"priority" binding:"required,min=1"`
}

type CustomerServiceRuleBatchActionReq struct {
	IDs []uint `json:"ids" binding:"required,min=1"`
}
