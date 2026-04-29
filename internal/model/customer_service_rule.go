package model

import (
	"encoding/json"
	"time"
)

// CustomerServiceRule 工单自动分单规则
type CustomerServiceRule struct {
	BaseModel
	RuleName          string          `json:"ruleName" gorm:"column:rule_name;type:varchar(50);not null;comment:规则名称(1-50字)"`
	Priority          int             `json:"priority" gorm:"column:priority;type:int;not null;default:1;comment:优先级(数字越小优先级越高)"`
	Status            int8            `json:"status" gorm:"column:status;type:tinyint(1);not null;default:1;comment:状态 0-禁用 1-启用"`
	ConditionRelation int8            `json:"conditionRelation" gorm:"column:condition_relation;type:tinyint(1);not null;default:0;comment:条件关系 0-全部满足 1-任一满足"`
	Conditions        json.RawMessage `json:"conditions" gorm:"column:conditions;type:json;comment:匹配条件列表(JSON格式)"`
	DispatchType      int8            `json:"dispatchType" gorm:"column:dispatch_type;type:tinyint(1);not null;comment:分单类型 0-固定小组 1-固定人员 2-小组内轮询 3-小组负载最少 4-技能标签+负载最少"`
	TargetUserID      string          `json:"targetUserId" gorm:"column:target_user_id;type:varchar(300);comment:目标人员ID"`
	PriorityUpdatedAt time.Time       `json:"priorityUpdatedAt" gorm:"column:priority_updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:优先级修改时间，同优先级按该时间倒序"`
}

func (CustomerServiceRule) TableName() string {
	return "t_customer_service_rule"
}
