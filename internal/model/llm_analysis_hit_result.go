package model

import "time"

// LLMAnalysisHitResult LLM 分析命中结果落库
type LLMAnalysisHitResult struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	Cno                    string  `json:"cno" gorm:"column:cno;type:varchar(64);index:idx_cno;comment:座席号"`
	SentenceBeginTimestamp int64   `json:"sentence_begin_timestamp" gorm:"column:sentence_begin_timestamp;type:bigint;index:idx_main_begin_ts,priority:2;comment:句子开始时间戳(毫秒)"`
	MonitorSide            int     `json:"monitor_side" gorm:"column:monitor_side;type:tinyint;comment:监控方"`
	MainUniqueID           string  `json:"main_unique_id" gorm:"column:main_unique_id;type:varchar(128);index:idx_main_unique_id;index:idx_main_begin_ts,priority:1;comment:主通话ID"`
	Text                   string  `json:"text" gorm:"column:text;type:text;comment:转写文本"`
	Hit                    bool    `json:"hit" gorm:"column:hit;type:tinyint(1);not null;default:0;index:idx_hit;comment:是否命中"`
	RecognizedCorrect      bool    `json:"recognized_correct" gorm:"column:recognized_correct;type:tinyint(1);not null;default:0;index:idx_recognized_correct;comment:是否识别正确"`
	Category               string  `json:"category" gorm:"column:category;type:varchar(64);index:idx_category;comment:命中分类"`
	SubType                string  `json:"sub_type" gorm:"column:sub_type;type:varchar(128);comment:具体子类型"`
	Reason                 string  `json:"reason" gorm:"column:reason;type:text;comment:命中原因"`
	Extra                  *string `json:"extra" gorm:"column:extra;type:json;comment:扩展字段JSON"`
	RawBody                string  `json:"raw_body" gorm:"column:raw_body;type:longtext;comment:原始请求体"`

	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
}

func (LLMAnalysisHitResult) TableName() string {
	return "t_llm_analysis_hit_result"
}
