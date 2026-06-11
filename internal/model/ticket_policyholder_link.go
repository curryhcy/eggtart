package model

import (
	"encoding/json"
	"fmt"
)

// TicketPolicyholderLinkType 工单关联投保人类型
type TicketPolicyholderLinkType int

const (
	// TicketPolicyholderLinkTypePhone 手机号
	TicketPolicyholderLinkTypePhone TicketPolicyholderLinkType = 1
	// TicketPolicyholderLinkTypeIDCard 身份证号
	TicketPolicyholderLinkTypeIDCard TicketPolicyholderLinkType = 2
)

// TicketPolicyholderLink 工单关联投保人（仅存关联键；年龄/标签等展示数据查询时调第三方接口）
type TicketPolicyholderLink struct {
	AuditModel

	TicketID          uint64                     `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`
	LinkType          TicketPolicyholderLinkType `json:"link_type" gorm:"type:tinyint;not null;comment:关联类型:1-手机号,2-身份证号"`
	LinkValue         string                     `json:"link_value" gorm:"type:varchar(64);not null;comment:关联输入值"`
	PolicyholderPhone string                     `json:"policyholder_phone" gorm:"column:policyholder_phone;type:varchar(32);comment:关联解析-投保人手机号(调保单/客户接口)"`
	PolicyholderName  string                     `json:"policyholder_name" gorm:"column:policyholder_name;type:varchar(64);comment:关联解析-投保人姓名(列表展示)"`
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
