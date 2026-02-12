package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type RolePermissionRepository interface {
	// 为角色分配权限
	AssignPermissionsToRole(ctx context.Context, roleID uint, permissionIDs []uint) error
	// 获取角色的所有权限
	GetRolePermissions(ctx context.Context, roleID uint) ([]model.Permission, error)
	// 移除角色的权限
	RemovePermissionsFromRole(ctx context.Context, roleID uint, permissionIDs []uint) error
	// 移除角色的所有权限
	RemoveAllPermissionsFromRole(ctx context.Context, roleID uint) error
	// 根据父id获取权限列表
	GetPermissionsByParentID(ctx context.Context, parentID uint) ([]model.Permission, error)
}

type rolePermissionRepository struct {
	db *gorm.DB
}

func NewRolePermissionRepository(db *gorm.DB) RolePermissionRepository {
	return &rolePermissionRepository{db: db}
}

func (r *rolePermissionRepository) AssignPermissionsToRole(ctx context.Context, roleID uint, permissionIDs []uint) error {
	// 批量创建角色权限关联
	rolePermissions := make([]model.RolePermission, len(permissionIDs))
	for i, permissionID := range permissionIDs {
		rolePermissions[i] = model.RolePermission{
			RoleID:       roleID,
			PermissionID: permissionID,
		}
	}
	return r.db.WithContext(ctx).Create(&rolePermissions).Error
}

func (r *rolePermissionRepository) GetRolePermissions(ctx context.Context, roleID uint) ([]model.Permission, error) {
	var permissions []model.Permission
	// 排除软删除的权限, 中间表软删除的也要排除
	err := r.db.WithContext(ctx).Model(&model.Permission{}).
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ? AND permissions.deleted_at IS NULL AND role_permissions.deleted_at IS NULL", roleID).
		Find(&permissions).Error
	return permissions, err
}

func (r *rolePermissionRepository) RemovePermissionsFromRole(ctx context.Context, roleID uint, permissionIDs []uint) error {
	return r.db.WithContext(ctx).
		Where("role_id = ? AND permission_id IN ?", roleID, permissionIDs).
		Delete(&model.RolePermission{}).Error
}

func (r *rolePermissionRepository) RemoveAllPermissionsFromRole(ctx context.Context, roleID uint) error {
	return r.db.WithContext(ctx).
		Where("role_id = ?", roleID).
		Delete(&model.RolePermission{}).Error
}

func (r *rolePermissionRepository) GetPermissionsByParentID(ctx context.Context, parentID uint) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.WithContext(ctx).Where("parent_id = ?", parentID).Find(&permissions).Error
	return permissions, err
}
