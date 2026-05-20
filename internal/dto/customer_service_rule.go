package dto

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// TargetUserIDInput 兼容逗号分隔字符串或 JSON 数字数组（如 [5,544]）。
type TargetUserIDInput string

func (t *TargetUserIDInput) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*t = ""
		return nil
	}
	if data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*t = TargetUserIDInput(strings.TrimSpace(s))
		return nil
	}
	var arr []any
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	parts := make([]string, 0, len(arr))
	for _, x := range arr {
		switch v := x.(type) {
		case float64:
			parts = append(parts, strconv.FormatInt(int64(v), 10))
		case string:
			s := strings.TrimSpace(v)
			if s != "" {
				parts = append(parts, s)
			}
		default:
			s := strings.TrimSpace(fmt.Sprint(v))
			if s != "" {
				parts = append(parts, s)
			}
		}
	}
	*t = TargetUserIDInput(strings.Join(parts, ","))
	return nil
}

type CustomerServiceRuleSaveReq struct {
	ID                  uint              `json:"id,omitempty"`
	RuleName            string            `json:"ruleName" binding:"required"`
	Priority            int               `json:"priority,omitempty"`
	Status              *int8             `json:"status,omitempty"`
	ConditionRelation   *int8             `json:"conditionRelation,omitempty" binding:"omitempty,oneof=0 1"`
	Conditions          json.RawMessage   `json:"conditions,omitempty"`
	DispatchType        *int8             `json:"dispatchType,omitempty" binding:"omitempty,oneof=0 1 2 3 4"`
	TargetUserID        TargetUserIDInput `json:"targetUserId,omitempty"`
}

type CustomerServiceRuleCreateReq struct {
	RuleName            string            `json:"ruleName" binding:"required"`
	Priority            int               `json:"priority,omitempty"`
	Status              *int8             `json:"status,omitempty"`
	ConditionRelation   *int8             `json:"conditionRelation,omitempty" binding:"omitempty,oneof=0 1"`
	Conditions          json.RawMessage   `json:"conditions,omitempty"`
	DispatchType        int8              `json:"dispatchType,omitempty" binding:"omitempty,oneof=1 2 3 4"`
	TargetUserID        TargetUserIDInput `json:"targetUserId,omitempty"`
}

type CustomerServiceRuleListReq struct {
	PageReq
	RuleName string `form:"ruleName" json:"ruleName"`
	Status   *int8  `form:"status" json:"status"`
}

// CustomerServiceRuleDispatchUsersReq 分单可选用户树（角色 secondLineSeat、exkfgl）；keyword 可选，模糊匹配用户名/昵称/手机号
type CustomerServiceRuleDispatchUsersReq struct {
	Keyword string `form:"keyword" json:"keyword"`
}

// DispatchDepartmentTreeNode 部门树节点，users 为直接挂在该部门下的可选用户
type DispatchDepartmentTreeNode struct {
	ID       uint                         `json:"id"`
	Name     string                       `json:"name"`
	Children []DispatchDepartmentTreeNode `json:"children"`
	Users    []UserSearchItem             `json:"users"`
}

type CustomerServiceRuleDetailResp struct {
	ID                uint            `json:"id"`
	RuleName          string          `json:"ruleName"`
	Priority          int             `json:"priority"`
	Status            int8            `json:"status"`
	ConditionRelation int8            `json:"conditionRelation"`
	Conditions        json.RawMessage `json:"conditions,omitempty"`
	DispatchType      int8            `json:"dispatchType"`
	TargetUserID      []uint64        `json:"targetUserId"`
	TargetUserName    []string        `json:"targetUserName"`
	CreatedAt         string          `json:"createdAt"`
	UpdatedAt         string          `json:"updatedAt"`
}

type CustomerServiceRuleListItem = CustomerServiceRuleDetailResp

type CustomerServiceRuleDeleteReq struct {
	ID uint `json:"id" binding:"required"`
}

// CustomerServiceRuleChangeStatusReq 单独切换规则启用/禁用
type CustomerServiceRuleChangeStatusReq struct {
	ID     uint `json:"id" binding:"required"`
	Status int8 `json:"status" binding:"oneof=0 1"`
}

type CustomerServiceRuleCopyReq struct {
	ID uint `json:"id" binding:"required"`
}

type CustomerServiceRulePriorityReq struct {
	ID uint `json:"id" binding:"required"`
	// NextID 落位后紧挨在拖拽项下方的那条规则 id（拖到第 3 位则传原第 4 位那条）
	NextID uint `json:"nextId" binding:"required"`
}

type CustomerServiceRuleBatchActionReq struct {
	IDs []uint `json:"ids" binding:"required,min=1"`
}
