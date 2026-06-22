package dto

// MilkTeaItem 奶茶商品条目
type MilkTeaItem struct {
	ID    uint    `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// MilkTeaOrderRequest 下单请求
type MilkTeaOrderRequest struct {
	ItemID   uint   `json:"item_id"`
	Quantity int    `json:"quantity"`
	Note     string `json:"note,omitempty"`
}

// MilkTeaOrderResponse 下单响应
type MilkTeaOrderResponse struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

// MilkTeaCallRecordsByPhoneRequest 查询手机号相关通话记录请求。
type MilkTeaCallRecordsByPhoneRequest struct {
	Phone string `json:"phone" binding:"required"`
}

// MilkTeaCallTranscriptDetailRequest 查询单通电话转写详情请求。
type MilkTeaCallTranscriptDetailRequest struct {
	Source string `json:"source" binding:"required"`
	CallID string `json:"call_id" binding:"required"`
}

// MilkTeaUnsignByPhoneRequest 按手机号解约请求。
type MilkTeaUnsignByPhoneRequest struct {
	Phone  string `json:"phone" binding:"required"`
	Remark string `json:"remark" binding:"required"`
}
