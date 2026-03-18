package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// TicketServiceRecordRepository 服务记录数据访问接口
type TicketServiceRecordRepository interface {
	Create(ctx context.Context, record *model.TicketServiceRecord) error
	Update(ctx context.Context, record *model.TicketServiceRecord) error
	Delete(ctx context.Context, id uint64) error
	FindByID(ctx context.Context, id uint64) (*model.TicketServiceRecord, error)
	ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketServiceRecord, error)
}

// ticketServiceRecordRepository 服务记录数据访问实现
type ticketServiceRecordRepository struct {
	db *gorm.DB
}

// NewTicketServiceRecordRepository 创建服务记录数据访问实例
func NewTicketServiceRecordRepository(db *gorm.DB) TicketServiceRecordRepository {
	return &ticketServiceRecordRepository{db: db}
}

// Create 创建服务记录
func (r *ticketServiceRecordRepository) Create(ctx context.Context, record *model.TicketServiceRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// Update 更新服务记录
func (r *ticketServiceRecordRepository) Update(ctx context.Context, record *model.TicketServiceRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

// Delete 删除服务记录
func (r *ticketServiceRecordRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.TicketServiceRecord{}, id).Error
}

// FindByID 根据ID查询服务记录
func (r *ticketServiceRecordRepository) FindByID(ctx context.Context, id uint64) (*model.TicketServiceRecord, error) {
	var record model.TicketServiceRecord
	err := r.db.WithContext(ctx).First(&record, id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// ListByTicketID 根据工单ID查询服务记录列表
func (r *ticketServiceRecordRepository) ListByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketServiceRecord, error) {
	var records []*model.TicketServiceRecord
	err := r.db.WithContext(ctx).
		Where("ticket_id = ?", ticketID).
		Order("created_at DESC").
		Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}
