package service

import (
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/repository"
	"lighthouse-backend/pkg/database"
	"sync"
)

type DepartmentService interface {
	Create(department *model.Department) error
	FindAll() ([]model.Department, error)
	FindByID(id uint) (*model.Department, error)
	Update(department *model.Department) error
	Delete(id uint) error
}

type departmentService struct {
	repo repository.DepartmentRepository
	once sync.Once
}

var (
	departmentServiceInstance *departmentService
	departmentServiceOnce     sync.Once
)

func GetDepartmentService() DepartmentService {
	departmentServiceOnce.Do(func() {
		departmentServiceInstance = &departmentService{}
	})
	return departmentServiceInstance
}

func (s *departmentService) getRepo() repository.DepartmentRepository {
	s.once.Do(func() {
		s.repo = repository.NewDepartmentRepository(database.GetDB())
	})
	return s.repo
}

func (s *departmentService) Create(department *model.Department) error {
	return s.getRepo().Create(department)
}

func (s *departmentService) FindAll() ([]model.Department, error) {
	return s.getRepo().FindAll()
}

func (s *departmentService) FindByID(id uint) (*model.Department, error) {
	return s.getRepo().FindByID(id)
}

func (s *departmentService) Update(department *model.Department) error {
	return s.getRepo().Update(department)
}

func (s *departmentService) Delete(id uint) error {
	return s.getRepo().Delete(id)
}
