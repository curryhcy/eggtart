package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"errors"

	"gorm.io/gorm"
)

// BankSignRecordRepository 银行签约记录数据访问接口
type BankSignRecordRepository interface {
	GetRealNameByPhoneNumber(ctx context.Context, phoneNumber string) (string, error)
}

type bankSignRecordRepository struct {
	db *gorm.DB
}

// NewBankSignRecordRepository 创建银行签约记录数据访问实例
func NewBankSignRecordRepository(db *gorm.DB) BankSignRecordRepository {
	return &bankSignRecordRepository{db: db}
}

func (r *bankSignRecordRepository) GetRealNameByPhoneNumber(ctx context.Context, phoneNumber string) (string, error) {
	var record model.BankSignRecord

	// 先按平台手机号查询
	err := r.db.WithContext(ctx).Model(&model.BankSignRecord{}).
		Where("phone_number = ?", phoneNumber).
		First(&record).Error
	if err == nil {
		return record.RealName, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}

	// 未命中则按银行预留手机号兜底查询
	err = r.db.WithContext(ctx).Model(&model.BankSignRecord{}).
		Where("mask_mobile_no = ?", phoneNumber).
		First(&record).Error
	if err != nil {
		return "", err
	}
	return record.RealName, nil
}
