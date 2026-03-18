package model

import (
	"time"
)

// TicketFlowAction 工单流转操作类型
type TicketFlowAction int

const (
	TicketFlowActionCreate   TicketFlowAction = 1 // 创建工单
	TicketFlowActionAssign   TicketFlowAction = 2 // 分配工单
	TicketFlowActionTransfer TicketFlowAction = 3 // 转分配
	TicketFlowActionHandle   TicketFlowAction = 4 // 开始处理
	TicketFlowActionSuspend  TicketFlowAction = 5 // 挂起工单
	TicketFlowActionUnsuspend TicketFlowAction = 6 // 解除挂起
	TicketFlowActionResume   TicketFlowAction = 7 // 恢复工单
	TicketFlowActionClose    TicketFlowAction = 8 // 关闭工单
	TicketFlowActionUpdate   TicketFlowAction = 9 // 修改工单
	TicketFlowActionAppend   TicketFlowAction = 10 // 追加反馈
)

// TicketFlow 工单流转记录表
type TicketFlow struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	// 关联工单
	TicketID uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:工单ID"`
	TicketNo string `json:"ticket_no" gorm:"type:varchar(20);not null;index:idx_ticket_no;comment:工单编号"`

	// 操作类型
	Action TicketFlowAction `json:"action" gorm:"type:tinyint;not null;comment:操作类型:1-创建,2-分配,3-转分配,4-开始处理,5-挂起,6-解除挂起,7-恢复,8-关闭,9-修改,10-追加"`

	// 操作前状态
	BeforeStatus TicketStatus `json:"before_status" gorm:"type:tinyint;comment:操作前状态"`

	// 操作后状态
	AfterStatus TicketStatus `json:"after_status" gorm:"type:tinyint;comment:操作后状态"`

	// 操作人
	OperatorID   uint64 `json:"operator_id" gorm:"comment:操作人ID"`
	OperatorName string `json:"operator_name" gorm:"type:varchar(64);comment:操作人姓名"`

	// 处理人变更信息
	OldAssigneeID   uint64 `json:"old_assignee_id" gorm:"comment:原处理人ID"`
	OldAssigneeName string `json:"old_assignee_name" gorm:"type:varchar(64);comment:原处理人姓名"`
	NewAssigneeID   uint64 `json:"new_assignee_id" gorm:"comment:新处理人ID"`
	NewAssigneeName string `json:"new_assignee_name" gorm:"type:varchar(64);comment:新处理人姓名"`

	// 操作内容/备注
	Content string `json:"content" gorm:"type:text;comment:操作内容，如挂起原因、关闭原因等"`

	// 创建时间
	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_created_at;comment:操作时间"`
}

// TableName 指定表名
func (TicketFlow) TableName() string {
	return "t_ticket_flow"
}

// GetActionName 获取操作类型名称
func (a TicketFlowAction) GetActionName() string {
	switch a {
	case TicketFlowActionCreate:
		return "创建工单"
	case TicketFlowActionAssign:
		return "分配工单"
	case TicketFlowActionTransfer:
		return "转分配"
	case TicketFlowActionHandle:
		return "开始处理"
	case TicketFlowActionSuspend:
		return "挂起工单"
	case TicketFlowActionUnsuspend:
		return "解除挂起"
	case TicketFlowActionResume:
		return "恢复工单"
	case TicketFlowActionClose:
		return "关闭工单"
	case TicketFlowActionUpdate:
		return "修改工单"
	case TicketFlowActionAppend:
		return "追加反馈"
	default:
		return "未知操作"
	}
}
