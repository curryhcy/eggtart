package dao

import (
	"context"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// TicketAttachmentRepository 工单附件数据访问接口
type TicketAttachmentRepository interface {
	Create(ctx context.Context, attachment *model.TicketAttachment) error
	BatchCreate(ctx context.Context, attachments []*model.TicketAttachment) error
	FindByID(ctx context.Context, id uint64) (*model.TicketAttachment, error)
	FindByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketAttachment, error)
	FindByTicketIDs(ctx context.Context, ticketIDs []uint64) ([]*model.TicketAttachment, error)
	CountByTicketID(ctx context.Context, ticketID uint64) (int64, error)
	SoftDeleteByID(ctx context.Context, id uint64) error
	SoftDeleteByTicketID(ctx context.Context, ticketID uint64) error
}

type ticketAttachmentRepository struct {
	db *gorm.DB
}

// NewTicketAttachmentRepository 创建工单附件数据访问实例
func NewTicketAttachmentRepository(db *gorm.DB) TicketAttachmentRepository {
	return &ticketAttachmentRepository{db: db}
}

// Create 创建工单附件
func (r *ticketAttachmentRepository) Create(ctx context.Context, attachment *model.TicketAttachment) error {
	return r.db.WithContext(ctx).Create(attachment).Error
}

// BatchCreate 批量创建工单附件
func (r *ticketAttachmentRepository) BatchCreate(ctx context.Context, attachments []*model.TicketAttachment) error {
	if len(attachments) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(attachments, len(attachments)).Error
}

// FindByID 根据ID查询未删除的附件
func (r *ticketAttachmentRepository) FindByID(ctx context.Context, id uint64) (*model.TicketAttachment, error) {
	if id == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var attachment model.TicketAttachment
	err := r.db.WithContext(ctx).
		Where("id = ? AND is_deleted = 0", id).
		First(&attachment).Error
	if err != nil {
		return nil, err
	}
	return &attachment, nil
}

// FindByTicketID 根据工单ID查询未删除的附件列表
func (r *ticketAttachmentRepository) FindByTicketID(ctx context.Context, ticketID uint64) ([]*model.TicketAttachment, error) {
	if ticketID == 0 {
		return []*model.TicketAttachment{}, nil
	}

	var attachments []*model.TicketAttachment
	err := r.db.WithContext(ctx).
		Where("ticket_id = ? AND is_deleted = 0", ticketID).
		Order("created_at DESC").
		Find(&attachments).Error
	if err != nil {
		return nil, err
	}
	return attachments, nil
}

// FindByTicketIDs 根据工单ID列表批量查询未删除的附件
func (r *ticketAttachmentRepository) FindByTicketIDs(ctx context.Context, ticketIDs []uint64) ([]*model.TicketAttachment, error) {
	if len(ticketIDs) == 0 {
		return []*model.TicketAttachment{}, nil
	}

	var attachments []*model.TicketAttachment
	err := r.db.WithContext(ctx).
		Where("ticket_id IN ? AND is_deleted = 0", ticketIDs).
		Order("created_at DESC").
		Find(&attachments).Error
	if err != nil {
		return nil, err
	}
	return attachments, nil
}

// CountByTicketID 根据工单ID统计未删除附件数量
func (r *ticketAttachmentRepository) CountByTicketID(ctx context.Context, ticketID uint64) (int64, error) {
	if ticketID == 0 {
		return 0, nil
	}

	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.TicketAttachment{}).
		Where("ticket_id = ? AND is_deleted = 0", ticketID).
		Count(&count).Error
	return count, err
}

// SoftDeleteByID 根据ID软删除附件
func (r *ticketAttachmentRepository) SoftDeleteByID(ctx context.Context, id uint64) error {
	if id == 0 {
		return nil
	}

	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&model.TicketAttachment{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"deleted_at": now,
		}).Error
}

// SoftDeleteByTicketID 根据工单ID软删除该工单下所有附件
func (r *ticketAttachmentRepository) SoftDeleteByTicketID(ctx context.Context, ticketID uint64) error {
	if ticketID == 0 {
		return nil
	}

	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&model.TicketAttachment{}).
		Where("ticket_id = ? AND is_deleted = 0", ticketID).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"deleted_at": now,
		}).Error
}
