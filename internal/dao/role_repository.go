package dao

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"strings"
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
	// FindUsersByRoleCodeAndDepartmentID 根据角色编码和部门查询启用用户
	FindUsersByRoleCodeAndDepartmentID(ctx context.Context, roleCode string, departmentID uint) ([]model.User, error)
	// FindUsersByRoleCodes 根据多个角色编码查询用户（去重）
	FindUsersByRoleCodes(ctx context.Context, roleCodes []string) ([]model.User, error)
	// FindUsersByRoleCodesPaged 根据多个角色编码分页查询用户（去重，按 users.id 升序）；keyword 非空时匹配用户名、昵称、手机号（模糊）
	FindUsersByRoleCodesPaged(ctx context.Context, roleCodes []string, keyword string, page, pageSize int) ([]model.User, int64, error)
	// FindUsersByRoleCodesWithKeyword 同分页接口过滤语义，返回全部匹配用户（去重，按 users.id 升序）
	FindUsersByRoleCodesWithKeyword(ctx context.Context, roleCodes []string, keyword string) ([]model.User, error)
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

// FindUsersByRoleCodeAndDepartmentID 根据角色编码和部门查询启用用户
func (r *roleRepository) FindUsersByRoleCodeAndDepartmentID(ctx context.Context, roleCode string, departmentID uint) ([]model.User, error) {
	var users []model.User
	if strings.TrimSpace(roleCode) == "" || departmentID == 0 {
		return users, nil
	}
	roleIDQuery := r.db.WithContext(ctx).
		Model(&model.Role{}).
		Select("id").
		Where("code = ? AND is_deleted = 0", roleCode).
		Limit(1)

	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("DISTINCT users.*").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Where("user_roles.role_id = (?) AND users.department_id = ? AND users.status = 1 AND users.is_deleted = 0 AND user_roles.is_deleted = 0", roleIDQuery, departmentID).
		Order("users.id ASC").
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

func (r *roleRepository) distinctDispatchUserIDsQuery(ctx context.Context, roleCodes []string, keyword string) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&model.User{}).
		Select("users.id").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.code IN ? AND users.status = 1 AND users.is_deleted = 0 AND user_roles.is_deleted = 0 AND roles.is_deleted = 0", roleCodes)
	if pat := dispatchUserKeywordLikePattern(keyword); pat != "" {
		q = q.Where("(users.username LIKE ? OR users.nickname LIKE ? OR users.phone LIKE ?)", pat, pat, pat)
	}
	return q.Group("users.id")
}

// FindUsersByRoleCodesPaged 根据多个角色编码分页查询用户（去重，按 users.id 升序）
func (r *roleRepository) FindUsersByRoleCodesPaged(ctx context.Context, roleCodes []string, keyword string, page, pageSize int) ([]model.User, int64, error) {
	var none []model.User
	if len(roleCodes) == 0 {
		return none, 0, nil
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > dto.PageSizeMax {
		pageSize = dto.PageSizeMax
	}
	offset := (page - 1) * pageSize

	var total int64
	if err := r.db.WithContext(ctx).Table("(?) as distinct_users", r.distinctDispatchUserIDsQuery(ctx, roleCodes, keyword)).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var ids []uint
	if err := r.distinctDispatchUserIDsQuery(ctx, roleCodes, keyword).Order("users.id ASC").Offset(offset).Limit(pageSize).Pluck("users.id", &ids).Error; err != nil {
		return nil, 0, err
	}
	if len(ids) == 0 {
		return none, total, nil
	}
	var users []model.User
	if err := r.db.WithContext(ctx).Where("id IN ? AND is_deleted = ?", ids, 0).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	byID := make(map[uint]model.User, len(users))
	for i := range users {
		byID[users[i].ID] = users[i]
	}
	ordered := make([]model.User, 0, len(ids))
	for _, id := range ids {
		if u, ok := byID[id]; ok {
			ordered = append(ordered, u)
		}
	}
	return ordered, total, nil
}

func (r *roleRepository) FindUsersByRoleCodesWithKeyword(ctx context.Context, roleCodes []string, keyword string) ([]model.User, error) {
	var none []model.User
	if len(roleCodes) == 0 {
		return none, nil
	}
	var ids []uint
	if err := r.distinctDispatchUserIDsQuery(ctx, roleCodes, keyword).Order("users.id ASC").Pluck("users.id", &ids).Error; err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return none, nil
	}
	var users []model.User
	if err := r.db.WithContext(ctx).Where("id IN ? AND is_deleted = ?", ids, 0).Find(&users).Error; err != nil {
		return nil, err
	}
	byID := make(map[uint]model.User, len(users))
	for i := range users {
		byID[users[i].ID] = users[i]
	}
	ordered := make([]model.User, 0, len(ids))
	for _, id := range ids {
		if u, ok := byID[id]; ok {
			ordered = append(ordered, u)
		}
	}
	return ordered, nil
}

// dispatchUserKeywordLikePattern 返回模糊匹配 pattern；keyword 为空或去通配后为空则返回空串（表示不按关键词过滤）
func dispatchUserKeywordLikePattern(keyword string) string {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return ""
	}
	kw = strings.ReplaceAll(kw, "%", "")
	kw = strings.ReplaceAll(kw, "_", "")
	kw = strings.TrimSpace(kw)
	if kw == "" {
		return ""
	}
	return "%" + kw + "%"
}
