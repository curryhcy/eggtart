package service

import (
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/repository"
	"lighthouse-backend/pkg/database"
	"sync"
)

type RolePermissionService interface {
	// 为角色分配权限
	AssignPermissionsToRole(roleID uint, permissionIDs []uint) error
	// 获取角色的所有权限
	GetRolePermissions(roleID uint) ([]model.Permission, error)
	// 移除角色的权限
	RemovePermissionsFromRole(roleID uint, permissionIDs []uint) error
	// 移除角色的所有权限
	RemoveAllPermissionsFromRole(roleID uint) error
	// 根据父id获取权限列表
	GetPermissionsByParentID(parentID uint) ([]model.Permission, error)
}

type rolePermissionService struct {
	repo repository.RolePermissionRepository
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

func (s *rolePermissionService) getRepo() repository.RolePermissionRepository {
	s.once.Do(func() {
		s.repo = repository.NewRolePermissionRepository(database.GetDB())
	})
	return s.repo
}

func (s *rolePermissionService) AssignPermissionsToRole(roleID uint, permissionIDs []uint) error {
	return s.getRepo().AssignPermissionsToRole(roleID, permissionIDs)
}

func (s *rolePermissionService) GetRolePermissions(roleID uint) ([]model.Permission, error) {
	return s.getRepo().GetRolePermissions(roleID)
}

func (s *rolePermissionService) RemovePermissionsFromRole(roleID uint, permissionIDs []uint) error {
	return s.getRepo().RemovePermissionsFromRole(roleID, permissionIDs)
}

func (s *rolePermissionService) RemoveAllPermissionsFromRole(roleID uint) error {
	return s.getRepo().RemoveAllPermissionsFromRole(roleID)
}

func (s *rolePermissionService) GetPermissionsByParentID(parentID uint) ([]model.Permission, error) {
	return s.getRepo().GetPermissionsByParentID(parentID)
}
