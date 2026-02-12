package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"sync"
)

type DepartmentService interface {
	Create(ctx context.Context, department *model.Department) error
	FindAll(ctx context.Context) ([]dto.DepartmentResponse, error)
	FindByID(ctx context.Context, id uint) (*model.Department, error)
	Update(ctx context.Context, department *model.Department) error
	Delete(ctx context.Context, id uint) error
}

type departmentService struct {
	repo dao.DepartmentRepository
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

func (s *departmentService) getRepo() dao.DepartmentRepository {
	s.once.Do(func() {
		s.repo = dao.NewDepartmentRepository(database.GetDB())
	})
	return s.repo
}

func (s *departmentService) Create(ctx context.Context, department *model.Department) error {
	return s.getRepo().Create(ctx, department)
}

func (s *departmentService) FindAll(ctx context.Context) ([]dto.DepartmentResponse, error) {
	departments, err := s.getRepo().FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var departmentResponses []dto.DepartmentResponse
	// 判断department中是否parent_id为0，如果是则为一级部门，递归查找子部门
	var buildTree func(parentID uint) []dto.DepartmentResponse
	buildTree = func(parentID uint) []dto.DepartmentResponse {
		var tree []dto.DepartmentResponse
		for _, dept := range departments {
			if dept.ParentID == parentID {
				node := dto.DepartmentResponse{
					Department: dept,
					Children:   buildTree(dept.ID),
				}
				tree = append(tree, node)
			}
		}
		return tree
	}
	departmentResponses = buildTree(0)

	return departmentResponses, nil
}
func (s *departmentService) FindByID(ctx context.Context, id uint) (*model.Department, error) {
	return s.getRepo().FindByID(ctx, id)
}

func (s *departmentService) Update(ctx context.Context, department *model.Department) error {
	return s.getRepo().Update(ctx, department)
}

func (s *departmentService) Delete(ctx context.Context, id uint) error {
	return s.getRepo().Delete(ctx, id)
}
