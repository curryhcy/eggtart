package dto

// CustomerInfo 返回给前端的客户信息结构（临时写死）
type CustomerInfo struct {
	InsuredName         string         `json:"insuredName"`
	CustomerName        string         `json:"customerName"`
	CustomerPhone       string         `json:"customerPhone"`
	TotalPayAmount      int64          `json:"totalPayAmount"`
	TotalRefundAmount   int64          `json:"totalRefundAmount"`
	LastPaySequenceTime string         `json:"lastPaySequenceTime"`
	CustomerAge         int            `json:"customerAge"`
	CustomerLevel       string         `json:"customerLevel"`
	TagCode             string         `json:"tagCode"`
	TagName             string         `json:"tagName"`
	CustomerIsBlack     bool           `json:"customerIsBlack"`
	CustomerSex         string         `json:"customerSex"`
	HasKnowledgeOrder   bool           `json:"hasKnowledgeOrder"`
	PhoneLocation       string         `json:"phoneLocation"`
	IDCardLocation      string         `json:"idCardLocation"`
	IndustryInfo        *IndustryInfo  `json:"industryInfo,omitempty"`
	ComplaintInfo       *ComplaintInfo `json:"complaintInfo,omitempty"`
}

// RestrictedCustomerInfo 特定用户可见的精简客户信息。
type RestrictedCustomerInfo struct {
	InsuredName       string `json:"insuredName"`
	CustomerName      string `json:"customerName"`
	TotalPayAmount    int64  `json:"totalPayAmount"`
	TotalRefundAmount int64  `json:"totalRefundAmount"`
	CustomerAge       int    `json:"customerAge"`
	PhoneLocation     string `json:"phoneLocation"`
	IDCardLocation    string `json:"idCardLocation"`
	CustomerPhone     string `json:"customerPhone"`
}

// IndustryInfo 行业信息
type IndustryInfo struct {
	IndustryRiskGrade     string `json:"industry_risk_grade"`
	IndCate1              string `json:"ind_cate1"`
	IndCate1Name          string `json:"ind_cate1_name"`
	IndCate2              string `json:"ind_cate2"`
	IndCate2Name          string `json:"ind_cate2_name"`
	BusType               string `json:"bus_type"`
	BusTypeName           string `json:"bus_type_name"`
	OccupationalRiskGrade string `json:"occupational_risk_grade"`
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
