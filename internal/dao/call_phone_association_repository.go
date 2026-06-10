package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type CallPhoneAssociationRepository interface {
	Create(ctx context.Context, row *model.CallPhoneAssociation) error
	UpdateByID(ctx context.Context, id uint64, updates map[string]any) error
	SoftDeleteByIDs(ctx context.Context, ids []uint64, operator string) error
	FindActiveByMainIDAndIncomingPhone(ctx context.Context, mainID, incomingPhone string) ([]model.CallPhoneAssociation, error)
	FindActiveByMainIDAndProvidedPhone(ctx context.Context, mainID, providedPhone string) ([]model.CallPhoneAssociation, error)
	UpdateIncomingByMainIDAndPhone(ctx context.Context, mainID, incomingPhone string, updates map[string]any) (int64, error)
	UpdateProvidedByMainIDAndPhone(ctx context.Context, mainID, providedPhone string, updates map[string]any) (int64, error)
	FindActiveByUniqueKey(ctx context.Context, mainID, incomingPhone, providedPhone string) (*model.CallPhoneAssociation, error)
	FindActiveByMainID(ctx context.Context, mainID string) ([]model.CallPhoneAssociation, error)
	ListGroupedProvidedPhonesByMainIDs(ctx context.Context, mainIDs []string) ([]CallPhoneAssociationGroupedProvidedPhones, error)
	FindActiveByIncomingPhone(ctx context.Context, incomingPhone string) ([]model.CallPhoneAssociation, error)
	FindActiveByProvidedPhone(ctx context.Context, providedPhone string) ([]model.CallPhoneAssociation, error)
	FindLatestActiveByIncomingPhone(ctx context.Context, incomingPhone string) (*model.CallPhoneAssociation, error)
	FindLatestActiveByMainID(ctx context.Context, mainID string) (*model.CallPhoneAssociation, error)
}

type CallPhoneAssociationGroupedProvidedPhones struct {
	MainID         string `gorm:"column:main_id"`
	ProvidedPhones string `gorm:"column:provided_phones"`
}

type callPhoneAssociationRepository struct {
	db *gorm.DB
}

func NewCallPhoneAssociationRepository(db *gorm.DB) CallPhoneAssociationRepository {
	return &callPhoneAssociationRepository{db: db}
}

func (r *callPhoneAssociationRepository) Create(ctx context.Context, row *model.CallPhoneAssociation) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *callPhoneAssociationRepository) UpdateByID(ctx context.Context, id uint64, updates map[string]any) error {
	if id == 0 || len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Model(&model.CallPhoneAssociation{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(updates).Error
}

func (r *callPhoneAssociationRepository) SoftDeleteByIDs(ctx context.Context, ids []uint64, operator string) error {
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		var row model.CallPhoneAssociation
		err := r.db.WithContext(ctx).
			Where("id = ? AND is_deleted = 0", id).
			First(&row).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				continue
			}
			return err
		}

		updates := map[string]any{
			"is_deleted": 1,
			"updated_by": operator,
			"deleted_at": gorm.Expr("NOW()"),
		}
		err = r.db.WithContext(ctx).
			Model(&model.CallPhoneAssociation{}).
			Where("id = ? AND is_deleted = 0", row.ID).
			Updates(updates).Error
		if err == nil {
			continue
		}
		if !isDuplicateKeyError(err) {
			return err
		}

		aliasProvidedPhone := buildDeletedProvidedPhoneAlias(row.ProvidedPhone, row.ID)
		err = r.db.WithContext(ctx).
			Model(&model.CallPhoneAssociation{}).
			Where("id = ? AND is_deleted = 0", row.ID).
			Updates(map[string]any{
				"provided_phone": aliasProvidedPhone,
				"is_deleted":     1,
				"updated_by":     operator,
				"deleted_at":     gorm.Expr("NOW()"),
			}).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func buildDeletedProvidedPhoneAlias(phone string, id uint64) string {
	suffix := fmt.Sprintf("#%d", id)
	maxLen := 32
	baseMaxLen := maxLen - len(suffix)
	if baseMaxLen < 1 {
		baseMaxLen = 1
	}
	base := phone
	if len(base) > baseMaxLen {
		base = base[:baseMaxLen]
	}
	return base + suffix
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "error 1062")
}

func (r *callPhoneAssociationRepository) FindActiveByMainIDAndIncomingPhone(ctx context.Context, mainID, incomingPhone string) ([]model.CallPhoneAssociation, error) {
	if mainID == "" || incomingPhone == "" {
		return []model.CallPhoneAssociation{}, nil
	}
	var rows []model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("main_id = ? AND incoming_phone = ? AND is_deleted = 0", mainID, incomingPhone).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *callPhoneAssociationRepository) FindActiveByMainIDAndProvidedPhone(ctx context.Context, mainID, providedPhone string) ([]model.CallPhoneAssociation, error) {
	if mainID == "" || providedPhone == "" {
		return []model.CallPhoneAssociation{}, nil
	}
	var rows []model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("main_id = ? AND provided_phone = ? AND is_deleted = 0", mainID, providedPhone).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *callPhoneAssociationRepository) UpdateIncomingByMainIDAndPhone(ctx context.Context, mainID, incomingPhone string, updates map[string]any) (int64, error) {
	if mainID == "" || incomingPhone == "" || len(updates) == 0 {
		return 0, nil
	}
	ret := r.db.WithContext(ctx).
		Model(&model.CallPhoneAssociation{}).
		Where("main_id = ? AND incoming_phone = ? AND is_deleted = 0", mainID, incomingPhone).
		Updates(updates)
	return ret.RowsAffected, ret.Error
}

func (r *callPhoneAssociationRepository) UpdateProvidedByMainIDAndPhone(ctx context.Context, mainID, providedPhone string, updates map[string]any) (int64, error) {
	if mainID == "" || providedPhone == "" || len(updates) == 0 {
		return 0, nil
	}
	ret := r.db.WithContext(ctx).
		Model(&model.CallPhoneAssociation{}).
		Where("main_id = ? AND provided_phone = ? AND is_deleted = 0", mainID, providedPhone).
		Updates(updates)
	return ret.RowsAffected, ret.Error
}

func (r *callPhoneAssociationRepository) FindActiveByUniqueKey(ctx context.Context, mainID, incomingPhone, providedPhone string) (*model.CallPhoneAssociation, error) {
	var row model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("main_id = ? AND incoming_phone = ? AND provided_phone = ? AND is_deleted = 0", mainID, incomingPhone, providedPhone).
		First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil //nolint:nilnil
		}
		return nil, err
	}
	return &row, nil
}

func (r *callPhoneAssociationRepository) FindActiveByMainID(ctx context.Context, mainID string) ([]model.CallPhoneAssociation, error) {
	if mainID == "" {
		return []model.CallPhoneAssociation{}, nil
	}
	var rows []model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("main_id = ? AND is_deleted = 0", mainID).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *callPhoneAssociationRepository) ListGroupedProvidedPhonesByMainIDs(ctx context.Context, mainIDs []string) ([]CallPhoneAssociationGroupedProvidedPhones, error) {
	rows := make([]CallPhoneAssociationGroupedProvidedPhones, 0)
	if len(mainIDs) == 0 {
		return rows, nil
	}
	err := r.db.WithContext(ctx).
		Table("t_call_phone_association").
		Select("main_id, GROUP_CONCAT(DISTINCT provided_phone ORDER BY provided_phone SEPARATOR ',') AS provided_phones").
		Where("is_deleted = 0").
		Where("main_id IN ?", mainIDs).
		Group("main_id").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *callPhoneAssociationRepository) FindActiveByIncomingPhone(ctx context.Context, incomingPhone string) ([]model.CallPhoneAssociation, error) {
	if incomingPhone == "" {
		return []model.CallPhoneAssociation{}, nil
	}
	var rows []model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("incoming_phone = ? AND is_deleted = 0", incomingPhone).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *callPhoneAssociationRepository) FindLatestActiveByIncomingPhone(ctx context.Context, incomingPhone string) (*model.CallPhoneAssociation, error) {
	if incomingPhone == "" {
		return nil, nil //nolint:nilnil
	}
	var row model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("incoming_phone = ? AND is_deleted = 0", incomingPhone).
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

func (r *callPhoneAssociationRepository) FindActiveByProvidedPhone(ctx context.Context, providedPhone string) ([]model.CallPhoneAssociation, error) {
	if providedPhone == "" {
		return []model.CallPhoneAssociation{}, nil
	}
	var rows []model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("provided_phone = ? AND is_deleted = 0", providedPhone).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *callPhoneAssociationRepository) FindLatestActiveByMainID(ctx context.Context, mainID string) (*model.CallPhoneAssociation, error) {
	if mainID == "" {
		return nil, nil //nolint:nilnil
	}
	var row model.CallPhoneAssociation
	err := r.db.WithContext(ctx).
		Where("main_id = ? AND is_deleted = 0", mainID).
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
