package model

import (
	"encoding/json"
	"time"
)

const (
	TicketSlaMatchStatusMatched   = "matched"
	TicketSlaMatchStatusUnmatched = "unmatched"
)

const (
	TicketSlaRoundStatusActive     = "active"
	TicketSlaRoundStatusSuperseded = "superseded"
)

const (
	TicketSlaRoundStartReasonInitialCreated  = "initial_created"
	TicketSlaRoundStartReasonPriorityUpgrade = "priority_upgraded"
	TicketSlaRoundStartReasonReactivated     = "reactivated"
)

const (
	TicketSlaMatchReasonRuleMatched              = "rule_matched"
	TicketSlaMatchReasonNoRuleMatched            = "no_rule_matched"
	TicketSlaMatchReasonReactivatedRuleMatched   = "reactivated_rule_matched"
	TicketSlaMatchReasonReactivatedNoRuleMatched = "reactivated_no_rule_matched"
)

const (
	TicketSlaDisplayStatusMatching   = "matching"
	TicketSlaDisplayStatusUnmatched  = "unmatched"
	TicketSlaDisplayStatusNotStarted = "not_started"
	TicketSlaDisplayStatusNormal     = "normal"
	TicketSlaDisplayStatusTimeout    = "timeout"
)

const (
	TicketSlaFinalStatusNormal  = "normal"
	TicketSlaFinalStatusTimeout = "timeout"
	TicketSlaFinalStatusSkipped = "skipped"
)

// TicketSlaMatch 保存工单当前 SLA 轮次、规则快照和三类 SLA 事实字段。
type TicketSlaMatch struct {
	ID                 uint64          `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	TicketID           uint64          `json:"ticketId" gorm:"column:ticket_id;not null"`
	TicketNo           string          `json:"ticketNo" gorm:"column:ticket_no;type:varchar(20);not null"`
	CurrentTicketKey   *uint64         `json:"currentTicketKey" gorm:"column:current_ticket_key"`
	SlaRound           int             `json:"slaRound" gorm:"column:sla_round;not null;default:1"`
	RoundStatus        string          `json:"roundStatus" gorm:"column:round_status;type:varchar(32);not null;default:active"`
	RoundStartReason   string          `json:"roundStartReason" gorm:"column:round_start_reason;type:varchar(32);not null;default:initial_created"`
	RoundStartedAt     time.Time       `json:"roundStartedAt" gorm:"column:round_started_at;not null"`
	MatchStatus        string          `json:"matchStatus" gorm:"column:match_status;type:varchar(32);not null"`
	MatchReason        string          `json:"matchReason" gorm:"column:match_reason;type:varchar(64);not null;default:''"`
	MatchedAt          time.Time       `json:"matchedAt" gorm:"column:matched_at;not null"`
	SourceTaskID       *uint64         `json:"sourceTaskId" gorm:"column:source_task_id"`
	PreviousMatchID    *uint64         `json:"previousMatchId" gorm:"column:previous_match_id"`
	SupersededAt       *time.Time      `json:"supersededAt" gorm:"column:superseded_at"`
	FromPriorityLevel  *int8           `json:"fromPriorityLevel" gorm:"column:from_priority_level"`
	ToPriorityLevel    *int8           `json:"toPriorityLevel" gorm:"column:to_priority_level"`
	SlaRuleID          *uint64         `json:"slaRuleId" gorm:"column:sla_rule_id"`
	SlaRuleName        *string         `json:"slaRuleName" gorm:"column:sla_rule_name;type:varchar(64)"`
	SlaRulePriority    *int            `json:"slaRulePriority" gorm:"column:sla_rule_priority"`
	SlaRuleUrgency     *int8           `json:"slaRuleUrgency" gorm:"column:sla_rule_urgency"`
	SlaRuleVersion     *int            `json:"slaRuleVersion" gorm:"column:sla_rule_version"`
	RuleSnapshotJSON   json.RawMessage `json:"ruleSnapshotJson" gorm:"column:rule_snapshot_json;type:json"`
	TicketSnapshotJSON json.RawMessage `json:"ticketSnapshotJson" gorm:"column:ticket_snapshot_json;type:json"`

	OverallDurationSeconds       *int `json:"overallDurationSeconds" gorm:"column:overall_duration_seconds"`
	FirstResponseDurationSeconds *int `json:"firstResponseDurationSeconds" gorm:"column:first_response_duration_seconds"`
	HandlingDurationSeconds      *int `json:"handlingDurationSeconds" gorm:"column:handling_duration_seconds"`

	OverallStartAt        *time.Time `json:"overallStartAt" gorm:"column:overall_start_at"`
	OverallDueAt          *time.Time `json:"overallDueAt" gorm:"column:overall_due_at"`
	OverallFinishedAt     *time.Time `json:"overallFinishedAt" gorm:"column:overall_finished_at"`
	OverallPausedSeconds  int        `json:"overallPausedSeconds" gorm:"column:overall_paused_seconds;not null;default:0"`
	OverallPausedAt       *time.Time `json:"overallPausedAt" gorm:"column:overall_paused_at"`
	OverallFinalStatus    *string    `json:"overallFinalStatus" gorm:"column:overall_final_status;type:varchar(32)"`
	OverallOverdueSeconds *int       `json:"overallOverdueSeconds" gorm:"column:overall_overdue_seconds"`

	FirstResponseStartAt        *time.Time `json:"firstResponseStartAt" gorm:"column:first_response_start_at"`
	FirstResponseDueAt          *time.Time `json:"firstResponseDueAt" gorm:"column:first_response_due_at"`
	FirstResponseFinishedAt     *time.Time `json:"firstResponseFinishedAt" gorm:"column:first_response_finished_at"`
	FirstResponsePausedSeconds  int        `json:"firstResponsePausedSeconds" gorm:"column:first_response_paused_seconds;not null;default:0"`
	FirstResponsePausedAt       *time.Time `json:"firstResponsePausedAt" gorm:"column:first_response_paused_at"`
	FirstResponseFinalStatus    *string    `json:"firstResponseFinalStatus" gorm:"column:first_response_final_status;type:varchar(32)"`
	FirstResponseOverdueSeconds *int       `json:"firstResponseOverdueSeconds" gorm:"column:first_response_overdue_seconds"`

	HandlingStartAt        *time.Time `json:"handlingStartAt" gorm:"column:handling_start_at"`
	HandlingDueAt          *time.Time `json:"handlingDueAt" gorm:"column:handling_due_at"`
	HandlingFinishedAt     *time.Time `json:"handlingFinishedAt" gorm:"column:handling_finished_at"`
	HandlingPausedSeconds  int        `json:"handlingPausedSeconds" gorm:"column:handling_paused_seconds;not null;default:0"`
	HandlingPausedAt       *time.Time `json:"handlingPausedAt" gorm:"column:handling_paused_at"`
	HandlingFinalStatus    *string    `json:"handlingFinalStatus" gorm:"column:handling_final_status;type:varchar(32)"`
	HandlingOverdueSeconds *int       `json:"handlingOverdueSeconds" gorm:"column:handling_overdue_seconds"`

	CreatedBy uint64     `json:"createdBy" gorm:"column:created_by"`
	UpdatedBy uint64     `json:"updatedBy" gorm:"column:updated_by"`
	CreatedAt time.Time  `json:"createdAt" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time  `json:"updatedAt" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
	IsDeleted bool       `json:"-" gorm:"column:is_deleted;not null;default:0"`
	DeletedAt *time.Time `json:"-" gorm:"column:deleted_at"`
}

func (TicketSlaMatch) TableName() string {
	return "t_ticket_sla_match"
}
