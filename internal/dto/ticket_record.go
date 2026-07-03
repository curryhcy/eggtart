package dto

// CreateTicketRecordReq 创建工单记录请求
type CreateTicketRecordReq struct {
	TicketID      uint64 `json:"ticketId" binding:"required"`
	RecordType    int    `json:"recordType" binding:"required,oneof=1 2 3"` // 1-手动记录 2-上传录音 3-外呼记录
	RecordTime    string `json:"recordTime"`                                // 记录时间，格式：2006-01-02 15:04:05，为空则取当前时间
	IsAnswered    int    `json:"isAnswered"`                                // 是否接听：-1-未确定，0-否，1-是，默认-1
	Duration      int    `json:"duration"`                                  // 通话时长（秒）
	RecordingURL  string `json:"recordingUrl"`                              // 录音URL
	RecordingName string `json:"recordingName"`                             // 录音文件名
	Remark        string `json:"remark"`                                    // 备注
	SeatVisible   *int   `json:"seatVisible"`                               // 坐席是否可见：0-否，1-是，默认1
	CallID        string `json:"callId"`                                    // 关联通话ID（外呼记录时使用）
}

// CreateTicketRecordResp 创建工单记录响应
type CreateTicketRecordResp struct {
	RecordID   uint64 `json:"recordId"`
	RecordNo   string `json:"recordNo"`
	RecordType int    `json:"recordType"`
}

// TicketRecordListReq 工单记录列表请求
type TicketRecordListReq struct {
	TicketID uint64 `form:"ticketId" binding:"required"`
}

// TicketRecordListResp 工单记录列表响应
type TicketRecordListResp struct {
	List []TicketRecordItem `json:"list"`
}

// TicketRecordItem 工单记录项
type TicketRecordItem struct {
	RecordID       uint64          `json:"recordId"`
	RecordNo       string          `json:"recordNo"`
	RecordType     int             `json:"recordType"`
	RecordTypeName string          `json:"recordTypeName"`
	RecordTime     string          `json:"recordTime"` // 记录时间
	IsAnswered     int             `json:"isAnswered"`
	Duration       int             `json:"duration"`
	RecordingURL   string          `json:"recordingUrl"`
	RecordingName  string          `json:"recordingName"`
	Remark         string          `json:"remark"`
	OperatorName   string          `json:"operatorName"`
	SeatVisible    int             `json:"seatVisible"`          // 坐席是否可见：0-否，1-是
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
	CallDetail     *CallDetailItem `json:"callDetail,omitempty"` // 外呼记录时返回通话详情
}

// CallDetailItem 通话详情项
type CallDetailItem struct {
	CallID        string `json:"callId"`        // 通话ID
	CallStartTime string `json:"callStartTime"` // 呼叫开始时间
	CallEndTime   string `json:"callEndTime"`   // 通话结束时间
	SeatName      string `json:"seatName"`      // 坐席名称
	Duration      int    `json:"duration"`      // 通话时长（秒）
	IsAnswered    int    `json:"isAnswered"`    // 是否接听：0-否，1-是
	RecordingURL  string `json:"recordingUrl"`  // 录音地址
	CallerPhone   string `json:"callerPhone"`   // 主叫号码
	CalleePhone   string `json:"calleePhone"`   // 被叫号码
}

// UpdateTicketRecordReq 更新工单记录请求
type UpdateTicketRecordReq struct {
	RecordID    uint64 `json:"recordId" binding:"required"`
	IsAnswered  int    `json:"isAnswered"`
	Duration    int    `json:"duration"`
	Remark      string `json:"remark"`
	SeatVisible *int   `json:"seatVisible"` // 坐席是否可见：0-否，1-是
}

// DeleteTicketRecordReq 删除工单记录请求
type DeleteTicketRecordReq struct {
	RecordID uint64 `json:"recordId" binding:"required"`
}

// UploadRecordingResp 上传录音文件响应（已废弃，请使用 UploadFileResp）
// Deprecated: 请使用 UploadFileResp
type UploadRecordingResp struct {
	FileURL  string `json:"fileUrl"`  // 文件访问URL
	FileName string `json:"fileName"` // 原始文件名
}

// UploadFileResp 通用文件上传响应
type UploadFileResp struct {
	FileURL  string `json:"fileUrl"`  // 文件访问URL
	FileName string `json:"fileName"` // 原始文件名
	FileType string `json:"fileType"` // 文件类型：image, audio, video, document, other
	FileSize int64  `json:"fileSize"` // 文件大小（字节）
}
