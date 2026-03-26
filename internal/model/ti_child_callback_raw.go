package model

import "time"

// TiChildCallBackRaw 子话单回调原始字段落库
type TiChildCallBackRaw struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	MainUniqueID   string `json:"main_unique_id" gorm:"column:main_unique_id;type:varchar(128);not null;index:idx_main_unique_id;comment:主通话ID"`
	UniqueID       string `json:"unique_id" gorm:"column:unique_id;type:varchar(128);comment:从通话ID"`
	EnterpriseID   string `json:"enterprise_id" gorm:"column:enterprise_id;type:varchar(64);comment:企业ID"`
	CallType       string `json:"call_type" gorm:"column:call_type;type:varchar(32);comment:呼叫类型"`
	DetailCallType string `json:"detail_call_type" gorm:"column:detail_call_type;type:varchar(32);comment:从呼叫类型"`
	StartTime      string `json:"start_time" gorm:"column:start_time;type:varchar(32);comment:开始时间"`
	AnswerTime     string `json:"answer_time" gorm:"column:answer_time;type:varchar(32);comment:应答时间"`
	EndTime        string `json:"end_time" gorm:"column:end_time;type:varchar(32);comment:结束时间"`
	CustomerNumber string `json:"customer_number" gorm:"column:customer_number;type:varchar(64);comment:客户号码"`
	Cno            string `json:"cno" gorm:"column:cno;type:varchar(64);comment:座席号"`
	RecordFile     string `json:"record_file" gorm:"column:record_file;type:varchar(512);comment:录音文件"`
	ObSipCause     string `json:"ob_sip_cause" gorm:"column:ob_sip_cause;type:varchar(64);comment:呼叫结果"`
	ObSipCauseRaw  string `json:"ob_sip_cause_raw" gorm:"column:ob_sip_cause_raw;type:varchar(64);comment:被叫状态"`

	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
}

func (TiChildCallBackRaw) TableName() string {
	return "t_ti_child_callback_raw"
}
