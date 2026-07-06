package model

import (
	"encoding/json"
	"time"
)

const (
	TicketSlaReminderMetricFirstResponse = "first_response"
	TicketSlaReminderMetricHandling      = "handling"
)

const (
	TicketSlaReminderPlanStatusPending    = "pending"
	TicketSlaReminderPlanStatusProcessing = "processing"
	TicketSlaReminderPlanStatusPaused     = "paused"
	TicketSlaReminderPlanStatusSent       = "sent"
	TicketSlaReminderPlanStatusCanceled   = "canceled"
	TicketSlaReminderPlanStatusFailed     = "failed"
)

const (
	TicketSlaReminderCancelReasonTicketClosed     = "ticket_closed"
	TicketSlaReminderCancelReasonMetricFinished   = "metric_finished"
	TicketSlaReminderCancelReasonMatchUnmatched   = "match_unmatched"
	TicketSlaReminderCancelReasonMatchSuperseded  = "match_superseded"
	TicketSlaReminderCancelReasonNoReceivers      = "no_receivers"
	TicketSlaReminderCancelReasonMetricNotStarted = "metric_not_started"
	TicketSlaReminderCancelReasonReminderExpired  = "reminder_expired"
)

// TicketSlaReminderPlan stores one reminder schedule for a ticket SLA metric.
type TicketSlaReminderPlan struct {
	ID                   uint64          `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	TicketID             uint64          `json:"ticketId" gorm:"column:ticket_id;not null"`
	TicketNo             string          `json:"ticketNo" gorm:"column:ticket_no;type:varchar(20);not null"`
	SlaMatchID           uint64          `json:"slaMatchId" gorm:"column:sla_match_id;not null"`
	SlaRuleID            *uint64         `json:"slaRuleId" gorm:"column:sla_rule_id"`
	SlaRuleVersion       *int            `json:"slaRuleVersion" gorm:"column:sla_rule_version"`
	MetricType           string          `json:"metricType" gorm:"column:metric_type;type:varchar(32);not null"`
	ReminderIndex        int             `json:"reminderIndex" gorm:"column:reminder_index;not null"`
	RemindType           string          `json:"remindType" gorm:"column:remind_type;type:varchar(32);not null"`
	OffsetSeconds        int             `json:"offsetSeconds" gorm:"column:offset_seconds;not null;default:0"`
	BaseDueAt            time.Time       `json:"baseDueAt" gorm:"column:base_due_at;not null"`
	BaseScheduledAt      time.Time       `json:"baseScheduledAt" gorm:"column:base_scheduled_at;not null"`
	ScheduledAt          time.Time       `json:"scheduledAt" gorm:"column:scheduled_at;not null"`
	TargetTypesJSON      json.RawMessage `json:"targetTypesJson" gorm:"column:target_types_json;type:json;not null"`
	SpecifiedUserIDsJSON json.RawMessage `json:"specifiedUserIdsJson" gorm:"column:specified_user_ids_json;type:json;not null"`
	ChannelsJSON         json.RawMessage `json:"channelsJson" gorm:"column:channels_json;type:json;not null"`
	Status               string          `json:"status" gorm:"column:status;type:varchar(32);not null;default:pending"`
	PausedAt             *time.Time      `json:"pausedAt" gorm:"column:paused_at"`
	LockedAt             *time.Time      `json:"lockedAt" gorm:"column:locked_at"`
	LockedBy             *string         `json:"lockedBy" gorm:"column:locked_by;type:varchar(64)"`
	Attempts             int             `json:"attempts" gorm:"column:attempts;not null;default:0"`
	NextRunAt            time.Time       `json:"nextRunAt" gorm:"column:next_run_at;not null"`
	LastError            *string         `json:"lastError" gorm:"column:last_error;type:varchar(1024)"`
	SentAt               *time.Time      `json:"sentAt" gorm:"column:sent_at"`
	CanceledReason       *string         `json:"canceledReason" gorm:"column:canceled_reason;type:varchar(64)"`
	CreatedBy            *uint64         `json:"createdBy" gorm:"column:created_by"`
	UpdatedBy            *uint64         `json:"updatedBy" gorm:"column:updated_by"`
	CreatedAt            time.Time       `json:"createdAt" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt            time.Time       `json:"updatedAt" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
	IsDeleted            bool            `json:"-" gorm:"column:is_deleted;not null;default:0"`
	DeletedAt            *time.Time      `json:"-" gorm:"column:deleted_at"`
}

func (TicketSlaReminderPlan) TableName() string {
	return "t_ticket_sla_reminder_plan"
}
