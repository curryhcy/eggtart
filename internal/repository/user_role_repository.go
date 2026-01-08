package repository

import (
	"lighthouse-backend/internal/model"

	"gorm.io/gorm"
)

type UserRoleRepository interface {
	// 为用户分配角色
	AssignRolesToUser(userID uint, roleIDs []uint) error
	// 获取用户的所有角色
	GetUserRoles(userID uint) ([]model.Role, error)
	// 移除用户的角色
	RemoveRolesFromUser(userID uint, roleIDs []uint) error
	// 移除用户的所有角色
	RemoveAllRolesFromUser(userID uint) error
}

type userRoleRepository struct {
	db *gorm.DB
}

func NewUserRoleRepository(db *gorm.DB) UserRoleRepository {
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) AssignRolesToUser(userID uint, roleIDs []uint) error {
	// 批量创建用户角色关联
	userRoles := make([]model.UserRole, len(roleIDs))
	for i, roleID := range roleIDs {
		userRoles[i] = model.UserRole{
			UserID: userID,
			RoleID: roleID,
		}
	}
	return r.db.Create(&userRoles).Error
}

func (r *userRoleRepository) GetUserRoles(userID uint) ([]model.Role, error) {
	var roles []model.Role
	err := r.db.
		Table("roles").
		Joins("INNER JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&roles).Error
	return roles, err
}

func (r *userRoleRepository) RemoveRolesFromUser(userID uint, roleIDs []uint) error {
	return r.db.
		Where("user_id = ? AND role_id IN ?", userID, roleIDs).
		Delete(&model.UserRole{}).Error
}

func (r *userRoleRepository) RemoveAllRolesFromUser(userID uint) error {
	return r.db.
		Where("user_id = ?", userID).
		Delete(&model.UserRole{}).Error
}
