package model

import (
	"time"
)

type TaskCall struct {
	ID           uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`
	MainID       string `json:"main_id" gorm:"type:varchar(128);not null;index:idx_main_id;comment:主id"`
	CallID       string `json:"call_id" gorm:"type:varchar(128);not null;index:idx_call_id;comment:呼叫唯一id"`
	MainUniqueID string `json:"main_unique_id" gorm:"type:varchar(128);not null;index:idx_call_id;comment:子id"`

	DepartCode  string `json:"depart_code" gorm:"type:varchar(16);comment:部门code"`
	CompanyCode string `json:"company_code" gorm:"type:varchar(16);index:idx_company_code;comment:职场code"`
	TeamCode    string `json:"team_code" gorm:"type:varchar(16);comment:团队code"`
	GroupCode   string `json:"group_code" gorm:"type:varchar(16);comment:小组code"`
	SeatId      string `json:"seat_id" gorm:"type:varchar(16);comment:坐席id"`
	SeatCode    string `json:"seat_code" gorm:"type:varchar(16);index:idx_seat_code;comment:坐席code"`
	SeatName    string `json:"seat_name" gorm:"type:varchar(16);comment:坐席name"`
	SeatLevel   string `json:"seat_level" gorm:"type:varchar(16);comment:坐席等级"`

	ProviderCode string `json:"provider_code" gorm:"type:varchar(16);comment:呼叫系统供应商:TI天润"`

	CustomerName     string `json:"customer_name" gorm:"type:varchar(64);comment:客户姓名"`
	CustomerPhone    string `json:"customer_phone" gorm:"type:varchar(32);index:idx_customer_phone;comment:客户手机号"`
	CustomerProvince string `json:"customer_province" gorm:"type:varchar(32);comment:客户省份"`
	CustomerCity     string `json:"customer_city" gorm:"type:varchar(32);comment:客户城市"`

	CallType    int `json:"call_type" gorm:"not null;comment:呼叫类型：1-呼入，2-呼出，3-内部通话"`
	CallStatus  int `json:"call_status" gorm:"not null;index:idx_call_status;comment:通话状态：1-未接通，2-已接通，3-已挂断"`
	StatusRobot int `json:"status_robot" gorm:"type:tinyint;not null;default:0;comment:机器人接听状态"`

	CallerPhone string `json:"caller_phone" gorm:"type:varchar(32);comment:主叫号码"`
	CalleePhone string `json:"callee_phone" gorm:"type:varchar(32);comment:被叫号码"`

	CallStartTime *time.Time `json:"call_start_time" gorm:"type:datetime;index:idx_call_time;comment:呼叫开始时间"`
	RingingTime   *time.Time `json:"ringing_time" gorm:"type:datetime;comment:客户振铃时间"`
	BridgeTime    *time.Time `json:"bridge_time" gorm:"type:datetime;comment:桥接时间"`
	ConnectTime   *time.Time `json:"connect_time" gorm:"type:datetime;comment:接通时间"`
	CallEndTime   *time.Time `json:"call_end_time" gorm:"type:datetime;comment:通话结束时间"`

	DurationSeconds int `json:"duration_seconds" gorm:"comment:通话总时长（秒）"`
	ConnectDuration int `json:"connect_duration" gorm:"comment:接通后通话时长（秒）"`

	WaitQueueDuration int `json:"wait_queue_duration" gorm:"comment:排队队列时长（秒）"`
	HangupBy          int `json:"hangup_by" gorm:"comment:挂断方：1-主叫方，2-被叫方，3-网络异常，4-系统挂断"`

	// 录音相关字段
	RecordingURL  string `json:"recording_url" gorm:"type:varchar(512);comment:通话录音地址"`
	RecordingID   string `json:"recording_id" gorm:"type:varchar(128);comment:录音文件标识"`
	RecordingName string `json:"recording_name" gorm:"type:varchar(255);comment:录音文件名"`
	HasOssStorage int8   `json:"has_oss_storage" gorm:"type:tinyint;default:0;comment:是否已上传OSS：0-否，1-是"`

	// 外显号码相关
	CallerDisplayNumber string `json:"caller_display_number" gorm:"type:varchar(32);comment:主叫外显号码"`
	CalleeDisplayNumber string `json:"callee_display_number" gorm:"type:varchar(32);comment:被叫外显号码"`
	DisplayNumberType   int    `json:"display_number_type" gorm:"comment:外显类型：1-手机号，2-固话，3-400，4-95，5-其他"`

	// 线路相关
	TrunkGroup  string `json:"trunk_group" gorm:"type:varchar(32);comment:中继组code"`
	TrunkNumber string `json:"trunk_number" gorm:"type:varchar(32);comment:中继号码"`
	QueueNumber string `json:"queue_number" gorm:"type:varchar(32);comment:队列号"`

	// 业务相关
	CallMode          int    `json:"call_mode" gorm:"comment:呼叫模式：1-预览外呼，2-预测外呼，3-自动外呼"`
	IvrList           string `json:"ivr_list" gorm:"type:varchar(128);comment:ivr轨迹"`
	LineServiceType   int    `json:"line_service_type" gorm:"comment:进线分类。1：产品咨询，2：理赔服务，3：查询保单，4：投诉建议，5：活动咨询，0：人工服务"`
	FirstCallCno      string `json:"firstCallCno"`                                                                     // 首呼座席
	FirstCallQno      string `json:"firstCallQno"`                                                                     // 首呼队列
	CdrCno            string `json:"cdr_cno"`                                                                          // 座席工号
	StateAction       string `json:"stateAction,omitempty"`                                                            // 状态动作（与action可能不同，如busyTransfer）
	State             string `json:"state,omitempty"`                                                                  // 状态描述（如：通话、空闲等）
	TransferCno       string `json:"transferCno,omitempty"`                                                            // 转接座席工号
	TransferTargetCno string `json:"transfer_target_cno,omitempty" gorm:"type:varchar(32);default:'';comment:被转接座席工号"` // 被转接目标座席工号（接收方）
	Remark            string `json:"remark" gorm:"type:text;comment:备注"`

	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}

// TableName 指定表名
func (TaskCall) TableName() string {
	return "t_task_call"
}
