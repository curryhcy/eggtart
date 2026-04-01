package dto

// CustomerInfo 返回给前端的客户信息结构（临时写死）
type CustomerInfo struct {
	InsuredName       string         `json:"insuredName"`
	CustomerName      string         `json:"customerName"`
	CustomerPhone     string         `json:"customerPhone"`
	CustomerAge       int            `json:"customerAge"`
	CustomerLevel     string         `json:"customerLevel"`
	TagCode           string         `json:"tagCode"`
	TagName           string         `json:"tagName"`
	CustomerIsBlack   bool           `json:"customerIsBlack"`
	CustomerSex       string         `json:"customerSex"`
	HasKnowledgeOrder bool           `json:"hasKnowledgeOrder"`
	PhoneLocation     string         `json:"phoneLocation"`
	IDCardLocation    string         `json:"idCardLocation"`
	ComplaintInfo     *ComplaintInfo `json:"complaintInfo,omitempty"`
}

// ComplaintInfo 投诉信息
type ComplaintInfo struct {
	ID                      int    `json:"id"`
	Phone                   string `json:"phone"`
	Channel                 string `json:"channel"`
	CreatedAt               string `json:"createdAt"`
	Type                    string `json:"type"`
	PrimaryClassification   string `json:"primaryClassification"`
	SecondaryClassification string `json:"secondaryClassification"`
	RelatedID               string `json:"relatedId"`
	CallInPhone             string `json:"callInPhone"`
}
