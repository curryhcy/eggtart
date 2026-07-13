package dao

import (
	"context"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// CallAutoImportBatchRepository 自动外呼导入批次仓库。
type CallAutoImportBatchRepository interface {
	Create(ctx context.Context, batch *model.CallAutoImportBatch) error
}

// CallAutoImportPhoneRepository 自动外呼导入号码仓库。
type CallAutoImportPhoneRepository interface {
	BatchCreate(ctx context.Context, phones []*model.CallAutoImportPhone) error
}

type callAutoImportBatchRepository struct {
	db *gorm.DB
}

type callAutoImportPhoneRepository struct {
	db *gorm.DB
}

func NewCallAutoImportBatchRepository(db *gorm.DB) CallAutoImportBatchRepository {
	return &callAutoImportBatchRepository{db: db}
}

func NewCallAutoImportPhoneRepository(db *gorm.DB) CallAutoImportPhoneRepository {
	return &callAutoImportPhoneRepository{db: db}
}

func (r *callAutoImportBatchRepository) Create(ctx context.Context, batch *model.CallAutoImportBatch) error {
	if batch == nil {
		return nil
	}
	return r.db.WithContext(ctx).Create(batch).Error
}

func (r *callAutoImportPhoneRepository) BatchCreate(ctx context.Context, phones []*model.CallAutoImportPhone) error {
	if len(phones) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(phones, 200).Error //nolint:mnd
}
