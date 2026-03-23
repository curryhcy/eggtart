package model

import (
	"encoding/json"
	"fmt"
)

// TicketFeedbackText 其他来源工单反馈内容表
type TicketFeedbackText struct {
	AuditModel

	// 关联工单
	TicketID uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`

	// 富文本内容
	Content string `json:"content" gorm:"type:text;not null;comment:富文本内容"`

	// 服务分类（存储字典value值）
	Category1 string `json:"category1" gorm:"column:category_1;type:varchar(64);comment:一级分类（字典value）"`
	Category2 string `json:"category2" gorm:"column:category_2;type:varchar(64);comment:二级分类（字典value）"`
}

// TableName 指定表名
func (TicketFeedbackText) TableName() string {
	return "t_ticket_feedback_text"
}

// ==================== 实现 Loggable 接口 ====================

// GetBizID 获取业务ID
func (t *TicketFeedbackText) GetBizID() string {
	return fmt.Sprintf("%d", t.ID)
}

// GetBizNo 获取业务编号（使用关联工单编号）
func (t *TicketFeedbackText) GetBizNo() string {
	return fmt.Sprintf("%d", t.TicketID)
}

// GetModule 获取业务模块
func (t *TicketFeedbackText) GetModule() LogModule {
	return LogModuleTicketFeedback
}

// ToJSON 转换为JSON
func (t *TicketFeedbackText) ToJSON() (string, error) {
	bytes, err := json.Marshal(t)
	if err != nil {
		return "", fmt.Errorf("marshal ticket feedback text to json failed: %w", err)
	}
	return string(bytes), nil
}
