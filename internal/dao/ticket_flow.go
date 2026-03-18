package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// TicketFlowRepository 工单流转记录数据访问接口
type TicketFlowRepository interface {
	Create(ctx context.Context, flow *model.TicketFlow) error
	ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFlow, error)
}

// ticketFlowRepository 工单流转记录数据访问实现
type ticketFlowRepository struct {
	db *gorm.DB
}

// NewTicketFlowRepository 创建工单流转记录数据访问实例
func NewTicketFlowRepository(db *gorm.DB) TicketFlowRepository {
	return &ticketFlowRepository{db: db}
}

// Create 创建流转记录
func (r *ticketFlowRepository) Create(ctx context.Context, flow *model.TicketFlow) error {
	return r.db.WithContext(ctx).Create(flow).Error
}

// ListByTicketID 根据工单ID查询流转记录列表
func (r *ticketFlowRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFlow, error) {
	var flows []*model.TicketFlow
	err := r.db.WithContext(ctx).
		Where("ticket_id = ?", ticketID).
		Order("created_at DESC").
		Find(&flows).Error
	if err != nil {
		return nil, err
	}
	return flows, nil
}
