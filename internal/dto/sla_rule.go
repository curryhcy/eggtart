package dto

const (
	SlaRuleStatusDisabled int8 = 0
	SlaRuleStatusEnabled  int8 = 1

	SlaUrgencyNormal   int8 = 1
	SlaUrgencyUrgent   int8 = 2
	SlaUrgencyCritical int8 = 3

	SlaConditionFieldBusinessType    = "business_type"
	SlaConditionFieldSource          = "source"
	SlaConditionFieldCategory1       = "category_1"
	SlaConditionFieldCategory2       = "category_2"
	SlaConditionFieldComplaintSource = "complaint_source"
	SlaConditionFieldInitiator       = "initiator"
	SlaConditionFieldPriorityLevel   = "priority_level"

	SlaConditionOperatorEq    = "eq"
	SlaConditionOperatorNeq   = "neq"
	SlaConditionOperatorIn    = "in"
	SlaConditionOperatorNotIn = "not_in"

	SlaReminderTypeBeforeDue = "before_due"
	SlaReminderTypeAtDue     = "at_due"
	SlaReminderTypeAfterDue  = "after_due"

	SlaReminderTargetCurrentHandler = "current_handler"
	SlaReminderTargetSpecifiedUser  = "specified_user"

	SlaReminderChannelFeishu          = "feishu" // legacy only; this release does not accept new Feishu reminder configs
	SlaReminderChannelInternalMessage = "internal_message"
)

type SlaTargetDurationDTO struct {
	Days    int `json:"days"`
	Hours   int `json:"hours"`
	Minutes int `json:"minutes"`
}

type SlaReminderOffsetDTO struct {
	Days    int `json:"days"`
	Hours   int `json:"hours"`
	Minutes int `json:"minutes"`
}

type SlaConditionExpression struct {
	Groups []SlaConditionGroupDTO `json:"groups"`
}

type SlaConditionGroupDTO struct {
	Conditions []SlaConditionItemDTO `json:"conditions"`
}

type SlaConditionItemDTO struct {
	Field    string   `json:"field"`
	Operator string   `json:"operator"`
	Values   []string `json:"values,omitempty"`
}

type SlaReminderConfigDTO struct {
	FirstResponse []SlaReminderNodeDTO `json:"firstResponse,omitempty"`
	Handling      []SlaReminderNodeDTO `json:"handling,omitempty"`
}

type SlaReminderNodeDTO struct {
	RemindType       string               `json:"remindType"`
	Offset           SlaReminderOffsetDTO `json:"offset"`
	TargetTypes      []string             `json:"targetTypes"`
	SpecifiedUserIDs []uint64             `json:"specifiedUserIds,omitempty"`
	Channels         []string             `json:"channels"`
}

type SlaRuleCreateReq struct {
	RuleName              string                 `json:"ruleName" binding:"required"`
	Urgency               int8                   `json:"urgency" binding:"required,oneof=1 2 3"`
	Conditions            SlaConditionExpression `json:"conditions"`
	OverallDuration       SlaTargetDurationDTO   `json:"overallDuration" binding:"required"`
	FirstResponseDuration SlaTargetDurationDTO   `json:"firstResponseDuration" binding:"required"`
	HandlingDuration      SlaTargetDurationDTO   `json:"handlingDuration" binding:"required"`
	ReminderConfig        SlaReminderConfigDTO   `json:"reminderConfig"`
}

type SlaRuleUpdateReq struct {
	ID                    uint                   `json:"id" binding:"required"`
	RuleName              string                 `json:"ruleName" binding:"required"`
	Urgency               int8                   `json:"urgency" binding:"required,oneof=1 2 3"`
	Conditions            SlaConditionExpression `json:"conditions"`
	OverallDuration       SlaTargetDurationDTO   `json:"overallDuration" binding:"required"`
	FirstResponseDuration SlaTargetDurationDTO   `json:"firstResponseDuration" binding:"required"`
	HandlingDuration      SlaTargetDurationDTO   `json:"handlingDuration" binding:"required"`
	ReminderConfig        SlaReminderConfigDTO   `json:"reminderConfig"`
}

type SlaRuleChangeStatusReq struct {
	ID     uint `json:"id" binding:"required"`
	Status int8 `json:"status" binding:"oneof=0 1"`
}

type SlaRuleListReq struct {
	PageReq
	RuleName     string `form:"ruleName" json:"ruleName"`
	BusinessType string `form:"businessType" json:"businessType"`
	Status       *int8  `form:"status" json:"status"`
	Urgency      *int8  `form:"urgency" json:"urgency"`
	CreatedBy    *uint  `form:"createdBy" json:"createdBy"`
	StartTime    string `form:"startTime" json:"startTime"`
	EndTime      string `form:"endTime" json:"endTime"`
}

type SlaRuleDetailReq struct {
	ID uint `form:"id" json:"id" binding:"required"`
}

type SlaRuleSwapPriorityReq struct {
	SourceID uint `json:"sourceId" binding:"required"`
	TargetID uint `json:"targetId" binding:"required"`
}

type SlaRuleListItem struct {
	ID            uint   `json:"id"`
	RuleName      string `json:"ruleName"`
	Priority      int    `json:"priority"`
	Urgency       int8   `json:"urgency"`
	UrgencyName   string `json:"urgencyName"`
	Status        int8   `json:"status"`
	StatusName    string `json:"statusName"`
	Version       int    `json:"version"`
	CreatedBy     uint   `json:"createdBy"`
	CreatedByName string `json:"createdByName"`
	UpdatedBy     uint   `json:"updatedBy"`
	UpdatedByName string `json:"updatedByName"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type SlaRuleDetailResp struct {
	ID                    uint                   `json:"id"`
	RuleName              string                 `json:"ruleName"`
	Priority              int                    `json:"priority"`
	Urgency               int8                   `json:"urgency"`
	UrgencyName           string                 `json:"urgencyName"`
	Status                int8                   `json:"status"`
	StatusName            string                 `json:"statusName"`
	Version               int                    `json:"version"`
	Conditions            SlaConditionExpression `json:"conditions"`
	OverallDuration       SlaTargetDurationDTO   `json:"overallDuration"`
	FirstResponseDuration SlaTargetDurationDTO   `json:"firstResponseDuration"`
	HandlingDuration      SlaTargetDurationDTO   `json:"handlingDuration"`
	ReminderConfig        SlaReminderConfigDTO   `json:"reminderConfig"`
	OperationRecords      []SlaRuleOperationItem `json:"operationRecords"`
	CreatedBy             uint                   `json:"createdBy"`
	CreatedByName         string                 `json:"createdByName"`
	UpdatedBy             uint                   `json:"updatedBy"`
	UpdatedByName         string                 `json:"updatedByName"`
	CreatedAt             string                 `json:"createdAt"`
	UpdatedAt             string                 `json:"updatedAt"`
}

type SlaRuleOperationItem struct {
	LogID         uint64 `json:"logId"`
	OperatorID    uint64 `json:"operatorId"`
	OperatorName  string `json:"operatorName"`
	Action        int    `json:"action"`
	ActionName    string `json:"actionName"`
	OperationDesc string `json:"operationDesc"`
	Version       int    `json:"version"`
	CreatedAt     string `json:"createdAt"`
}

type SlaConditionOptionsResp struct {
	Fields []SlaConditionFieldOption `json:"fields"`
}

type SlaConditionFieldOption struct {
	Field       string                    `json:"field"`
	Label       string                    `json:"label"`
	ValueType   string                    `json:"valueType"`
	ParentField string                    `json:"parentField,omitempty"`
	Operators   []string                  `json:"operators"`
	Options     []SlaConditionValueOption `json:"options"`
}

type SlaConditionValueOption struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	ParentValue string `json:"parentValue,omitempty"`
	Enable      *int   `json:"enable,omitempty"`
}
