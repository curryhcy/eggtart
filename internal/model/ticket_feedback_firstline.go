package model

import (
	"encoding/json"
	"fmt"
	"time"
)

// TicketFeedbackFirstLine 一线升级工单反馈内容表
type TicketFeedbackFirstLine struct {
	AuditModel

	// 关联工单
	TicketID uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`

	// 主通话ID
	MainID string `json:"main_id" gorm:"column:main_id;type:varchar(64);index:idx_main_id;comment:主通话ID"`

	// 进线信息
	CallTime  *time.Time `json:"call_time" gorm:"type:datetime;not null;comment:进线时间"`
	CallPhone string     `json:"call_phone" gorm:"type:varchar(32);not null;comment:进线号码"`

	// 升级信息
	UpgradeReason string `json:"upgrade_reason" gorm:"type:varchar(255);not null;comment:升级原因"`

	// 关联信息
	RelatedPolicy string `json:"related_policy" gorm:"type:varchar(64);comment:关联保单"`

	// 坐席信息
	SeatName string `json:"seat_name" gorm:"type:varchar(64);not null;comment:接线坐席"`
	SeatID   string `json:"seat_id" gorm:"type:varchar(32);comment:坐席ID"`

	// 备注
	Remark string `json:"remark" gorm:"type:text;comment:自定义备注"`
}

// TableName 指定表名
func (TicketFeedbackFirstLine) TableName() string {
	return "t_ticket_feedback_firstline"
}

// ==================== 实现 Loggable 接口 ====================

// GetBizID 获取业务ID
func (t *TicketFeedbackFirstLine) GetBizID() string {
	return fmt.Sprintf("%d", t.ID)
}

// GetBizNo 获取业务编号（使用关联工单编号）
func (t *TicketFeedbackFirstLine) GetBizNo() string {
	return fmt.Sprintf("%d", t.TicketID)
}

// GetModule 获取业务模块
func (t *TicketFeedbackFirstLine) GetModule() LogModule {
	return LogModuleTicketFeedback
}

// ToJSON 转换为JSON
func (t *TicketFeedbackFirstLine) ToJSON() (string, error) {
	bytes, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("marshal ticket feedback firstline to json failed: %w", err)
	}
	return string(bytes), nil
}
