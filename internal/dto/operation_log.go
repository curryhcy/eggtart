package dto

// OperationLogListReq 操作日志列表请求
type OperationLogListReq struct {
	PageReq
	Module     string `form:"module"`     // 业务模块:ticket/ticket_feedback/service_record
	BizID      string `form:"bizId"`      // 业务ID
	BizNo      string `form:"bizNo"`      // 业务编号
	Action     int    `form:"action"`     // 操作类型:1-新增,2-修改,3-删除
	OperatorID uint64 `form:"operatorId"` // 操作人ID
}

// OperationLogListResp 操作日志列表响应
type OperationLogListResp struct {
	List     []OperationLogItem `json:"list"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
}

// OperationLogItem 操作日志项
type OperationLogItem struct {
	LogID         uint64 `json:"logId"`
	Module        string `json:"module"`               // 业务模块
	ModuleName    string `json:"moduleName"`           // 模块名称
	Action        int    `json:"action"`               // 操作类型
	ActionName    string `json:"actionName"`           // 操作类型名称
	BizID         string `json:"bizId"`                // 业务ID
	BizNo         string `json:"bizNo"`                // 业务编号
	OperatorID    uint64 `json:"operatorId"`           // 操作人ID
	OperatorName  string `json:"operatorName"`         // 操作人姓名
	OperationDesc string `json:"operationDesc"`        // 操作记录描述
	BeforeData    string `json:"beforeData,omitempty"` // 操作前数据
	AfterData     string `json:"afterData,omitempty"`  // 操作后数据
	DiffData      string `json:"diffData,omitempty"`   // 变更差异
	IPAddress     string `json:"ipAddress,omitempty"`  // IP地址
	RequestURL    string `json:"requestUrl,omitempty"` // 请求URL
	CreatedAt     string `json:"createdAt"`            // 操作时间
}

// OperationLogDetailReq 操作日志详情请求
type OperationLogDetailReq struct {
	LogID uint64 `form:"logId" binding:"required"`
}

// OperationLogDetailResp 操作日志详情响应
type OperationLogDetailResp struct {
	LogID         uint64                 `json:"logId"`
	Module        string                 `json:"module"`
	ModuleName    string                 `json:"moduleName"`
	Action        int                    `json:"action"`
	ActionName    string                 `json:"actionName"`
	BizID         string                 `json:"bizId"`
	BizNo         string                 `json:"bizNo"`
	OperatorID    uint64                 `json:"operatorId"`
	OperatorName  string                 `json:"operatorName"`
	OperationDesc string                 `json:"operationDesc"`
	BeforeData    map[string]interface{} `json:"beforeData,omitempty"`
	AfterData     map[string]interface{} `json:"afterData,omitempty"`
	DiffData      map[string]interface{} `json:"diffData,omitempty"`
	IPAddress     string                 `json:"ipAddress"`
	UserAgent     string                 `json:"userAgent"`
	RequestURL    string                 `json:"requestUrl"`
	RequestMethod string                 `json:"requestMethod"`
	ExecuteTime   int                    `json:"executeTime"`
	Status        int                    `json:"status"`
	ErrorMsg      string                 `json:"errorMsg"`
	CreatedAt     string                 `json:"createdAt"`
}

// TicketLogListReq 工单日志列表请求
type TicketLogListReq struct {
	TicketID uint64 `form:"ticketId" binding:"required"` // 工单ID
	LogType  string `form:"logType"`                     // 日志类型：all-全部, ticket-工单操作, feedback-反馈, record-记录
	Page     int    `form:"page"`                        // 页码
	PageSize int    `form:"pageSize"`                    // 每页数量
}

// TicketLogListResp 工单日志列表响应
type TicketLogListResp struct {
	List  []TicketLogItem `json:"list"`
	Total int64           `json:"total"`
}

// TicketLogItem 工单日志项（用于前端展示）
type TicketLogItem struct {
	LogID         uint64 `json:"logId"`         // 日志ID
	OperatorName  string `json:"operatorName"`  // 操作人
	OperatorTime  string `json:"operatorTime"`  // 操作时间
	OperationType string `json:"operationType"` // 操作类型
	OperationDesc string `json:"operationDesc"` // 操作记录描述
}
