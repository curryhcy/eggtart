package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// TicketFeedbackFirstLineRepository 一线升级反馈内容数据访问接口
type TicketFeedbackFirstLineRepository interface {
	Create(ctx context.Context, feedback *model.TicketFeedbackFirstLine) error
	ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFeedbackFirstLine, error)
	ListByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64][]*model.TicketFeedbackFirstLine, error)
	FindLatestByMainID(ctx context.Context, mainID string) (*model.TicketFeedbackFirstLine, error)
}

// TicketFeedbackTextRepository 其他来源反馈内容数据访问接口
type TicketFeedbackTextRepository interface {
	Create(ctx context.Context, feedback *model.TicketFeedbackText) error
	ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFeedbackText, error)
	ListByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64][]*model.TicketFeedbackText, error)
}

// ticketFeedbackFirstLineRepository 一线升级反馈内容数据访问实现
type ticketFeedbackFirstLineRepository struct {
	db *gorm.DB
}

// NewTicketFeedbackFirstLineRepository 创建一线升级反馈内容数据访问实例
func NewTicketFeedbackFirstLineRepository(db *gorm.DB) TicketFeedbackFirstLineRepository {
	return &ticketFeedbackFirstLineRepository{db: db}
}

// Create 创建一线升级反馈内容
func (r *ticketFeedbackFirstLineRepository) Create(ctx context.Context, feedback *model.TicketFeedbackFirstLine) error {
	return r.db.WithContext(ctx).Create(feedback).Error
}

// ListByTicketID 根据工单ID查询一线升级反馈内容列表
func (r *ticketFeedbackFirstLineRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFeedbackFirstLine, error) {
	var feedbacks []*model.TicketFeedbackFirstLine
	err := r.db.WithContext(ctx).
		Where("ticket_id = ?", ticketID).
		Order("created_at ASC").
		Find(&feedbacks).Error
	if err != nil {
		return nil, err
	}
	return feedbacks, nil
}

func (r *ticketFeedbackFirstLineRepository) ListByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64][]*model.TicketFeedbackFirstLine, error) {
	out := make(map[uint64][]*model.TicketFeedbackFirstLine, len(ticketIDs))
	if len(ticketIDs) == 0 {
		return out, nil
	}
	var rows []*model.TicketFeedbackFirstLine
	err := r.db.WithContext(ctx).
		Where("ticket_id IN ?", ticketIDs).
		Order("ticket_id ASC, created_at ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.TicketID] = append(out[row.TicketID], row)
	}
	return out, nil
}

func (r *ticketFeedbackFirstLineRepository) FindLatestByMainID(ctx context.Context, mainID string) (*model.TicketFeedbackFirstLine, error) {
	if mainID == "" {
		return nil, nil //nolint:nilnil
	}
	var row model.TicketFeedbackFirstLine
	err := r.db.WithContext(ctx).
		Where("main_id = ?", mainID).
		Order("id DESC").
		First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil //nolint:nilnil
		}
		return nil, err
	}
	return &row, nil
}

// ticketFeedbackTextRepository 其他来源反馈内容数据访问实现
type ticketFeedbackTextRepository struct {
	db *gorm.DB
}

// NewTicketFeedbackTextRepository 创建其他来源反馈内容数据访问实例
func NewTicketFeedbackTextRepository(db *gorm.DB) TicketFeedbackTextRepository {
	return &ticketFeedbackTextRepository{db: db}
}

// Create 创建其他来源反馈内容
func (r *ticketFeedbackTextRepository) Create(ctx context.Context, feedback *model.TicketFeedbackText) error {
	return r.db.WithContext(ctx).Create(feedback).Error
}

// ListByTicketID 根据工单ID查询其他来源反馈内容列表
func (r *ticketFeedbackTextRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketFeedbackText, error) {
	var feedbacks []*model.TicketFeedbackText
	err := r.db.WithContext(ctx).
		Where("ticket_id = ?", ticketID).
		Order("created_at ASC").
		Find(&feedbacks).Error
	if err != nil {
		return nil, err
	}
	return feedbacks, nil
}

func (r *ticketFeedbackTextRepository) ListByTicketIDs(ctx context.Context, ticketIDs []uint64) (map[uint64][]*model.TicketFeedbackText, error) {
	out := make(map[uint64][]*model.TicketFeedbackText, len(ticketIDs))
	if len(ticketIDs) == 0 {
		return out, nil
	}
	var rows []*model.TicketFeedbackText
	err := r.db.WithContext(ctx).
		Where("ticket_id IN ?", ticketIDs).
		Order("ticket_id ASC, created_at ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.TicketID] = append(out[row.TicketID], row)
	}
	return out, nil
}
