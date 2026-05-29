package dao

import (
	"context"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type ZhiChiMainCallRecordRepository interface {
	CountInboundByPhone(ctx context.Context, phone string, startTimeMilli int64) (int64, error)
}

type zhiChiMainCallRecordRepository struct {
	db *gorm.DB
}

const zhiChiCallTypeIn = 2

func NewZhiChiMainCallRecordRepository(db *gorm.DB) ZhiChiMainCallRecordRepository {
	return &zhiChiMainCallRecordRepository{db: db}
}

func (r *zhiChiMainCallRecordRepository) CountInboundByPhone(ctx context.Context, phone string, startTimeMilli int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.ZhiChiMainCallRecord{}).
		Where("customer_number = ?", phone).
		Where("call_type = ?", zhiChiCallTypeIn).
		Where("start_time >= ?", startTimeMilli).
		Count(&count).Error
	return count, err
}
