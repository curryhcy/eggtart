package model

// CallAutoImportBatch 自动外呼导入批次记录。
type CallAutoImportBatch struct {
	BaseModel
	TaskID       int    `json:"task_id" gorm:"column:task_id;not null;index:idx_task_file,priority:1;comment:自动外呼任务ID"`
	FileID       int    `json:"file_id" gorm:"column:file_id;not null;index:idx_task_file,priority:2;comment:批次文件ID"`
	BatchName    string `json:"batch_name" gorm:"column:batch_name;type:varchar(64);not null;default:'';comment:批次名"`
	ImportTotal  int    `json:"import_total" gorm:"column:import_total;not null;default:0;comment:导入总数"`
	SuccessTotal int    `json:"success_total" gorm:"column:success_total;not null;default:0;comment:成功总数"`
	InvalidTotal int    `json:"invalid_total" gorm:"column:invalid_total;not null;default:0;comment:无效总数"`
	RequestID    string `json:"request_id" gorm:"column:request_id;type:varchar(64);not null;default:'';comment:三方请求ID"`
	Description  string `json:"description" gorm:"column:description;type:varchar(255);not null;default:'';comment:三方返回描述"`
	Source       int8   `json:"source" gorm:"column:source;not null;default:1;comment:来源:1接口/定时任务"`
}

func (CallAutoImportBatch) TableName() string {
	return "t_call_auto_import_batch"
}

// CallAutoImportPhone 自动外呼导入号码明细。
type CallAutoImportPhone struct {
	BaseModel
	BatchID      uint   `json:"batch_id" gorm:"column:batch_id;not null;index:idx_batch_line,priority:1;index:idx_task_file,priority:1;comment:批次ID"`
	TaskID       int    `json:"task_id" gorm:"column:task_id;not null;index:idx_task_file,priority:2;comment:自动外呼任务ID"`
	FileID       int    `json:"file_id" gorm:"column:file_id;not null;index:idx_task_file,priority:3;comment:批次文件ID"`
	LineNo       int    `json:"line_no" gorm:"column:line_no;not null;default:0;index:idx_batch_line,priority:2;comment:导入序号"`
	Phone        string `json:"phone" gorm:"column:phone;type:varchar(32);not null;index:idx_phone;comment:导入号码"`
	ContactName  string `json:"contact_name" gorm:"column:contact_name;type:varchar(64);not null;default:'';comment:联系人名"`
	PropertyJSON string `json:"property_json" gorm:"column:property_json;type:json;comment:导入属性JSON"`
	ImportStatus int8   `json:"import_status" gorm:"column:import_status;not null;default:1;comment:导入状态"`
	FailReason   string `json:"fail_reason" gorm:"column:fail_reason;type:varchar(255);not null;default:'';comment:失败原因"`
}

func (CallAutoImportPhone) TableName() string {
	return "t_call_auto_import_phone"
}
