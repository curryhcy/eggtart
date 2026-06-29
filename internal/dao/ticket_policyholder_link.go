package dao

import (
	"context"
	"errors"
	"time"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrPolicyholderLinkAlreadyExists = errors.New("policyholder link already exists")
	ErrPolicyholderLinkNotFound      = errors.New("policyholder link not found")
)

// TicketPolicyholderLinkRepository 工单关联投保人数据访问接口
type TicketPolicyholderLinkRepository interface {
	Create(ctx context.Context, req dto.LinkTicketReq, operatorID uint64) error
	DeleteByTicketID(ctx context.Context, ticketID uint64, operatorID uint64) error
	FindByTicketID(ctx context.Context, ticketID uint64) (*model.TicketPolicyholderLink, error)
	FindByTicketIDs(ctx context.Context, ticketIDs []uint64) ([]*model.TicketPolicyholderLink, error)
	FindByPolicyholderPhone(ctx context.Context, phone string) ([]*model.TicketPolicyholderLink, error)
}

type ticketPolicyholderLinkRepository struct {
	db *gorm.DB
}

// NewTicketPolicyholderLinkRepository 创建工单关联投保人数据访问实例
func NewTicketPolicyholderLinkRepository(db *gorm.DB) TicketPolicyholderLinkRepository {
	return &ticketPolicyholderLinkRepository{db: db}
}

// Create 创建工单关联投保人记录（事务 + 行锁保证同一工单仅一条生效数据）
func (r *ticketPolicyholderLinkRepository) Create(ctx context.Context, req dto.LinkTicketReq, operatorID uint64) error {
	link := &model.TicketPolicyholderLink{
		AuditModel: model.AuditModel{
			CreatedBy: uint(operatorID),
			UpdatedBy: uint(operatorID),
		},
		TicketID:          req.TicketID,
		PolicyholderPhone: req.PolicyholderPhone,
		PolicyholderName:  req.PolicyholderName,
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.TicketPolicyholderLink
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("ticket_id = ? AND is_deleted = 0", req.TicketID).
			First(&existing).Error
		if err == nil {
			return ErrPolicyholderLinkAlreadyExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return tx.Create(link).Error
	})
}

// DeleteByTicketID 软删除解除工单关联投保人（事务 + 行锁）
func (r *ticketPolicyholderLinkRepository) DeleteByTicketID(ctx context.Context, ticketID uint64, operatorID uint64) error {
	if ticketID == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.TicketPolicyholderLink
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("ticket_id = ? AND is_deleted = 0", ticketID).
			First(&existing).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPolicyholderLinkNotFound
			}
			return err
		}

		now := time.Now()
		existing.IsDeleted = true
		existing.DeletedAt = &now
		existing.UpdatedBy = uint(operatorID)
		return tx.Save(&existing).Error
	})
}

// FindByTicketID 根据工单ID查询有效关联投保人，不存在时返回 (nil, nil)
func (r *ticketPolicyholderLinkRepository) FindByTicketID(ctx context.Context, ticketID uint64) (*model.TicketPolicyholderLink, error) {
	if ticketID == 0 {
		return nil, nil //nolint:nilnil
	}

	var link model.TicketPolicyholderLink
	err := r.db.WithContext(ctx).
		Where("ticket_id = ? AND is_deleted = 0", ticketID).
		First(&link).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil //nolint:nilnil
		}
		return nil, err
	}
	return &link, nil
}

// FindByTicketIDs 批量查询有效关联投保人
func (r *ticketPolicyholderLinkRepository) FindByTicketIDs(ctx context.Context, ticketIDs []uint64) ([]*model.TicketPolicyholderLink, error) {
	if len(ticketIDs) == 0 {
		return []*model.TicketPolicyholderLink{}, nil
	}

	var links []*model.TicketPolicyholderLink

	err := r.db.WithContext(ctx).
		Where("ticket_id IN ? AND is_deleted = 0", ticketIDs).
		Find(&links).Error

	if err != nil {
		return nil, err
	}
	return links, nil
}

// FindByPolicyholderPhone 根据投保人手机号查询有效关联记录
func (r *ticketPolicyholderLinkRepository) FindByPolicyholderPhone(ctx context.Context, phone string) ([]*model.TicketPolicyholderLink, error) {
	if phone == "" {
		return []*model.TicketPolicyholderLink{}, nil
	}

	var links []*model.TicketPolicyholderLink
	err := r.db.WithContext(ctx).
		Where("policyholder_phone = ? AND is_deleted = 0", phone).
		Find(&links).Error
	if err != nil {
		return nil, err
	}
	return links, nil
}
