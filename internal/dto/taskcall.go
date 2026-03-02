package dto

// BusyResponse 当 Code == "BUSY" 时返回的结构体
type BusyResponse struct {
	CustomerName  string `json:"customerName"`
	CustomerPhone string `json:"customerPhone"`
	CustomerArea  string `json:"customerArea"`
	CallTime      string `json:"callTime"` // 格式化后的时间，例如 "11:45"
}
