package dto

// SaveTaskCallServiceSummaryReq 保存服务总结请求
type SaveTaskCallServiceSummaryReq struct {
	MainID     string                        `json:"mainId" binding:"required"`
	TemplateID string                        `json:"templateId" binding:"required"`
	Remark     string                        `json:"remark"`
	Values     []TaskCallServiceSummaryValue `json:"values"`
}

// TaskCallServiceSummaryValue 字段值
type TaskCallServiceSummaryValue struct {
	FieldID    string      `json:"fieldId" binding:"required"`
	FieldType  string      `json:"fieldType"`
	FieldValue interface{} `json:"fieldValue"`
	SortOrder  int         `json:"sortOrder"`
}

// GetTaskCallServiceSummaryReq 查询服务总结请求
type GetTaskCallServiceSummaryReq struct {
	MainID string `form:"mainId" json:"mainId" binding:"required"`
}

// TaskCallServiceSummaryValueResp 字段值返回
type TaskCallServiceSummaryValueResp struct {
	FieldID    string `json:"fieldId"`
	FieldName  string `json:"fieldName"`
	FieldType  string `json:"fieldType"`
	FieldValue string `json:"fieldValue"`
	SortOrder  int    `json:"sortOrder"`
}

// TaskCallServiceSummaryDetailResp 服务总结详情返回
type TaskCallServiceSummaryDetailResp struct {
	SummaryID  string                            `json:"summaryId"`
	MainID     string                            `json:"mainId"`
	TemplateID string                            `json:"templateId"`
	SubmitTime string                            `json:"submitTime"`
	SubmitBy   string                            `json:"submitBy"`
	Remark     string                            `json:"remark"`
	Values     []TaskCallServiceSummaryValueResp `json:"values"`
}
