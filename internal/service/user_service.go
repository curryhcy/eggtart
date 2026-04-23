package service

import (
	"context"
	crand "crypto/rand"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/client/sms"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/utils"
	"fmt"
	"log"
	"math/big"
	"strings"
	"sync"
)

//nolint:unused
const userByIDCachePrefix = "cache:user:id:"

//nolint:unused
func userByIDCacheKey(id uint) string {
	return fmt.Sprintf("%s%d", userByIDCachePrefix, id)
}

// UserService 用户服务接口
type UserService interface {
	GetAll(ctx context.Context, req dto.UserRequest) ([]dto.UserListItem, int64, error)
	GetSimpleList(ctx context.Context) ([]dto.UserSimpleItem, error)
	GetByID(ctx context.Context, id uint) (*model.User, error)
	FindByID(ctx context.Context, id uint) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	Create(ctx context.Context, user dto.UserCreateRequest) error
	Update(ctx context.Context, user dto.UserUpdateRequest) error
	Delete(ctx context.Context, id uint) error
	ResetPassword(ctx context.Context, id uint) (*dto.UserResetPasswordResponse, error)
	FindPermissionsByUserID(ctx context.Context, userID uint) ([]model.Permission, error)
	// 根据用户id获取角色列表
	FindRolesByUserID(ctx context.Context, userID uint) ([]model.Role, error)
	// 根据部门id查找部门
	FindDepartmentByID(ctx context.Context, departmentID uint) (*model.Department, error)
	// 搜索用户（用于工单分配下拉）
	Search(ctx context.Context, req dto.UserSearchReq) (*dto.PageResp[dto.UserSearchItem], error)
}

type userService struct {
	repo             dao.UserRepository
	agentProfileRepo dao.AgentProfileRepository
	roleRepo         dao.RoleRepository
	departmentRepo   dao.DepartmentRepository
	once             sync.Once
}

var (
	userServiceInstance UserService
	userServiceOnce     sync.Once
	PASSWORD            = "hpbx123456" // 默认密码
)

// GetUserService 获取用户服务单例
func GetUserService() UserService {
	userServiceOnce.Do(func() {
		userServiceInstance = &userService{}
	})
	return userServiceInstance
}

// getRepo 懒加载获取 Repository
func (s *userService) getRepo() dao.UserRepository {
	s.once.Do(func() {
		s.repo = dao.NewUserRepository(database.GetDB())
		s.agentProfileRepo = dao.NewAgentProfileRepository(database.GetDB())
		s.roleRepo = dao.NewRoleRepository(database.GetDB())
		s.departmentRepo = dao.NewDepartmentRepository(database.GetDB())
	})
	return s.repo
}

// GetAll 获取所有用户
func (s *userService) GetAll(ctx context.Context, req dto.UserRequest) ([]dto.UserListItem, int64, error) {
	if req.DepartmentID > 0 {
		departmentIDs, err := s.collectDepartmentIDs(ctx, req.DepartmentID)
		if err != nil {
			return nil, 0, err
		}
		req.DepartmentIDs = departmentIDs
	}

	users, total, err := s.getRepo().FindAllByParams(ctx, req)
	if err != nil {
		return nil, 0, err
	}

	// 批量获取用户ID
	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	// 批量查询坐席档案
	agentProfiles, err := s.agentProfileRepo.FindByUserIDs(ctx, userIDs)
	if err != nil {
		agentProfiles = []model.AgentProfile{}
	}
	profileMap := make(map[uint]*model.AgentProfile)
	for i := range agentProfiles {
		profileMap[agentProfiles[i].UserID] = &agentProfiles[i]
	}

	var userList []dto.UserListItem
	for _, user := range users {
		roleIds := []uint{}
		userRoles, err := GetUserRoleService().GetUserRoles(ctx, user.ID)
		if err == nil {
			for _, ur := range userRoles {
				roleIds = append(roleIds, ur.ID)
			}
		}

		// 获取坐席档案，如果没有则使用默认值
		acceptOrderSwitch := 0
		if profile, exists := profileMap[user.ID]; exists {
			acceptOrderSwitch = profile.AcceptOrderSwitch
		}

		userList = append(userList, dto.UserListItem{
			ID:                user.ID,
			Username:          user.Username,
			Nickname:          user.Nickname,
			Email:             user.Email,
			Phone:             user.Phone,
			Status:            user.Status,
			DepartmentID:      user.DepartmentID,
			RoleIDs:           roleIds,
			Qnos:              user.Qnos,
			AcceptOrderSwitch: acceptOrderSwitch,
		})
	}
	return userList, total, nil
}

//nolint:all
func (s *userService) collectDepartmentIDs(ctx context.Context, rootDepartmentID uint) ([]uint, error) {
	if rootDepartmentID == 0 {
		return nil, nil
	}

	// Ensure repositories are initialized.
	s.getRepo()

	departments, err := s.departmentRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	childrenByParent := make(map[uint][]uint, len(departments))
	departmentExists := false
	for _, department := range departments {
		if department.ID == rootDepartmentID {
			departmentExists = true
		}
		childrenByParent[department.ParentID] = append(childrenByParent[department.ParentID], department.ID)
	}

	if !departmentExists {
		return []uint{rootDepartmentID}, nil
	}

	result := make([]uint, 0, 8)
	queue := []uint{rootDepartmentID}
	visited := make(map[uint]struct{}, 8)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if _, ok := visited[current]; ok {
			continue
		}
		visited[current] = struct{}{}
		result = append(result, current)
		queue = append(queue, childrenByParent[current]...)
	}

	return result, nil
}

// GetSimpleList 获取所有用户（简洁版）
func (s *userService) GetSimpleList(ctx context.Context) ([]dto.UserSimpleItem, error) {
	users, err := s.getRepo().FindAll(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]dto.UserSimpleItem, 0, len(users))
	for _, user := range users {
		name := strings.TrimSpace(user.Nickname)
		if name == "" {
			name = strings.TrimSpace(user.Username)
		}
		items = append(items, dto.UserSimpleItem{
			ID:   user.ID,
			Name: name,
		})
	}
	return items, nil
}

// GetByID 根据ID获取用户
func (s *userService) GetByID(ctx context.Context, id uint) (*model.User, error) {
	return s.getRepo().FindByID(ctx, id)
}

// FindByID 根据ID查找用户
func (s *userService) FindByID(ctx context.Context, id uint) (*model.User, error) {
	return s.getRepo().FindByID(ctx, id)
}

// FindByUsername 根据用户名查找用户
func (s *userService) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	return s.getRepo().FindByUsername(ctx, username)
}

// Create 创建用户
//
//nolint:mnd // 包含业务常量，如话机类型和权限设置
func (s *userService) Create(ctx context.Context, req dto.UserCreateRequest) error {
	existingUser, _ := s.FindByUsername(ctx, req.Username)
	if existingUser != nil {
		return fmt.Errorf("用户名已存在")
	}
	password := PASSWORD // 默认密码
	if req.Password != "" {
		password = req.Password
	}
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	user := &model.User{
		Username:     req.Username,
		Password:     hashedPassword,
		Nickname:     req.Nickname,
		Email:        req.Email,
		Phone:        req.Phone,
		Status:       int(req.Status),
		DepartmentID: req.DepartmentID,
		Qnos:         req.Qnos,
	}
	if err := s.getRepo().Create(ctx, user); err != nil {
		return err
	}

	// 创建坐席档案
	agentProfile := &model.AgentProfile{
		AuditModel: model.AuditModel{
			CreatedBy: user.ID,
			UpdatedBy: user.ID,
		},
		UserID:            user.ID,
		AcceptOrderSwitch: int(req.AcceptOrderSwitch),
	}
	if err := s.agentProfileRepo.Create(ctx, agentProfile); err != nil {
		log.Printf("创建用户坐席档案失败: userID=%d, err=%v", user.ID, err)
	}

	// 分配角色
	if len(req.RoleIDs) > 0 {
		err := GetUserRoleService().AssignRolesToUser(ctx, user.ID, req.RoleIDs)
		if err != nil {
			return err
		}
	}
	// 判断是否需要同步到天润系统（有队列才同步）
	if len(req.Qnos) > 0 {
		// 创建话机
		_, err := GetClinkService().CreateExten(ctx, &clinkcc.CreateExtenRequest{
			ExtenNumber: fmt.Sprintf("%04d", user.ID),
			Password:    password,
			AreaCode:    "021",
			Type:        2,
			Allow:       6,
		})
		if err != nil {
			log.Printf("创建话机失败: userID=%d, err=%v", user.ID, err)
			return err
		}
		log.Printf("成功创建话机: userID=%d, exten=%s", user.ID, fmt.Sprintf("%04d", user.ID))
		// 创建天润坐席
		_, err = GetClinkService().CreateClient(ctx, &clinkcc.CreateClientRequest{
			Cno:      fmt.Sprintf("%04d", user.ID),
			Name:     req.Username,
			AreaCode: "021",
			Password: "82a287575927febff7e71a1f330d8c75", // 固定密码, 需和天润对接
			Qnos:     req.Qnos,
		})
		if err != nil {
			log.Printf("创建天润坐席: userID=%d, err=%v", user.ID, err)
			return err
		}
		log.Printf("成功创建用户并同步到天润系统: userID=%d, username=%s", user.ID, req.Username)
	}

	if user.Phone != "" {
		msgID, smsErr := sms.SendPasswordResetSMS(ctx, user.Phone, password)
		log.Printf("创建用户发送初始密码短信: userID=%d phone=%s msgID=%s err=%v", user.ID, user.Phone, msgID, smsErr)
	}

	return nil
}

// Update 更新用户
//
//nolint:mnd // 包含业务常量，如话机类型和权限设置
func (s *userService) Update(ctx context.Context, user dto.UserUpdateRequest) error {
	// 业务逻辑：检查用户是否存在
	currentUser, err := s.getRepo().FindByID(ctx, user.ID)
	if err != nil {
		return err
	}
	// 更新用户信息
	updatedUser := &model.User{
		Username:     user.Username,
		Nickname:     user.Nickname,
		Email:        user.Email,
		Phone:        user.Phone,
		Status:       int(user.Status),
		DepartmentID: user.DepartmentID,
		Password:     currentUser.Password,
		BaseModel: model.BaseModel{
			ID: user.ID,
		},
		Qnos: user.Qnos,
	}
	if err := s.getRepo().Update(ctx, updatedUser); err != nil {
		return err
	}
	// 更新用户角色
	existingRoles, err := GetUserRoleService().GetUserRoles(ctx, user.ID)
	if err != nil {
		return err
	}
	existingRoleIDs := make(map[uint]bool)
	for _, r := range existingRoles {
		existingRoleIDs[r.ID] = true
	}
	newRoleIDs := make(map[uint]bool)
	for _, id := range user.RoleIDs {
		newRoleIDs[id] = true
	}
	var rolesToAdd []uint
	var rolesToRemove []uint
	for id := range newRoleIDs {
		if !existingRoleIDs[id] {
			rolesToAdd = append(rolesToAdd, id)
		}
	}
	for id := range existingRoleIDs {
		if !newRoleIDs[id] {
			rolesToRemove = append(rolesToRemove, id)
		}
	}
	if len(rolesToAdd) > 0 {
		err = GetUserRoleService().AssignRolesToUser(ctx, user.ID, rolesToAdd)
		if err != nil {
			return err
		}
	}
	if len(rolesToRemove) > 0 {
		err = GetUserRoleService().RemoveRolesFromUser(ctx, user.ID, rolesToRemove)
		if err != nil {
			return err
		}
	}

	// 判断之前是否绑定了天润系统
	if currentUser.Qnos == nil && user.Qnos != nil {
		// 创建话机
		_, err := GetClinkService().CreateExten(ctx, &clinkcc.CreateExtenRequest{
			ExtenNumber: fmt.Sprintf("%04d", user.ID),
			Password:    PASSWORD,
			AreaCode:    "021",
			Type:        2,
			Allow:       6,
		})
		if err != nil {
			return err
		}
		// 创建天润坐席
		_, err = GetClinkService().CreateClient(ctx, &clinkcc.CreateClientRequest{
			Cno:      fmt.Sprintf("%04d", user.ID),
			Name:     user.Username,
			AreaCode: "021",
			Password: "82a287575927febff7e71a1f330d8c75", // 固定密码, 需和天润对接
			Qnos:     user.Qnos,
		})
		if err != nil {
			return err
		}
	} else {
		// 更新天润坐席
		_, err = GetClinkService().UpdateClient(ctx, &clinkcc.CreateClientRequest{
			Cno:      fmt.Sprintf("%04d", user.ID),
			Name:     user.Username,
			AreaCode: "021",
			Password: "82a287575927febff7e71a1f330d8c75", // 固定密码, 需和天润对接
			Qnos:     user.Qnos,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Delete 删除用户
func (s *userService) Delete(ctx context.Context, id uint) error {
	return s.getRepo().Delete(ctx, id)
}

// ResetPassword 重置密码
//
//nolint:mnd
func (s *userService) ResetPassword(ctx context.Context, id uint) (*dto.UserResetPasswordResponse, error) {
	user, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user.Phone == "" {
		return nil, fmt.Errorf("用户手机号为空，无法发送重置密码短信")
	}

	plainPwd, err := generateRandomPassword(10)
	if err != nil {
		return nil, err
	}
	hashedPassword, err := utils.HashPassword(plainPwd)
	if err != nil {
		return nil, err
	}

	user.Password = hashedPassword
	if err := s.getRepo().Update(ctx, user); err != nil {
		return nil, err
	}

	smsContent := fmt.Sprintf("您的密码是%s", plainPwd)
	resp := &dto.UserResetPasswordResponse{
		UserID:        user.ID,
		Phone:         user.Phone,
		PlainPassword: plainPwd,
		SMSContent:    smsContent,
	}

	msgID, smsErr := sms.SendPasswordResetSMS(ctx, user.Phone, plainPwd)
	log.Printf("发送重置密码短信给用户 %d，手机号 %s，结果: msgID=%s, error=%v", user.ID, user.Phone, msgID, smsErr)
	if smsErr != nil {
		resp.SendStatus = "failed"
		resp.SendError = smsErr.Error()
		return resp, nil //nolint:nilerr
	}

	resp.SendStatus = "sent"
	return resp, nil
}

func generateRandomPassword(length int) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	if length <= 0 {
		return "", fmt.Errorf("length must be greater than 0")
	}
	bytes := make([]byte, length)
	maxN := big.NewInt(int64(len(alphabet)))
	for i := 0; i < length; i++ {
		n, err := crand.Int(crand.Reader, maxN)
		if err != nil {
			return "", err
		}
		bytes[i] = alphabet[n.Int64()]
	}
	return string(bytes), nil
}

// FindPermissionsByUserID 根据用户ID查找权限
func (s *userService) FindPermissionsByUserID(ctx context.Context, userID uint) ([]model.Permission, error) {
	// 1.先查找这个用户有哪些角色
	userRoles, err := GetUserRoleService().GetUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	// 2.根据角色查找权限, 判断是否有子权限,如果有则递归查找
	var allPermissions []model.Permission
	permissionMap := make(map[uint]model.Permission)
	fetchPermissions := func(roleID uint) error {
		rolePermissions, err := GetRolePermissionService().GetRolePermissions(ctx, roleID)
		if err != nil {
			return err
		}
		for _, perm := range rolePermissions {
			if _, exists := permissionMap[perm.ID]; !exists {
				permissionMap[perm.ID] = perm
				allPermissions = append(allPermissions, perm)
				// 递归查找子权限
				childPerms, err := GetRolePermissionService().GetPermissionsByParentID(ctx, perm.ID)
				if err != nil {
					return err
				}
				for _, childPerm := range childPerms {
					if _, exists := permissionMap[childPerm.ID]; !exists {
						permissionMap[childPerm.ID] = childPerm
						allPermissions = append(allPermissions, childPerm)
					}
				}
			}
		}
		return nil
	}

	for _, userRole := range userRoles {
		if err := fetchPermissions(userRole.ID); err != nil {
			return nil, err
		}
	}

	return allPermissions, nil
}

// FindRolesByUserID 根据用户ID查找角色列表
func (s *userService) FindRolesByUserID(ctx context.Context, userID uint) ([]model.Role, error) {
	return GetRoleService().FindRolesByUserID(ctx, userID)
}

// 根据部门id查找部门
func (s *userService) FindDepartmentByID(ctx context.Context, departmentID uint) (*model.Department, error) {
	return GetDepartmentService().FindByID(ctx, departmentID)
}

// Search 搜索用户（用于工单分配下拉）
// 只返回角色为二线客服(secondLineSeat)的用户
func (s *userService) Search(ctx context.Context, req dto.UserSearchReq) (*dto.PageResp[dto.UserSearchItem], error) {
	// 获取所有二线客服角色的用户
	users, err := s.roleRepo.FindUsersByRoleCode(ctx, "secondLineSeat")
	if err != nil {
		return nil, err
	}

	// 过滤用户（按关键词搜索）
	var filteredUsers []model.User
	for _, user := range users {
		// 关键词过滤
		if req.Keyword != "" {
			if !strings.Contains(user.Username, req.Keyword) && !strings.Contains(user.Nickname, req.Keyword) {
				continue
			}
		}
		filteredUsers = append(filteredUsers, user)
	}

	// 分页
	total := int64(len(filteredUsers))
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if start > int(total) {
		start = int(total)
	}
	if end > int(total) {
		end = int(total)
	}
	pageUsers := filteredUsers[start:end]

	items := make([]dto.UserSearchItem, 0, len(pageUsers))
	for _, user := range pageUsers {
		items = append(items, dto.UserSearchItem{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
			Phone:    user.Phone,
		})
	}

	return &dto.PageResp[dto.UserSearchItem]{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}
