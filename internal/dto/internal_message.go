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

// InternalMessageMockBroadcastReq 创建 mock 广播消息
// targetUserIds 为空时，默认广播给在线用户；若无在线用户则回退到当前用户。
type InternalMessageMockBroadcastReq struct {
	Title         string   `json:"title"`
	Content       string   `json:"content"`
	MessageType   string   `json:"messageType"`
	Priority      int      `json:"priority"`
	TargetUserIDs []uint64 `json:"targetUserIds"`
}

// InternalMessageMockBroadcastResp mock 广播创建结果
type InternalMessageMockBroadcastResp struct {
	MessageID     string   `json:"messageId"`
	DeliveryCount int      `json:"deliveryCount"`
	TargetUserIDs []uint64 `json:"targetUserIds"`
	DeliveryIDs   []string `json:"deliveryIds"`
}
