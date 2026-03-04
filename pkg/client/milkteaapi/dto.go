package milkteaapi

// SupportLoginRequest 第三方登录请求
// product_tag 固定传 2
type SupportLoginRequest struct {
	AgentEmail string `json:"agent_email"`
	ProductTag int    `json:"product_tag"`
}

// SupportLoginResponse 第三方登录响应
type SupportLoginResponse struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Body    SupportLoginBody `json:"body"`
}

// SupportLoginBody 第三方登录响应体
type SupportLoginBody struct {
	UserName           string   `json:"user_name"`
	Token              string   `json:"token"`
	Role               string   `json:"role"`
	UserID             uint     `json:"user_id"`
	RolePath           []string `json:"role_path"`
	IsCommission       bool     `json:"is_commission"`
	IsConfigAdx        bool     `json:"is_config_adx"`
	IsDailyDataVisible bool     `json:"is_daily_data_visible"`
	CanAssignCompany   bool     `json:"can_assign_company"`
	LarkBound          bool     `json:"lark_bound"`
	LarkState          string   `json:"lark_state"`
	PhoneBound         bool     `json:"phone_bound"`
	IsCustomerManager  int      `json:"is_customer_manager"`
}

// GetCustomerInfoRequest 客户信息查询请求
type GetCustomerInfoRequest struct {
	TradeNo string `json:"trade_no"`
}

// GetCustomerInfoResponse 客户信息查询响应
type GetCustomerInfoResponse struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Body    GetCustomerInfoBody `json:"body"`
}

// GetCustomerInfoBody 客户信息查询业务体
type GetCustomerInfoBody struct {
	CustomerInfos []CustomerInfo `json:"customer_infos"`
}

// CustomerInfo 客户信息
type CustomerInfo struct {
	InsuredName       string `json:"insured_name"`
	CustomerName      string `json:"customer_name"`
	CustomerPhoneMask string `json:"customer_phone_mask_number"`
	CustomerPhone     string `json:"customer_phone_number"`
	CustomerAge       int    `json:"customer_age"`
	CustomerLevel     string `json:"customer_level"`
	CustomerIsBlack   bool   `json:"customer_is_black"`
	CustomerSex       string `json:"customer_sex"`
	HasKnowledgeOrder bool   `json:"has_knowledge_order"`
	PhoneLocation     string `json:"phone_location"`
	IDCardLocation    string `json:"id_card_location"`
}
