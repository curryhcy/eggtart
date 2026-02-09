package service

import (
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
)

type RoleService interface {
	Create(role dto.CreateRoleRequest) error
	FindAll() ([]dto.RoleResponse, error)
	FindByID(id uint) (*model.Role, error)
	Update(role dto.UpdateRoleRequest) error
	Delete(id uint) error
	// 根据用户id查询角色列表
	FindRolesByUserID(userID uint) ([]model.Role, error)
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

func (s *roleService) Create(role dto.CreateRoleRequest) error {
	newRole := model.Role{
		Name:        role.Name,
		Description: role.Description,
		Code:        role.Code,
		Status:      role.Status,
	}
	err := s.getRepo().Create(&newRole)
	if err != nil {
		return err
	}
	if len(role.Permissions) > 0 {
		err = GetRolePermissionService().AssignPermissionsToRole(newRole.ID, role.Permissions)
		if err != nil {
			return err
		}
	}
	return err
}

func (s *roleService) FindAll() ([]dto.RoleResponse, error) {
	roles, err := s.getRepo().FindAll()
	if err != nil {
		return nil, err
	}
	var roleResponses []dto.RoleResponse
	for _, role := range roles {
		permissions, err := GetRolePermissionService().GetRolePermissions(role.ID)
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

func (s *roleService) FindByID(id uint) (*model.Role, error) {
	return s.getRepo().FindByID(id)
}

func (s *roleService) Update(role dto.UpdateRoleRequest) error {
	existingRole, err := s.getRepo().FindByID(uint(role.ID))
	if err != nil {
		return err
	}
	existingRole.Name = role.Name
	existingRole.Description = role.Description
	existingRole.Code = role.Code
	existingRole.Status = role.Status
	err = s.getRepo().Update(existingRole)
	if err != nil {
		return err
	}
	if len(role.Permissions) > 0 {
		// 先删除旧的权限关联
		err = GetRolePermissionService().RemoveAllPermissionsFromRole(existingRole.ID)
		if err != nil {
			return err
		}
		err = GetRolePermissionService().AssignPermissionsToRole(existingRole.ID, role.Permissions)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *roleService) Delete(id uint) error {
	return s.getRepo().Delete(id)
}

// 根据用户id查询角色列表
func (s *roleService) FindRolesByUserID(userID uint) ([]model.Role, error) {
	return s.getRepo().FindRolesByUserID(userID)
}
