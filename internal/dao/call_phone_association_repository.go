package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type CallPhoneAssociationRepository interface {
	Create(ctx context.Context, row *model.CallPhoneAssociation) error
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
