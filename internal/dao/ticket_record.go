package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/utils"
	"fmt"

	"gorm.io/gorm"
)

// TicketRecordRepository 工单记录数据访问接口
type TicketRecordRepository interface {
	Create(ctx context.Context, record *model.TicketRecord) error
	Update(ctx context.Context, record *model.TicketRecord) error
	Delete(ctx context.Context, id uint64) error
	FindByID(ctx context.Context, id uint64) (*model.TicketRecord, error)
	ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketRecord, error)
	// LastByTicketIDs 批量查询每个工单最新一条记录（按 id 最大）
	LastByTicketIDs(ctx context.Context, ticketIDs []uint64, seatVisibleOnly *bool) (map[uint64]*model.TicketRecord, error)
	// UpdateCallID 根据ID更新工单记录的call_id
	UpdateCallID(ctx context.Context, id uint64, callID string) error
}

// ticketRecordRepository 工单记录数据访问实现
type ticketRecordRepository struct {
	db *gorm.DB
}

// NewTicketRecordRepository 创建工单记录数据访问实例
func NewTicketRecordRepository(db *gorm.DB) TicketRecordRepository {
	return &ticketRecordRepository{db: db}
}

// Create 创建工单记录
func (r *ticketRecordRepository) Create(ctx context.Context, record *model.TicketRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// Update 更新工单记录
func (r *ticketRecordRepository) Update(ctx context.Context, record *model.TicketRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

// Delete 删除工单记录
func (r *ticketRecordRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.TicketRecord{}, id).Error
}

// FindByID 根据ID查询工单记录
func (r *ticketRecordRepository) FindByID(ctx context.Context, id uint64) (*model.TicketRecord, error) {
	var record model.TicketRecord
	err := r.db.WithContext(ctx).First(&record, id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// ListByTicketID 根据工单ID查询工单记录列表
func (r *ticketRecordRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketRecord, error) {
	var records []*model.TicketRecord
	err := r.db.WithContext(ctx).
		Where("ticket_id = ?", ticketID).
		Order("created_at DESC").
		Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// LastByTicketIDs 批量查询每个工单最新一条记录（按 id 最大）
func (r *ticketRecordRepository) LastByTicketIDs(ctx context.Context, ticketIDs []uint64, seatVisibleOnly *bool) (map[uint64]*model.TicketRecord, error) {
	out := make(map[uint64]*model.TicketRecord, len(ticketIDs))
	if len(ticketIDs) == 0 {
		return out, nil
	}

	// 第一步：按 ticket_id 分组取 ticket_id 和最大 id
	query := r.db.WithContext(ctx).
		Model(&model.TicketRecord{}).
		Select("ticket_id, MAX(id) as max_id").
		Where("ticket_id IN ?", ticketIDs).
		Group("ticket_id")

	if seatVisibleOnly != nil {
		query = query.Where("seat_visible = ?", utils.BoolToInt(*seatVisibleOnly))
	}

	var rows []ticketRecordMaxID
	if err := query.Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("LastByTicketIDs err: %w", err)
	}
	if len(rows) == 0 {
		return out, nil
	}

	maxIDs := make([]uint64, 0, len(rows))
	for _, row := range rows {
		maxIDs = append(maxIDs, row.MaxID)
	}

	// 第二步：根据最大 id 查询完整记录
	var records []model.TicketRecord
	if err := r.db.WithContext(ctx).Where("id IN ?", maxIDs).Find(&records).Error; err != nil {
		return nil, err
	}
	for i := range records {
		out[records[i].TicketID] = &records[i]
	}
	return out, nil
}

type ticketRecordMaxID struct {
	TicketID uint64 `gorm:"column:ticket_id"`
	MaxID    uint64 `gorm:"column:max_id"`
}

// UpdateCallID 根据ID更新工单记录的call_id
func (r *ticketRecordRepository) UpdateCallID(ctx context.Context, id uint64, callID string) error {
	result := r.db.WithContext(ctx).
		Model(&model.TicketRecord{}).
		Where("id = ?", id).
		Update("call_id", callID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("未找到id=%d的工单记录", id)
	}
	return nil
}
