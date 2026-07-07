package dto

// InternalMessagePollReq 轮询请求（前端每30秒调用一次）
type InternalMessagePollReq struct{}

// InternalMessageItem 待播报消息
type InternalMessageItem struct {
	DeliveryID    string `json:"deliveryId"`
	MessageID     string `json:"messageId"`
	Title         string `json:"title"`
	Content       string `json:"content"`
	MessageType   string `json:"messageType"`
	Priority      int    `json:"priority"`
	AckDeadlineAt string `json:"ackDeadlineAt"`
}

// InternalMessagePollResp 轮询响应
type InternalMessagePollResp struct {
	Online bool                  `json:"online"`
	Items  []InternalMessageItem `json:"items"`
}

// InternalMessageAckReq 播报确认请求
type InternalMessageAckReq struct {
	DeliveryID string `json:"deliveryId" binding:"required"`
}

// InternalMessageAckAllResp 当前用户全部已读响应。
type InternalMessageAckAllResp struct {
	AcknowledgedCount int64 `json:"acknowledgedCount"`
}

// InternalMessageMockBroadcastReq 创建 mock 广播消息
// targetUserIds 为空时，默认广播给在线用户；若无在线用户则回退到当前用户。
type InternalMessageMockBroadcastReq struct {
	Title         string   `json:"title"`
	Content       string   `json:"content"`
	MessageType   string   `json:"messageType"`
	Priority      int      `json:"priority"`
	TargetUserIDs []uint64 `json:"targetUserIds"`
}

// InternalMessageOpenNotifyReq 开放接口：按 mainId 发送坐席通知
type InternalMessageOpenNotifyReq struct {
	Title       string `json:"title" binding:"required"`
	Content     string `json:"content" binding:"required"`
	MessageType string `json:"messageType" binding:"required"`
	MainID      string `json:"mainId" binding:"required"`
}

// InternalMessageMockBroadcastResp mock 广播创建结果
type InternalMessageMockBroadcastResp struct {
	MessageID     string   `json:"messageId"`
	DeliveryCount int      `json:"deliveryCount"`
	TargetUserIDs []uint64 `json:"targetUserIds"`
	DeliveryIDs   []string `json:"deliveryIds"`
}

// InternalMessageBroadcastConfigListReq 自定义播报列表查询
// 时间筛选基于创建时间 createdAt。
type InternalMessageBroadcastConfigListReq struct {
	Page         int    `form:"page"`
	PageSize     int    `form:"pageSize"`
	StartTime    string `form:"startTime"`
	EndTime      string `form:"endTime"`
	OperatorName string `form:"operatorName"`
	DepartmentID uint   `form:"departmentId"`
}

// InternalMessageBroadcastConfigUpsertReq 自定义播报新增/编辑
// broadcastAt 非必填；为空时表示立即生效（start_at 为 NULL）。
// departmentIds 为页面勾选的部门；实际投递会自动覆盖其子部门下用户。
type InternalMessageBroadcastConfigUpsertReq struct {
	Title         string `json:"title"`
	Content       string `json:"content"`
	BroadcastAt   string `json:"broadcastAt"`
	DepartmentIDs []uint `json:"departmentIds"`
	Priority      int    `json:"priority"`
}

// InternalMessageBroadcastConfigItem 自定义播报列表项
type InternalMessageBroadcastConfigItem struct {
	ID              uint64   `json:"id"`
	MessageID       string   `json:"messageId"`
	BroadcastAt     string   `json:"broadcastAt"`
	Title           string   `json:"title"`
	Content         string   `json:"content"`
	DepartmentIDs   []uint   `json:"departmentIds"`
	DepartmentNames []string `json:"departmentNames"`
	IsEnabled       int8     `json:"isEnabled"`
	OperatorName    string   `json:"operatorName"`
	CreatedBy       string   `json:"createdBy"`
	UpdatedBy       string   `json:"updatedBy"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

// InternalMessageBroadcastConfigDetailResp 自定义播报详情
type InternalMessageBroadcastConfigDetailResp struct {
	ID              uint64   `json:"id"`
	MessageID       string   `json:"messageId"`
	BroadcastAt     string   `json:"broadcastAt"`
	Title           string   `json:"title"`
	Content         string   `json:"content"`
	DepartmentIDs   []uint   `json:"departmentIds"`
	DepartmentNames []string `json:"departmentNames"`
	IsEnabled       int8     `json:"isEnabled"`
	OperatorName    string   `json:"operatorName"`
	CreatedBy       string   `json:"createdBy"`
	UpdatedBy       string   `json:"updatedBy"`
	CreatedAt       string   `json:"createdAt"`
	UpdatedAt       string   `json:"updatedAt"`
}

// InternalMessageBroadcastConfigStatusReq 自定义播报启用状态变更
type InternalMessageBroadcastConfigStatusReq struct {
	IsEnabled int8 `json:"isEnabled" binding:"required,oneof=0 1"`
}

// InternalMessageListReq 当前用户站内信分页列表
// tab: all|unread，默认 all。
type InternalMessageListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Tab      string `form:"tab"`
}

// InternalMessageListItem 当前用户站内信列表项
type InternalMessageListItem struct {
	DeliveryID    string `json:"deliveryId"`
	MessageID     string `json:"messageId"`
	Title         string `json:"title"`
	Content       string `json:"content"`
	MessageType   string `json:"messageType"`
	Priority      int    `json:"priority"`
	Status        int8   `json:"status"`
	StatusName    string `json:"statusName"`
	ClaimAt       string `json:"claimAt"`
	AckAt         string `json:"ackAt"`
	AckDeadlineAt string `json:"ackDeadlineAt"`
	CreatedAt     string `json:"createdAt"`
}
