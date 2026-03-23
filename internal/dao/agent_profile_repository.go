package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// AgentProfileRepository 客服坐席档案数据访问层接口
type AgentProfileRepository interface {
	// FindByUserID 根据用户ID查找坐席档案
	FindByUserID(ctx context.Context, userID uint) (*model.AgentProfile, error)
	// FindByUserIDs 批量根据用户ID查找坐席档案
	FindByUserIDs(ctx context.Context, userIDs []uint) ([]model.AgentProfile, error)
	// Create 创建坐席档案
	Create(ctx context.Context, profile *model.AgentProfile) error
	// Update 更新坐席档案
	Update(ctx context.Context, profile *model.AgentProfile) error
	// CreateOrUpdate 创建或更新坐席档案
	CreateOrUpdate(ctx context.Context, profile *model.AgentProfile) error
	// FindAllWithAcceptOrderEnabled 查询所有开启接单的坐席档案
	FindAllWithAcceptOrderEnabled(ctx context.Context) ([]model.AgentProfile, error)
}

type agentProfileRepository struct {
	db *gorm.DB
}

// NewAgentProfileRepository 创建坐席档案仓库实例
func NewAgentProfileRepository(db *gorm.DB) AgentProfileRepository {
	return &agentProfileRepository{
		db: db,
	}
}

// FindByUserID 根据用户ID查找坐席档案
//
//nolint:mnd
func (r *agentProfileRepository) FindByUserID(ctx context.Context, userID uint) (*model.AgentProfile, error) {
	var profile model.AgentProfile
	err := r.db.WithContext(ctx).Where("user_id = ? AND is_deleted = ?", userID, 0).First(&profile).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 如果没有找到，返回默认档案
			return &model.AgentProfile{
				UserID:               userID,
				AcceptOrderSwitch:    0,
				MaxUnfinishedTickets: 10,
				EmergencyPriority:    1,
				DailyMaxTickets:      50,
				AutoAssignEnabled:    1,
			}, nil
		}
		return nil, err
	}
	return &profile, nil
}

// FindByUserIDs 批量根据用户ID查找坐席档案
func (r *agentProfileRepository) FindByUserIDs(ctx context.Context, userIDs []uint) ([]model.AgentProfile, error) {
	var profiles []model.AgentProfile
	err := r.db.WithContext(ctx).Where("user_id IN ? AND is_deleted = ?", userIDs, 0).Find(&profiles).Error
	return profiles, err
}

// Create 创建坐席档案
func (r *agentProfileRepository) Create(ctx context.Context, profile *model.AgentProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

// Update 更新坐席档案
func (r *agentProfileRepository) Update(ctx context.Context, profile *model.AgentProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

// CreateOrUpdate 创建或更新坐席档案
func (r *agentProfileRepository) CreateOrUpdate(ctx context.Context, profile *model.AgentProfile) error {
	var existing model.AgentProfile
	err := r.db.WithContext(ctx).Where("user_id = ? AND is_deleted = ?", profile.UserID, 0).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// 不存在则创建
			return r.db.WithContext(ctx).Create(profile).Error
		}
		return err
	}
	// 存在则更新
	profile.ID = existing.ID
	return r.db.WithContext(ctx).Save(profile).Error
}

// FindAllWithAcceptOrderEnabled 查询所有开启接单的坐席档案
func (r *agentProfileRepository) FindAllWithAcceptOrderEnabled(ctx context.Context) ([]model.AgentProfile, error) {
	var profiles []model.AgentProfile
	err := r.db.WithContext(ctx).Where("accept_order_switch = ? AND is_deleted = ?", 1, 0).Find(&profiles).Error
	return profiles, err
}
