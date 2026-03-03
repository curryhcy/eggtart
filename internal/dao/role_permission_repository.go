package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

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
	// 如果没有传入权限，则只做清空（软删除现有的关联）
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 软删除该角色现有的所有关联（只影响未删除记录）
	if err := tx.Model(&model.RolePermission{}).
		Where("role_id = ? AND is_deleted = 0", roleID).
		Updates(map[string]interface{}{"is_deleted": 1, "deleted_at": time.Now()}).Error; err != nil {
		tx.Rollback()
		return err
	}

	if len(permissionIDs) == 0 {
		// 只是清空，提交并返回
		if err := tx.Commit().Error; err != nil {
			return err
		}
		return nil
	}

	// 构造要插入的新关联并批量创建
	rps := make([]model.RolePermission, 0, len(permissionIDs))
	for _, pid := range permissionIDs {
		rps = append(rps, model.RolePermission{RoleID: roleID, PermissionID: pid})
	}

	if err := tx.Create(&rps).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}
	return nil
}

func (r *rolePermissionRepository) GetRolePermissions(ctx context.Context, roleID uint) ([]model.Permission, error) {
	var permissions []model.Permission
	// 排除软删除的权限, 中间表软删除的也要排除
	err := r.db.WithContext(ctx).Model(&model.Permission{}).
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ? AND permissions.is_deleted = 0 AND role_permissions.is_deleted = 0", roleID).
		Find(&permissions).Error
	return permissions, err
}

func (r *rolePermissionRepository) RemovePermissionsFromRole(ctx context.Context, roleID uint, permissionIDs []uint) error {
	// 软删除中间表记录
	return r.db.WithContext(ctx).
		Model(&model.RolePermission{}).
		Where("role_id = ? AND permission_id IN ?", roleID, permissionIDs).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"deleted_at": time.Now(),
		}).Error
}

func (r *rolePermissionRepository) RemoveAllPermissionsFromRole(ctx context.Context, roleID uint) error {
	return r.db.WithContext(ctx).
		Model(&model.RolePermission{}).
		Where("role_id = ?", roleID).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"deleted_at": time.Now(),
		}).Error
}

func (r *rolePermissionRepository) GetPermissionsByParentID(ctx context.Context, parentID uint) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.WithContext(ctx).Where("parent_id = ? AND is_deleted = 0", parentID).Find(&permissions).Error
	return permissions, err
}
