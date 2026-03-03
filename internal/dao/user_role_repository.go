package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

	"gorm.io/gorm"
)

type UserRoleRepository interface {
	// 为用户分配角色
	AssignRolesToUser(ctx context.Context, userID uint, roleIDs []uint) error
	// 获取用户的所有角色
	GetUserRoles(ctx context.Context, userID uint) ([]model.Role, error)
	// 移除用户的角色
	RemoveRolesFromUser(ctx context.Context, userID uint, roleIDs []uint) error
	// 移除用户的所有角色
	RemoveAllRolesFromUser(ctx context.Context, userID uint) error
}

type userRoleRepository struct {
	db *gorm.DB
}

func NewUserRoleRepository(db *gorm.DB) UserRoleRepository {
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) AssignRolesToUser(ctx context.Context, userID uint, roleIDs []uint) error {
	// 批量创建用户角色关联
	userRoles := make([]model.UserRole, len(roleIDs))
	for i, roleID := range roleIDs {
		userRoles[i] = model.UserRole{
			UserID: userID,
			RoleID: roleID,
		}
	}
	return r.db.WithContext(ctx).Create(&userRoles).Error
}

func (r *userRoleRepository) GetUserRoles(ctx context.Context, userID uint) ([]model.Role, error) {
	var roles []model.Role
	// 排除软删除的角色, 中间表软删除的也要排除
	err := r.db.WithContext(ctx).Model(&model.Role{}).
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ? AND roles.is_deleted = 0 AND user_roles.is_deleted = 0", userID).
		Find(&roles).Error
	return roles, err
}

func (r *userRoleRepository) RemoveRolesFromUser(ctx context.Context, userID uint, roleIDs []uint) error {
	// 软删除中间表记录
	return r.db.WithContext(ctx).
		Model(&model.UserRole{}).
		Where("user_id = ? AND role_id IN ?", userID, roleIDs).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"deleted_at": time.Now(),
		}).Error
}

func (r *userRoleRepository) RemoveAllRolesFromUser(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).
		Model(&model.UserRole{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"deleted_at": time.Now(),
		}).Error
}
