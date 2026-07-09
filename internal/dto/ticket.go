package dto

import (
	"time"
)

// CreateTicketReq 创建工单请求
type CreateTicketReq struct {
	BusinessType    string `json:"businessType"`
	Source          int    `json:"source" binding:"required"`
	CreateType      int    `json:"createType" binding:"required,oneof=1 2"`
	ComplaintTime   string `json:"complaintTime"` // 格式：2006-01-02 15:04:05
	ComplaintPhone  string `json:"complaintPhone"`
	ComplaintSource string `json:"complaintSource"` // 投诉来源（字典value）
	Category1       string `json:"category1"`
	Category2       string `json:"category2"`
	Remark          string `json:"remark"`

	// 一线升级专用字段
	MainID            string `json:"mainId"`        // 主通话ID
	CallTime          string `json:"callTime"`      // source=1时必填
	CallPhone         string `json:"callPhone"`     // source=1时必填
	UpgradeReason     string `json:"upgradeReason"` // source=1时必填
	RelatedPolicy     string `json:"relatedPolicy"`
	SeatName          string `json:"seatName"` // source=1时必填
	SeatID            string `json:"seatId"`
	PolicyholderPhone string `json:"policyholderPhone"`
	PolicyholderName  string `json:"policyholderName"`

	// 其他来源字段
	FeedbackContent string `json:"feedbackContent"` // source!=1时必填

	// 处理人信息（可选）
	AssigneeID uint64 `json:"assigneeId"` // 指定处理人ID
}

// CreateTicketResp 创建工单响应
type CreateTicketResp struct {
	TicketID          uint64               `json:"ticketId"`
	TicketNo          string               `json:"ticketNo"`
	BusinessType      string               `json:"businessType"`
	Source            int                  `json:"source"`
	SourceName        string               `json:"sourceName"`
	CreateType        int                  `json:"createType"`
	CreateTypeName    string               `json:"createTypeName"`
	Status            int                  `json:"status"`
	StatusName        string               `json:"statusName"`
	ComplaintTime     string               `json:"complaintTime"`
	ComplaintPhone    string               `json:"complaintPhone"`
	ComplaintSource   string               `json:"complaintSource"`
	Initiator         int                  `json:"initiator"`
	InitiatorName     string               `json:"initiatorName"`
	Category1         string               `json:"category1"`
	Category2         string               `json:"category2"`
	PriorityLevel     int                  `json:"priorityLevel"`
	PriorityLevelName string               `json:"priorityLevelName"`
	Remark            string               `json:"remark"`
	CreatedBy         string               `json:"createdBy"`
	CreatorID         uint64               `json:"creatorId"`
	CreatedAt         string               `json:"createdAt"`
	UpdatedAt         string               `json:"updatedAt"`
	FeedbackList      []TicketFeedbackItem `json:"feedbackList"`
	FeedbackContent   string               `json:"feedbackContent,omitempty"`
}

// CheckTicketExistReq 查询工单是否存在请求
type CheckTicketExistReq struct {
	ComplaintPhone string `form:"complaintPhone" binding:"required"`
}

// CheckTicketExistResp 查询工单是否存在响应
type CheckTicketExistResp struct {
	Exist      bool   `json:"exist"`
	TicketID   uint64 `json:"ticketId,omitempty"`
	TicketNo   string `json:"ticketNo,omitempty"`
	Status     int    `json:"status,omitempty"`
	StatusName string `json:"statusName,omitempty"`
}

// TicketListReq 工单列表请求
type TicketListReq struct {
	PageReq
	TicketNo             string   `form:"ticketNo"`
	ComplaintPhone       string   `form:"complaintPhone"`
	ComplaintTime        string   `form:"complaintTime"` // 格式：2006-01-02 15:04:05
	Status               int      `form:"status"`
	StatusList           []int    `form:"statusList[]"` // 状态数组，支持多选
	StatusMulti          []int    `form:"statusList"`   // 兼容无[]传参
	AssigneeID           uint64   `form:"assigneeId"`
	AssigneeIDList       []uint64 `form:"assigneeIdList[]"` // 处理人数组，支持多选
	AssigneeMulti        []uint64 `form:"assigneeIdList"`   // 兼容无[]传参
	CreatorIDList        []uint64 `form:"creatorIds[]"`     // 创建人数组，支持多选
	Category1            string   `form:"category1"`
	Category2            string   `form:"category2"`
	Category1List        []string `form:"category1List[]"`    // 一级分类数组，支持多选
	Category1Multi       []string `form:"category1List"`      // 兼容无[]传参
	Category2List        []string `form:"category2List[]"`    // 二级分类数组，支持多选
	Category2Multi       []string `form:"category2List"`      // 兼容无[]传参
	StartTime            string   `form:"startTime"`          // 创建时间范围-开始，格式：2006-01-02
	EndTime              string   `form:"endTime"`            // 创建时间范围-结束，格式：2006-01-02
	UpdatedAtStartTime   string   `form:"updatedAtStartTime"` // 更新时间范围-开始，格式：2006-01-02
	UpdatedAtEndTime     string   `form:"updatedAtEndTime"`   // 更新时间范围-结束，格式：2006-01-02
	Keyword              string   `form:"keyword"`            // 综合查询：投保人手机号/投诉电话/投保人姓名
	PolicyholderPhone    string   `form:"policyholderPhone"`
	PolicyholderName     string   `form:"policyholderName"`
	IsLinked             *int     `form:"isLinked"`              // 是否已关联投保人：1-是 0-否
	BusinessType         string   `form:"businessType"`          // 业务主体
	Source               int      `form:"source"`                // 工单来源
	SourceList           []int    `form:"sourceList[]"`          // 来源数组，支持多选
	SourceMulti          []int    `form:"sourceList"`            // 兼容无[]传参
	ComplaintSource      string   `form:"complaintSource"`       // 投诉来源（字典value）
	ComplaintSourceList  []string `form:"complaintSourceList[]"` // 投诉来源数组，支持多选
	ComplaintSourceMulti []string `form:"complaintSourceList"`   // 兼容无[]传参
	Initiator            int      `form:"initiator"`             // 发起方:1-内部,2-外部
	InitiatorList        []int    `form:"initiatorList[]"`       // 发起方数组，支持多选
	InitiatorMulti       []int    `form:"initiatorList"`         // 兼容无[]传参
	PriorityLevel        int      `form:"priorityLevel"`         // 优先级:1-普通,2-紧急,3-特急
	PriorityLevelList    []int    `form:"priorityLevelList[]"`   // 优先级数组，支持多选
	PriorityLevelMulti   []int    `form:"priorityLevelList"`     // 兼容无[]传参
	DepartmentIDs        []uint   `form:"departmentIds[]" json:"departmentIds"`
	ResolveTimeliness    int      `form:"resolveTimeliness"` // 解决时效：1-大约48小时未处理(>=48h) 2-大于72小时未处理(>=72h)，仅待处理/处理中
	PageSource           string   `form:"pageSource"`        // 页面来源：myticket-我的工单
	IsCollection         int      `form:"isCollection"`      // 是否只返回收藏工单：1-是 0-否
	IsWorkbench          int      `form:"isWorkbench"`       // 是否工作台场景：1-是，排序规则为 优先级>收藏>时间
}

// TicketListResp 工单列表响应
type TicketListResp struct {
	List     []TicketListItem `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

// TicketListItem 工单列表项
type TicketListItem struct {
	TicketID                uint64                `json:"ticketId"`
	TicketNo                string                `json:"ticketNo"`
	BusinessType            string                `json:"businessType"`
	Source                  int                   `json:"source"`
	SourceName              string                `json:"sourceName"`
	Status                  int                   `json:"status"`
	StatusName              string                `json:"statusName"`
	ComplaintTime           string                `json:"complaintTime"` // 投诉时间
	ComplaintPhone          string                `json:"complaintPhone"`
	ComplaintSource         string                `json:"complaintSource"`
	ComplaintSourceLabel    string                `json:"complaintSourceLabel"`
	Initiator               int                   `json:"initiator"`
	InitiatorName           string                `json:"initiatorName"`
	PolicyholderPhone       string                `json:"policyholderPhone"`
	PolicyholderName        string                `json:"policyholderName"`
	IsLinked                bool                  `json:"isLinked"`
	LinkedPolicyholderPhone string                `json:"linkedPolicyholderPhone,omitempty"`
	LinkedPolicyholderName  string                `json:"linkedPolicyholderName,omitempty"`
	Category1               string                `json:"category1"`
	CategoryLabel1          string                `json:"categoryLabel1"`
	Category2               string                `json:"category2"`
	CategoryLabel2          string                `json:"categoryLabel2"`
	PriorityLevel           int                   `json:"priorityLevel"`
	PriorityLevelName       string                `json:"priorityLevelName"`
	Collection              int                   `json:"collection"`
	AssigneeID              uint64                `json:"assigneeId"`
	AssigneeName            string                `json:"assigneeName"`
	CreatedBy               string                `json:"createdBy"`
	CreatorName             string                `json:"creatorName"`
	CreatedAt               string                `json:"createdAt"`
	UpdatedAt               string                `json:"updatedAt"`
	CloseTime               string                `json:"closeTime"`
	LastRecord              *TicketListLastRecord `json:"lastRecord,omitempty"`
	CurrentSlaStatus        string                `json:"currentSlaStatus"`
	OverallSlaStatus        string                `json:"overallSlaStatus"`
}

// TicketListLastRecord 工单列表最近一次工单记录
type TicketListLastRecord struct {
	RecordID   uint64 `json:"recordId"`
	RecordNo   string `json:"recordNo"`
	RecordType int    `json:"recordType"`
	RecordTime string `json:"recordTime"`
	Duration   int    `json:"duration"`
	IsAnswered int    `json:"isAnswered"`
	Remark     string `json:"remark"`
}

// TicketDetailReq 工单详情请求
type TicketDetailReq struct {
	TicketID uint64 `form:"ticketId" binding:"required"`
}

// TicketDetailByMainIDReq 根据主通话ID查询工单详情请求
type TicketDetailByMainIDReq struct {
	MainID string `form:"mainId"`
}

// TicketFeedbackContentItem 催单反馈项
type TicketFeedbackContentItem struct {
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

// TicketDetailResp 工单详情响应
type TicketDetailResp struct {
	TicketID                uint64                       `json:"ticketId"`
	TicketNo                string                       `json:"ticketNo"`
	BusinessType            string                       `json:"businessType"`
	Source                  int                          `json:"source"`
	SourceName              string                       `json:"sourceName"`
	CreateType              int                          `json:"createType"`
	CreateTypeName          string                       `json:"createTypeName"`
	Status                  int                          `json:"status"`
	StatusName              string                       `json:"statusName"`
	ComplaintTime           string                       `json:"complaintTime"`
	ComplaintPhone          string                       `json:"complaintPhone"`
	ComplaintSource         string                       `json:"complaintSource"`
	Initiator               int                          `json:"initiator"`
	InitiatorName           string                       `json:"initiatorName"`
	PolicyholderPhone       string                       `json:"policyholderPhone"`
	PolicyholderName        string                       `json:"policyholderName"`
	LinkedPolicyholderPhone string                       `json:"linkedPolicyholderPhone,omitempty"`
	LinkedPolicyholderName  string                       `json:"linkedPolicyholderName,omitempty"`
	Category1               string                       `json:"category1"`
	CategoryLabel1          string                       `json:"categoryLabel1"`
	Category2               string                       `json:"category2"`
	CategoryLabel2          string                       `json:"categoryLabel2"`
	PriorityLevel           int                          `json:"priorityLevel"`
	PriorityLevelName       string                       `json:"priorityLevelName"`
	Collection              int                          `json:"collection"`
	AssigneeID              uint64                       `json:"assigneeId"`
	AssigneeName            string                       `json:"assigneeName"`
	SuspendType             int                          `json:"suspendType,omitempty"`
	SuspendTypeName         string                       `json:"suspendTypeName,omitempty"`
	SuspendReason           string                       `json:"suspendReason,omitempty"`
	SuspendTime             string                       `json:"suspendTime,omitempty"`
	ResumeTime              string                       `json:"resumeTime,omitempty"`
	CloseReason             string                       `json:"closeReason,omitempty"`
	CloseTime               string                       `json:"closeTime,omitempty"`
	Satisfaction            int                          `json:"satisfaction,omitempty"`
	Remark                  string                       `json:"remark"`
	CreatedBy               string                       `json:"createdBy"`
	CreatorID               uint64                       `json:"creatorId"`
	CreatedAt               string                       `json:"createdAt"`
	UpdatedAt               string                       `json:"updatedAt"`
	FeedbackList            []TicketFeedbackItem         `json:"feedbackList"`
	FeedbackContent         string                       `json:"feedbackContent"`
	FeedbackContents        []TicketFeedbackContentItem  `json:"feedbackContents,omitempty"` // 多条催单内容，仅 Source 非一线/二线升级且有多条时返回
	CurrentSlaStatus        string                       `json:"currentSlaStatus"`
	OverallSlaStatus        string                       `json:"overallSlaStatus"`
	Attachments             []TicketAttachmentDetailItem `json:"attachments,omitempty"`
}

// TicketFeedbackItem 工单反馈项
type TicketFeedbackItem struct {
	FeedbackID          uint64   `json:"feedbackId"`
	MainID              string   `json:"mainId,omitempty"` // 主通话ID
	CallTime            string   `json:"callTime,omitempty"`
	CallPhone           string   `json:"callPhone,omitempty"`
	UpgradeReason       string   `json:"upgradeReason,omitempty"`
	RelatedPolicy       []string `json:"relatedPolicy,omitempty"`
	Remark              string   `json:"remark,omitempty"`              // 服务记录(remark)
	ServiceTemplateName string   `json:"serviceTemplateName,omitempty"` // 服务总结名称
	SeatName            string   `json:"seatName,omitempty"`
	Content             string   `json:"content,omitempty"` // 富文本内容
	CreatedBy           string   `json:"createdBy"`
	CreatedAt           string   `json:"createdAt"`
}

type LinkTicketReq struct {
	TicketID          uint64 `json:"ticketId" binding:"required"`          // 主工单ID
	PolicyholderPhone string `json:"policyholderPhone" binding:"required"` // 投保人手机号
	PolicyholderName  string `json:"policyholderName" binding:"required"`  // 投保人姓名
}

type UnlinkTicketReq struct {
	TicketID uint64 `json:"ticketId" binding:"required"` // 主工单ID
}

// CollectTicketReq 工单收藏操作请求
type CollectTicketReq struct {
	TicketID  uint64 `json:"ticketId" binding:"required"`   // 工单ID
	IsCollect int    `json:"isCollect" binding:"oneof=0 1"` // 是否收藏：1-收藏 0-取消收藏
}

// UpdateTicketReq 修改工单请求
type UpdateTicketReq struct {
	TicketID        uint64 `json:"ticketId" binding:"required"`
	BusinessType    string `json:"businessType"`
	Category1       string `json:"category1"`
	Category2       string `json:"category2"`
	ComplaintSource string `json:"complaintSource"`
	Remark          string `json:"remark"`

	ChangedFields    []string        `json:"changedFields,omitempty"`
	ChangedFieldSet  map[string]bool `json:"-"`
	SubmittedFields  map[string]bool `json:"-"`
	HasChangedFields bool            `json:"-"`
}

// HandoverTicketReq 交接工单请求
type HandoverTicketReq struct {
	TicketID       uint64 `json:"ticketId" binding:"required"`
	HandoverReason string `json:"handoverReason" binding:"required"`
}

// ActivateTicketReq 激活工单请求
type ActivateTicketReq struct {
	TicketID       uint64 `json:"ticketId" binding:"required"`
	ActivateRemark string `json:"activateRemark"`
}

// UrgeTicketReq 催单请求
type UrgeTicketReq struct {
	TicketID uint64 `json:"ticketId" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

// CloseTicketReq 关闭工单请求
type CloseTicketReq struct {
	TicketID     uint64 `json:"ticketId" binding:"required"`
	CloseReason  string `json:"closeReason"`
	Satisfaction int    `json:"satisfaction"` // 1-5
}

// SuspendTicketReq 挂起工单请求
type SuspendTicketReq struct {
	TicketID      uint64 `json:"ticketId" binding:"required"`
	SuspendType   int    `json:"suspendType" binding:"required,oneof=1 2"` // 1-常规挂起 2-异常挂起
	SuspendReason string `json:"suspendReason" binding:"omitempty"`
}

// UnsuspendTicketReq 解除挂起请求
type UnsuspendTicketReq struct {
	TicketID uint64 `json:"ticketId" binding:"required"`
}

// ResumeTicketReq 恢复工单请求
type ResumeTicketReq struct {
	TicketID uint64 `json:"ticketId" binding:"required"`
}

// AppendFeedbackReq 追加反馈请求
type AppendFeedbackReq struct {
	TicketID uint64 `json:"ticketId" binding:"required"`

	// 一线升级字段
	MainID        string `json:"mainId"`
	CallTime      string `json:"callTime"`
	CallPhone     string `json:"callPhone"`
	UpgradeReason string `json:"upgradeReason"`
	Category1     string `json:"category1"`
	Category2     string `json:"category2"`
	RelatedPolicy string `json:"relatedPolicy"`
	SeatName      string `json:"seatName"`
	SeatID        string `json:"seatId"`
	Remark        string `json:"remark"`

	// 其他来源字段
	FeedbackContent string `json:"feedbackContent"`
}

// AssignTicketReq 分配工单请求
type AssignTicketReq struct {
	TicketID   uint64 `json:"ticketId" binding:"required"`
	AssigneeID uint64 `json:"assigneeId" binding:"required"`
	Remark     string `json:"remark"`
}

// BatchAssignTicketReq 批量分配工单请求
type BatchAssignTicketReq struct {
	TicketIDs  []uint64 `json:"ticketIds" binding:"required"`
	AssigneeID uint64   `json:"assigneeId" binding:"required"`
	Remark     string   `json:"remark"`
}

// 批量分配方式
const (
	BatchAssignModeEven = 1 // 平均分配
)

// BatchAssignV2TicketReq 批量分配工单请求（v2，支持多坐席与分配方式）
type BatchAssignV2TicketReq struct {
	TicketIDs   []uint64 `json:"ticketIds" binding:"required"`
	AssigneeIDs []uint64 `json:"assigneeIds" binding:"required,min=1"`
	AssignMode  int      `json:"assignMode" binding:"required,oneof=1"`
	Remark      string   `json:"remark"`
}

// BatchAssignTicketResp 批量分配工单响应
type BatchAssignTicketResp struct {
	SuccessCount int `json:"successCount"`
	FailCount    int `json:"failCount"`
}

// TransferTicketReq 转分配工单请求
type TransferTicketReq struct {
	TicketID   uint64 `json:"ticketId" binding:"required"`
	AssigneeID uint64 `json:"assigneeId" binding:"required"`
	Remark     string `json:"remark"`
}

// FormatTime 格式化时间
func FormatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// EggtartTicketReplyReq eggtart 工单回复请求，调用 milktea 系统
type EggtartTicketReplyReq struct {
	TicketID  int64  `json:"ticketId" binding:"required"`
	Content   string `json:"content" binding:"required"`
	AgentName string `json:"agentName"`
	ReplyTime string `json:"replyTime"`
}

// EggtartTicketReplyResp eggtart 工单回复响应
type EggtartTicketReplyResp struct {
	TicketID int64 `json:"ticketId"`
}
