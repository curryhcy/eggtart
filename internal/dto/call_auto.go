package dto

// CallAutoTaskOperateRequest 自动外呼任务操作请求。
type CallAutoTaskOperateRequest struct {
	TaskID int `json:"taskId" binding:"required"`
}

// CallAutoTaskPauseRequest 自动外呼任务暂停请求。
type CallAutoTaskPauseRequest struct {
	TaskID        int  `json:"taskId" binding:"required"`
	PauseDuration *int `json:"pauseDuration"`
}

// CallAutoTaskTel 任务号码。
type CallAutoTaskTel struct {
	Tel      string `json:"tel" binding:"required"`
	Priority *int   `json:"priority"`
	Property string `json:"property"`
}

// CallAutoImportTaskFileTelRequest 导入任务号码请求。
type CallAutoImportTaskFileTelRequest struct {
	TaskID             int               `json:"taskId"`
	FileID             *int              `json:"fileId"`
	Priority           *int              `json:"priority"`
	IsRepeat           *int              `json:"isRepeat"`
	BridgeVoicePath    string            `json:"bridgeVoicePath"`
	BridgeVoiceType    *int              `json:"bridgeVoiceType"`
	TaskTelList        []CallAutoTaskTel `json:"taskTelList"`
	ImportTelAutoStart *int              `json:"importTelAutoStart"`
	OperatorUserID     uint              `json:"-"`
}

// CallAutoTaskOperateResponse 自动外呼任务操作响应。
type CallAutoTaskOperateResponse struct {
	Result      int    `json:"result"`
	RequestID   string `json:"requestId"`
	Description string `json:"description"`
}

// CallAutoImportTaskFileTelResponse 导入任务号码响应。
type CallAutoImportTaskFileTelResponse struct {
	TaskID             string            `json:"taskId"`
	Name               string            `json:"name"`
	Priority           int               `json:"priority"`
	IsRepeat           int               `json:"isRepeat"`
	ImportTelAutoStart int               `json:"importTelAutoStart"`
	TaskTelList        []CallAutoTaskTel `json:"taskTelList"`
}

// CallAutoGetTaskFileRequest 获取任务批次信息请求。
type CallAutoGetTaskFileRequest struct {
	TaskID int `form:"taskId" binding:"required"`
	FileID int `form:"fileId" binding:"required"`
}

// CallAutoTaskFile 批次详情。
type CallAutoTaskFile struct {
	ID                int    `json:"id"`
	TaskID            int    `json:"taskId"`
	Name              string `json:"name"`
	ImportTotalCount  int    `json:"importTotalCount"`
	ImportCount       int    `json:"importCount"`
	ImportFailCount   int    `json:"importFailCount"`
	RepeatCount       int    `json:"repeatCount"`
	RestrictCount     int    `json:"restrictCount"`
	Status            int    `json:"status"`
	Priority          int    `json:"priority"`
	Property          any    `json:"property"`
	CurrentCount      any    `json:"currentCount"`
	CalledCount       any    `json:"calledCount"`
	UnCallCount       any    `json:"unCallCount"`
	DeleteCount       any    `json:"deleteCount"`
	DeleteCalledCount int    `json:"deleteCalledCount"`
	DeleteUnCallCount int    `json:"deleteUnCallCount"`
	CreateTime        string `json:"createTime"`
	UpdateTime        string `json:"updateTime"`
}

// CallAutoGetTaskFileResponse 获取任务批次信息响应。
type CallAutoGetTaskFileResponse struct {
	Result          int              `json:"result"`
	TaskFile        CallAutoTaskFile `json:"taskFile"`
	RestrictTelList []any            `json:"restrictTelList"`
	RequestID       string           `json:"requestId"`
	Description     string           `json:"description"`
}
