package model

import "time"

// TiRealtimeTranscribeCallBackRaw 实时转写回调原始字段落库
type TiRealtimeTranscribeCallBackRaw struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	//nolint:lll
	MainUniqueID string `json:"main_unique_id" gorm:"column:main_unique_id;type:varchar(128);not null;index:idx_main_unique_id;index:idx_main_begin_ts,priority:1;index:idx_enterprise_main,priority:2;uniqueIndex:uk_main_sentence,priority:1;comment:主通话ID"`
	UniqueID               string `json:"unique_id" gorm:"column:unique_id;type:varchar(128);index:idx_unique_id;comment:从通话ID"`
	SentenceID             string `json:"sentence_id" gorm:"column:sentence_id;type:varchar(64);not null;uniqueIndex:uk_main_sentence,priority:2;comment:句子唯一ID"`
	SentenceIndex          *int   `json:"sentence_index" gorm:"column:sentence_index;type:int;comment:句子序号"`
	SentenceBeginTimestamp *int64 `json:"sentence_begin_timestamp" gorm:"column:sentence_begin_timestamp;type:bigint;index:idx_main_begin_ts,priority:2;comment:句子开始时间戳(毫秒)"`
	MonitorSide            *int   `json:"monitor_side" gorm:"column:monitor_side;type:tinyint;comment:监控方"`
	Finish                 *int   `json:"finish" gorm:"column:finish;type:tinyint;index:idx_finish;comment:是否结束标记"`
	EnterpriseID           *int64 `json:"enterprise_id" gorm:"column:enterprise_id;type:bigint;index:idx_enterprise_main,priority:1;comment:企业ID"`
	Cno                    string `json:"cno" gorm:"column:cno;type:varchar(64);index:idx_cno;comment:座席号"`
	Text                   string `json:"text" gorm:"column:text;type:text;comment:转写文本"`
	BeginTime              *int   `json:"begin_time" gorm:"column:begin_time;type:int;comment:句子开始偏移(ms)"`
	EndTime                *int   `json:"end_time" gorm:"column:end_time;type:int;comment:句子结束偏移(ms)"`
	SentenceType           string `json:"sentence_type" gorm:"column:sentence_type;type:varchar(32);comment:句子类型"`
	RawBody                string `json:"raw_body" gorm:"column:raw_body;type:longtext;comment:原始请求体"`

	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
}

func (TiRealtimeTranscribeCallBackRaw) TableName() string {
	return "t_ti_realtime_transcribe_callback_raw"
}
