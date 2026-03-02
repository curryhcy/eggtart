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
