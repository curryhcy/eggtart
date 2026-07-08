package model

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TicketStatus 工单状态
type TicketStatus int

const (
	// TicketStatusPendingAssign 待分配
	TicketStatusPendingAssign TicketStatus = 1
	// TicketStatusPending 待处理
	TicketStatusPending TicketStatus = 2
	// TicketStatusProcessing 处理中
	TicketStatusProcessing TicketStatus = 3
	// TicketStatusSuspended 挂起中
	TicketStatusSuspended TicketStatus = 4
	// TicketStatusClosed 已关闭
	TicketStatusClosed TicketStatus = 5
	// TicketStatusHandover 待交接
	TicketStatusHandover TicketStatus = 6
)

// TicketResolveTimeliness 解决时效筛选
type TicketResolveTimeliness int

const (
	// TicketResolveTimelinessAbout48H 大约48小时未处理（>=48h，含72h以上）
	TicketResolveTimelinessAbout48H TicketResolveTimeliness = 1
	// TicketResolveTimelinessOver72H 大于72小时未处理（>=72h）
	TicketResolveTimelinessOver72H TicketResolveTimeliness = 2

	TicketResolveTimelinessAbout48Hours = 48
	TicketResolveTimelinessOver72Hours  = 72
)

// ResolveTimelinessStatuses 解决时效筛选适用的工单状态：待处理、处理中
var ResolveTimelinessStatuses = []TicketStatus{
	TicketStatusPending,
	TicketStatusProcessing,
}

// TicketSource 工单来源
type TicketSource int

const (
	// TicketSourceFirstLine 一线升级
	TicketSourceFirstLine TicketSource = 1
	// TicketSourceSystem 系统自动创建
	TicketSourceSystem TicketSource = 2
	// TicketSourceManual 手动创建
	TicketSourceManual TicketSource = 3
	// TicketSourceRefunder 调单
	TicketSourceRefunder TicketSource = 4
	// TicketSourceRobot 机器人
	TicketSourceRobot TicketSource = 5
	// TicketSourceRefundException 退款异常
	TicketSourceRefundException TicketSource = 6
	// TicketSourceSecondLine 二线升级
	TicketSourceSecondLine TicketSource = 7
)

// IsLineUpgradeSource 判断是否为一线/二线升级来源（共享反馈表逻辑）。
func (s TicketSource) IsLineUpgradeSource() bool {
	return s == TicketSourceFirstLine || s == TicketSourceSecondLine
}

// TicketCreateType 工单创建方式
type TicketCreateType int

const (
	// TicketCreateTypeAuto 自动创建
	TicketCreateTypeAuto TicketCreateType = 1
	// TicketCreateTypeManual 手动创建
	TicketCreateTypeManual TicketCreateType = 2
)

// SuspendType 挂起类型
type SuspendType int

const (
	// SuspendTypeNormal 常规挂起
	SuspendTypeNormal SuspendType = 1
	// SuspendTypeAbnormal 保司/系统异常挂起
	SuspendTypeAbnormal SuspendType = 2
)

// Initiator 发起方（两级编码：十位=一级 1内部/2外部，个位=二级细分）。
// 由 DetermineInitiator 根据「工单来源 + 一级分类」自动判定，不应由前端直接传入。
type Initiator int

const (
	// InitiatorInternalFirstLine 内部-一线升级
	InitiatorInternalFirstLine Initiator = 11
	// InitiatorInternalSecondLine 内部-二线升级
	InitiatorInternalSecondLine Initiator = 14
	// InitiatorInternalAI 内部-AI升级
	InitiatorInternalAI Initiator = 12
	// InitiatorInternalOther 内部-其他
	InitiatorInternalOther Initiator = 13
	// InitiatorExternalAI 外部-AI升级
	InitiatorExternalAI Initiator = 21
	// InitiatorExternalEmail 外部-邮件
	InitiatorExternalEmail Initiator = 22
	// InitiatorExternalOther 外部-其他
	InitiatorExternalOther Initiator = 23
)

// Ticket 工单主表
type Ticket struct {
	AuditModel

	// 工单编号: YYYYMMDD + 6位自增序列
	TicketNo string `json:"ticket_no" gorm:"type:varchar(20);not null;uniqueIndex:idx_ticket_no;comment:工单编号"`

	// 业务主体
	BusinessType string `json:"business_type" gorm:"type:varchar(32);not null;comment:业务主体，如车险业务、健康险业务等"`

	// 部门
	DepartCode        string `json:"depart_code" gorm:"column:depart_code;type:varchar(16);comment:部门code"`
	CreatorDepartCode string `json:"creator_depart_code" gorm:"column:creator_depart_code;type:varchar(16);comment:创建人部门code"`

	// 工单来源
	Source TicketSource `json:"source" gorm:"type:tinyint;not null;default:1;comment:工单来源:1-一线升级,2-系统自动创建,3-手动创建,4-调单,5-机器人,6-退款异常,7-二线升级"`

	// 创建方式
	CreateType TicketCreateType `json:"create_type" gorm:"type:tinyint;not null;default:1;comment:创建方式:1-自动创建,2-手动创建"`

	// 处理人
	AssigneeID   uint64 `json:"assignee_id" gorm:"index:idx_assignee;comment:处理人ID"`
	AssigneeName string `json:"assignee_name" gorm:"type:varchar(64);comment:处理人姓名"`

	// 投诉信息
	ComplaintTime  *time.Time `json:"complaint_time" gorm:"type:datetime;comment:投诉时间"`
	ComplaintPhone string     `json:"complaint_phone" gorm:"type:varchar(32);not null;index:idx_complaint_phone;comment:投诉电话"`

	// 投诉来源（存储字典value）
	ComplaintSource string `json:"complaint_source" gorm:"type:varchar(64);comment:投诉来源（字典value）"`

	// 发起方（两级编码:11-内部一线升级,12-内部AI升级,13-内部其他,21-外部AI升级,22-外部邮件,23-外部其他；由 source+category1 自动判定）
	Initiator Initiator `json:"initiator" gorm:"type:tinyint;comment:发起方:11-内部一线升级,12-内部AI升级,13-内部其他,21-外部AI升级,22-外部邮件,23-外部其他"`

	// 投保人信息
	PolicyholderPhone string `json:"policyholder_phone" gorm:"column:policyholder_phone;type:varchar(32);index:idx_policyholder_phone;comment:投保人手机号"`
	PolicyholderName  string `json:"policyholder_name" gorm:"column:policyholder_name;type:varchar(64);comment:投保人姓名"`

	// 服务分类（存储字典value值）
	Category1 string `json:"category_1" gorm:"column:category_1;type:varchar(64);comment:一级分类（字典value）"`
	Category2 string `json:"category_2" gorm:"column:category_2;type:varchar(64);comment:二级分类（字典value）"`

	// 优先级（由一级分类自动判定）
	PriorityLevel int `json:"priority_level" gorm:"column:priority_level;type:tinyint;not null;default:1;comment:优先级:1-普通,2-紧急,3-特急（预留扩展，未来可增加0-极低或4-紧急）"`

	// 收藏：0-否 1-是
	Collection int `json:"collection" gorm:"column:collection;type:tinyint;not null;default:0;comment:收藏:0-否,1-是"`

	// 工单状态
	Status TicketStatus `json:"status" gorm:"type:tinyint;not null;default:1;index:idx_status;comment:工单状态:1-待分配,2-待处理,3-处理中,4-挂起中,5-已关闭,6-待交接"`

	// 挂起信息
	SuspendType   SuspendType `json:"suspend_type" gorm:"type:tinyint;comment:挂起类型:1-常规挂起,2-异常挂起"`
	SuspendReason string      `json:"suspend_reason" gorm:"type:varchar(255);comment:挂起原因"`
	SuspendTime   *time.Time  `json:"suspend_time" gorm:"type:datetime;comment:挂起时间"`
	ResumeTime    *time.Time  `json:"resume_time" gorm:"type:datetime;comment:恢复时间"`

	// 关闭信息
	CloseReason  string     `json:"close_reason" gorm:"type:varchar(255);comment:关闭原因"`
	CloseTime    *time.Time `json:"close_time" gorm:"type:datetime;comment:关闭时间"`
	Satisfaction int        `json:"satisfaction" gorm:"type:tinyint;comment:满意度:1-5星"`

	// 时间统计
	FirstAssignTime *time.Time `json:"first_assign_time" gorm:"type:datetime;comment:首次分配时间"`
	FirstHandleTime *time.Time `json:"first_handle_time" gorm:"type:datetime;comment:首次处理时间"`
	HandleDuration  int        `json:"handle_duration" gorm:"comment:处理时长(秒)"`
	SuspendDuration int        `json:"suspend_duration" gorm:"comment:挂起时长(秒)"`

	// SLA
	SlaApplicable bool `json:"sla_applicable" gorm:"column:sla_applicable;type:tinyint(1);not null;default:0;comment:是否纳入新SLA流程"`

	// 备注
	Remark string `json:"remark" gorm:"type:text;comment:备注"`

	// HandoverReason 交接原因（仅写入操作日志，不落库）
	HandoverReason string `json:"handover_reason" gorm:"-"`

	// ActivateRemark 激活备注（仅写入操作日志，不落库）
	ActivateRemark string `json:"activate_remark" gorm:"-"`
}

// TableName 指定表名
func (Ticket) TableName() string {
	return "t_ticket"
}

// IsClosed 检查工单是否已关闭
func (t *Ticket) IsClosed() bool {
	return t.Status == TicketStatusClosed
}

// CanAssign 检查工单是否可以被分配
func (t *Ticket) CanAssign() bool {
	return !t.IsClosed()
}

// CanSuspend 检查工单是否可以挂起
func (t *Ticket) CanSuspend() bool {
	return t.Status == TicketStatusPending || t.Status == TicketStatusProcessing
}

// CanHandover 检查工单是否可改为待交接
func (t *Ticket) CanHandover() bool {
	return t.Status == TicketStatusPending ||
		t.Status == TicketStatusProcessing ||
		t.Status == TicketStatusSuspended
}

// CanActivate 检查工单是否可激活（已关闭且有处理人）
func (t *Ticket) CanActivate() bool {
	return t.Status == TicketStatusClosed && t.AssigneeID > 0
}

// CanResume 检查工单是否可以恢复
func (t *Ticket) CanResume() bool {
	return t.Status == TicketStatusSuspended
}

// CanClose 检查工单是否可以关闭
func (t *Ticket) CanClose() bool {
	return t.Status == TicketStatusPendingAssign ||
		t.Status == TicketStatusPending ||
		t.Status == TicketStatusProcessing || t.Status == TicketStatusHandover
}

// DepartCodeFromDepartmentID 部门 ID 转 depart_code（与 callDataPage、工单列表筛选一致）
func DepartCodeFromDepartmentID(departmentID uint) string {
	if departmentID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(departmentID), 10)
}

// GetStatusName 获取状态名称
func (s TicketStatus) GetStatusName() string {
	switch s {
	case TicketStatusPendingAssign:
		return "待分配"
	case TicketStatusPending:
		return "待处理"
	case TicketStatusProcessing:
		return "处理中"
	case TicketStatusSuspended:
		return "挂起中"
	case TicketStatusClosed:
		return "已关闭"
	case TicketStatusHandover:
		return "待交接"
	default:
		return StringUnknown
	}
}

// GetSourceName 获取来源名称
func (s TicketSource) GetSourceName() string {
	switch s {
	case TicketSourceFirstLine:
		return "一线升级"
	case TicketSourceSecondLine:
		return "二线升级"
	case TicketSourceSystem:
		return "系统自动创建"
	case TicketSourceManual:
		return "手动创建"
	case TicketSourceRefunder:
		return "调单"
	case TicketSourceRobot:
		return "机器人"
	case TicketSourceRefundException:
		return "退款异常"
	default:
		return StringUnknown
	}
}

// GetSuspendTypeName 获取挂起类型名称
func (s SuspendType) GetSuspendTypeName() string {
	switch s {
	case SuspendTypeNormal:
		return "常规挂起"
	case SuspendTypeAbnormal:
		return "保司/系统异常挂起"
	default:
		return StringUnknown
	}
}

// GetInitiatorName 获取发起方（二级）全名
func (i Initiator) GetInitiatorName() string {
	switch i {
	case InitiatorInternalFirstLine:
		return "内部-一线升级"
	case InitiatorInternalSecondLine:
		return "内部-二线升级"
	case InitiatorInternalAI:
		return "内部-AI升级"
	case InitiatorInternalOther:
		return "内部-其他"
	case InitiatorExternalAI:
		return "外部-AI升级"
	case InitiatorExternalEmail:
		return "外部-邮件"
	case InitiatorExternalOther:
		return "外部-其他"
	default:
		return StringUnknown
	}
}

const (
	// initiatorLevelDivisor 发起方编码由一级(十位)与二级(个位)组成：编码 = 一级*initiatorLevelDivisor + 二级。
	initiatorLevelDivisor = 10
	// initiatorLevel1Internal 一级编码：内部
	initiatorLevel1Internal = 1
	// initiatorLevel1External 一级编码：外部
	initiatorLevel1External = 2
)

// Level1 返回发起方一级编码（initiatorLevel1Internal-内部，initiatorLevel1External-外部）。
func (i Initiator) Level1() int {
	return int(i) / initiatorLevelDivisor
}

// GetInitiatorLevel1Name 获取发起方一级名称（内部/外部）。
func (i Initiator) GetInitiatorLevel1Name() string {
	switch i.Level1() {
	case initiatorLevel1Internal:
		return "内部"
	case initiatorLevel1External:
		return "外部"
	default:
		return StringUnknown
	}
}

// initiatorAICategoryValues 触发「内部-AI升级」的一级分类集合（字典 value）。
var initiatorAICategoryValues = map[string]struct{}{
	"official_call":        {},
	"refund_err":           {},
	"ai_question_callback": {},
}

// DetermineInitiator 按「3.3 完整枚举判定规则」由工单来源与一级分类计算发起方：
//  1. 一线升级 → 内部-一线升级
//  2. 二线升级 → 内部-二线升级
//  3. 机器人   → 外部-AI升级
//  4. 调单     → 外部-邮件
//  5. 其余来源且 category1 命中 AI 升级集合 → 内部-AI升级
//  6. 系统/手动创建（category1 未命中集合）→ 内部-其他
//  7. 兜底 → 外部-其他
func DetermineInitiator(source TicketSource, category1 string) Initiator {
	// 规则1：一线升级 → 内部-一线升级
	if source == TicketSourceFirstLine {
		return InitiatorInternalFirstLine
	}
	// 规则2：二线升级 → 内部-二线升级
	if source == TicketSourceSecondLine {
		return InitiatorInternalSecondLine
	}
	// 规则3：机器人 → 外部-AI升级
	if source == TicketSourceRobot {
		return InitiatorExternalAI
	}
	// 规则4：调单（调单邮件）→ 外部-邮件
	if source == TicketSourceRefunder {
		return InitiatorExternalEmail
	}
	// 规则5：其余来源且 category1 命中 AI 升级集合 → 内部-AI升级
	if _, ok := initiatorAICategoryValues[strings.TrimSpace(category1)]; ok {
		return InitiatorInternalAI
	}
	// 规则6：系统/手动创建（命中集合的已被规则5拦截）→ 内部-其他
	if source == TicketSourceSystem || source == TicketSourceManual {
		return InitiatorInternalOther
	}
	// 规则7：兜底 → 外部-其他
	return InitiatorExternalOther
}

// ==================== 实现 Loggable 接口 ====================

// GetBizID 获取业务ID
func (t *Ticket) GetBizID() string {
	return fmt.Sprintf("%d", t.ID)
}

// GetBizNo 获取业务编号
func (t *Ticket) GetBizNo() string {
	return t.TicketNo
}

// GetModule 获取业务模块
func (t *Ticket) GetModule() LogModule {
	return LogModuleTicket
}

// ToJSON 转换为JSON
func (t *Ticket) ToJSON() (string, error) {
	bytes, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("marshal ticket to json failed: %w", err)
	}
	return string(bytes), nil
}
