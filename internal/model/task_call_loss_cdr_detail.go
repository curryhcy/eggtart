package model

import "time"

// TaskCallLossCdrDetail 呼损话单详情表
// 对应表：t_task_call_loss_cdr_detail
type TaskCallLossCdrDetail struct {
	ID uint64 `json:"id" gorm:"primaryKey;column:id;autoIncrement;comment:主键ID"`

	RequestID    string `json:"request_id" gorm:"column:request_id;type:varchar(64);not null;comment:请求ID"`
	MainUniqueID string `json:"main_unique_id" gorm:"column:main_unique_id;type:varchar(128);not null;comment:主通话ID"`
	CallID       string `json:"call_id" gorm:"column:call_id;type:varchar(128);comment:通话ID"`

	CustomerNumber        string `json:"customer_number" gorm:"column:customer_number;type:varchar(64);comment:客户号码"`
	CustomerNumberEncrypt string `json:"customer_number_encrypt" gorm:"column:customer_number_encrypt;type:varchar(256);comment:客户加密号码"`
	CustomerProvince      string `json:"customer_province" gorm:"column:customer_province;type:varchar(64);comment:客户省份"`
	CustomerCity          string `json:"customer_city" gorm:"column:customer_city;type:varchar(64);comment:客���城市"`

	CdrCno          string `json:"cdr_cno" gorm:"column:cdr_cno;type:varchar(32);comment:座席工号"`
	FirstCallNumber string `json:"first_call_number" gorm:"column:first_call_number;type:varchar(64);comment:首呼号码"`
	FirstCallCno    string `json:"first_call_cno" gorm:"column:first_call_cno;type:varchar(64);comment:首呼坐席号"`
	FirstCallCname  string `json:"first_call_cname" gorm:"column:first_call_cname;type:varchar(128);comment:首呼坐席姓名"`
	FirstCallQno    string `json:"first_call_qno" gorm:"column:first_call_qno;type:varchar(64);comment:首呼队列号"`
	FirstCallQname  string `json:"first_call_qname" gorm:"column:first_call_qname;type:varchar(128);comment:首呼队列名称"`

	IvrName     string `json:"ivr_name" gorm:"column:ivr_name;type:varchar(128);comment:IVR名称"`
	Hotline     string `json:"hotline" gorm:"column:hotline;type:varchar(64);comment:热线号码"`
	HotlineName string `json:"hotline_name" gorm:"column:hotline_name;type:varchar(128);comment:热线名称"`
	Xnumber     string `json:"xnumber" gorm:"column:xnumber;type:varchar(64);comment:扩展号码"`

	Status       string `json:"status" gorm:"column:status;type:varchar(64);comment:状态文本"`
	StatusResult string `json:"status_result" gorm:"column:status_result;type:varchar(64);comment:状态结果"`
	StatusRobot  string `json:"status_robot" gorm:"column:status_robot;type:varchar(64);comment:机器人状态"`

	HandleStatus  int    `json:"handle_status" gorm:"column:handle_status;comment:处理状态默认0待处理 1已处理"`
	CallMissCount int    `json:"call_miss_count" gorm:"column:call_miss_count;comment:count"`
	FollowMethod  string `json:"follow_method" gorm:"column:follow_method;type:varchar(64);comment:跟进方式"`

	WebrtcCallID      string `json:"webrtc_call_id" gorm:"column:webrtc_call_id;type:varchar(128);comment:webrtc通话ID"`
	RecordFile        string `json:"record_file" gorm:"column:record_file;type:varchar(512);comment:录音文件"`
	OnHookSource      string `json:"on_hook_source" gorm:"column:on_hook_source;type:varchar(64);comment:挂断来源"`
	InvestigationKeys int    `json:"investigation_keys" gorm:"column:investigation_keys;comment:调查键数量"`
	AgentAnswerInTime string `json:"agent_answer_in_time" gorm:"column:agent_answer_in_time;type:varchar(16);comment:坐席及时接听"`
	Evaluation        string `json:"evaluation" gorm:"column:evaluation;type:varchar(16);comment:是否评价"`

	UserField     *string `json:"user_field" gorm:"column:user_field;type:json;comment:用户扩展字段JSON"`
	TagNames      *string `json:"tag_names" gorm:"column:tag_names;type:json;comment:标签数组JSON"`
	Investigation *string `json:"investigation" gorm:"column:investigation;type:json;comment:调查对象JSON"`
	IvrFlows      *string `json:"ivr_flows" gorm:"column:ivr_flows;type:json;comment:IVR流程数组JSON"`

	StartTime     int        `json:"start_time" gorm:"column:start_time;comment:开始时间戳(秒)"`
	CallStartTime *time.Time `json:"call_start_time" gorm:"type:datetime;index:idx_call_time;comment:呼叫开始时间"`
	HandleSeconds int        `json:"handle_seconds" gorm:"comment:处理时长"`

	EndTime             int64 `json:"end_time" gorm:"column:end_time;comment:结束时间戳(秒)"`
	BridgeTime          int64 `json:"bridge_time" gorm:"column:bridge_time;comment:接通时间戳(秒)"`
	BridgeDuration      int   `json:"bridge_duration" gorm:"column:bridge_duration;comment:接通时长(秒)"`
	TotalDuration       int   `json:"total_duration" gorm:"column:total_duration;comment:总时长(秒)"`
	FirstJoinQueueTime  int64 `json:"first_join_queue_time" gorm:"column:first_join_queue_time;comment:首次入队时间戳(秒)"`
	FirstLeaveQueueTime int64 `json:"first_leave_queue_time" gorm:"column:first_leave_queue_time;comment:首次离队时间戳(秒)"`
	FirstQueueDuration  int   `json:"first_queue_duration" gorm:"column:first_queue_duration;comment:首次排队时长(秒)"`
	SayVoiceDuration    int   `json:"say_voice_duration" gorm:"column:say_voice_duration;comment:语音播报时长(秒)"`

	MarkData string `json:"mark_data" gorm:"column:mark_data;type:text;comment:标记数据"`
	RtcUID   string `json:"rtc_uid" gorm:"column:rtc_uid;type:varchar(128);comment:RTC UID"`
	BindType int    `json:"bind_type" gorm:"column:bind_type;comment:绑定类型"`

	DepartCode string `json:"depart_code" gorm:"type:varchar(16);comment:部门code"`
	SeatId     string `json:"seat_id" gorm:"type:varchar(16);comment:坐席id"`
	SeatName   string `json:"seat_name" gorm:"type:varchar(16);comment:坐席name"`

	RawJSON   *string   `json:"raw_json" gorm:"column:raw_json;type:json;comment:整条明细原始JSON"`
	Remark    string    `json:"remark" gorm:"type:text;comment:备注"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
}

func (TaskCallLossCdrDetail) TableName() string {
	return "t_task_call_loss_cdr_detail"
}
