package model

import "time"

// TaskCallServiceSummary 服务总结主表
// 一通主通话可以保存多次总结，因此 summary_id 是业务唯一键。
type TaskCallServiceSummary struct {
	BaseModel
	SummaryID  string     `json:"summaryId" gorm:"column:summary_id;type:varchar(64);not null;index:idx_summary_id;comment:服务总结ID"`
	MainID     string     `json:"mainId" gorm:"column:main_id;type:varchar(64);not null;index:idx_main_id;comment:主通话ID"`
	TemplateID string     `json:"templateId" gorm:"column:template_id;type:varchar(64);not null;index:idx_template_id;comment:模板ID"`
	SubmitTime *time.Time `json:"submitTime" gorm:"column:submit_time;type:datetime;index:idx_submit_time;comment:提交时间"`
	SubmitBy   string     `json:"submitBy" gorm:"column:submit_by;type:varchar(32);comment:提交人"`
	Remark     string     `json:"remark" gorm:"column:remark;type:varchar(500);comment:备注"`
	CreatedBy  string     `json:"createdBy" gorm:"column:created_by;type:varchar(32);comment:创建人"`
	UpdatedBy  string     `json:"updatedBy" gorm:"column:updated_by;type:varchar(32);comment:更新人"`
}

func (TaskCallServiceSummary) TableName() string {
	return "t_task_call_service_summary"
}
