package model

import "time"

// IncomingCallCallbackRaw 存储来电回调字段数据
type IncomingCallCallbackRaw struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	CallID                 string `json:"call_id" gorm:"column:call_id;type:varchar(128);comment:通话ID"`
	Event                  string `json:"event" gorm:"column:event;type:varchar(32);comment:事件类型"`
	UniqueID               string `json:"unique_id" gorm:"column:unique_id;type:varchar(128);comment:从通话ID"`
	EnterpriseID           string `json:"enterprise_id" gorm:"column:enterprise_id;type:varchar(64);comment:企业ID"`
	MainUniqueID           string `json:"main_unique_id" gorm:"column:main_unique_id;type:varchar(128);not null;index:idx_main_unique_id;comment:主通话ID"`
	Hotline                string `json:"hotline" gorm:"column:hotline;type:varchar(64);comment:热线号码"`
	Cno                    string `json:"cno" gorm:"column:cno;type:varchar(64);comment:座席号"`
	BindTel                string `json:"bind_tel" gorm:"column:bind_tel;type:varchar(64);comment:座席绑定电话"`
	CustomerNumber         string `json:"customer_number" gorm:"column:customer_number;type:varchar(64);comment:客户号码"`
	CustomerNumberEncrypt  string `json:"customer_number_encrypt" gorm:"column:customer_number_encrypt;type:varchar(128);comment:客户加密号码"`
	CustomerNumberType     *int   `json:"customer_number_type" gorm:"column:customer_number_type;type:int;comment:客户号码类型"`
	CustomerNumberAreaCode string `json:"customer_number_area_code" gorm:"column:customer_number_area_code;type:varchar(32);comment:客户号码区号"`
	CallType               *int   `json:"call_type" gorm:"column:call_type;type:int;comment:呼叫类型，1呼入/4外呼"`
	NumberTrunk            string `json:"number_trunk" gorm:"column:number_trunk;type:varchar(64);comment:中继号码"`
	RingTime               *int64 `json:"ring_time" gorm:"column:ring_time;type:bigint;comment:响铃时间(时间戳)"`
	Qno                    string `json:"qno" gorm:"column:qno;type:varchar(64);comment:队列号"`
	ConsulterCno           string `json:"consulter_cno" gorm:"column:consulter_cno;type:varchar(64);comment:咨询来源座席号"`
	TransferCno            string `json:"transfer_cno" gorm:"column:transfer_cno;type:varchar(64);comment:转移来源座席号"`

	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
}

func (IncomingCallCallbackRaw) TableName() string {
	return "t_incoming_call_callback_raw"
}
