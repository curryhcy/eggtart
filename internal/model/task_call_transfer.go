package model

import "time"

// TaskCallTransfer 一次通话转接事件（一条记录表示从A转给B）
type TaskCallTransfer struct {
	ID              uint64     `json:"id" gorm:"primaryKey;autoIncrement;comment:主键ID"`
	MainID          string     `json:"main_id" gorm:"type:varchar(128);not null;index:idx_main_time,priority:1;index:idx_main_round,priority:1;comment:通话主ID"`
	TransferRound   int        `json:"transfer_round" gorm:"type:int unsigned;not null;default:1;index:idx_main_round,priority:2;comment:同一main_id下的第几次转接"`
	FromCno         string     `json:"from_cno" gorm:"type:varchar(32);not null;index:idx_from_cno_time,priority:1;comment:转出坐席工号"`
	FromSeatID      string     `json:"from_seat_id" gorm:"column:from_seat_id;type:varchar(16);default:null;comment:转出坐席seat_id(users.id)"`
	FromSeatName    string     `json:"from_seat_name" gorm:"column:from_seat_name;type:varchar(64);not null;default:'';comment:转出坐席名称(users.nickname)"`
	ToCno           string     `json:"to_cno" gorm:"type:varchar(32);not null;index:idx_to_cno_time,priority:1;comment:转入坐席工号"`
	ToSeatID        string     `json:"to_seat_id" gorm:"column:to_seat_id;type:varchar(16);default:null;comment:转入坐席seat_id(users.id)"`
	ToSeatName      string     `json:"to_seat_name" gorm:"column:to_seat_name;type:varchar(64);not null;default:'';comment:转入坐席名称(users.nickname)"`
	ClientName      string     `json:"clientName" gorm:"column:client_name;type:varchar(64);not null;default:'';comment:坐席名称(clientName)"`
	EventTime       time.Time  `json:"event_time" gorm:"type:datetime;not null;index:idx_main_time,priority:2;index:idx_from_cno_time,priority:2;index:idx_to_cno_time,priority:2;comment:转接发生时间"`
	StartTimeMillis *time.Time `json:"startTimeMillis" gorm:"column:start_time_millis;type:datetime;default:null;comment:startTimeMillis转换时间"`
	StartTime       *time.Time `json:"startTime" gorm:"column:start_time;type:datetime;default:null;comment:startTime转换时间"`
	LoginDuration   int        `json:"loginDuration" gorm:"column:login_duration;type:int unsigned;not null;default:0;comment:时长(秒)"`
	CustomerNumber  string     `json:"customerNumber" gorm:"column:customer_number;type:varchar(32);not null;default:'';index:idx_customer_number;comment:客户号码(customerNumber)"`
	FromCallID      string     `json:"from_call_id" gorm:"type:varchar(128);default:null;comment:转出侧call_id"`
	ToCallID        string     `json:"to_call_id" gorm:"type:varchar(128);default:null;comment:转入侧call_id"`
	Source          string     `json:"source" gorm:"type:varchar(32);not null;default:'add_task_call_async';comment:写入来源"`
	Action          string     `json:"action" gorm:"type:varchar(64);not null;default:'';comment:动作类型(data.Action)"`
	IsValid         int8       `json:"is_valid" gorm:"type:tinyint;not null;default:1;comment:是否有效:1-有效,0-无效/撤销"`
	Extra           string     `json:"extra" gorm:"type:json;default:null;comment:扩展字段"`
	CreatedAt       time.Time  `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP;comment:更新时间"`
}

func (TaskCallTransfer) TableName() string {
	return "t_task_call_transfer"
}
