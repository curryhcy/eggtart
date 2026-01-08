package service

import (
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/repository"
	"lighthouse-backend/pkg/database"
	"sync"
)

type RoleService interface {
	Create(role *model.Role) error
	FindAll() ([]model.Role, error)
	FindByID(id uint) (*model.Role, error)
	Update(role *model.Role) error
	Delete(id uint) error
}

type roleService struct {
	repo repository.RoleRepository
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

func (s *roleService) getRepo() repository.RoleRepository {
	s.once.Do(func() {
		s.repo = repository.NewRoleRepository(database.GetDB())
	})
	return s.repo
}

func (s *roleService) Create(role *model.Role) error {
	return s.getRepo().Create(role)
}

func (s *roleService) FindAll() ([]model.Role, error) {
	return s.getRepo().FindAll()
}

func (s *roleService) FindByID(id uint) (*model.Role, error) {
	return s.getRepo().FindByID(id)
}

func (s *roleService) Update(role *model.Role) error {
	return s.getRepo().Update(role)
}

func (s *roleService) Delete(id uint) error {
	return s.getRepo().Delete(id)
}
