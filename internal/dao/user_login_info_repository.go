package dao

import (
	"context"
	"errors"
	"strings"
	"time"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type UserLoginInfoRecord struct {
	UserID         uint64
	Username       string
	DepartmentID   uint
	DepartmentName string
	IP             string
	PollAt         time.Time
}

type UserLoginInfoRepository interface {
	RecordPollHeartbeat(ctx context.Context, in UserLoginInfoRecord) error
}

type userLoginInfoRepository struct {
	db *gorm.DB
}

func NewUserLoginInfoRepository(db *gorm.DB) UserLoginInfoRepository {
	return &userLoginInfoRepository{db: db}
}

func (r *userLoginInfoRepository) RecordPollHeartbeat(ctx context.Context, in UserLoginInfoRecord) error {
	if in.UserID == 0 {
		return nil
	}
	in.Username = strings.TrimSpace(in.Username)
	in.DepartmentName = strings.TrimSpace(in.DepartmentName)
	in.IP = strings.TrimSpace(in.IP)
	if in.PollAt.IsZero() {
		in.PollAt = time.Now()
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.UserLoginInfo
		err := tx.Where("user_id = ?", in.UserID).First(&current).Error
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			createRow := &model.UserLoginInfo{
				UserID:         in.UserID,
				Username:       in.Username,
				DepartmentID:   in.DepartmentID,
				DepartmentName: in.DepartmentName,
				LastLoginIP:    in.IP,
				LastLoginAt:    in.PollAt,
			}
			if err := tx.Create(createRow).Error; err != nil {
				return err
			}
			trace := &model.UserLoginTrace{
				UserID:         in.UserID,
				Username:       in.Username,
				DepartmentID:   in.DepartmentID,
				DepartmentName: in.DepartmentName,
				FromIP:         "",
				ToIP:           in.IP,
				EventType:      "init",
				LoginAt:        in.PollAt,
			}
			return tx.Create(trace).Error
		}

		changedIP := strings.TrimSpace(current.LastLoginIP) != in.IP
		updates := map[string]any{
			"username":        in.Username,
			"department_id":   in.DepartmentID,
			"department_name": in.DepartmentName,
			"last_login_ip":   in.IP,
			"last_login_at":   in.PollAt,
		}
		if err := tx.Model(&model.UserLoginInfo{}).Where("id = ?", current.ID).Updates(updates).Error; err != nil {
			return err
		}
		if !changedIP {
			return nil
		}
		trace := &model.UserLoginTrace{
			UserID:         in.UserID,
			Username:       in.Username,
			DepartmentID:   in.DepartmentID,
			DepartmentName: in.DepartmentName,
			FromIP:         current.LastLoginIP,
			ToIP:           in.IP,
			EventType:      "ip_change",
			LoginAt:        in.PollAt,
		}
		return tx.Create(trace).Error
	})
}
