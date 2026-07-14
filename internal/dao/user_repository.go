package dao

import (
	"context"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// UserRepository 用户数据访问层接口
type UserRepository interface {
	FindAll(ctx context.Context) ([]model.User, error)
	ListDistinctSeatLevels(ctx context.Context) ([]string, error)
	FindByID(ctx context.Context, id uint) (*model.User, error)
	// FindByIDs 根据ID批量查找未删除的用户
	// FindByDepartmentIDs 根据部门ID批量查找未删除的用户
	FindByIDs(ctx context.Context, ids []uint) ([]model.User, error)
	FindByDepartmentIDs(ctx context.Context, departmentIDs []uint) ([]model.User, error)
	FindEnableByDepartmentIDs(ctx context.Context, departmentIDs []uint, qnos []string) ([]model.User, error)
	FindIDsByDepartmentIDsPaged(ctx context.Context, departmentIDs []uint, offset, limit int) ([]uint, error)
	CountByDepartmentIDs(ctx context.Context, departmentIDs []uint) (int64, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByEmails(ctx context.Context, emails []string) ([]model.User, error)
	FindByUsernames(ctx context.Context, usernames []string) ([]model.User, error)
	FindByCnos(ctx context.Context, cnos []string) ([]model.User, error)
	FindNicknamesByIDs(ctx context.Context, ids []uint) (map[uint]string, error)
	Create(ctx context.Context, user *model.User) error
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id uint) error
	FindAllByParams(ctx context.Context, req dto.UserRequest) ([]model.User, int64, error)
	UpdateSyncToMilkTea(ctx context.Context, id uint, syncToMilkTea bool) error
	UpdateTeamLeader(ctx context.Context, id uint, isTeamLeader int) error
	BatchUpdateSeatLevelsByUsername(ctx context.Context, seatLevelByUsername map[string]string) (int64, []string, error)
	BatchUpdateUserFieldsByID(ctx context.Context, updatesByID map[uint]map[string]interface{}) (int64, []uint, error)
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓库实例
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

// FindAll 获取所有未删除的用户
func (r *userRepository) FindAll(ctx context.Context) ([]model.User, error) {
	var users []model.User
	err := r.db.WithContext(ctx).Where("is_deleted = ?", 0).Find(&users).Error
	return users, err
}

// ListDistinctSeatLevels 查询 users 表去重后的 seat_level 集合（过滤空值）
func (r *userRepository) ListDistinctSeatLevels(ctx context.Context) ([]string, error) {
	var seatLevels []string
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("is_deleted = ? AND seat_level IS NOT NULL AND seat_level <> ?", 0, "").
		Distinct("seat_level").
		Order("seat_level ASC").
		Pluck("seat_level", &seatLevels).Error
	return seatLevels, err
}

// FindByID 根据ID查找未删除的用户
func (r *userRepository) FindByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("id = ? AND is_deleted = ?", id, 0).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByIDs 根据ID批量查找未删除的用户
func (r *userRepository) FindByIDs(ctx context.Context, ids []uint) ([]model.User, error) {
	var users []model.User
	if len(ids) == 0 {
		return users, nil
	}
	err := r.db.WithContext(ctx).Where("id IN ? AND is_deleted = ?", ids, 0).Find(&users).Error
	return users, err
}

func (r *userRepository) FindByDepartmentIDs(ctx context.Context, departmentIDs []uint) ([]model.User, error) {
	var users []model.User
	if len(departmentIDs) == 0 {
		return users, nil
	}
	err := r.db.WithContext(ctx).Where("department_id IN ? AND is_deleted = ?", departmentIDs, 0).Find(&users).Error
	return users, err
}

func (r *userRepository) FindEnableByDepartmentIDs(ctx context.Context, departmentIDs []uint, qnos []string) ([]model.User, error) {
	var users []model.User
	query := r.db.WithContext(ctx).Where("is_deleted = ? AND status = ?", 0, 1)
	if len(departmentIDs) > 0 {
		query = query.Where("department_id IN ?", departmentIDs)
	}
	cleanedQnos := make([]string, 0, len(qnos))
	for _, qno := range qnos {
		qno = strings.TrimSpace(qno)
		if qno == "" {
			continue
		}
		cleanedQnos = append(cleanedQnos, qno)
	}
	if len(cleanedQnos) > 0 {
		orConditions := make([]string, 0, len(cleanedQnos))
		orArgs := make([]interface{}, 0, len(cleanedQnos))
		for _, qno := range cleanedQnos {
			orConditions = append(orConditions, "qnos LIKE ?")
			orArgs = append(orArgs, "%"+qno+"%")
		}
		query = query.Where("("+strings.Join(orConditions, " OR ")+")", orArgs...)
	}
	err := query.Find(&users).Error
	return users, err
}

// FindByUsername 根据用户名查找用户（未删除）
func (r *userRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).Where("is_deleted = ?", 0).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail 根据邮箱查找用户（未删除）
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).Where("is_deleted = ?", 0).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmails 根据邮箱列表批量查找用户（未删除）
func (r *userRepository) FindByEmails(ctx context.Context, emails []string) ([]model.User, error) {
	var users []model.User
	if len(emails) == 0 {
		return users, nil
	}
	err := r.db.WithContext(ctx).Where("email IN ? AND is_deleted = ?", emails, 0).Find(&users).Error
	return users, err
}

// FindByUsernames 根据用户名列表批量查找用户（未删除）
func (r *userRepository) FindByUsernames(ctx context.Context, usernames []string) ([]model.User, error) {
	var users []model.User
	if len(usernames) == 0 {
		return users, nil
	}
	err := r.db.WithContext(ctx).Where("username IN ? AND is_deleted = ?", usernames, 0).Find(&users).Error
	return users, err
}

// FindByCnos 根据 cno 批量查找用户（未删除）。
// 转换规则：4 位 cno 去掉前导 0 后即为 users.id，例如 0049 -> 49。
func (r *userRepository) FindByCnos(ctx context.Context, cnos []string) ([]model.User, error) {
	return r.FindByIDs(ctx, convertCnosToUserIDs(cnos))
}

// FindNicknamesByIDs 根据用户ID批量查询昵称（过滤已删除用户）。
func (r *userRepository) FindNicknamesByIDs(ctx context.Context, ids []uint) (map[uint]string, error) {
	result := make(map[uint]string)
	if len(ids) == 0 {
		return result, nil
	}

	type userNicknameRow struct {
		ID       uint   `gorm:"column:id"`
		Nickname string `gorm:"column:nickname"`
	}

	rows := make([]userNicknameRow, 0, len(ids))
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("id, nickname").
		Where("id IN ? AND is_deleted = ?", ids, 0).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		result[row.ID] = strings.TrimSpace(row.Nickname)
	}

	return result, nil
}

// Create 创建用户
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// Update 更新用户（仅更新字段，不改变删除标志）
func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete 软删除用户：设置 is_deleted=1 并更新 deleted_at 时间
func (r *userRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_deleted": 1,
		"deleted_at": time.Now(),
	}).Error
}

func (r *userRepository) FindAllByParams(ctx context.Context, req dto.UserRequest) ([]model.User, int64, error) {
	var users []model.User
	query := r.db.WithContext(ctx).Model(&model.User{}).Where("is_deleted = ?", 0)
	if req.UserID > 0 {
		query = query.Where("id = ?", req.UserID)
	}
	if req.Name != "" {
		query = query.Where("(username LIKE ? OR nickname LIKE ?)", "%"+req.Name+"%", "%"+req.Name+"%")
	}
	if req.Nickname != "" {
		query = query.Where("nickname LIKE ?", "%"+req.Nickname+"%")
	}
	if req.Email != "" {
		query = query.Where("email LIKE ?", "%"+req.Email+"%")
	}
	if req.UserIDCard != "" {
		query = query.Where("user_id_card = ?", req.UserIDCard)
	}
	if req.SeatLevel != "" {
		query = query.Where("seat_level = ?", req.SeatLevel)
	}
	if len(req.DepartmentIDs) > 0 {
		query = query.Where("department_id IN ?", req.DepartmentIDs)
	} else if req.DepartmentID > 0 {
		query = query.Where("department_id = ?", req.DepartmentID)
	}
	var total int64
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = query.Offset((req.PageReq.Page - 1) * req.PageReq.PageSize).Limit(req.PageReq.PageSize).Find(&users).Error
	return users, total, err
}

// UpdateSyncToMilkTea 只更��� sync_to_milk_tea 字段
func (r *userRepository) UpdateSyncToMilkTea(ctx context.Context, id uint, syncToMilkTea bool) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("sync_to_milk_tea", syncToMilkTea).Error
}

// UpdateTeamLeader 更新是否为班组长
func (r *userRepository) UpdateTeamLeader(ctx context.Context, id uint, isTeamLeader int) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("is_team_leader", isTeamLeader).Error
}

func (r *userRepository) BatchUpdateSeatLevelsByUsername(ctx context.Context, seatLevelByUsername map[string]string) (int64, []string, error) {
	if len(seatLevelByUsername) == 0 {
		return 0, nil, nil
	}

	usernames := make([]string, 0, len(seatLevelByUsername))
	for username := range seatLevelByUsername {
		if strings.TrimSpace(username) == "" {
			continue
		}
		usernames = append(usernames, username)
	}
	if len(usernames) == 0 {
		return 0, nil, nil
	}

	var existingUsers []model.User
	if err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("username").
		Where("username IN ? AND is_deleted = ?", usernames, 0).
		Find(&existingUsers).Error; err != nil {
		return 0, nil, err
	}

	existingSet := make(map[string]struct{}, len(existingUsers))
	for _, user := range existingUsers {
		existingSet[user.Username] = struct{}{}
	}

	missing := make([]string, 0)
	for _, username := range usernames {
		if _, ok := existingSet[username]; !ok {
			missing = append(missing, username)
		}
	}

	var affected int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for username := range existingSet {
			result := tx.Model(&model.User{}).
				Where("username = ? AND is_deleted = ?", username, 0).
				Update("seat_level", seatLevelByUsername[username])
			if result.Error != nil {
				return result.Error
			}
			affected += result.RowsAffected
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}

	return affected, missing, nil
}

func (r *userRepository) BatchUpdateUserFieldsByID(ctx context.Context, updatesByID map[uint]map[string]interface{}) (int64, []uint, error) {
	if len(updatesByID) == 0 {
		return 0, nil, nil
	}

	ids := make([]uint, 0, len(updatesByID))
	for id, updates := range updatesByID {
		if id == 0 || len(updates) == 0 {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return 0, nil, nil
	}

	var existingUsers []model.User
	if err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("id").
		Where("id IN ? AND is_deleted = ?", ids, 0).
		Find(&existingUsers).Error; err != nil {
		return 0, nil, err
	}

	existingSet := make(map[uint]struct{}, len(existingUsers))
	for _, user := range existingUsers {
		existingSet[user.ID] = struct{}{}
	}

	missing := make([]uint, 0)
	for _, id := range ids {
		if _, ok := existingSet[id]; !ok {
			missing = append(missing, id)
		}
	}

	var affected int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for id := range existingSet {
			updates := updatesByID[id]
			if len(updates) == 0 {
				continue
			}
			normalizedUpdates, normalizeErr := normalizeUserUpdateFields(updates)
			if normalizeErr != nil {
				return normalizeErr
			}
			result := tx.Model(&model.User{}).
				Where("id = ? AND is_deleted = ?", id, 0).
				Updates(normalizedUpdates)
			if result.Error != nil {
				return result.Error
			}
			affected += result.RowsAffected
		}
		return nil
	})
	if err != nil {
		return 0, nil, err
	}

	return affected, missing, nil
}

func normalizeUserUpdateFields(updates map[string]interface{}) (map[string]interface{}, error) {
	normalized := make(map[string]interface{}, len(updates))
	for key, value := range updates {
		if key != "qnos" {
			normalized[key] = value
			continue
		}

		switch q := value.(type) {
		case []string:
			bytes, err := json.Marshal(q)
			if err != nil {
				return nil, err
			}
			normalized[key] = string(bytes)
		case []interface{}:
			items := make([]string, 0, len(q))
			for _, item := range q {
				text, ok := item.(string)
				if !ok {
					continue
				}
				if strings.TrimSpace(text) == "" {
					continue
				}
				items = append(items, strings.TrimSpace(text))
			}
			bytes, err := json.Marshal(items)
			if err != nil {
				return nil, err
			}
			normalized[key] = string(bytes)
		default:
			normalized[key] = value
		}
	}
	return normalized, nil
}

func (r *userRepository) FindIDsByDepartmentIDsPaged(ctx context.Context, departmentIDs []uint, offset, limit int) ([]uint, error) {
	ids := make([]uint, 0)
	if len(departmentIDs) == 0 || limit <= 0 {
		return ids, nil
	}
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Select("id").
		Where("department_id IN ? AND is_deleted = ?", departmentIDs, 0).
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Pluck("id", &ids).Error
	return ids, err
}

func (r *userRepository) CountByDepartmentIDs(ctx context.Context, departmentIDs []uint) (int64, error) {
	if len(departmentIDs) == 0 {
		return 0, nil
	}
	var total int64
	err := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("department_id IN ? AND is_deleted = ?", departmentIDs, 0).
		Count(&total).Error
	return total, err
}

func convertCnosToUserIDs(cnos []string) []uint {
	ids := make([]uint, 0, len(cnos))
	seen := make(map[uint]struct{}, len(cnos))
	for _, cno := range cnos {
		trimmed := strings.TrimSpace(cno)
		if trimmed == "" {
			continue
		}
		trimmed = strings.TrimLeft(trimmed, "0")
		if trimmed == "" {
			continue
		}
		parsed, err := strconv.ParseUint(trimmed, 10, 64)
		if err != nil || parsed == 0 {
			continue
		}
		id := uint(parsed)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}
