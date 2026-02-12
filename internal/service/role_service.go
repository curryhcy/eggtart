package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
)

type RoleService interface {
	Create(ctx context.Context, role dto.CreateRoleRequest) error
	FindAll(ctx context.Context) ([]dto.RoleResponse, error)
	FindByID(ctx context.Context, id uint) (*model.Role, error)
	Update(ctx context.Context, role dto.UpdateRoleRequest) error
	Delete(ctx context.Context, id uint) error
	// 根据用户id查询角色列表
	FindRolesByUserID(ctx context.Context, userID uint) ([]model.Role, error)
}

type roleService struct {
	repo dao.RoleRepository
	once sync.Once
}

var (
	roleServiceInstance *roleService
	roleServiceOnce     sync.Once
)

func GetRoleService() RoleService {
	roleServiceOnce.Do(func() {
		roleServiceInstance = &roleService{}
	})
	return roleServiceInstance
}

func (s *roleService) getRepo() dao.RoleRepository {
	s.once.Do(func() {
		s.repo = dao.NewRoleRepository(database.GetDB())
	})
	return s.repo
}

func (s *roleService) Create(ctx context.Context, role dto.CreateRoleRequest) error {
	newRole := model.Role{
		Name:        role.Name,
		Description: role.Description,
		Code:        role.Code,
		Status:      role.Status,
	}
	err := s.getRepo().Create(ctx, &newRole)
	if err != nil {
		return err
	}
	if len(role.Permissions) > 0 {
		err = GetRolePermissionService().AssignPermissionsToRole(ctx, newRole.ID, role.Permissions)
		if err != nil {
			return err
		}
	}
	return err
}

func (s *roleService) FindAll(ctx context.Context) ([]dto.RoleResponse, error) {
	roles, err := s.getRepo().FindAll(ctx)
	if err != nil {
		return nil, err
	}
	var roleResponses []dto.RoleResponse
	for _, role := range roles {
		permissions, err := GetRolePermissionService().GetRolePermissions(ctx, role.ID)
		if err != nil {
			return nil, err
		}
		var permissionIDs []uint
		for _, permission := range permissions {
			permissionIDs = append(permissionIDs, permission.ID)
		}
		roleResponses = append(roleResponses, dto.RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			Code:        role.Code,
			Status:      role.Status,
			Permissions: permissionIDs,
		})
	}
	return roleResponses, nil
}

func (s *roleService) FindByID(ctx context.Context, id uint) (*model.Role, error) {
	return s.getRepo().FindByID(ctx, id)
}

func (s *roleService) Update(ctx context.Context, role dto.UpdateRoleRequest) error {
	existingRole, err := s.getRepo().FindByID(ctx, uint(role.ID))
	if err != nil {
		return err
	}
	existingRole.Name = role.Name
	existingRole.Description = role.Description
	existingRole.Code = role.Code
	existingRole.Status = role.Status
	err = s.getRepo().Update(ctx, existingRole)
	if err != nil {
		return err
	}
	if len(role.Permissions) > 0 {
		// 先删除旧的权限关联
		err = GetRolePermissionService().RemoveAllPermissionsFromRole(ctx, existingRole.ID)
		if err != nil {
			return err
		}
		err = GetRolePermissionService().AssignPermissionsToRole(ctx, existingRole.ID, role.Permissions)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *roleService) Delete(ctx context.Context, id uint) error {
	return s.getRepo().Delete(ctx, id)
}

// 根据用户id查询角色列表
func (s *roleService) FindRolesByUserID(ctx context.Context, userID uint) ([]model.Role, error) {
	return s.getRepo().FindRolesByUserID(ctx, userID)
}
