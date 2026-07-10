package dto

import (
	"bytes"
	"eggtart-backend/internal/model"
	"encoding/json"
	"strings"
	"time"
)

// FlexibleString 兼容前端传字符串或数字的请求字段。
type FlexibleString string

func (s *FlexibleString) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) || len(data) == 0 {
		*s = ""
		return nil
	}

	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*s = FlexibleString(strings.TrimSpace(str))
		return nil
	}

	var num json.Number
	if err := json.Unmarshal(data, &num); err == nil {
		*s = FlexibleString(num.String())
		return nil
	}

	return json.Unmarshal(data, &str)
}

func (s *FlexibleString) UnmarshalText(text []byte) error {
	*s = FlexibleString(strings.TrimSpace(string(text)))
	return nil
}

func (s FlexibleString) String() string {
	return string(s)
}

// WorkbenchCallQuery 查询通话记录参数
type WorkbenchCallQuery struct {
	PageReq
	CustomerPhone string `form:"customerPhone" json:"customerPhone"`
	CallStatus    int    `form:"callStatus" json:"callStatus"` // 过滤通话状态
	StartTime     string `form:"startTime" json:"startTime"`   // 格式: 2006-01-02 15:04:05
	EndTime       string `form:"endTime" json:"endTime"`       // 格式: 2006-01-02 15:04:05
}

// WorkbenchCallFavoriteAddRequest 收藏通话请求
type WorkbenchCallFavoriteAddRequest struct {
	MainID string `json:"mainId"`
}

// WorkbenchCallFavoriteRemoveRequest 取消收藏请求
type WorkbenchCallFavoriteRemoveRequest struct {
	MainID string `json:"mainId"`
}

const (
	WorkbenchCallFavoriteTypeAdd    = 1
	WorkbenchCallFavoriteTypeRemove = 2
)

// WorkbenchCallFavoriteOperateRequest 收藏操作请求
// type: 1=收藏, 2=取消收藏
type WorkbenchCallFavoriteOperateRequest struct {
	MainID string `json:"mainId"`
	Type   int    `json:"type"`
}

// WorkbenchCallFavoriteListQuery 收藏列表分页查询
type WorkbenchCallFavoriteListQuery struct {
	PageReq
}

// WorkbenchCallItem 前端展示的通话记录项
type WorkbenchCallItem struct {
	model.TaskCall
}

// WorkbenchAgentInfo 座席信息（简要）
type WorkbenchAgentInfo struct {
	LastCallTime int64  `json:"lastCallTime"` // unix秒
	LastCallID   string `json:"lastCallId"`
	Status       string `json:"status"`
}

// WorkbenchFindPaymentsRequest 查询订单参数
type WorkbenchFindPaymentsRequest struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Current            int     `json:"current"`
	Page               int     `json:"page"`
	PageSize           int     `json:"pageSize"`
	Total              int     `json:"total"`
	CyclePaymentID     int64   `json:"cycle_payment_id"`
}

// WorkbenchFindPaymentsResponse 查询订单返回体（映射后的分页结构）
type WorkbenchFindPaymentsResponse struct {
	List     []map[string]any `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

// WorkbenchSessionInitRequest 初始化会话请求
type WorkbenchSessionInitRequest struct {
	MainUniqueID   string `json:"mainUniqueId"`
	CustomerNumber string `json:"customerNumber"`
}

// WorkbenchLatestPendingMainIDRequest 最近5分钟待处理通话查询请求
type WorkbenchLatestPendingMainIDRequest struct {
	CustomerNumber string `json:"customerNumber"`
}

// WorkbenchInsuranceIndexRequest 查询保单参数
type WorkbenchInsuranceIndexRequest struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderName   *string `json:"policyholder_name"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Status             *int    `json:"status"`
	Current            int     `json:"current"`
	PageSize           int     `json:"pageSize"`
	Total              int     `json:"total"`
}

// WorkbenchInsuranceIndexResponse 查询保单返回体（映射后的分页结构）
type WorkbenchInsuranceIndexResponse struct {
	List     []map[string]any `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

// WorkbenchIndustryQueryRequest 行业信息查询请求
type WorkbenchIndustryQueryRequest struct {
	Phone string `json:"phone"`
}

// WorkbenchAddRiskRequest 添加风险标签请求
type WorkbenchAddRiskRequest struct {
	MainID        string `json:"mainId"`
	CustomerPhone string `json:"customerPhone"`
	RiskType      string `json:"riskType"`
}

// WorkbenchAddRiskResponse 添加风险标签响应
type WorkbenchAddRiskResponse struct {
	Phones []string `json:"phones"`
	Count  int      `json:"count"`
}

// WorkbenchIndustryQueryResponse 行业信息查询响应
type WorkbenchIndustryQueryResponse struct {
	IndustryRiskGrade     string `json:"industry_risk_grade"`
	IndCate1              string `json:"ind_cate1"`
	IndCate1Name          string `json:"ind_cate1_name"`
	IndCate2              string `json:"ind_cate2"`
	IndCate2Name          string `json:"ind_cate2_name"`
	BusType               string `json:"bus_type"`
	BusTypeName           string `json:"bus_type_name"`
	OccupationalRiskGrade string `json:"occupational_risk_grade"`
}

// WorkbenchCustomerRiskV2Response 客户风险标签查询响应
type WorkbenchCustomerRiskV2Response struct {
	CustomerLevel string `json:"customerLevel"`
	TagCode       string `json:"tagCode"`
	TagName       string `json:"tagName"`
}

// WorkbenchCallHistoryRequest 按 callId 或手机号查询该手机号通话历史
// paramNum: 可能是 callId，也可能是手机号
// mainId: 当 paramNum 不是手机号时，直接使用 mainId 查询
type WorkbenchCallHistoryRequest struct {
	ParamNum string `json:"paramNum"`
	MainID   string `json:"mainId"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

// WorkbenchCallHistoryItem 通话历史展示项
// 部分字段先按固定值返回，后续可按业务数据补齐
type WorkbenchCallHistoryItem struct {
	CallTypeName         string `json:"callTypeName"`         // 呼叫类型
	CallType             int    `json:"callType"`             // 呼叫类型
	CallTime             string `json:"callTime"`             // 通话时间
	CallDuration         int    `json:"callDuration"`         // 通话时长 HH:MM:SS
	AnswerStatus         string `json:"answerStatus"`         // 接听状态
	IncomingPhone        string `json:"incomingPhone"`        // 来电手机号
	AnswerSeat           string `json:"answerSeat"`           // 接听坐席
	TransferSeat         string `json:"transferSeat"`         // 转接坐席
	CustomerPhone        string `json:"customerPhone"`        // 客户手机号
	CallID               string `json:"callId"`               // 通话编号
	MainID               string `json:"mainId"`               // 主通话编号
	Map3Url              string `json:"map3Url"`              // 通话录音URL
	SummaryClassifyNames string `json:"summaryClassifyNames"` // 服务分类
	SummaryTemplateName  string `json:"summaryTemplateName"`  // 服务模板
	Remark               string `json:"remark"`               // 备注
	TrunkNumber          string `json:"trunkNumber" `
}

// WorkbenchCustomerInfoQuery 客户信息查询参数（转发第三方保单接口）
type WorkbenchCustomerInfoQuery struct {
	TradeNo            string  `json:"trade_no"`
	PolicyholderName   *string `json:"policyholder_name"`
	PolicyholderIDCard *string `json:"policyholder_id_card"`
	Status             *int    `json:"status"`
}

// WorkbenchCallPhoneByRealPhoneRequest realPhone 查询 callPhone 请求
type WorkbenchCallPhoneByRealPhoneRequest struct {
	RealPhone string `json:"realPhone"`
}

// WorkbenchCallPhoneByRealPhoneResponse realPhone 查询 callPhone 响应
type WorkbenchCallPhoneByRealPhoneResponse struct {
	CallPhone string `json:"callPhone"`
}

// WorkbenchCustomerSMSRecordRequest 查询短信记录参数
type WorkbenchCustomerSMSRecordRequest struct {
	PhoneNumber      string `json:"phone_number"`
	Page             int    `json:"page"`
	PageSize         int    `json:"page_size"`
	SmsType          string `json:"sms_type"`          // 短信类型：notify-通知类, marketing-营销类, verify_code-验证码, flash-闪信
	SendStatus       *int   `json:"send_status"`       // 发送状态：0-提交失败，1-提交成功，2-发送成功，3-发送失败
	BrokerageCompany string `json:"brokerage_company"` // 经纪公司，调奶茶得传上
}

// WorkbenchCustomerSMSRecordItem 单条短信记录
type WorkbenchCustomerSMSRecordItem struct {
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

// WorkbenchCustomerSMSRecordResponse 短信记录分页结果
type WorkbenchCustomerSMSRecordResponse struct {
	PhoneNumber string                           `json:"phone_number"`
	Total       int64                            `json:"total"`
	SendCount   int64                            `json:"send_count"`
	ReplyCount  int64                            `json:"reply_count"`
	Page        int                              `json:"page"`
	PageSize    int                              `json:"page_size"`
	TotalPages  int                              `json:"total_pages"`
	HasNext     bool                             `json:"has_next"`
	Records     []WorkbenchCustomerSMSRecordItem `json:"records"`
}

// WorkbenchInsuranceBlockUserSaveRequest 屏蔽用户保存请求
// shieldType: phone_number / id_card
type WorkbenchInsuranceBlockUserSaveRequest struct {
	ID          int64    `json:"id"`
	ShieldType  string   `json:"shieldType"`
	PhoneNumber []string `json:"phone_number"`
	IDCard      []string `json:"id_card"`
	BlockTypes  []int    `json:"block_types"`
	Remark      string   `json:"remark"`
}

// WorkbenchInsuranceBlockUserSaveResponse 屏蔽用户保存结果
type WorkbenchInsuranceBlockUserSaveResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// WorkbenchSMSQuerySignRequest 查询短信签名请求
type WorkbenchSMSQuerySignRequest struct {
	ProductNo string `json:"product_no"`
	PayScene  int    `json:"pay_scene"`
}

// WorkbenchSMSQuerySignResponse 查询短信签名响应
type WorkbenchSMSQuerySignResponse struct {
	Signature string `json:"signature"`
}

// WorkbenchSMSSignOptionsRequest 查询短信签名选项请求
type WorkbenchSMSSignOptionsRequest struct {
	Platform   string `json:"platform"`
	ProductTag int    `json:"product_tag"`
}

// WorkbenchSMSSignOptionItem 短信签名选项
type WorkbenchSMSSignOptionItem struct {
	Enable bool   `json:"enable"`
	ID     int64  `json:"id"`
	Key    string `json:"key"`
	Name   string `json:"name"`
}

// WorkbenchSMSSignOptionsResponse 查询短信签名选项响应
type WorkbenchSMSSignOptionsResponse struct {
	Options []WorkbenchSMSSignOptionItem `json:"options"`
}

// WorkbenchSMSTemplateSelfIndexRequest 查询短信模板列表请求
type WorkbenchSMSTemplateSelfIndexRequest struct {
	ApplicationScopes []string `json:"application_scopes"`
	ProductTag        int      `json:"productTag"`
	PageSize          int      `json:"pageSize"`
}

// WorkbenchSMSTemplateSelfTemplateItem 短信模板项
type WorkbenchSMSTemplateSelfTemplateItem struct {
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

// WorkbenchSMSTemplateSelfIndexResponse 查询短信模板列表响应
type WorkbenchSMSTemplateSelfIndexResponse struct {
	List       []WorkbenchSMSTemplateSelfTemplateItem `json:"list"`
	Pagination map[string]any                         `json:"pagination"`
}

// WorkbenchSMSPlaceholderQueryRequest 查询短信占位符请求
type WorkbenchSMSPlaceholderQueryRequest struct {
	SMSSign       string   `json:"sms_sign"`
	PolicyNo      string   `json:"policy_no"`
	OutTradeNo    string   `json:"out_trade_no"`
	PhoneNumber   string   `json:"phone_number"`
	TemplateID    int64    `json:"template_id"`
	PolicyNos     []string `json:"policy_nos"`      // 保单号列表（多保单模式，与单保单模式互斥）
	CycleOrderNos []string `json:"cycle_order_nos"` // 周期订单号列表（多保单模式，与单保单模式互斥）
}

// WorkbenchSMSPlaceholderItem 占位符项
type WorkbenchSMSPlaceholderItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// WorkbenchSMSPlaceholderQueryResponse 查询短信占位符响应
type WorkbenchSMSPlaceholderQueryResponse struct {
	Items  []WorkbenchSMSPlaceholderItem `json:"items"`
	Source string                        `json:"source"`
}

// WorkbenchSMSInsuranceSendRequest 发送保险短信请求
type WorkbenchSMSInsuranceSendRequest struct {
	SMSSign     string                        `json:"sms_sign"`
	PolicyNo    string                        `json:"policy_no"`
	OutTradeNo  string                        `json:"out_trade_no"`
	PhoneNumber string                        `json:"phone_number"`
	TemplateID  int64                         `json:"template_id"`
	Params      []WorkbenchSMSPlaceholderItem `json:"params"`
	Source      string                        `json:"source"`
}

// WorkbenchSMSInsuranceSendResponse 发送保险短信响应
type WorkbenchSMSInsuranceSendResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// WorkbenchSMSSendExistRequest 查询短信是否已发送请求
type WorkbenchSMSSendExistRequest struct {
	PhoneNumber string `json:"phone_number"`
	TemplateID  int64  `json:"template_id"`
}

// WorkbenchSMSSendExistResponse 查询短信是否已发送响应
type WorkbenchSMSSendExistResponse struct {
	SentIn10Min bool `json:"sent_in_10_min"`
	SentIn1Day  bool `json:"sent_in_1_day"`
}

// WorkbenchSmsSendBatchSaveRequest 批量发送短信保存请求
// 透传至奶茶 management-be-go /api/vip/sms_send_batch/save
type WorkbenchSmsSendBatchSaveRequest struct {
	ID               int64                             `json:"id"`
	Name             string                            `json:"name"`          // 任务名称
	SendPlatform     string                            `json:"send_platform"` // 发送平台
	IsCustomize      bool                              `json:"is_customize"`  // 是否为自定义内容
	SmsSignID        int64                             `json:"sms_sign_id"`   // 短信签名ID
	TemplateID       int64                             `json:"template_id"`   // 模板ID
	SmsType          string                            `json:"sms_type"`      // 短信类型
	Content          string                            `json:"content"`       // 短信内容
	SendTime         *string                           `json:"send_time"`     // 发送时间（立即发送时传null）
	PhoneNumbers     []string                          `json:"phone_numbers"` // 手机号列表
	OriginURL        string                            `json:"origin_url"`
	ShortURLDomain   string                            `json:"short_url_domain"`
	ProductTag       int8                              `json:"product_tag"`
	MediaServiceID   string                            `json:"media_service_id"`
	MediaTemplateID  string                            `json:"media_template_id"`
	Params           map[string]string                 `json:"params"`
	DeliveryPlatform string                            `json:"delivery_platform"`
	SmsSendGroup     int64                             `json:"sms_send_group"`
	CompanyPaidID    []int64                           `json:"company_paid_id"`
	Title            string                            `json:"title"`
	Extra            WorkbenchSmsSendBatchSaveReqExtra `json:"extra"`
}

// WorkbenchSmsSendBatchSaveReqExtra 批量发送短信扩展参数
type WorkbenchSmsSendBatchSaveReqExtra struct {
	ExpandContent    string `json:"expand_content"`     // 扩展短信内容
	ExpandTemplateID int64  `json:"expand_template_id"` // 扩展模板ID
	ExpandSmsType    string `json:"expand_sms_type"`    // 扩展短信类型
}

// WorkbenchSmsSendBatchSaveResponse 批量发送短信保存响应
type WorkbenchSmsSendBatchSaveResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// WorkbenchGigiDynamicConfigGetPageRequest 动态配置列表查询请求
// 透传至奶茶 management-be-go /api/vip/gigi_dynamic_config/index
type WorkbenchGigiDynamicConfigGetPageRequest struct {
	Current   int    `json:"current"`
	PageSize  int    `json:"pageSize"`
	Category  string `json:"category"`
	ConfigKey string `json:"config_key"`
	Doc       string `json:"doc"`
}

// WorkbenchGigiDynamicConfigItem 动态配置项
type WorkbenchGigiDynamicConfigItem struct {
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

// WorkbenchGigiDynamicConfigGetPageResponse 动态配置列表查询响应
type WorkbenchGigiDynamicConfigGetPageResponse struct {
	List       []WorkbenchGigiDynamicConfigItem `json:"list"`
	Pagination map[string]any                   `json:"pagination"`
}

// WorkbenchCallPhoneAssociationSaveRequest 保存通话手机号关联请求
// mainId 可选：传则优先使用；不传则按 incomingPhone 反查最新通话 mainId
type WorkbenchCallPhoneAssociationSaveRequest struct {
	MainID        string `json:"mainId"`
	IncomingPhone string `json:"incomingPhone"`
	ProvidedPhone string `json:"providedPhone"`
}

// WorkbenchCallPhoneAssociationSaveResponse 保存通话手机号关联响应
type WorkbenchCallPhoneAssociationSaveResponse struct {
	ID            uint64 `json:"id"`
	MainID        string `json:"mainId"`
	IncomingPhone string `json:"incomingPhone"`
	ProvidedPhone string `json:"providedPhone"`
}

// WorkbenchCallPhoneAssociationUpsertItem 新增/编辑通话手机号关联单项
type WorkbenchCallPhoneAssociationUpsertItem struct {
	MainID           string `json:"mainId"`
	Phone            string `json:"phone"`
	PhoneSource      string `json:"phoneSource"` // incoming_phone / provided_phone
	IsPrimaryContact int8   `json:"isPrimaryContact"`
	ContactDesc      string `json:"contactDesc"`
}

// WorkbenchCallPhoneAssociationUpsertRequest 新增/编辑通话手机号关联请求（批量）
type WorkbenchCallPhoneAssociationUpsertRequest struct {
	MainID        string                                    `json:"mainId"`
	IncomingPhone string                                    `json:"incomingPhone"`
	List          []WorkbenchCallPhoneAssociationUpsertItem `json:"list"`
}

// WorkbenchCallPhoneAssociationUpsertResult 新增/编辑通话手机号关联处理结果
type WorkbenchCallPhoneAssociationUpsertResult struct {
	MainID           string `json:"mainId"`
	Phone            string `json:"phone"`
	PhoneSource      string `json:"phoneSource"`
	IsPrimaryContact int8   `json:"isPrimaryContact"`
	ContactDesc      string `json:"contactDesc"`
	Operation        string `json:"operation"` // created / updated
}

// WorkbenchCallPhoneAssociationUpsertResponse 新增/编辑通话手机号关联响应
type WorkbenchCallPhoneAssociationUpsertResponse struct {
	List         []WorkbenchCallPhoneAssociationUpsertResult `json:"list"`
	DeletedCount int                                         `json:"deletedCount"`
}

// WorkbenchCallPhoneAssociationQueryRequest 查询关联手机号请求
type WorkbenchCallPhoneAssociationQueryRequest struct {
	MainID        string `json:"mainId"`
	IncomingPhone string `json:"incomingPhone"`
}

// WorkbenchCallPhoneAssociationQueryResponse 查询关联手机号响应
type WorkbenchCallPhoneAssociationQueryResponse struct {
	ProvidedPhones []string `json:"providedPhones"`
	MatchBy        string   `json:"matchBy"` // mainId / incomingPhone / none
}

// WorkbenchCallPhoneAssociationQueryAllItem 查询关联手机号全字段单项
type WorkbenchCallPhoneAssociationQueryAllItem struct {
	MainID           string `json:"mainId"`
	Phone            string `json:"phone"`
	PhoneSource      string `json:"phoneSource"` // incoming_phone / provided_phone
	IsPrimaryContact int8   `json:"isPrimaryContact"`
	ContactDesc      string `json:"contactDesc"`
}

// WorkbenchCallPhoneAssociationQueryAllRecord 查询关联手机号原始记录（不去重）
type WorkbenchCallPhoneAssociationQueryAllRecord struct {
	ID                       uint64 `json:"id"`
	MainID                   string `json:"mainId"`
	IncomingPhone            string `json:"incomingPhone"`
	IncomingIsPrimaryContact int8   `json:"incomingIsPrimaryContact"`
	IncomingContactDesc      string `json:"incomingContactDesc"`
	ProvidedPhone            string `json:"providedPhone"`
	ProvidedIsPrimaryContact int8   `json:"providedIsPrimaryContact"`
	ProvidedContactDesc      string `json:"providedContactDesc"`
}

// WorkbenchCallPhoneAssociationQueryAllResponse 查询关联手机号全字段响应
type WorkbenchCallPhoneAssociationQueryAllResponse struct {
	List    []WorkbenchCallPhoneAssociationQueryAllItem   `json:"list"`
	Records []WorkbenchCallPhoneAssociationQueryAllRecord `json:"records"`
	MatchBy string                                        `json:"matchBy"` // mainId / incomingPhone / none
}

// WorkbenchRecordURLRequest 根据主通话ID查询录音URL请求
type WorkbenchRecordURLRequest struct {
	MainID string `json:"mainId"`
}

// WorkbenchRecordURLResponse 根据主通话ID查询录音URL响应
type WorkbenchRecordURLResponse struct {
	MainID    string `json:"mainId"`
	RecordURL string `json:"recordUrl"`
}

// WorkbenchUpgradeTicketRequest 工作台升级工单请求
// 工单来源由当前用户权限决定：有 ticketSource_secondline 权限则为二线升级，否则为一线升级。
type WorkbenchUpgradeTicketRequest struct {
	MainId            string `json:"MainId"`
	PolicyholderPhone string `json:"policyholderPhone"`
	PolicyholderName  string `json:"policyholderName"`
	IsOwner           *bool  `json:"isOwner"`

	Remark        string `json:"remark"`
	CallTime      string `json:"callTime" binding:"required"`
	CallPhone     string `json:"callPhone" binding:"required"`
	UpgradeReason string `json:"upgradeReason" binding:"required"`
}

// WorkbenchCallDataPageRequest 通话数据查询请求
// 时间使用 startTime/endTime；两者都不传时后端默认最近1个月。
type WorkbenchCallDataPageRequest struct {
	PageReq
	DepartmentIDs  []uint `json:"departmentIds"`
	StartTime      string `json:"startTime"`
	EndTime        string `json:"endTime"`
	QuickRangeDays int    `json:"quickRangeDays"`

	CustomerPhone   string         `json:"customerPhone"`
	CallType        int            `json:"callType"` // 1-呼入 2-外呼
	TrunkNumber     string         `json:"trunkNumber"`
	MainID          string         `json:"mainId"`
	CallID          string         `json:"callId"` // 兼容旧字段
	AnswerSeat      FlexibleString `json:"answerSeat" form:"answerSeat"`
	CallStatus      int            `json:"callStatus"` // 1-未接通 2-已接通
	CallResult      string         `json:"callResult"`
	ServiceCategory string         `json:"serviceCategory"`
	RelatedPhone    string         `json:"relatedPhone"`
	TemplateID      string         `json:"templateId" form:"templateId"`
	TemplateIDRaw   string         `json:"template_id" form:"template_id"` // 兼容旧字段
	IsTransfer      *int           `json:"isTransfer" form:"isTransfer"`   // 1-非转接 2-转接
}

// WorkbenchCallDataItem 通话数据列表项
type WorkbenchCallTransferRecordItem struct {
	ID              uint64     `json:"id"`
	MainID          string     `json:"mainId"`
	TransferRound   int        `json:"transferRound"`
	FromCno         string     `json:"fromCno"`
	FromSeatID      string     `json:"fromSeatId"`
	FromSeatName    string     `json:"fromSeatName"`
	ToCno           string     `json:"toCno"`
	ToSeatID        string     `json:"toSeatId"`
	ToSeatName      string     `json:"toSeatName"`
	ClientName      string     `json:"clientName"`
	EventTime       time.Time  `json:"eventTime"`
	StartTimeMillis *time.Time `json:"startTimeMillis"`
	StartTime       *time.Time `json:"startTime"`
	LoginDuration   int        `json:"loginDuration"`
	CustomerNumber  string     `json:"customerNumber"`
	FromCallID      string     `json:"fromCallId"`
	ToCallID        string     `json:"toCallId"`
	Source          string     `json:"source"`
	Action          string     `json:"action"`
	IsValid         int8       `json:"isValid"`
	Extra           string     `json:"extra"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

type WorkbenchCallDataItem struct {
	CallTime            string                            `json:"callTime"`
	CallStartTime       string                            `json:"callStartTime"`
	RingingTime         string                            `json:"ringingTime"`
	ConnectTime         string                            `json:"connectTime"`
	CallEndTime         string                            `json:"callEndTime"`
	CallID              string                            `json:"callId"`
	CallType            int                               `json:"callType"`
	CallTypeName        string                            `json:"callTypeName"`
	CustomerPhone       string                            `json:"customerPhone"`
	TrunkNumber         string                            `json:"trunkNumber"`
	AnswerSeat          string                            `json:"answerSeat"`
	TransferRecord      string                            `json:"transferRecord"`
	TransferRecordList  []WorkbenchCallTransferRecordItem `json:"transferRecordList"`
	FirstNickName       string                            `json:"firstNickName"`
	Nickname            string                            `json:"nickname"`
	CallResult          string                            `json:"callResult"`
	ServiceCategory     string                            `json:"serviceCategory"`
	RelatedPhones       string                            `json:"relatedPhones"`
	SummaryExtendFields string                            `json:"summaryExtendFields"`
	CallDuration        int                               `json:"callDuration"`
	HangupBy            int                               `json:"hangupBy"`
	HangupByDesc        string                            `json:"hangupByDesc"`
	RecordingPlayURL    string                            `json:"recordingPlayUrl"`
	MainID              string                            `json:"mainId"`
}

// WorkbenchInboundCountRequest 进线次数统计请求
type WorkbenchInboundCountRequest struct {
	Phone     string `json:"phone" binding:"required"`
	StartTime string `json:"startTime"` // 格式: 2006-01-02 15:04:05，不传默认一个月前
}

// WorkbenchInboundCountResponse 进线次数统计响应
type WorkbenchInboundCountResponse struct {
	Count int64 `json:"count"`
}

// WorkbenchGetLatestInsuranceSignatureRequest 查询最新保单签名请求
type WorkbenchGetLatestInsuranceSignatureRequest struct {
	PolicyNos     []string `json:"policy_nos"`
	CycleOrderNos []string `json:"cycle_order_nos"`
}

// WorkbenchGetLatestInsuranceSignatureResponse 查询最新保单签名响应
type WorkbenchGetLatestInsuranceSignatureResponse struct {
	SmsSignature string `json:"sms_signature"`
}
