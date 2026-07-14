package model

import "time"

// ClinkCdrIbAgentDetail Clink 呼入记录明细落库模型。
type ClinkCdrIbAgentDetail struct {
	ID                    uint64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	UniqueID              string     `json:"unique_id" gorm:"column:unique_id;type:varchar(128);not null;default:'';uniqueIndex:uk_unique_id"`
	MainUniqueID          string     `json:"main_unique_id" gorm:"column:main_unique_id;type:varchar(128);not null;default:'';index:idx_main_unique_id"`
	Qno                   string     `json:"qno" gorm:"column:qno;type:varchar(32);not null;default:''"`
	Qname                 string     `json:"qname" gorm:"column:qname;type:varchar(128);not null;default:''"`
	Cno                   string     `json:"cno" gorm:"column:cno;type:varchar(32);not null;default:'';index:idx_cno"`
	ClientName            string     `json:"client_name" gorm:"column:client_name;type:varchar(64);not null;default:''"`
	ClientNumber          string     `json:"client_number" gorm:"column:client_number;type:varchar(32);not null;default:''"`
	ClientNumberAreaCode  string     `json:"client_number_area_code" gorm:"column:client_number_area_code;type:varchar(16);not null;default:''"`
	ClientNumberRegion    string     `json:"client_number_region" gorm:"column:client_number_region;type:varchar(64);not null;default:''"`
	BridgeStatus          string     `json:"bridge_status" gorm:"column:bridge_status;type:varchar(32);not null;default:''"`
	BridgeStatusDetail    string     `json:"bridge_status_detail" gorm:"column:bridge_status_detail;type:varchar(64);not null;default:''"`
	SipCauseDesc          string     `json:"sip_cause_desc" gorm:"column:sip_cause_desc;type:varchar(128);not null;default:''"`
	OnHookSource          string     `json:"on_hook_source" gorm:"column:on_hook_source;type:varchar(64);not null;default:''"`
	AgentAnswerInTime     int        `json:"agent_answer_in_time" gorm:"column:agent_answer_in_time;type:int;not null;default:0"`
	DetailCallType        string     `json:"detail_call_type" gorm:"column:detail_call_type;type:varchar(64);not null;default:''"`
	CallID                string     `json:"call_id" gorm:"column:call_id;type:varchar(64);not null;default:''"`
	WebrtcCallID          string     `json:"webrtc_call_id" gorm:"column:webrtc_call_id;type:varchar(64);not null;default:''"`
	RecordFile            string     `json:"record_file" gorm:"column:record_file;type:varchar(512);not null;default:''"`
	StartTime             *time.Time `json:"start_time" gorm:"column:start_time;type:datetime;index:idx_start_time"`
	RingTime              *time.Time `json:"ring_time" gorm:"column:ring_time;type:datetime"`
	IbRingingDuration     int        `json:"ib_ringing_duration" gorm:"column:ib_ringing_duration;type:int;not null;default:0"`
	AnswerTime            *time.Time `json:"answer_time" gorm:"column:answer_time;type:datetime"`
	OffhookTime           *time.Time `json:"offhook_time" gorm:"column:offhook_time;type:datetime"`
	SayVoiceDuration      int        `json:"say_voice_duration" gorm:"column:say_voice_duration;type:int;not null;default:0"`
	IvrName               string     `json:"ivr_name" gorm:"column:ivr_name;type:varchar(128);not null;default:''"`
	EndTime               *time.Time `json:"end_time" gorm:"column:end_time;type:datetime"`
	BridgeDuration        int        `json:"bridge_duration" gorm:"column:bridge_duration;type:int;not null;default:0"`
	CustomerNumber        string     `json:"customer_number" gorm:"column:customer_number;type:varchar(32);not null;default:'';index:idx_customer_number"`
	CustomerNumberEncrypt string     `json:"customer_number_encrypt" gorm:"column:customer_number_encrypt;type:varchar(255);not null;default:''"`
	CustomerProvince      string     `json:"customer_province" gorm:"column:customer_province;type:varchar(64);not null;default:''"`
	CustomerCity          string     `json:"customer_city" gorm:"column:customer_city;type:varchar(64);not null;default:''"`
	DisplayNumber         string     `json:"display_number" gorm:"column:display_number;type:varchar(32);not null;default:''"`
	DisplayNumberAreaCode string     `json:"display_number_area_code" gorm:"column:display_number_area_code;type:varchar(16);not null;default:''"`
	DisplayNumberRegion   string     `json:"display_number_region" gorm:"column:display_number_region;type:varchar(64);not null;default:''"`
	Hotline               string     `json:"hotline" gorm:"column:hotline;type:varchar(32);not null;default:''"`
	HotlineName           string     `json:"hotline_name" gorm:"column:hotline_name;type:varchar(128);not null;default:''"`
	Remember              string     `json:"remember" gorm:"column:remember;type:text"`
	BindType              int        `json:"bind_type" gorm:"column:bind_type;type:int;not null;default:0"`
	CreatedAt             time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt             time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (ClinkCdrIbAgentDetail) TableName() string {
	return "t_clink_cdr_ib_agent_detail"
}
