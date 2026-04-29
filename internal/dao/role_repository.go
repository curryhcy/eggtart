package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

	"gorm.io/gorm"
)

type RoleRepository interface {
	Create(ctx context.Context, role *model.Role) error
	FindAll(ctx context.Context) ([]model.Role, error)
	FindByID(ctx context.Context, id uint) (*model.Role, error)
	Update(ctx context.Context, role *model.Role) error
	Delete(ctx context.Context, id uint) error
	FindRolesByUserID(ctx context.Context, userID uint) ([]model.Role, error)
	// FindUsersByRoleCode 根据角色编码查询具有该角色的所有用户
	FindUsersByRoleCode(ctx context.Context, roleCode string) ([]model.User, error)
	// FindUsersByRoleCodes 根据多个角色编码查询用户（去重）
	FindUsersByRoleCodes(ctx context.Context, roleCodes []string) ([]model.User, error)
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) Create(ctx context.Context, role *model.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *roleRepository) FindAll(ctx context.Context) ([]model.Role, error) {
	var roles []model.Role
	err := r.db.WithContext(ctx).Where("is_deleted = ?", 0).Find(&roles).Error
	return roles, err
}

func (r *roleRepository) FindByID(ctx context.Context, id uint) (*model.Role, error) {
	var role model.Role
	err := r.db.WithContext(ctx).Where("id = ? AND is_deleted = ?", id, 0).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Update(ctx context.Context, role *model.Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

func (r *roleRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&model.Role{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_deleted": 1,
		"deleted_at": time.Now(),
	}).Error
}

// 根据用户id返回角色列表,不要user_roles表中的deleted_at字段
func (r *roleRepository) FindRolesByUserID(ctx context.Context, userID uint) ([]model.Role, error) {
	var roles []model.Role
	err := r.db.WithContext(ctx).
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ? AND roles.is_deleted = 0 AND user_roles.is_deleted = 0", userID).
		Find(&roles).Error
	return roles, err
}

// FindUsersByRoleCode 根据角色编码查询具有该角色的所有用户
func (r *roleRepository) FindUsersByRoleCode(ctx context.Context, roleCode string) ([]model.User, error) {
	var users []model.User
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.code = ? AND users.status = 1 AND users.is_deleted = 0 AND user_roles.is_deleted = 0 AND roles.is_deleted = 0", roleCode).
		Find(&users).Error
	return users, err
}

// FindUsersByRoleCodes 根据多个角色编码查询用户（去重）
func (r *roleRepository) FindUsersByRoleCodes(ctx context.Context, roleCodes []string) ([]model.User, error) {
	var users []model.User
	if len(roleCodes) == 0 {
		return users, nil
	}
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("DISTINCT users.*").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.code IN ? AND users.status = 1 AND users.is_deleted = 0 AND user_roles.is_deleted = 0 AND roles.is_deleted = 0", roleCodes).
		Find(&users).Error
	return users, err
}
