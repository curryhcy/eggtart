package model

import (
	"time"
)

const StringUnknown = "未知"
const StringUnknownModule = "未知模块"

// LogAction 操作类型
type LogAction int

const (
	LogActionCreate LogAction = 1 // 新增
	LogActionUpdate LogAction = 2 // 修改
	LogActionDelete LogAction = 3 // 删除
)

// LogModule 业务模块类型
type LogModule string

const (
	LogModuleTicket                 LogModule = "ticket"                   // 工单管理
	LogModuleTicketFeedback         LogModule = "ticket_feedback"          // 工单反馈
	LogModuleTicketRecord           LogModule = "ticket_record"            // 工单记录
	LogModuleTicketPolicyholderLink LogModule = "ticket_policyholder_link" // 工单关联投保人
	LogModuleTicketAttachment       LogModule = "ticket_attachment"        // 工单附件
	LogModuleUser                   LogModule = "user"                     // 用户管理
	LogModuleRole                   LogModule = "role"                     // 角色管理
	LogModuleDict                   LogModule = "dict"                     // 字典管理
)

// OperationLog 通用操作日志表
type OperationLog struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	// 业务模块
	Module LogModule `json:"module" gorm:"type:varchar(32);not null;index:idx_module;comment:业务模块:ticket-工单,ticket_feedback-反馈,ticket_record-工单记录等"`

	// 操作类型
	Action LogAction `json:"action" gorm:"type:tinyint;not null;index:idx_action;comment:操作类型:1-新增,2-修改,3-删除"`

	// 业务标识
	BizID string `json:"biz_id" gorm:"type:varchar(64);not null;index:idx_biz_id;comment:业务主键ID，如工单ID、反馈ID等"`
	BizNo string `json:"biz_no" gorm:"type:varchar(64);index:idx_biz_no;comment:业务编号，如工单编号（便于查询展示）"`

	// 操作人
	OperatorID   uint64 `json:"operator_id" gorm:"index:idx_operator_created;comment:操作人ID"`
	OperatorName string `json:"operator_name" gorm:"type:varchar(64);comment:操作人姓名"`

	// 数据记录（使用JSON类型存储）
	BeforeData *string `json:"before_data" gorm:"type:json;comment:操作前数据（修改/删除时记录）"`
	AfterData  *string `json:"after_data" gorm:"type:json;comment:操作后数据（新增/修改时记录）"`
	DiffData   *string `json:"diff_data" gorm:"type:json;comment:变更内容差异（仅修改时记录，记录变更的字段）"`

	// 请求信息
	IPAddress     string `json:"ip_address" gorm:"type:varchar(64);comment:操作IP地址"`
	UserAgent     string `json:"user_agent" gorm:"type:varchar(512);comment:浏览器UA"`
	RequestURL    string `json:"request_url" gorm:"type:varchar(255);comment:请求URL"`
	RequestMethod string `json:"request_method" gorm:"type:varchar(10);comment:请求方法:GET/POST/PUT/DELETE"`

	// 执行信息
	ExecuteTime int    `json:"execute_time" gorm:"comment:执行时长(毫秒)"`
	Status      int    `json:"status" gorm:"type:tinyint;default:1;comment:操作状态:0-失败,1-成功"`
	ErrorMsg    string `json:"error_msg" gorm:"type:varchar(500);comment:错误信息"`

	// 操作时间
	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_created_at;comment:操作时间"`
}

// TableName 指定表名
func (OperationLog) TableName() string {
	return "sys_operation_log"
}

// GetActionName 获取操作类型名称
func (a LogAction) GetActionName() string {
	switch a {
	case LogActionCreate:
		return "新增"
	case LogActionUpdate:
		return "修改"
	case LogActionDelete:
		return "删除"
	default:
		return StringUnknown
	}
}

// GetModuleName 获取模块名称
func (m LogModule) GetModuleName() string {
	switch m {
	case LogModuleTicket:
		return "工单管理"
	case LogModuleTicketFeedback:
		return "工单反馈"
	case LogModuleTicketRecord:
		return "工单记录"
	case LogModuleTicketPolicyholderLink:
		return "工单关联投保人"
	case LogModuleTicketAttachment:
		return "工单附件"
	case LogModuleUser:
		return "用户管理"
	case LogModuleRole:
		return "角色管理"
	case LogModuleDict:
		return "字典管理"
	case LogModuleDepartment:
		return "部门管理"
	case LogModulePermission:
		return "权限管理"
	case LogModuleAgentProfile:
		return "坐席档案"
	case LogModuleInternalMsg:
		return "站内消息"
	case LogModuleSummaryTmpl:
		return "服务小结模板"
	case LogModuleSummaryField:
		return "服务小结字段"
	case LogModuleSlaRule:
		return "SLA规则"
	default:
		return StringUnknownModule
	}
}

// Loggable 可记录日志的接口
type Loggable interface {
	GetBizID() string
	GetBizNo() string
	GetModule() LogModule
	ToJSON() (string, error)
}
