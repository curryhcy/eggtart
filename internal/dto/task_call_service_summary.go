package dto

// SaveTaskCallServiceSummaryReq 保存服务总结请求
type SaveTaskCallServiceSummaryReq struct {
	CallID     string                        `json:"callId" binding:"required"`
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
	CallID string `form:"callId" json:"callId" binding:"required"`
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
	CallID     string                            `json:"callId"`
	TemplateID string                            `json:"templateId"`
	SubmitTime string                            `json:"submitTime"`
	SubmitBy   string                            `json:"submitBy"`
	Remark     string                            `json:"remark"`
	Values     []TaskCallServiceSummaryValueResp `json:"values"`
}
