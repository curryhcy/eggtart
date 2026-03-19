package dto

// CreateServiceRecordReq 创建服务记录请求
type CreateServiceRecordReq struct {
	TicketID      uint64 `json:"ticketId" binding:"required"`
	RecordType    int    `json:"recordType" binding:"required,oneof=1 2 3"` // 1-手动记录 2-上传录音 3-外呼记录
	IsAnswered    int    `json:"isAnswered"`                                // 0-否 1-是，默认1
	Duration      int    `json:"duration"`                                  // 通话时长（秒）
	RecordingURL  string `json:"recordingUrl"`                              // 录音URL
	RecordingName string `json:"recordingName"`                             // 录音文件名
	Remark        string `json:"remark"`                                    // 备注
	CallID        string `json:"callId"`                                    // 关联通话ID（外呼记录时使用）
}

// CreateServiceRecordResp 创建服务记录响应
type CreateServiceRecordResp struct {
	RecordID   uint64 `json:"recordId"`
	RecordNo   string `json:"recordNo"`
	RecordType int    `json:"recordType"`
}

// ServiceRecordListReq 服务记录列表请求
type ServiceRecordListReq struct {
	TicketID uint64 `form:"ticketId" binding:"required"`
}

// ServiceRecordListResp 服务记录列表响应
type ServiceRecordListResp struct {
	List []ServiceRecordItem `json:"list"`
}

// ServiceRecordItem 服务记录项
type ServiceRecordItem struct {
	RecordID       uint64          `json:"recordId"`
	RecordNo       string          `json:"recordNo"`
	RecordType     int             `json:"recordType"`
	RecordTypeName string          `json:"recordTypeName"`
	IsAnswered     int             `json:"isAnswered"`
	Duration       int             `json:"duration"`
	RecordingURL   string          `json:"recordingUrl"`
	RecordingName  string          `json:"recordingName"`
	Remark         string          `json:"remark"`
	OperatorName   string          `json:"operatorName"`
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
	CallDetail     *CallDetailItem `json:"callDetail,omitempty"` // 外呼记录时返回通话详情
}

// CallDetailItem 通话详情项
type CallDetailItem struct {
	CallID        string `json:"callId"`
	CallStartTime string `json:"callStartTime"`
	CallEndTime   string `json:"callEndTime"`
	SeatName      string `json:"seatName"`
	Duration      int    `json:"duration"`
}

// UpdateServiceRecordReq 更新服务记录请求
type UpdateServiceRecordReq struct {
	RecordID   uint64 `json:"recordId" binding:"required"`
	IsAnswered int    `json:"isAnswered"`
	Duration   int    `json:"duration"`
	Remark     string `json:"remark"`
}

// DeleteServiceRecordReq 删除服务记录请求
type DeleteServiceRecordReq struct {
	RecordID uint64 `json:"recordId" binding:"required"`
}

// UploadRecordingResp 上传录音文件响应
type UploadRecordingResp struct {
	FileURL  string `json:"fileUrl"`  // 文件访问URL
	FileName string `json:"fileName"` // 原始文件名
}
