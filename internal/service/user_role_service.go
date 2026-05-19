package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
)

type UserRoleService interface {
	// 为用户分配角色
	AssignRolesToUser(ctx context.Context, userID uint, roleIDs []uint) error
	// 获取用户的所有角色
	GetUserRoles(ctx context.Context, userID uint) ([]model.Role, error)
	// 批量获取用户角色ID
	GetUserRoleIDsByUserIDs(ctx context.Context, userIDs []uint) (map[uint][]uint, error)
	// 移除用户的角色
	RemoveRolesFromUser(ctx context.Context, userID uint, roleIDs []uint) error
	// 移除用户的所有角色
	RemoveAllRolesFromUser(ctx context.Context, userID uint) error
}

type userRoleService struct {
	repo dao.UserRoleRepository
	once sync.Once
}

var (
	userRoleServiceInstance *userRoleService
	userRoleServiceOnce     sync.Once
)

func GetUserRoleService() UserRoleService {
	userRoleServiceOnce.Do(func() {
		userRoleServiceInstance = &userRoleService{}
	})
	return userRoleServiceInstance
}

func (s *userRoleService) getRepo() dao.UserRoleRepository {
	s.once.Do(func() {
		s.repo = dao.NewUserRoleRepository(database.GetDB())
	})
	return s.repo
}

func (s *userRoleService) AssignRolesToUser(ctx context.Context, userID uint, roleIDs []uint) error {
	return s.getRepo().AssignRolesToUser(ctx, userID, roleIDs)
}

func (s *userRoleService) GetUserRoles(ctx context.Context, userID uint) ([]model.Role, error) {
	return s.getRepo().GetUserRoles(ctx, userID)
}

func (s *userRoleService) GetUserRoleIDsByUserIDs(ctx context.Context, userIDs []uint) (map[uint][]uint, error) {
	return s.getRepo().GetUserRoleIDsByUserIDs(ctx, userIDs)
}

func (s *userRoleService) RemoveRolesFromUser(ctx context.Context, userID uint, roleIDs []uint) error {
	return s.getRepo().RemoveRolesFromUser(ctx, userID, roleIDs)
}

func (s *userRoleService) RemoveAllRolesFromUser(ctx context.Context, userID uint) error {
	return s.getRepo().RemoveAllRolesFromUser(ctx, userID)
}
