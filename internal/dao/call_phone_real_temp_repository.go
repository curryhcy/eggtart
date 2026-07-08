package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type CallPhoneRealTempRepository interface {
	Create(ctx context.Context, row *model.CallPhoneRealTemp) error
	FindFirstActiveByRealPhone(ctx context.Context, realPhone string) (*model.CallPhoneRealTemp, error)
	FindLatestActiveByRealPhone(ctx context.Context, realPhone string) (*model.CallPhoneRealTemp, error)
	FindLatestActiveByRealPhoneWithCallPhone(ctx context.Context, realPhone string) (*model.CallPhoneRealTemp, error)
	MapCallPhoneToRealPhone(ctx context.Context, callPhones []string) (map[string]string, error)
	CountActiveByUserID(ctx context.Context, userID uint64) (int64, error)
}

type callPhoneRealTempRepository struct {
	db *gorm.DB
}

func NewCallPhoneRealTempRepository(db *gorm.DB) CallPhoneRealTempRepository {
	return &callPhoneRealTempRepository{db: db}
}

func (r *callPhoneRealTempRepository) Create(ctx context.Context, row *model.CallPhoneRealTemp) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *callPhoneRealTempRepository) FindFirstActiveByRealPhone(ctx context.Context, realPhone string) (*model.CallPhoneRealTemp, error) {
	if realPhone == "" {
		return nil, nil //nolint:nilnil
	}

	var row model.CallPhoneRealTemp
	err := r.db.WithContext(ctx).
		Where("real_phone = ? AND is_deleted = 0", realPhone).
		Order("id ASC").
		First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil //nolint:nilnil
		}
		return nil, err
	}

	return &row, nil
}

func (r *callPhoneRealTempRepository) FindLatestActiveByRealPhone(ctx context.Context, realPhone string) (*model.CallPhoneRealTemp, error) {
	if realPhone == "" {
		return nil, nil //nolint:nilnil
	}

	var row model.CallPhoneRealTemp
	err := r.db.WithContext(ctx).
		Where("real_phone = ? AND is_deleted = 0", realPhone).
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

func (r *callPhoneRealTempRepository) FindLatestActiveByRealPhoneWithCallPhone(ctx context.Context, realPhone string) (*model.CallPhoneRealTemp, error) {
	if realPhone == "" {
		return nil, nil //nolint:nilnil
	}

	var row model.CallPhoneRealTemp
	err := r.db.WithContext(ctx).
		Where("real_phone = ? AND call_phone <> '' AND is_deleted = 0", realPhone).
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

func (r *callPhoneRealTempRepository) CountActiveByUserID(ctx context.Context, userID uint64) (int64, error) {
	if userID == 0 {
		return 0, nil
	}

	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.CallPhoneRealTemp{}).
		Where("user_id = ? AND is_deleted = 0", userID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *callPhoneRealTempRepository) MapCallPhoneToRealPhone(ctx context.Context, callPhones []string) (map[string]string, error) {
	result := make(map[string]string, len(callPhones))
	if len(callPhones) == 0 {
		return result, nil
	}

	rows := make([]model.CallPhoneRealTemp, 0, len(callPhones))
	err := r.db.WithContext(ctx).
		Where("call_phone IN ? AND call_phone <> '' AND real_phone <> '' AND is_deleted = 0", callPhones).
		Order("id DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		if _, ok := result[row.CallPhone]; ok {
			continue
		}
		result[row.CallPhone] = row.RealPhone
	}

	return result, nil
}
