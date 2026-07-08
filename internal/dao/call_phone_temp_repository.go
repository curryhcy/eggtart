package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type CallPhoneTempRepository interface {
	FindRandomActiveBySex(ctx context.Context, sex int8) (*model.CallPhoneTemp, error)
}

type callPhoneTempRepository struct {
	db *gorm.DB
}

func NewCallPhoneTempRepository(db *gorm.DB) CallPhoneTempRepository {
	return &callPhoneTempRepository{db: db}
}

func (r *callPhoneTempRepository) FindRandomActiveBySex(ctx context.Context, sex int8) (*model.CallPhoneTemp, error) {
	if sex != 1 && sex != 2 {
		return nil, nil //nolint:nilnil
	}

	var row model.CallPhoneTemp
	err := r.db.WithContext(ctx).
		Where("sex = ? AND is_deleted = 0", sex).
		Order("RAND()").
		First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil //nolint:nilnil
		}
		return nil, err
	}

	return &row, nil
}
