package service

import (
	"lighthouse-backend/internal/model"
	"lighthouse-backend/internal/repository"
	"lighthouse-backend/pkg/database"
	"sync"
)

// UserService 用户服务接口
type UserService interface {
	GetAll() ([]model.User, error)
	GetByID(id uint) (*model.User, error)
	FindByID(id uint) (*model.User, error)
	FindByUsername(username string) (*model.User, error)
	Create(user *model.User) error
	Update(user *model.User) error
	Delete(id uint) error
}

type userService struct {
	repo repository.UserRepository
	once sync.Once
}

var (
	userServiceInstance UserService
	userServiceOnce     sync.Once
)

// GetUserService 获取用户服务单例
func GetUserService() UserService {
	userServiceOnce.Do(func() {
		userServiceInstance = &userService{}
	})
	return userServiceInstance
}

// getRepo 懒加载获取 Repository
func (s *userService) getRepo() repository.UserRepository {
	s.once.Do(func() {
		s.repo = repository.NewUserRepository(database.GetDB())
	})
	return s.repo
}

// GetAll 获取所有用户
func (s *userService) GetAll() ([]model.User, error) {
	return s.getRepo().FindAll()
}

// GetByID 根据ID获取用户
func (s *userService) GetByID(id uint) (*model.User, error) {
	return s.getRepo().FindByID(id)
}

// FindByID 根据ID查找用户
func (s *userService) FindByID(id uint) (*model.User, error) {
	return s.getRepo().FindByID(id)
}

// FindByUsername 根据用户名查找用户
func (s *userService) FindByUsername(username string) (*model.User, error) {
	return s.getRepo().FindByUsername(username)
}

// Create 创建用户
func (s *userService) Create(user *model.User) error {
	return s.getRepo().Create(user)
}

// Update 更新用户
func (s *userService) Update(user *model.User) error {
	// 业务逻辑：检查用户是否存在
	_, err := s.getRepo().FindByID(user.ID)
	if err != nil {
		return err
	}
	return s.getRepo().Update(user)
}

// Delete 删除用户
func (s *userService) Delete(id uint) error {
	return s.getRepo().Delete(id)
}
