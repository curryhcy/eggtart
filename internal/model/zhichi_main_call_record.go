package model

type ZhiChiMainCallRecord struct {
	ID              uint64 `gorm:"primaryKey;autoIncrement"`
	CallID          string `gorm:"column:call_id;type:varchar(64);not null;uniqueIndex"`
	CallType        int    `gorm:"column:call_type;type:int;not null"`
	MainDialType    string `gorm:"column:main_dial_type;type:varchar(64);not null"`
	CustomerNumber  string `gorm:"column:customer_number;type:varchar(32)"`
	GatewayNumber   string `gorm:"column:gateway_number;type:varchar(32)"`
	StartTime       int64  `gorm:"column:start_time;type:bigint"`
	EndTime         int64  `gorm:"column:end_time;type:bigint"`
	Duration        int    `gorm:"column:duration;type:int"`
	CallResult      string `gorm:"column:call_result;type:varchar(64)"`
	RecordURL       string `gorm:"column:record_url;type:text"`
	BelongAgentName string `gorm:"column:belong_agent_name;type:varchar(64)"`
}

func (ZhiChiMainCallRecord) TableName() string {
	return "zhichi_main_call_records"
}
