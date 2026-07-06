package dto

// DeleteTicketAttachmentReq 删除工单附件请求
type DeleteTicketAttachmentReq struct {
	AttachmentID uint64 `json:"attachmentId" binding:"required"`
}

// TicketAttachmentListReq 工单附件列表请求
type TicketAttachmentListReq struct {
	TicketID uint64 `json:"ticketId" binding:"required"`
}

// TicketAttachmentListResp 工单附件列表响应
type TicketAttachmentListResp struct {
	List []TicketAttachmentItem `json:"list"`
}

// BatchUploadTicketAttachmentResp 批量上传工单附件响应
type BatchUploadTicketAttachmentResp struct {
	List []TicketAttachmentItem `json:"list"`
}

// TicketAttachmentItem 工单附件项
type TicketAttachmentItem struct {
	AttachmentID uint64 `json:"attachmentId"`
	TicketID     uint64 `json:"ticketId"`
	FileName     string `json:"fileName"`
	FileURL      string `json:"fileUrl"`
	FileURLMD5   string `json:"fileUrlMd5"`
	FileSize     int64  `json:"fileSize"`
	CreatedBy    uint64 `json:"createdBy"`
	CreatedAt    string `json:"createdAt"`
}

// TicketAttachmentDetailItem 工单详情中的附件项
type TicketAttachmentDetailItem struct {
	AttachmentID uint64 `json:"attachmentId"`
	FileName     string `json:"fileName"`
	FileURL      string `json:"fileUrl"`
}
