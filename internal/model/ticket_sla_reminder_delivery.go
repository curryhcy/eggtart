package model

import "time"

const (
	TicketSlaReminderDeliveryStatusPending  = "pending"
	TicketSlaReminderDeliveryStatusSending  = "sending"
	TicketSlaReminderDeliveryStatusSent     = "sent"
	TicketSlaReminderDeliveryStatusFailed   = "failed"
	TicketSlaReminderDeliveryStatusCanceled = "canceled"
)

const (
	TicketSlaReminderDeliveryCancelReasonReceiverChanged = "receiver_changed"
)

// TicketSlaReminderDelivery stores one receiver delivery for a reminder plan.
type TicketSlaReminderDelivery struct {
	ID             uint64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	TicketID       uint64     `json:"ticketId" gorm:"column:ticket_id;not null"`
	TicketNo       string     `json:"ticketNo" gorm:"column:ticket_no;type:varchar(20);not null"`
	SlaMatchID     uint64     `json:"slaMatchId" gorm:"column:sla_match_id;not null"`
	ReminderPlanID uint64     `json:"reminderPlanId" gorm:"column:reminder_plan_id;not null"`
	MetricType     string     `json:"metricType" gorm:"column:metric_type;type:varchar(32);not null"`
	ReminderIndex  int        `json:"reminderIndex" gorm:"column:reminder_index;not null"`
	Channel        string     `json:"channel" gorm:"column:channel;type:varchar(32);not null"`
	TargetType     string     `json:"targetType" gorm:"column:target_type;type:varchar(64);not null;default:''"`
	ReceiverID     uint64     `json:"receiverId" gorm:"column:receiver_id;not null"`
	ReceiverName   string     `json:"receiverName" gorm:"column:receiver_name;type:varchar(64);not null;default:''"`
	IdempotencyKey string     `json:"idempotencyKey" gorm:"column:idempotency_key;type:varchar(191);not null"`
	Status         string     `json:"status" gorm:"column:status;type:varchar(32);not null;default:pending"`
	RetryCount     int        `json:"retryCount" gorm:"column:retry_count;not null;default:0"`
	NextRetryAt    *time.Time `json:"nextRetryAt" gorm:"column:next_retry_at"`
	LockedAt       *time.Time `json:"lockedAt" gorm:"column:locked_at"`
	LockedBy       *string    `json:"lockedBy" gorm:"column:locked_by;type:varchar(64)"`
	LastError      *string    `json:"lastError" gorm:"column:last_error;type:varchar(1024)"`
	CanceledReason *string    `json:"canceledReason" gorm:"column:canceled_reason;type:varchar(64)"`
	SentAt         *time.Time `json:"sentAt" gorm:"column:sent_at"`
	CreatedAt      time.Time  `json:"createdAt" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time  `json:"updatedAt" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
	IsDeleted      bool       `json:"-" gorm:"column:is_deleted;not null;default:0"`
	DeletedAt      *time.Time `json:"-" gorm:"column:deleted_at"`
}

func (TicketSlaReminderDelivery) TableName() string {
	return "t_ticket_sla_reminder_delivery"
}
