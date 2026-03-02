package dto

// CustomerInfo 返回给前端的客户信息结构（临时写死）
type CustomerInfo struct {
	InsuredName       string `json:"insuredName"`
	CustomerName      string `json:"customerName"`
	CustomerPhone     string `json:"customerPhone"`
	CustomerAge       int    `json:"customerAge"`
	CustomerLevel     string `json:"customerLevel"`
	CustomerIsBlack   bool   `json:"customerIsBlack"`
	CustomerSex       string `json:"customerSex"`
	HasKnowledgeOrder bool   `json:"hasKnowledgeOrder"`
	PhoneLocation     string `json:"phoneLocation"`
	IDCardLocation    string `json:"idCardLocation"`
}
