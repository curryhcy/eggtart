package dao

import (
	"context"
	"strings"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// SMSSendLogRepository 短信发送记录仓储。
type SMSSendLogRepository interface {
	Create(ctx context.Context, row *model.SMSSendLog) error
	ExistsByScenePhoneAndCreatedAtRange(ctx context.Context, phone string, startAt time.Time) (bool, error)
}

type smsSendLogRepository struct {
	db *gorm.DB
}

func NewSMSSendLogRepository(db *gorm.DB) SMSSendLogRepository {
	return &smsSendLogRepository{db: db}
}

func (r *smsSendLogRepository) Create(ctx context.Context, row *model.SMSSendLog) error {
	if row == nil {
		return nil
	}
	row.SMSScene = strings.TrimSpace(row.SMSScene)
	row.CustomerPhone = strings.TrimSpace(row.CustomerPhone)
	row.MainID = strings.TrimSpace(row.MainID)
	if row.SMSScene == "" || row.CustomerPhone == "" {
		return nil
	}

	return r.db.WithContext(ctx).Create(row).Error
}

func (r *smsSendLogRepository) ExistsByScenePhoneAndCreatedAtRange(ctx context.Context, phone string, startAt time.Time) (bool, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return false, nil
	}

	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.SMSSendLog{}).
		Where("created_at >= ?", startAt).
		Where("customer_phone = ?", phone).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
