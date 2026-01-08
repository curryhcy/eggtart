package service

import (
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/repository"
	"lighthouse-backend/pkg/database"
	"sync"
)

type UserRoleService interface {
	// 为用户分配角色
	AssignRolesToUser(userID uint, roleIDs []uint) error
	// 获取用户的所有角色
	GetUserRoles(userID uint) ([]model.Role, error)
	// 移除用户的角色
	RemoveRolesFromUser(userID uint, roleIDs []uint) error
	// 移除用户的所有角色
	RemoveAllRolesFromUser(userID uint) error
}

type userRoleService struct {
	repo repository.UserRoleRepository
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

func (s *userRoleService) getRepo() repository.UserRoleRepository {
	s.once.Do(func() {
		s.repo = repository.NewUserRoleRepository(database.GetDB())
	})
	return s.repo
}

func (s *userRoleService) AssignRolesToUser(userID uint, roleIDs []uint) error {
	return s.getRepo().AssignRolesToUser(userID, roleIDs)
}

func (s *userRoleService) GetUserRoles(userID uint) ([]model.Role, error) {
	return s.getRepo().GetUserRoles(userID)
}

func (s *userRoleService) RemoveRolesFromUser(userID uint, roleIDs []uint) error {
	return s.getRepo().RemoveRolesFromUser(userID, roleIDs)
}

func (s *userRoleService) RemoveAllRolesFromUser(userID uint) error {
	return s.getRepo().RemoveAllRolesFromUser(userID)
}
