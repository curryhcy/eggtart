package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
)

type PermissionService interface {
	Create(ctx context.Context, permission *model.Permission) error
	FindAll(ctx context.Context) ([]dto.PermissionResponse, error)
	FindByID(ctx context.Context, id uint) (*model.Permission, error)
	Update(ctx context.Context, permission *model.Permission) error
	Delete(ctx context.Context, id uint) error
}

type permissionService struct {
	repo dao.PermissionRepository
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

func (s *permissionService) getRepo() dao.PermissionRepository {
	s.once.Do(func() {
		s.repo = dao.NewPermissionRepository(database.GetDB())
	})
	return s.repo
}

func (s *permissionService) Create(ctx context.Context, permission *model.Permission) error {
	return s.getRepo().Create(ctx, permission)
}

func (s *permissionService) FindAll(ctx context.Context) ([]dto.PermissionResponse, error) {
	permissions, err := s.getRepo().FindAll(ctx)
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

func (s *permissionService) FindByID(ctx context.Context, id uint) (*model.Permission, error) {
	return s.getRepo().FindByID(ctx, id)
}

func (s *permissionService) Update(ctx context.Context, permission *model.Permission) error {
	return s.getRepo().Update(ctx, permission)
}

func (s *permissionService) Delete(ctx context.Context, id uint) error {
	return s.getRepo().Delete(ctx, id)
}
