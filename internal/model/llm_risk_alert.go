package model

import "time"

const (
	LLMRiskTriggerSameTag      = "SAME_TAG"
	LLMRiskTriggerDistinctTags = "DISTINCT_TAGS"
)

// LLMRiskAlert 一通电话触发的外溢风险预警快照。
type LLMRiskAlert struct {
	ID             uint64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	MainUniqueID   string     `json:"mainUniqueId" gorm:"column:main_unique_id;type:varchar(128);not null;uniqueIndex:uk_main_unique_id;comment:主通话ID"`
	IncomingTime   *time.Time `json:"incomingTime" gorm:"column:incoming_time;type:datetime;index:idx_incoming_time;comment:进线时间"`
	SeatID         uint64     `json:"seatId" gorm:"column:seat_id;not null;default:0;index:idx_seat_id;comment:坐席用户ID"`
	SeatName       string     `json:"seatName" gorm:"column:seat_name;type:varchar(64);not null;default:'';comment:坐席名称"`
	DepartmentID   uint       `json:"departmentId" gorm:"column:department_id;not null;default:0;index:idx_department_time,priority:1;comment:部门ID"`
	DepartmentName string     `json:"departmentName" gorm:"column:department_name;type:varchar(100);not null;default:'';comment:部门名称"`
	RiskHits       string     `json:"-" gorm:"column:risk_hits;type:json;not null;comment:风险标签及次数JSON"`
	TriggerRule    string     `json:"triggerRule" gorm:"column:trigger_rule;type:varchar(32);not null;comment:触发规则"`
	CustomerPhone  string     `json:"customerPhone" gorm:"column:customer_phone;type:varchar(32);not null;default:'';index:idx_customer_phone;comment:客户手机号"`
	AlertContent   string     `json:"alertContent" gorm:"column:alert_content;type:varchar(255);not null;comment:预警内容"`
	CreatedAt      time.Time  `json:"createdAt" gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_department_time,priority:2"`
}

func (LLMRiskAlert) TableName() string { return "t_llm_risk_alert" }
