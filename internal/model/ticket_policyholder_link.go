package model

import (
	"encoding/json"
	"fmt"
)

// TicketPolicyholderLink 工单关联投保人
type TicketPolicyholderLink struct {
	AuditModel

	TicketID          uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`
	PolicyholderPhone string `json:"policyholder_phone" gorm:"column:policyholder_phone;type:varchar(32);not null;comment:关联解析-投保人手机号(调保单/客户接口)"`
	PolicyholderName  string `json:"policyholder_name" gorm:"column:policyholder_name;type:varchar(64);not null;comment:关联解析-投保人姓名(列表展示)"`
}

// TableName 指定表名
func (TicketPolicyholderLink) TableName() string {
	return "t_ticket_policyholder_link"
}

// ==================== 实现 Loggable 接口 ====================

// GetBizID 获取业务ID
func (t *TicketPolicyholderLink) GetBizID() string {
	return fmt.Sprintf("%d", t.ID)
}

// GetBizNo 获取业务编号（关联工单ID，便于按工单查询操作日志）
func (t *TicketPolicyholderLink) GetBizNo() string {
	return fmt.Sprintf("%d", t.TicketID)
}

// GetModule 获取业务模块
func (t *TicketPolicyholderLink) GetModule() LogModule {
	return LogModuleTicketPolicyholderLink
}

// ToJSON 转换为JSON
func (t *TicketPolicyholderLink) ToJSON() (string, error) {
	bytes, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("marshal ticket policyholder link to json failed: %w", err)
	}
	return string(bytes), nil
}
