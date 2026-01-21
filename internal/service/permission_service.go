package service

import (
	"lighthouse-backend/internal/dto"
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/repository"
	"lighthouse-backend/pkg/database"
	"sync"
)

type PermissionService interface {
	Create(permission *model.Permission) error
	FindAll() ([]dto.PermissionResponse, error)
	FindByID(id uint) (*model.Permission, error)
	Update(permission *model.Permission) error
	Delete(id uint) error
}

type permissionService struct {
	repo repository.PermissionRepository
	once sync.Once
}

var (
	permissionServiceInstance *permissionService
	permissionServiceOnce     sync.Once
)

func GetPermissionService() PermissionService {
	permissionServiceOnce.Do(func() {
		permissionServiceInstance = &permissionService{}
	})
	return permissionServiceInstance
}

func (s *permissionService) getRepo() repository.PermissionRepository {
	s.once.Do(func() {
		s.repo = repository.NewPermissionRepository(database.GetDB())
	})
	return s.repo
}

func (s *permissionService) Create(permission *model.Permission) error {
	return s.getRepo().Create(permission)
}

func (s *permissionService) FindAll() ([]dto.PermissionResponse, error) {
	permissions, err := s.getRepo().FindAll()
	if err != nil {
		return nil, err
	}

	var permissionResponses []dto.PermissionResponse
	// 判断permission中是否parent_id为0，如果是则为一级菜单，递归查找子菜单
	var buildTree func(parentID uint) []dto.PermissionResponse
	buildTree = func(parentID uint) []dto.PermissionResponse {
		var tree []dto.PermissionResponse
		for _, perm := range permissions {
			if perm.ParentID == parentID {
				node := dto.PermissionResponse{
					Permission: perm,
					Children:   buildTree(perm.ID),
				}
				tree = append(tree, node)
			}
		}
		return tree
	}
	permissionResponses = buildTree(0)
	return permissionResponses, nil
}

func (s *permissionService) FindByID(id uint) (*model.Permission, error) {
	return s.getRepo().FindByID(id)
}

func (s *permissionService) Update(permission *model.Permission) error {
	return s.getRepo().Update(permission)
}

func (s *permissionService) Delete(id uint) error {
	return s.getRepo().Delete(id)
}
