package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
)

type RolePermissionService interface {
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

type rolePermissionService struct {
	repo dao.RolePermissionRepository
	once sync.Once
}

var (
	rolePermissionServiceInstance *rolePermissionService
	rolePermissionServiceOnce     sync.Once
)

func GetRolePermissionService() RolePermissionService {
	rolePermissionServiceOnce.Do(func() {
		rolePermissionServiceInstance = &rolePermissionService{}
	})
	return rolePermissionServiceInstance
}

func (s *rolePermissionService) getRepo() dao.RolePermissionRepository {
	s.once.Do(func() {
		s.repo = dao.NewRolePermissionRepository(database.GetDB())
	})
	return s.repo
}

func (s *rolePermissionService) AssignPermissionsToRole(ctx context.Context, roleID uint, permissionIDs []uint) error {
	return s.getRepo().AssignPermissionsToRole(ctx, roleID, permissionIDs)
}

func (s *rolePermissionService) GetRolePermissions(ctx context.Context, roleID uint) ([]model.Permission, error) {
	return s.getRepo().GetRolePermissions(ctx, roleID)
}

func (s *rolePermissionService) RemovePermissionsFromRole(ctx context.Context, roleID uint, permissionIDs []uint) error {
	return s.getRepo().RemovePermissionsFromRole(ctx, roleID, permissionIDs)
}

func (s *rolePermissionService) RemoveAllPermissionsFromRole(ctx context.Context, roleID uint) error {
	return s.getRepo().RemoveAllPermissionsFromRole(ctx, roleID)
}

func (s *rolePermissionService) GetPermissionsByParentID(ctx context.Context, parentID uint) ([]model.Permission, error) {
	return s.getRepo().GetPermissionsByParentID(ctx, parentID)
}
