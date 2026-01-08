package service

import (
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/repository"
	"lighthouse-backend/pkg/database"
	"sync"
)

type PermissionService interface {
	Create(permission *model.Permission) error
	FindAll() ([]model.Permission, error)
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

func (s *permissionService) FindAll() ([]model.Permission, error) {
	return s.getRepo().FindAll()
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
