package model

import (
	"encoding/json"
	"time"
)

const (
	TicketSlaTaskTypeInitialMatch           = "initial_match"
	TicketSlaTaskTypePriorityUpgradeRematch = "priority_upgrade_rematch"
	TicketSlaTaskTypeReactivateRematch      = "reactivate_rematch"
)

const (
	TicketSlaTaskStatusPending            = "pending"
	TicketSlaTaskStatusProcessing         = "processing"
	TicketSlaTaskStatusMatched            = "matched"
	TicketSlaTaskStatusUnmatched          = "unmatched"
	TicketSlaTaskStatusNoRuleKeepOriginal = "no_rule_keep_original"
	TicketSlaTaskStatusFailed             = "failed"
	TicketSlaTaskStatusCanceled           = "canceled"
)

// TicketSlaMatchTask 工单 SLA 异步匹配任务。
type TicketSlaMatchTask struct {
	ID                         uint64          `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	TicketID                   uint64          `json:"ticketId" gorm:"column:ticket_id;not null"`
	TicketNo                   string          `json:"ticketNo" gorm:"column:ticket_no;type:varchar(20);not null"`
	TaskType                   string          `json:"taskType" gorm:"column:task_type;type:varchar(32);not null"`
	Status                     string          `json:"status" gorm:"column:status;type:varchar(32);not null;default:pending"`
	TaskSource                 string          `json:"taskSource" gorm:"column:task_source;type:varchar(32);not null;default:normal"`
	IdempotencyKey             string          `json:"idempotencyKey" gorm:"column:idempotency_key;type:varchar(191);not null"`
	SlaRound                   int             `json:"slaRound" gorm:"column:sla_round;not null;default:1"`
	MatchPriority              int8            `json:"matchPriority" gorm:"column:match_priority;not null"`
	TicketSnapshotJSON         json.RawMessage `json:"ticketSnapshotJson" gorm:"column:ticket_snapshot_json;type:json;not null"`
	CandidateRulesSnapshotJSON json.RawMessage `json:"candidateRulesSnapshotJson" gorm:"column:candidate_rules_snapshot_json;type:json;not null"`
	FromPriorityLevel          *int8           `json:"fromPriorityLevel" gorm:"column:from_priority_level"`
	ToPriorityLevel            *int8           `json:"toPriorityLevel" gorm:"column:to_priority_level"`
	CurrentMatchID             *uint64         `json:"currentMatchId" gorm:"column:current_match_id"`
	LockedAt                   *time.Time      `json:"lockedAt" gorm:"column:locked_at"`
	LockedBy                   *string         `json:"lockedBy" gorm:"column:locked_by;type:varchar(64)"`
	Attempts                   int             `json:"attempts" gorm:"column:attempts;not null;default:0"`
	NextRunAt                  time.Time       `json:"nextRunAt" gorm:"column:next_run_at;not null;default:CURRENT_TIMESTAMP"`
	LastError                  *string         `json:"lastError" gorm:"column:last_error;type:text"`
	ResultMatchID              *uint64         `json:"resultMatchId" gorm:"column:result_match_id"`
	CreatedAt                  time.Time       `json:"createdAt" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt                  time.Time       `json:"updatedAt" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
}

func (TicketSlaMatchTask) TableName() string {
	return "t_ticket_sla_match_task"
}
