package model

import "time"

// TaskCallAIDetail AI 机器人通话详情落库模型。
type TaskCallAIDetail struct {
	ID                 uint64    `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	MainID             string    `json:"main_id" gorm:"column:main_id;type:varchar(128);not null;default:'';index:idx_main_id"`
	RequestID          string    `json:"request_id" gorm:"column:request_id;type:varchar(64);not null;default:'';index:idx_request_id"`
	CdrStartTime       int64     `json:"cdr_start_time" gorm:"column:cdr_start_time;type:bigint;not null;default:0;index:idx_cdr_start_time"`
	BridgeTime         int64     `json:"bridge_time" gorm:"column:bridge_time;type:bigint;not null;default:0"`
	EndTime            int64     `json:"end_time" gorm:"column:end_time;type:bigint;not null;default:0"`
	BridgeDuration     int       `json:"bridge_duration" gorm:"column:bridge_duration;type:int;not null;default:0"`
	BotName            string    `json:"bot_name" gorm:"column:bot_name;type:varchar(128);not null;default:''"`
	CustomerNumber     string    `json:"customer_number" gorm:"column:customer_number;type:varchar(64);not null;default:'';index:idx_customer_number"`
	CustomerNumberEnc  string    `json:"customer_number_enc" gorm:"column:customer_number_enc;type:varchar(256);not null;default:''"`
	Status             int       `json:"status" gorm:"column:status;type:int;not null;default:0"`
	StatusResult       int       `json:"status_result" gorm:"column:status_result;type:int;not null;default:0"`
	RoundCount         int       `json:"round_count" gorm:"column:round_count;type:int;not null;default:0"`
	InterruptCount     int       `json:"interrupt_count" gorm:"column:interrupt_count;type:int;not null;default:0"`
	Transfer           int       `json:"transfer" gorm:"column:transfer;type:int;not null;default:0"`
	CallIntention      string    `json:"call_intention" gorm:"column:call_intention;type:varchar(255);not null;default:''"`
	FrequentIntention  string    `json:"frequent_intention" gorm:"column:frequent_intention;type:varchar(255);not null;default:''"`
	IntentionTag       string    `json:"intention_tag" gorm:"column:intention_tag;type:varchar(255);not null;default:''"`
	Solve              int       `json:"solve" gorm:"column:solve;type:int;not null;default:0"`
	FirstIBStatus      int       `json:"first_ib_status" gorm:"column:first_ib_status;type:int;not null;default:0"`
	FirstIBSolveStatus int       `json:"first_ib_solve_status" gorm:"column:first_ib_solve_status;type:int;not null;default:0"`
	TransferReason     string    `json:"transfer_reason" gorm:"column:transfer_reason;type:varchar(512);not null;default:''"`
	Info               string    `json:"info" gorm:"column:info;type:text"`
	VagentRecordFile   string    `json:"vagent_record_file" gorm:"column:vagent_record_file;type:varchar(512);not null;default:''"`
	TaskID             int       `json:"task_id" gorm:"column:task_id;type:int;not null;default:0"`
	UserField          *string   `json:"user_field" gorm:"column:user_field;type:json"`
	TransferBridge     int       `json:"transfer_bridge" gorm:"column:transfer_bridge;type:int;not null;default:0"`
	GreetingEnd        int       `json:"greeting_end" gorm:"column:greeting_end;type:int;not null;default:0"`
	EndFlow            string    `json:"end_flow" gorm:"column:end_flow;type:varchar(255);not null;default:''"`
	Rasr               *string   `json:"rasr" gorm:"column:rasr;type:json"`
	OnHookSource       string    `json:"on_hook_source" gorm:"column:on_hook_source;type:varchar(128);not null;default:''"`
	ABTaskGroupName    string    `json:"ab_task_group_name" gorm:"column:ab_task_group_name;type:varchar(128);not null;default:''"`
	BusinessTagNames   *string   `json:"business_tag_names" gorm:"column:business_tag_names;type:json"`
	ReviewStatus       int       `json:"review_status" gorm:"column:review_status;type:int;not null;default:0"`
	CreatedAt          time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (TaskCallAIDetail) TableName() string {
	return "t_task_call_ai_detail"
}
