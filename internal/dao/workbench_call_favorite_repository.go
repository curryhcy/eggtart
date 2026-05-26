package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WorkbenchCallFavoriteRepository interface {
	CreateOrRestore(ctx context.Context, row *model.WorkbenchCallFavorite) error
	SoftDelete(ctx context.Context, userID uint, mainID string) (int64, error)
	FindActiveMainIDsByUser(ctx context.Context, userID uint, page, pageSize int) ([]string, int64, error)
	FindActiveMainIDSet(ctx context.Context, userID uint, mainIDs []string) (map[string]struct{}, error)
}

type workbenchCallFavoriteRepository struct {
	db *gorm.DB
}

func NewWorkbenchCallFavoriteRepository(db *gorm.DB) WorkbenchCallFavoriteRepository {
	return &workbenchCallFavoriteRepository{db: db}
}

func (r *workbenchCallFavoriteRepository) CreateOrRestore(ctx context.Context, row *model.WorkbenchCallFavorite) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}, {Name: "main_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"is_deleted": 0,
				"deleted_at": nil,
				"updated_at": now,
			}),
		}).
		Create(row).Error
}

func (r *workbenchCallFavoriteRepository) SoftDelete(ctx context.Context, userID uint, mainID string) (int64, error) {
	now := time.Now()
	ret := r.db.WithContext(ctx).
		Model(&model.WorkbenchCallFavorite{}).
		Where("user_id = ? AND main_id = ? AND is_deleted = 0", userID, mainID).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"deleted_at": now,
		})
	if ret.Error != nil {
		return 0, ret.Error
	}
	return ret.RowsAffected, nil
}

func (r *workbenchCallFavoriteRepository) FindActiveMainIDsByUser(ctx context.Context, userID uint, page, pageSize int) ([]string, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	db := r.db.WithContext(ctx).
		Model(&model.WorkbenchCallFavorite{}).
		Where("user_id = ? AND is_deleted = 0", userID)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []string{}, 0, nil
	}

	offset := (page - 1) * pageSize
	var mainIDs []string
	if err := db.Order("updated_at DESC").Limit(pageSize).Offset(offset).Pluck("main_id", &mainIDs).Error; err != nil {
		return nil, 0, err
	}
	return mainIDs, total, nil
}

func (r *workbenchCallFavoriteRepository) FindActiveMainIDSet(ctx context.Context, userID uint, mainIDs []string) (map[string]struct{}, error) {
	set := make(map[string]struct{}, len(mainIDs))
	if len(mainIDs) == 0 {
		return set, nil
	}

	var ids []string
	err := r.db.WithContext(ctx).
		Model(&model.WorkbenchCallFavorite{}).
		Where("user_id = ? AND is_deleted = 0 AND main_id IN ?", userID, mainIDs).
		Pluck("main_id", &ids).Error
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set, nil
}
