package milkteaapi

import "encoding/json"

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
	KefuLevel          int      `json:"kefu_level"` // 客服级别
}

// GetCustomerInfoRequest 客户信息查询请求
type GetCustomerInfoRequest struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderName   *string `json:"policyholder_name"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Status             *int    `json:"status"`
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
	InsuredName         string `json:"insured_name"`
	CustomerName        string `json:"customer_name"`
	CustomerPhoneMask   string `json:"customer_phone_mask_number"`
	CustomerPhone       string `json:"customer_phone_number"`
	TotalPayAmount      int64  `json:"total_pay_amount"`
	TotalRefundAmount   int64  `json:"total_refund_amount"`
	LastPaySequenceTime string `json:"last_pay_sequence_time"`
	CustomerAge         int    `json:"customer_age"`
	CustomerLevel       string `json:"customer_level"`
	CustomerIsBlack     bool   `json:"customer_is_black"`
	CustomerSex         string `json:"customer_sex"`
	HasKnowledgeOrder   bool   `json:"has_knowledge_order"`
	PhoneLocation       string `json:"phone_location"`
	IDCardLocation      string `json:"id_card_location"`
}

// GetComplaintIndexRequest 投诉查询请求
type GetComplaintIndexRequest struct {
	TradeNo string `json:"trade_no"`
}

// GetComplaintIndexResponse 投诉查询响应
type GetComplaintIndexResponse struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Body    ComplaintInfoBody `json:"body"`
}

// ComplaintInfoBody 投诉信息
// 第三方字段为大写开头，这里按原始字段映射
type ComplaintInfoBody struct {
	ID                      int    `json:"ID"`
	Phone                   string `json:"Phone"`
	Channel                 string `json:"Channel"`
	CreatedAt               string `json:"CreatedAt"`
	Type                    string `json:"Type"`
	PrimaryClassification   string `json:"PrimaryClassification"`
	SecondaryClassification string `json:"SecondaryClassification"`
	RelatedID               string `json:"RelatedID"`
	CallInPhone             string `json:"CallInPhone"`
}

// FindPaymentsRequest 查订单请求
type FindPaymentsRequest struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	CyclePaymentID     int64   `json:"cycle_payment_id"`
	Current            int     `json:"current"`
	PageSize           int     `json:"pageSize"`
	Total              int     `json:"total"`
}

// FindPaymentsResponse 查订单响应
type FindPaymentsResponse struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Body    FindPaymentsBody `json:"body"`
}

// FindPaymentsBody 查订单业务体
type FindPaymentsBody struct {
	List       []map[string]any `json:"list"`
	Pagination map[string]any   `json:"pagination"`
}

// InsuranceIndexRequest 查询保单请求
type InsuranceIndexRequest struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderName   *string `json:"policyholder_name"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Status             *int    `json:"status"`
	Current            int     `json:"current"`
	PageSize           int     `json:"pageSize"`
	Total              int     `json:"total"`
}

// InsuranceIndexResponse 查询保单响应
type InsuranceIndexResponse struct {
	Code    int                `json:"code"`
	Message string             `json:"message"`
	Body    InsuranceIndexBody `json:"body"`
}

// InsuranceIndexBody 查询保单业务体
type InsuranceIndexBody struct {
	List       []map[string]any `json:"list"`
	Pagination map[string]any   `json:"pagination"`
}

// CustomerSMSRecordRequest 查询客户短信记录请求
type CustomerSMSRecordRequest struct {
	PhoneNumber      string `json:"phone_number"`
	Page             int    `json:"page"`
	PageSize         int    `json:"page_size"`
	SmsType          string `json:"sms_type"`
	SendStatus       *int   `json:"send_status"`
	BrokerageCompany string `json:"brokerage_company"`
}

// CustomerSMSRecordResponse 查询客户短信记录响应
type CustomerSMSRecordResponse struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Body    CustomerSMSRecordBody `json:"body"`
}

// CustomerSMSRecordBody 短信记录业务体
type CustomerSMSRecordBody struct {
	PhoneNumber string                  `json:"phone_number"`
	Total       int64                   `json:"total"`
	SendCount   int64                   `json:"send_count"`
	ReplyCount  int64                   `json:"reply_count"`
	Page        int                     `json:"page"`
	PageSize    int                     `json:"page_size"`
	TotalPages  int                     `json:"total_pages"`
	HasNext     bool                    `json:"has_next"`
	Records     []CustomerSMSRecordItem `json:"records"`
}

// CustomerSMSRecordItem 单条短信记录
type CustomerSMSRecordItem struct {
	ID                int64  `json:"id"`
	PhoneNumber       string `json:"phone_number"`
	CustomerName      string `json:"customer_name"`
	RecordType        string `json:"record_type"`
	SendFormattedTime string `json:"send_formatted_time"`
	SMSContent        string `json:"sms_content"`
	TemplateName      string `json:"template_name"`
	Sender            string `json:"sender"`
	SMSSignature      string `json:"sms_signature"`
	SMSType           string `json:"sms_type"`
	SMSTypeName       string `json:"sms_type_name"`
	SendStatus        int    `json:"send_status"`
	SendStatusName    string `json:"send_status_name"`
	SendPlatform      string `json:"send_platform"`
	SendPlatformName  string `json:"send_platform_name"`
	SendTime          string `json:"send_time"`
	BusinessScene     int    `json:"business_scene"`
	BusinessSceneName string `json:"business_scene_name"`
	Carrier           string `json:"carrier"`
	IsRetry           string `json:"isRetry"`
	ReceiveTime       string `json:"receive_time"`
	SenderTypeCN      string `json:"sender_type_cn"`
	ReplyTime         string `json:"reply_time"`
}

// InsuranceBlockUserSaveRequest 屏蔽用户保存请求
type InsuranceBlockUserSaveRequest struct {
	ID          int64    `json:"id"`
	ShieldType  string   `json:"shieldType"`
	UserName    string   `json:"user_name"`
	PhoneNumber []string `json:"phone_number"`
	IDCard      []string `json:"id_card"`
	BlockType   int      `json:"block_type"`
	BlockTypes  []int    `json:"block_types"`
	Remark      string   `json:"remark"`
	Source      string   `json:"source"`
	InputMode   string   `json:"input_mode"`
}

// InsuranceBlockUserSaveResponse 屏蔽用户保存响应
type InsuranceBlockUserSaveResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// IncomingCallTrunkListResponse 来电中继号码列表响应
type IncomingCallTrunkListResponse struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Body    []string `json:"body"`
}

// AutoCallPhoneResponse 自动外呼号码列表响应
type AutoCallPhoneResponse struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Body    []string `json:"body"`
}

// ConfigByKeyResponse 动态配置按 key 查询响应。
// Body 结构在不同配置项下可能不一致，使用 RawMessage 由调用方按需解析。
type ConfigByKeyResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Body    json.RawMessage `json:"body"`
}

// ConfigByKeyItem 动态配置项。
type ConfigByKeyItem struct {
	Category    string `json:"category"`
	ConfigKey   string `json:"config_key"`
	ConfigValue string `json:"config_value"`
}

// EggtartAIStreamResponse Eggtart AI 流式服务动态配置响应。
// Body 使用 any，以兼容动态配置返回的任意 JSON 对象或数组。
type EggtartAIStreamResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Body    any    `json:"body"`
}

// GetCustomerRiskRequest 客户风险等级查询请求
type GetCustomerRiskRequest struct {
	Phone string `json:"Phone"`
}

// GetCustomerRiskResponse 客户风险等级查询响应
type GetCustomerRiskResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Body    string `json:"body"`
}

// GetCustomerRiskV2Response 客户风险标签查询响应（v2）
type GetCustomerRiskV2Response struct {
	Code    int                   `json:"code"`
	Message string                `json:"message"`
	Body    GetCustomerRiskV2Body `json:"body"`
}

// GetCustomerRiskV2Body 客户风险标签查询响应体（v2）
type GetCustomerRiskV2Body struct {
	TagCode string `json:"tagCode"`
	TagName string `json:"tagName"`
}

// LatestUserRiskTagRequest 最新用户风险标签查询请求。
type LatestUserRiskTagRequest struct {
	Phone string `json:"phone"`
}

// LatestSMSSignatureRequest 最新短信签名查询请求。
type LatestSMSSignatureRequest struct {
	Phone string `json:"phone"`
}

// LatestSMSSignatureResponse 最新短信签名查询响应。
type LatestSMSSignatureResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Body    LatestSMSSignatureBody `json:"body"`
}

// LatestSMSSignatureBody 最新短信签名查询响应体。
type LatestSMSSignatureBody struct {
	SMSSignature string `json:"sms_signature"`
}

// LatestUserRiskTagResponse 最新用户风险标签查询响应。
type LatestUserRiskTagResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Body    *LatestUserRiskTagBody `json:"body"`
}

// LatestUserRiskTagBody 最新用户风险标签详情。
type LatestUserRiskTagBody struct {
	ID        int64  `json:"id"`
	UserID    string `json:"user_id"`
	Phone     string `json:"phone"`
	TagLevel  string `json:"tag_level"`
	TagCode   string `json:"tag_code"`
	TagName   string `json:"tag_name"`
	TagSource string `json:"tag_source"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// IndustryQueryResponse 行业信息查询响应
type IndustryQueryResponse struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Body    IndustryQueryBody `json:"body"`
}

// IndustryQueryBody 行业信息查询响应体
type IndustryQueryBody struct {
	IndustryRiskGrade     string `json:"industry_risk_grade"`
	IndCate1              string `json:"ind_cate1"`
	IndCate1Name          string `json:"ind_cate1_name"`
	IndCate2              string `json:"ind_cate2"`
	IndCate2Name          string `json:"ind_cate2_name"`
	BusType               string `json:"bus_type"`
	BusTypeName           string `json:"bus_type_name"`
	OccupationalRiskGrade string `json:"occupational_risk_grade"`
}

// QuerySignRequest 短信签名查询请求
type QuerySignRequest struct {
	ProductNo string `json:"product_no"`
	PayScene  int    `json:"pay_scene"`
}

// QuerySignResponse 短信签名查询响应
type QuerySignResponse struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Body    QuerySignBody `json:"body"`
}

// QuerySignBody 短信签名查询响应体
type QuerySignBody struct {
	Signature string `json:"signature"`
}

// SMSignOptionsRequest 短信签名选项请求
type SMSignOptionsRequest struct {
	Platform   string `json:"platform"`
	ProductTag int    `json:"product_tag"`
}

// SMSignOptionsResponse 短信签名选项响应
type SMSignOptionsResponse struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Body    []SMSignOptionDTO `json:"body"`
}

// SMSignOptionDTO 短信签名选项
type SMSignOptionDTO struct {
	Enable bool   `json:"enable"`
	ID     int64  `json:"id"`
	Key    string `json:"key"`
	Name   string `json:"name"`
}

// SMSTemplateSelfIndexRequest 自建短信模板列表请求
type SMSTemplateSelfIndexRequest struct {
	ApplicationScopes []string `json:"application_scopes"`
	ProductTag        int      `json:"productTag"`
	PageSize          int      `json:"pageSize"`
}

// SMSTemplateSelfIndexResponse 自建短信模板列表响应
type SMSTemplateSelfIndexResponse struct {
	Code    int                      `json:"code"`
	Message string                   `json:"message"`
	Body    SMSTemplateSelfIndexBody `json:"body"`
}

// SMSTemplateSelfIndexBody 自建短信模板列表响应体
type SMSTemplateSelfIndexBody struct {
	List       []SMSTemplateSelfItem `json:"list"`
	Pagination map[string]any        `json:"pagination"`
}

// SMSTemplateSelfItem 自建短信模板项
type SMSTemplateSelfItem struct {
	ID                int64    `json:"id"`
	Name              string   `json:"name"`
	Type              string   `json:"type"`
	Content           string   `json:"content"`
	Enable            bool     `json:"enable"`
	Mark              string   `json:"mark"`
	CreatorID         int64    `json:"creator_id"`
	CreatedAt         string   `json:"created_at"`
	UpdaterID         int64    `json:"updater_id"`
	UpdatedAt         string   `json:"updated_at"`
	OriginURL         string   `json:"origin_url"`
	ShortURLDomain    string   `json:"short_url_domain"`
	IsReported        bool     `json:"is_reported"`
	ProductTag        int      `json:"product_tag"`
	ApplicationScopes []string `json:"application_scopes"`
	TypeCN            string   `json:"type_cn"`
	CreatorCN         string   `json:"creator_cn"`
	UpdaterCN         string   `json:"updater_cn"`
}

// SMSInsurancePlaceholderQueryRequest 短信占位符查询请求
type SMSInsurancePlaceholderQueryRequest struct {
	SMSSign       string   `json:"sms_sign"`
	PolicyNo      string   `json:"policy_no"`
	OutTradeNo    string   `json:"out_trade_no"`
	PhoneNumber   string   `json:"phone_number"`
	TemplateID    int64    `json:"template_id"`
	PolicyNos     []string `json:"policy_nos"`      // 保单号列表（多保单模式，与单保单模式互斥）
	CycleOrderNos []string `json:"cycle_order_nos"` // 周期订单号列表（多保单模式，与单保单模式互斥）
}

// SMSInsurancePlaceholderQueryResponse 短信占位符查询响应
type SMSInsurancePlaceholderQueryResponse struct {
	Code    int                              `json:"code"`
	Message string                           `json:"message"`
	Body    SMSInsurancePlaceholderQueryBody `json:"body"`
}

// SMSInsurancePlaceholderQueryBody 短信占位符查询响应体
type SMSInsurancePlaceholderQueryBody struct {
	Items  []SMSPlaceholderItem `json:"items"`
	Source string               `json:"source"`
}

// SMSPlaceholderItem 占位符项
type SMSPlaceholderItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// SMSInsuranceSendRequest 保险短信发送请求
type SMSInsuranceSendRequest struct {
	SMSSign     string               `json:"sms_sign"`
	PolicyNo    string               `json:"policy_no"`
	OutTradeNo  string               `json:"out_trade_no"`
	PhoneNumber string               `json:"phone_number"`
	TemplateID  int64                `json:"template_id"`
	Params      []SMSPlaceholderItem `json:"params"`
	Source      string               `json:"source"`
}

// SMSInsuranceSendResponse 保险短信发送响应
type SMSInsuranceSendResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// SMSSendExistRequest 查询短信是否已发送请求
type SMSSendExistRequest struct {
	PhoneNumber string `json:"phone_number"`
	TemplateID  int64  `json:"template_id"`
}

// SMSSendExistResponse 查询短信是否已发送响应
type SMSSendExistResponse struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Body    SMSSendExistBody `json:"body"`
}

// SMSSendExistBody 查询短信是否已发送响应体
type SMSSendExistBody struct {
	SentIn10Min bool `json:"sent_in_10_min"`
	SentIn1Day  bool `json:"sent_in_1_day"`
}

// SmsSendBatchSaveRequest 批量发送短信保存请求
// 对应 management-be-go /api/vip/sms_send_batch/save 入参
type SmsSendBatchSaveRequest struct {
	ID               int64                    `json:"id"`
	Name             string                   `json:"name"`          // 任务名称
	SendPlatform     string                   `json:"send_platform"` // 发送平台
	IsCustomize      bool                     `json:"is_customize"`  // 是否为自定义内容
	SmsSignID        int64                    `json:"sms_sign_id"`   // 短信签名ID
	TemplateID       int64                    `json:"template_id"`   // 模板ID
	SmsType          string                   `json:"sms_type"`      // 短信类型
	Content          string                   `json:"content"`       // 短信内容
	SendTime         *string                  `json:"send_time"`     // 发送时间（立即发送时传null）
	PhoneNumbers     []string                 `json:"phone_numbers"` // 手机号列表
	OriginURL        string                   `json:"origin_url"`
	ShortURLDomain   string                   `json:"short_url_domain"`
	ProductTag       int8                     `json:"product_tag"`
	MediaServiceID   string                   `json:"media_service_id"`
	MediaTemplateID  string                   `json:"media_template_id"`
	Params           map[string]string        `json:"params"`
	DeliveryPlatform string                   `json:"delivery_platform"`
	SmsSendGroup     int64                    `json:"sms_send_group"`
	CompanyPaidID    []int64                  `json:"company_paid_id"`
	Title            string                   `json:"title"`
	Extra            SmsSendBatchSaveReqExtra `json:"extra"`
}

// SmsSendBatchSaveReqExtra 批量发送短信扩展参数
type SmsSendBatchSaveReqExtra struct {
	ExpandContent    string `json:"expand_content"`     // 扩展短信内容
	ExpandTemplateID int64  `json:"expand_template_id"` // 扩展模板ID
	ExpandSmsType    string `json:"expand_sms_type"`    // 扩展短信类型
}

// SmsSendBatchSaveResponse 批量发送短信保存响应
type SmsSendBatchSaveResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MilkTeaRole 奶茶用户角色枚举
type MilkTeaRole string

const (
	MilkTeaRoleCustomerService         MilkTeaRole = "customer_service"          // 外包客服
	MilkTeaRoleCustomerServiceOfficial MilkTeaRole = "customer_service_official" // 正式客服
)

// CreateUserRequest 创建用户请求 (调用奶茶 management-be-go /user/create)
type CreateUserRequest struct {
	Name        string      `json:"name"`
	PhoneNumber string      `json:"phone_number"`
	Email       string      `json:"email"`
	Password    string      `json:"password,omitempty"`
	Role        MilkTeaRole `json:"role"`
	KefuLevel   int         `json:"kefu_level"`
	Pages       []int       `json:"pages"`
	IsValid     bool        `json:"is_valid"` // 是否可用
}

// CreateUserResponse 创建用户响应
type CreateUserResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// IndexUserRequest 查询用户列表请求 (调用奶茶 management-be-go /user/index)
type IndexUserRequest struct {
	Current  int      `json:"current"`
	PageSize int      `json:"page_size"`
	Emails   []string `json:"emails"`
	Name     string   `json:"name"`
	IsValid  *int     `json:"is_valid" structs:"is_valid"` // 是否有效，用于查询过滤
}

// IndexUserResponse 查询用户列表响应
type IndexUserResponse struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Body    IndexUserBody `json:"body"`
}

// IndexUserBody 用户列表响应体
type IndexUserBody struct {
	List       []IndexUserItem `json:"list"`
	Pagination PaginationInfo  `json:"pagination"`
}

// VisibleProductIDs 可见产品ID（按品牌）
type VisibleProductIDs struct {
	IsAll bool    `json:"isAll"`
	IDs   []int64 `json:"ids"`
}

// VisibleProducts 可见产品配置
type VisibleProducts struct {
	Vivo   VisibleProductIDs `json:"vivo"`
	Oppo   VisibleProductIDs `json:"oppo"`
	Huawei VisibleProductIDs `json:"huawei"`
	Xiaomi VisibleProductIDs `json:"xiaomi"`
	Honor  VisibleProductIDs `json:"honor"`
}

// IndexUserItem 用户列表项 (与 management-be-go resp.IndexUserItem 对齐)
type IndexUserItem struct {
	ID                         int64           `json:"id"`
	Name                       string          `json:"name"`
	Role                       string          `json:"role"`
	KefuLevel                  int             `json:"kefu_level"`
	Email                      string          `json:"email"`
	PhoneNumber                string          `json:"phone_number"`
	Pages                      []int           `json:"pages"`
	IsValid                    bool            `json:"is_valid"`
	IsAllProductsVisible       bool            `json:"is_all_products_visible"`
	IsAllChannelsVisible       bool            `json:"is_all_channels_visible"`
	IsAllPageVisible           bool            `json:"is_all_page_visible"`
	Channels                   []string        `json:"channels"`
	IsConfigAdx                bool            `json:"is_config_adx"`
	IsCommission               bool            `json:"is_commission"`
	IsDailyDataVisible         bool            `json:"is_daily_data_visible"`
	VisibleProducts            VisibleProducts `json:"visible_products"`
	VisibleProductIDs          []int           `json:"visible_product_ids"`
	CanAssignCompany           bool            `json:"can_assign_company"`
	IsAllCompanyVisible        bool            `json:"is_all_company_visible"`
	VisibleCompanyIDs          []int           `json:"visible_company_ids"`
	Moor7Key                   string          `json:"moor7_key"`
	CompanyCategory            []int           `json:"company_category"`
	CompanyGroupIsolateIDs     []int           `json:"company_group_isolate_ids"`
	KefuCompanyGroupIsolateIDs []int           `json:"kefu_company_group_isolate_ids"`
	IsCustomerManager          int             `json:"is_customer_manager"`
}

// ToEditUserRequest 将 IndexUserItem 转换为 EditUserRequest，保留所有原有字段。
// 调用方只需覆盖需要修改的字段（如 Name、PhoneNumber、KefuLevel 等），
// 避免 EditUser 接口因缺失字段而用零值覆盖原有数据。
func (m *IndexUserItem) ToEditUserRequest() EditUserRequest {
	return EditUserRequest{
		UserID:                     m.ID,
		Name:                       m.Name,
		PhoneNumber:                m.PhoneNumber,
		Email:                      m.Email,
		Role:                       MilkTeaRole(m.Role),
		KefuLevel:                  m.KefuLevel,
		IsValid:                    m.IsValid,
		Pages:                      m.Pages,
		IsAllProductsVisible:       m.IsAllProductsVisible,
		IsAllChannelsVisible:       m.IsAllChannelsVisible,
		IsAllPageVisible:           m.IsAllPageVisible,
		Channels:                   m.Channels,
		IsConfigAdx:                m.IsConfigAdx,
		IsCommission:               m.IsCommission,
		IsDailyDataVisible:         m.IsDailyDataVisible,
		VisibleProducts:            m.VisibleProducts,
		VisibleProductIDs:          m.VisibleProductIDs,
		CanAssignCompany:           m.CanAssignCompany,
		IsAllCompanyVisible:        m.IsAllCompanyVisible,
		VisibleCompanyIDs:          m.VisibleCompanyIDs,
		Moor7Key:                   m.Moor7Key,
		CompanyCategory:            m.CompanyCategory,
		CompanyGroupIsolateIDs:     m.CompanyGroupIsolateIDs,
		KefuCompanyGroupIsolateIDs: m.KefuCompanyGroupIsolateIDs,
		IsCustomerManager:          m.IsCustomerManager,
	}
}

// PaginationInfo 分页信息
type PaginationInfo struct {
	Current  int `json:"current"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

// EditUserRequest 更新用户请求 (调用奶茶 management-be-go /user/edit)
// 必须传全部字段，否则缺失字段会以零值覆盖原有数据
type EditUserRequest struct {
	UserID                     int64           `json:"user_id"`
	Name                       string          `json:"name"`
	PhoneNumber                string          `json:"phone_number"`
	Email                      string          `json:"email"`
	Password                   string          `json:"password,omitempty"`
	Role                       MilkTeaRole     `json:"role"`
	KefuLevel                  int             `json:"kefu_level"`
	Pages                      []int           `json:"pages"`
	IsValid                    bool            `json:"is_valid"`
	IsAllProductsVisible       bool            `json:"is_all_products_visible"`
	IsAllChannelsVisible       bool            `json:"is_all_channels_visible"`
	IsAllPageVisible           bool            `json:"is_all_page_visible"`
	Channels                   []string        `json:"channels"`
	IsConfigAdx                bool            `json:"is_config_adx"`
	IsCommission               bool            `json:"is_commission"`
	IsDailyDataVisible         bool            `json:"is_daily_data_visible"`
	VisibleProducts            VisibleProducts `json:"visible_products"`
	VisibleProductIDs          []int           `json:"visible_product_ids"`
	CanAssignCompany           bool            `json:"can_assign_company"`
	IsAllCompanyVisible        bool            `json:"is_all_company_visible"`
	VisibleCompanyIDs          []int           `json:"visible_company_ids"`
	Moor7Key                   string          `json:"moor7_key"`
	CompanyCategory            []int           `json:"company_category"`
	CompanyGroupIsolateIDs     []int           `json:"company_group_isolate_ids"`
	KefuCompanyGroupIsolateIDs []int           `json:"kefu_company_group_isolate_ids"`
	IsCustomerManager          int             `json:"is_customer_manager"`
}

// EditUserResponse 更新用户响应
type EditUserResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// BatchCreateUserRequest 批量创建用户请求
type BatchCreateUserRequest struct {
	Users []CreateUserRequest `json:"users"`
}

// BatchCreateUserError 批量创建失败项
type BatchCreateUserError struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// BatchCreateUserData 批量创建响应数据
type BatchCreateUserData struct {
	Total   int                    `json:"total"`
	Success int                    `json:"success"`
	Failed  int                    `json:"failed"`
	Errors  []BatchCreateUserError `json:"errors"`
}

// BatchCreateUserResponse 批量创建用户响应
type BatchCreateUserResponse struct {
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Data    BatchCreateUserData `json:"data"`
}

const (
	// MarkUserRiskTagCallBackTypeCall 通话挂机/话单回调
	MarkUserRiskTagCallBackTypeCall string = "1"
	// MarkUserRiskTagCallBackTypeServiceSummary 服务总结提交触发
	MarkUserRiskTagCallBackTypeServiceSummary string = "2"
)

// MarkUserRiskTagRequest 标记用户风险标签请求（多场景复用）
type MarkUserRiskTagRequest struct {
	CallBackType   string `json:"call_back_type"`
	NumberTrunk    string `json:"number_trunk,omitempty"`
	CustomerNumber string `json:"customer_number,omitempty"`

	//remark
	MainUniqueID string `json:"main_unique_id,omitempty"`
	CallType     string `json:"call_type,omitempty"`
}

// MarkUserRiskTagResponse 标记用户风险标签响应
type MarkUserRiskTagResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// CreateUserRiskTagRequest 创建用户风险标签请求。
type CreateUserRiskTagRequest struct {
	Phone     string `json:"phone"`
	TagLevel  string `json:"tag_level"`
	TagCode   string `json:"tag_code"`
	TagName   string `json:"tag_name"`
	TagSource string `json:"tag_source"`
	Remark    string `json:"remark"`
}

// CreateUserRiskTagResponse 创建用户风险标签响应。
type CreateUserRiskTagResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// EggtartTicketReplyRequest eggtart 工单回复请求（调奶茶系统）
type EggtartTicketReplyRequest struct {
	TicketID  string `json:"ticketId"`
	Content   string `json:"content"`
	AgentName string `json:"agentName"`
	ReplyTime string `json:"replyTime"`
}

// EggtartTicketReplyResponse eggtart 工单回复响应
type EggtartTicketReplyResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// UnsignByPhoneRequest 按手机号解约请求。
type UnsignByPhoneRequest struct {
	Phone  string `json:"phone"`
	Remark string `json:"remark"`
}

// UnsignByPhoneResponse 按手机号解约响应。
type UnsignByPhoneResponse struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (r UnsignByPhoneResponse) MessageText() string {
	if r.Msg != "" {
		return r.Msg
	}
	return r.Message
}

// MarkFaceVerifyPassRequest 通知奶茶人脸验证通过
type MarkFaceVerifyPassRequest struct {
	Email string `json:"email"`
}

// MarkFaceVerifyPassResponse 通知奶茶人脸验证通过响应
type MarkFaceVerifyPassResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// GetCallRecordsByPhoneRequest 查询手机号相关通话记录请求。
type GetCallRecordsByPhoneRequest struct {
	Phone string `json:"phone"`
}

// GetCallRecordsByPhoneResponse 查询手机号相关通话记录响应。
type GetCallRecordsByPhoneResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Body    json.RawMessage `json:"body"`
}

// CallRecordItem 通话记录。
type CallRecordItem struct {
	CallID               string          `json:"call_id"`
	CustomerNumber       string          `json:"customer_number"`
	Duration             int64           `json:"duration"`
	CallType             string          `json:"call_type"`
	GatewayNumber        string          `json:"gateway_number"`
	CallResult           string          `json:"call_result"`
	FirstAgent           string          `json:"first_agent"`
	BelongAgentName      string          `json:"belong_agent_name"`
	TransferAgents       []string        `json:"transfer_agents"`
	StartTime            int64           `json:"start_time"`
	EndTime              int64           `json:"end_time"`
	RecordURL            string          `json:"record_url"`
	SummaryClassifyNames string          `json:"summary_classify_names"`
	SummaryTemplateName  string          `json:"summary_template_name"`
	Remark               string          `json:"remark"`
	SummaryTime          int64           `json:"summary_time"`
	Source               string          `json:"source"`
	CallTranscript       *CallTranscript `json:"call_transcript"`
}

// GetCallTranscriptDetailRequest 查询单通电话转写详情请求。
type GetCallTranscriptDetailRequest struct {
	Source string `json:"source"`
	CallID string `json:"call_id"`
}

// GetCallTranscriptDetailResponse 查询单通电话转写详情响应。
type GetCallTranscriptDetailResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Body    json.RawMessage `json:"body"`
}

// CallTranscriptDetailBody 转写详情响应体。
type CallTranscriptDetailBody struct {
	CallTranscript *CallTranscript `json:"call_transcript"`
}

// GigiDynamicConfigGetPageRequest 动态配置分页查询请求。
type GigiDynamicConfigGetPageRequest struct {
	Current   int    `json:"current"`
	PageSize  int    `json:"pageSize"`
	Category  string `json:"category"`
	ConfigKey string `json:"config_key"`
	Doc       string `json:"doc"`
}

// GigiDynamicConfigGetPageResponse 动态配置分页查询响应。
type GigiDynamicConfigGetPageResponse struct {
	Code    int                          `json:"code"`
	Message string                       `json:"message"`
	Body    GigiDynamicConfigGetPageBody `json:"body"`
}

// GigiDynamicConfigGetPageBody 动态配置分页查询响应体。
type GigiDynamicConfigGetPageBody struct {
	List       []GigiDynamicConfigItem `json:"list"`
	Pagination map[string]any          `json:"pagination"`
}

// GigiDynamicConfigItem 动态配置项。
type GigiDynamicConfigItem struct {
	ID          int    `json:"id"`
	Category    string `json:"category"`
	ConfigKey   string `json:"config_key"`
	ConfigValue string `json:"config_value"`
	ConfigType  string `json:"config_type"`
	Doc         string `json:"doc"`
	Operator    int64  `json:"operator"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	OperatorCn  string `json:"operator_cn"`
}

// CallTranscript 通话转写详情。
type CallTranscript struct {
	ID                  int64            `json:"id"`
	CallID              string           `json:"callId"`
	Source              string           `json:"source"`
	OriginalRecordURL   string           `json:"originalRecordUrl"`
	TransferRecordURL   string           `json:"transferRecordUrl"`
	ConvertTextStatus   int              `json:"convertTextStatus"`
	ConvertTextStatusCN string           `json:"convertTextStatusCn"`
	RecordText          []CallRecordText `json:"recordText"`
	AIAnalysis          map[string]any   `json:"aiAnalysis"`
}

// CallRecordText 单句转写文本。
type CallRecordText struct {
	Seq           int64  `json:"seq"`
	Text          string `json:"text"`
	SpeakerType   int    `json:"speakerType"`
	SpeakerTypeCN string `json:"speakerTypeCn"`
	SpeakerID     int64  `json:"speakerId"`
	Gender        string `json:"gender"`
	GenderCN      string `json:"genderCn"`
	Emotion       string `json:"emotion"`
	EmotionCN     string `json:"emotionCn"`
}
