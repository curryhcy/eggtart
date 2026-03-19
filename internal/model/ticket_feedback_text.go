package model

import (
	"encoding/json"
	"fmt"
	"time"
)

// TicketFeedbackText 其他来源工单反馈内容表
type TicketFeedbackText struct {
	ID uint64 `json:"id" gorm:"primaryKey;autoIncrement;comment:主键id"`

	// 关联工单
	TicketID uint64 `json:"ticket_id" gorm:"not null;index:idx_ticket_id;comment:关联工单ID"`

	// 富文本内容
	Content string `json:"content" gorm:"type:text;not null;comment:富文本内容"`

	// 服务分类
	CategoryID1   int    `json:"category_id1" gorm:"comment:一级分类ID"`
	CategoryName1 string `json:"category_name1" gorm:"type:varchar(64);comment:一级分类名称"`
	CategoryID2   int    `json:"category_id2" gorm:"comment:二级分类ID"`
	CategoryName2 string `json:"category_name2" gorm:"type:varchar(64);comment:二级分类名称"`

	// 创建信息
	CreatedBy string `json:"created_by" gorm:"type:varchar(64);not null;comment:创建人"`
	CreatorID uint64 `json:"creator_id" gorm:"comment:创建人ID"`
	CreatedAt time.Time `json:"created_at" gorm:"type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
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
		return "", err
	}
	return string(bytes), nil
}
