//nolint:all
package service

import (
	"context"
	crand "crypto/rand"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/client/sms"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/excel"
	"eggtart-backend/pkg/logger"
	cos "eggtart-backend/pkg/oss"
	"eggtart-backend/pkg/utils"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

//nolint:unused
const userByIDCachePrefix = "cache:user:id:"

//nolint:unused
func userByIDCacheKey(id uint) string {
	return fmt.Sprintf("%s%d", userByIDCachePrefix, id)
}

// 分页常量
const (
	defaultMilkTeaIndexPageSize = 1000
	defaultMilkTeaQueryPageSize = 100
	userExportExcelSheetName    = "Sheet1"
	userExportDataStartRow      = 2
	userExportQnoWidth          = 4
	userExportTextYes           = "是"
	userExportTextNo            = "否"
	userBatchAddSheetName       = "批量新增"
	userBatchUpdateSheetName    = "批量更新(谨慎操作)"
	clinkAreaCode               = "021"
	clinkClientPassword         = "82a287575927febff7e71a1f330d8c75"
)

var (
	milkTeaIsValidTrue = 1
	userExportHeaders  = []string{"用户ID", "用户名", "姓名", "邮箱", "手机号", "身份证号", "坐席等级", "部门ID", "部门名称", "状态", "角色名称", "技能组名称", "接单开关", "同步奶茶", "是否班组长"}
)

// UserService 用户服务接口
type UserService interface {
	GetAll(ctx context.Context, req dto.UserRequest) ([]dto.UserListItem, int64, error)
	ListSeatLevels(ctx context.Context) ([]string, error)
	GetAllForExport(ctx context.Context, req dto.UserRequest) ([]dto.UserListItem, error)
	ExportUsersExcel(ctx context.Context, req dto.UserRequest) ([]byte, error)
	GetSimpleList(ctx context.Context) ([]dto.UserSimpleItem, error)
	GetUsersGroupByQno(ctx context.Context) (*dto.UserGroupByQnoResp, error)
	GetUsersGroupByDepartment(ctx context.Context, req dto.UserGroupByDepartmentRequest) (*dto.UserGroupByDepartmentResp, error)
	GetUsersByDepartment(ctx context.Context, req dto.UserGroupByDepartmentRequest) (*dto.UserByDepartmentResp, error)
	// 获取指定部门ID列表下的用户ID，支持分页（用于坐席状态查询等场景）
	GetUserIDsByDepartments(ctx context.Context, departmentIDs []uint, pageNum, pageSize int) ([]uint, error)
	GetUserIDsByDepartmentsAll(ctx context.Context, departmentIDs []uint) ([]uint, error)
	GetUserCountByDepartments(ctx context.Context, departmentIDs []uint) (int64, error)
	GetByID(ctx context.Context, id uint) (*model.User, error)
	FindByID(ctx context.Context, id uint) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByEmails(ctx context.Context, emails []string) ([]model.User, error)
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
	// 搜索坐席（姓名、部门筛选，返回未完结工单数）
	SearchSeats(ctx context.Context, req dto.SeatSearchReq) (*dto.PageResp[dto.SeatSearchItem], error)
	// 批量导入创建用户
	BatchCreate(ctx context.Context, items []dto.UserBatchImportItem) (*dto.UserBatchImportResponse, error)
	// 从 Excel 文件批量导入创建用��
	BatchImportFromExcel(ctx context.Context, reader io.Reader) (*dto.UserBatchImportResponse, error)
	// 从 Excel 文件批量按用户名更新坐席等级
	BatchUpdateSeatLevelFromExcel(ctx context.Context, reader io.Reader) (*dto.UserSeatLevelImportResponse, error)
	// 切换班组长状态
	ToggleTeamLeader(ctx context.Context, userID uint, isTeamLeader int) error
}

// GetAllForExport 导出专用查询（不影响列表分页查询逻辑）
func (s *userService) GetAllForExport(ctx context.Context, req dto.UserRequest) ([]dto.UserListItem, error) {
	if req.DepartmentID > 0 {
		departmentIDs, err := s.collectDepartmentIDs(ctx, req.DepartmentID)
		if err != nil {
			return nil, err
		}
		req.DepartmentIDs = departmentIDs
	}

	users, _, err := s.getRepo().FindAllByParams(ctx, req)
	if err != nil {
		return nil, err
	}

	userIDs := make([]uint, 0, len(users))
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	roleIDsByUserID, err := GetUserRoleService().GetUserRoleIDsByUserIDs(ctx, userIDs)
	if err != nil {
		roleIDsByUserID = map[uint][]uint{}
	}

	agentProfiles, err := s.agentProfileRepo.FindByUserIDs(ctx, userIDs)
	if err != nil {
		agentProfiles = []model.AgentProfile{}
	}
	profileMap := make(map[uint]*model.AgentProfile, len(agentProfiles))
	for i := range agentProfiles {
		profileMap[agentProfiles[i].UserID] = &agentProfiles[i]
	}

	userList := make([]dto.UserListItem, 0, len(users))
	for _, user := range users {
		roleIDs := roleIDsByUserID[user.ID]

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
			UserIDCard:        user.UserIDCard,
			SeatLevel:         user.SeatLevel,
			Status:            user.Status,
			DepartmentID:      user.DepartmentID,
			RoleIDs:           roleIDs,
			Qnos:              user.Qnos,
			AcceptOrderSwitch: acceptOrderSwitch,
			SyncToMilkTea:     user.SyncToMilkTea,
			IsTeamLeader:      user.IsTeamLeader,
		})
	}

	return userList, nil
}

func (s *userService) ExportUsersExcel(ctx context.Context, req dto.UserRequest) ([]byte, error) {
	users, err := s.GetAllForExport(ctx, req)
	if err != nil {
		return nil, err
	}

	departmentNameByID, roleNameByID, queueNameByQno := s.buildExportLookupMaps(ctx, users)
	return s.buildUsersExportExcel(users, departmentNameByID, roleNameByID, queueNameByQno)
}

func (s *userService) buildExportLookupMaps(ctx context.Context, users []dto.UserListItem) (map[uint]string, map[uint]string, map[string]string) {
	departmentNameByID := s.getExportDepartmentNameMap(ctx)
	roleNameByID := s.getExportRoleNameMapForUsers(ctx, users)
	queueNameByQno := s.getExportQueueNameMapForUsers(ctx, users)
	return departmentNameByID, roleNameByID, queueNameByQno
}

func (s *userService) getExportDepartmentNameMap(ctx context.Context) map[uint]string {
	s.getRepo()
	departments, err := s.departmentRepo.FindAll(ctx)
	if err != nil {
		return map[uint]string{}
	}

	nameByID := make(map[uint]string, len(departments))
	for _, department := range departments {
		nameByID[department.ID] = department.Name
	}
	return nameByID
}

func (s *userService) getExportRoleNameMapForUsers(ctx context.Context, users []dto.UserListItem) map[uint]string {
	roleIDs := make(map[uint]struct{})
	for _, user := range users {
		for _, roleID := range user.RoleIDs {
			roleIDs[roleID] = struct{}{}
		}
	}
	if len(roleIDs) == 0 {
		return map[uint]string{}
	}

	s.getRepo()
	roles, err := s.roleRepo.FindAll(ctx)
	if err != nil {
		return map[uint]string{}
	}

	nameByID := make(map[uint]string, len(roleIDs))
	for _, role := range roles {
		if _, ok := roleIDs[role.ID]; !ok {
			continue
		}
		nameByID[role.ID] = role.Name
	}
	return nameByID
}

func (s *userService) getExportQueueNameMapForUsers(ctx context.Context, users []dto.UserListItem) map[string]string {
	hasQnos := false
	for _, user := range users {
		if len(user.Qnos) > 0 {
			hasQnos = true
			break
		}
	}
	if !hasQnos {
		return map[string]string{}
	}

	resp, err := GetClinkService().ListQueues(ctx)
	if err != nil || resp == nil {
		return map[string]string{}
	}

	nameByQno := make(map[string]string, len(resp.Queues))
	for _, queue := range resp.Queues {
		normalized := normalizeSingleQnoForExport(queue.QNo)
		if normalized == "" {
			continue
		}
		nameByQno[normalized] = queue.Name
	}
	return nameByQno
}

func (s *userService) buildUsersExportExcel(users []dto.UserListItem, departmentNameByID map[uint]string, roleNameByID map[uint]string, queueNameByQno map[string]string) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	for i, header := range userExportHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := f.SetCellValue(userExportExcelSheetName, cell, header); err != nil {
			return nil, fmt.Errorf("set export header cell %s: %w", cell, err)
		}
	}

	for i, user := range users {
		rowNum := i + userExportDataStartRow
		roleNames := make([]string, 0, len(user.RoleIDs))
		for _, roleID := range user.RoleIDs {
			if roleName, ok := roleNameByID[roleID]; ok && roleName != "" {
				roleNames = append(roleNames, roleName)
			}
		}

		normalizedQnos := normalizeQnosForExport(user.Qnos)
		skillGroupNames := make([]string, 0, len(normalizedQnos))
		for _, qno := range normalizedQnos {
			if queueName, ok := queueNameByQno[qno]; ok && queueName != "" {
				skillGroupNames = append(skillGroupNames, queueName)
			}
		}

		row := []any{
			strconv.FormatUint(uint64(user.ID), 10),
			user.Username,
			user.Nickname,
			user.Email,
			user.Phone,
			user.UserIDCard,
			user.SeatLevel,
			strconv.FormatUint(uint64(user.DepartmentID), 10),
			departmentNameByID[user.DepartmentID],
			exportUserStatusText(user.Status),
			strings.Join(uniqueExportStrings(roleNames), ","),
			strings.Join(uniqueExportStrings(skillGroupNames), ","),
			exportBoolIntText(user.AcceptOrderSwitch),
			exportBoolText(user.SyncToMilkTea),
			exportBoolIntText(user.IsTeamLeader),
		}

		for colIdx, value := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowNum)
			if err := f.SetCellValue(userExportExcelSheetName, cell, value); err != nil {
				return nil, fmt.Errorf("set export data cell %s: %w", cell, err)
			}
		}
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("write export workbook buffer: %w", err)
	}
	return buf.Bytes(), nil
}

func normalizeQnosForExport(qnos []string) []string {
	result := make([]string, 0, len(qnos))
	for _, qno := range qnos {
		normalized := normalizeSingleQnoForExport(qno)
		if normalized == "" {
			continue
		}
		result = append(result, normalized)
	}
	return uniqueExportStrings(result)
}

func normalizeSingleQnoForExport(qno string) string {
	qno = strings.TrimSpace(qno)
	if qno == "" {
		return ""
	}

	if num, err := strconv.Atoi(qno); err == nil {
		return fmt.Sprintf("%0*d", userExportQnoWidth, num)
	}

	if len(qno) >= userExportQnoWidth {
		return qno
	}
	return fmt.Sprintf("%0*s", userExportQnoWidth, qno)
}

func uniqueExportStrings(values []string) []string {
	if len(values) <= 1 {
		return values
	}
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func exportUserStatusText(status int) string {
	if status == 1 {
		return "启用"
	}
	return "禁用"
}

func exportBoolIntText(value int) string {
	if value == 1 {
		return userExportTextYes
	}
	return userExportTextNo
}

func exportBoolText(value bool) string {
	if value {
		return userExportTextYes
	}
	return userExportTextNo
}

type userService struct {
	repo             dao.UserRepository
	agentProfileRepo dao.AgentProfileRepository
	roleRepo         dao.RoleRepository
	departmentRepo   dao.DepartmentRepository
	ticketRepo       dao.TicketRepository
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
		s.ticketRepo = dao.NewTicketRepository(database.GetDB())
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
			UserIDCard:        user.UserIDCard,
			SeatLevel:         user.SeatLevel,
			Status:            user.Status,
			DepartmentID:      user.DepartmentID,
			RoleIDs:           roleIds,
			Qnos:              user.Qnos,
			AcceptOrderSwitch: acceptOrderSwitch,
			SyncToMilkTea:     user.SyncToMilkTea,
			IsTeamLeader:      user.IsTeamLeader,
		})
	}

	// 批量查询奶茶用户的客服级别
	if len(userList) > 0 {
		userList = s.fillMilkTeaKefuLevel(ctx, userList)
	}

	return userList, total, nil
}

// ListSeatLevels 获取 users 表中去重后的 seat_level 集合
func (s *userService) ListSeatLevels(ctx context.Context) ([]string, error) {
	return s.getRepo().ListDistinctSeatLevels(ctx)
}

// fillMilkTeaKefuLevel 从奶茶系统批量查询客服级别并回填
func (s *userService) fillMilkTeaKefuLevel(ctx context.Context, userList []dto.UserListItem) []dto.UserListItem {
	var emails []string
	for _, u := range userList {
		if u.SyncToMilkTea && strings.TrimSpace(u.Email) != "" {
			emails = append(emails, u.Email)
		}
	}
	if len(emails) == 0 {
		return userList
	}

	claims, err := utils.ParseClaimsFromContext(ctx)
	if err != nil || claims == nil {
		return userList
	}
	operator, err := s.FindByUsername(ctx, claims.Username)
	if err != nil || operator == nil || strings.TrimSpace(operator.Email) == "" {
		return userList
	}

	mtClient := milkteaapi.NewClient("", nil)
	loginBody, err := utils.GetCachedSupportLoginToken(ctx, operator.Email)
	if err != nil {
		return userList
	}

	indexBody, err := mtClient.IndexUser(ctx, loginBody.Token, milkteaapi.IndexUserRequest{
		Current:  1,
		PageSize: defaultMilkTeaIndexPageSize,
		Emails:   emails,
		IsValid:  &milkTeaIsValidTrue,
	})
	if err != nil {
		return userList
	}

	kefuLevelMap := make(map[string]int)
	for _, item := range indexBody.List {
		if strings.TrimSpace(item.Email) != "" {
			kefuLevelMap[item.Email] = item.KefuLevel
		}
	}

	for i := range userList {
		if userList[i].SyncToMilkTea {
			if level, ok := kefuLevelMap[userList[i].Email]; ok {
				userList[i].KefuLevel = level
			}
		}
	}
	return userList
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

// GetUserIDsByDepartments 获取指定部门ID列表下的用户ID，支持分页（用于坐席状态查询等场景）
func (s *userService) GetUserIDsByDepartments(ctx context.Context, departmentIDs []uint, pageNum, pageSize int) ([]uint, error) {
	s.getRepo()
	if pageNum < 1 {
		pageNum = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (pageNum - 1) * pageSize
	return s.repo.FindIDsByDepartmentIDsPaged(ctx, departmentIDs, offset, pageSize)
}

func (s *userService) GetUserIDsByDepartmentsAll(ctx context.Context, departmentIDs []uint) ([]uint, error) {
	s.getRepo()
	users, err := s.repo.FindByDepartmentIDs(ctx, departmentIDs)
	if err != nil {
		return nil, err
	}
	ids := make([]uint, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}
	return ids, nil
}

func (s *userService) GetUserCountByDepartments(ctx context.Context, departmentIDs []uint) (int64, error) {
	s.getRepo()
	return s.repo.CountByDepartmentIDs(ctx, departmentIDs)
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

func (s *userService) GetUsersGroupByQno(ctx context.Context) (*dto.UserGroupByQnoResp, error) {
	dictResp, err := GetDictService().GetDictData(ctx, "call_qnos", "")
	if err != nil {
		return nil, err
	}

	users, err := s.getRepo().FindAll(ctx)
	if err != nil {
		return nil, err
	}

	groups := make([]dto.UserGroupByQnoGroup, 0, len(dictResp.List))
	for _, item := range dictResp.List {
		qno := strings.TrimSpace(fmt.Sprintf("%v", item.Value))
		if qno == "" {
			continue
		}

		groupUsers := make([]dto.UserGroupByQnoItem, 0)
		for _, user := range users {
			if !containsString(user.Qnos, qno) {
				continue
			}
			groupUsers = append(groupUsers, dto.UserGroupByQnoItem{
				ID:       user.ID,
				Username: user.Username,
				Nickname: user.Nickname,
			})
		}

		groups = append(groups, dto.UserGroupByQnoGroup{
			Qno:   qno,
			Label: item.Label,
			Users: groupUsers,
		})
	}

	return &dto.UserGroupByQnoResp{List: groups}, nil
}

func containsString(values []string, target string) bool {
	target = strings.TrimSpace(target)
	if target == "" {
		return false
	}
	for _, value := range values {
		if strings.TrimSpace(value) == target {
			return true
		}
	}
	return false
}

// Group users by department
func (s *userService) GetUsersGroupByDepartment(ctx context.Context, req dto.UserGroupByDepartmentRequest) (*dto.UserGroupByDepartmentResp, error) {
	s.getRepo()
	if len(req.DepartmentIDs) == 0 {
		if req.CurrentUserID == 0 {
			return nil, fmt.Errorf("current user id is required")
		}
		currentUser, err := s.FindByID(ctx, req.CurrentUserID)
		if err != nil {
			return nil, err
		}
		if currentUser == nil || currentUser.DepartmentID == 0 {
			return &dto.UserGroupByDepartmentResp{List: []dto.UserGroupByDepartmentGroup{}}, nil
		}
		departmentIDs, err := s.collectDepartmentIDs(ctx, currentUser.DepartmentID)
		if err != nil {
			return nil, err
		}
		req.DepartmentIDs = departmentIDs
	}

	departments, err := s.departmentRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	allowed := map[uint]struct{}{}
	if len(req.DepartmentIDs) > 0 {
		for _, id := range req.DepartmentIDs {
			allowed[id] = struct{}{}
		}
	}
	filteredDepartments := make([]model.Department, 0, len(departments))
	departmentIDs := make([]uint, 0, len(departments))
	for _, dept := range departments {
		if len(allowed) > 0 {
			if _, ok := allowed[dept.ID]; !ok {
				continue
			}
		}
		filteredDepartments = append(filteredDepartments, dept)
		departmentIDs = append(departmentIDs, dept.ID)
	}
	users, err := s.repo.FindByDepartmentIDs(ctx, departmentIDs)
	if err != nil {
		return nil, err
	}
	usersByDepartment := make(map[uint][]dto.UserGroupByDepartmentItem, len(departmentIDs))
	for _, user := range users {
		usersByDepartment[user.DepartmentID] = append(usersByDepartment[user.DepartmentID], dto.UserGroupByDepartmentItem{
			ID:       user.ID,
			Cno:      fmt.Sprintf("%04d", user.ID),
			Username: user.Username,
			Nickname: user.Nickname,
		})
	}
	groups := make([]dto.UserGroupByDepartmentGroup, 0, len(filteredDepartments))
	for _, dept := range filteredDepartments {
		groups = append(groups, dto.UserGroupByDepartmentGroup{
			DepartmentID:   dept.ID,
			DepartmentName: dept.Name,
			Users:          usersByDepartment[dept.ID],
		})
	}
	return &dto.UserGroupByDepartmentResp{List: groups}, nil
}

func (s *userService) GetUsersByDepartment(ctx context.Context, req dto.UserGroupByDepartmentRequest) (*dto.UserByDepartmentResp, error) {
	grouped, err := s.GetUsersGroupByDepartment(ctx, req)
	if err != nil {
		return nil, err
	}
	items := make([]dto.UserGroupByDepartmentItem, 0)
	for _, group := range grouped.List {
		items = append(items, group.Users...)
	}
	return &dto.UserByDepartmentResp{List: items}, nil
}

// GetByID 根据ID获取用户
func (s *userService) GetByID(ctx context.Context, id uint) (*model.User, error) {
	return dao.NewUserRepository(database.GetReadDB()).FindByID(ctx, id)
}

// FindByID 根据ID查找用户
func (s *userService) FindByID(ctx context.Context, id uint) (*model.User, error) {
	return dao.NewUserRepository(database.GetReadDB()).FindByID(ctx, id)
}

// FindByUsername 根据用户名查找用户
func (s *userService) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	return s.getRepo().FindByUsername(ctx, username)
}

// FindByEmails 根据邮箱批量查找用户
func (s *userService) FindByEmails(ctx context.Context, emails []string) ([]model.User, error) {
	return s.getRepo().FindByEmails(ctx, emails)
}

func validateUserIDCard(idCard string) error {
	ok, msg := utils.CheckIDCard(idCard)
	if ok {
		return nil
	}
	if msg == "" {
		msg = "身份证号不合法"
	}
	return errors.New(msg)
}

// Create 创建用户
func (s *userService) Create(ctx context.Context, req dto.UserCreateRequest) error {
	existingUser, _ := s.FindByUsername(ctx, req.Username)
	if existingUser != nil {
		return fmt.Errorf("用户名已存在")
	}
	existingEmailUser, _ := s.getRepo().FindByEmail(ctx, strings.TrimSpace(req.Email))
	if existingEmailUser != nil {
		return fmt.Errorf("邮箱已存在")
	}
	if err := validateUserIDCard(req.UserIDCard); err != nil {
		return err
	}
	password := PASSWORD
	if req.Password != "" {
		password = req.Password
	}
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	user := &model.User{
		Username:      req.Username,
		Password:      hashedPassword,
		Nickname:      req.Nickname,
		Email:         req.Email,
		Phone:         req.Phone,
		UserIDCard:    strings.TrimSpace(req.UserIDCard),
		Status:        int(req.Status),
		DepartmentID:  req.DepartmentID,
		Qnos:          req.Qnos,
		SyncToMilkTea: req.SyncToMilkTea,
	}
	if err := s.getRepo().Create(ctx, user); err != nil {
		return err
	}

	agentProfile := &model.AgentProfile{
		AuditModel:        model.AuditModel{CreatedBy: user.ID, UpdatedBy: user.ID},
		UserID:            user.ID,
		AcceptOrderSwitch: int(req.AcceptOrderSwitch),
	}
	if err := s.agentProfileRepo.Create(ctx, agentProfile); err != nil {
		log.Printf("创建用户坐席档案失败: userID=%d, err=%v", user.ID, err)
	}

	if len(req.RoleIDs) > 0 {
		if err := GetUserRoleService().AssignRolesToUser(ctx, user.ID, req.RoleIDs); err != nil {
			return err
		}
	}

	if req.SyncToMilkTea {
		if err := s.syncToMilkTea(ctx, user, req, password); err != nil {
			return err
		}
	}

	if len(req.Qnos) > 0 {
		if err := s.syncToTi(ctx, user, req, password); err != nil {
			return err
		}
	}

	if user.Phone != "" {
		msgID, smsErr := sms.SendPasswordResetSMS(ctx, user.Phone, password)
		log.Printf("创建用户发送初始密码短信: userID=%d phone=%s msgID=%s err=%v", user.ID, user.Phone, msgID, smsErr)
	}

	return nil
}

func (s *userService) syncToMilkTea(ctx context.Context, user *model.User, req dto.UserCreateRequest, password string) error {
	return s.syncToMilkTeaWithToken(ctx, user, req, password, "")
}

func (s *userService) syncToMilkTeaWithToken(ctx context.Context, user *model.User, req dto.UserCreateRequest, password, token string) error {
	claims, err := utils.ParseClaimsFromContext(ctx)
	if err != nil || claims == nil {
		_ = s.getRepo().Delete(ctx, user.ID)
		return fmt.Errorf("同步奶茶失败: 无法获取当前操作人信息")
	}
	operator, err := s.FindByUsername(ctx, claims.Username)
	if err != nil || operator == nil {
		_ = s.getRepo().Delete(ctx, user.ID)
		return fmt.Errorf("同步奶茶失败: 无法获取当前操作人邮箱")
	}

	mtClient := milkteaapi.NewClient("", nil)
	var loginBody *milkteaapi.SupportLoginBody
	if token != "" {
		loginBody = &milkteaapi.SupportLoginBody{Token: token}
	} else {
		lb, err := utils.GetCachedSupportLoginToken(ctx, operator.Email)
		if err != nil {
			_ = s.getRepo().Delete(ctx, user.ID)
			return fmt.Errorf("同步奶茶失败(登录): %w", err)
		}
		loginBody = lb
	}

	// 查询奶茶账号是否存在
	mtUser := s.indexMilkTeaUser(ctx, mtClient, loginBody.Token, user, req.Nickname, req.Username)

	if mtUser != nil {
		// 奶茶账号已存在，走更新逻辑
		editReq := mtUser.ToEditUserRequest()
		editReq.Name = req.Nickname
		editReq.PhoneNumber = req.Phone
		editReq.Email = req.Email
		editReq.KefuLevel = req.KefuLevel
		editReq.IsValid = true
		if _, err := mtClient.EditUser(ctx, loginBody.Token, editReq); err != nil {
			_ = s.getRepo().Delete(ctx, user.ID)
			return fmt.Errorf("同步奶茶失败(更新): %w", err)
		}
	} else {
		// 奶茶账号不存在，走创建逻辑
		if _, err := mtClient.CreateUser(ctx, loginBody.Token, milkteaapi.CreateUserRequest{
			Name:        req.Nickname,
			PhoneNumber: req.Phone,
			Email:       req.Email,
			Password:    password,
			Role:        milkteaapi.MilkTeaRoleCustomerService,
			KefuLevel:   req.KefuLevel,
			Pages:       []int{195, 205, 220, 217},
			IsValid:     true,
		}); err != nil {
			_ = s.getRepo().Delete(ctx, user.ID)
			return fmt.Errorf("同步奶茶失败(创建): %w", err)
		}
	}
	return nil
}

// indexMilkTeaUserByFields 按 email -> name1 -> name2 顺序查询奶茶账号
func (s *userService) indexMilkTeaUserByFields(ctx context.Context, mtClient *milkteaapi.Client, token, email, name1, name2 string) *milkteaapi.IndexUserItem {
	if email != "" {
		indexBody, err := mtClient.IndexUser(ctx, token, milkteaapi.IndexUserRequest{
			Current:  1,
			PageSize: defaultMilkTeaQueryPageSize,
			Emails:   []string{email},
			IsValid:  &milkTeaIsValidTrue,
		})
		if err == nil && len(indexBody.List) > 0 {
			return &indexBody.List[0]
		}
	}

	if name1 != "" {
		indexBody, err := mtClient.IndexUser(ctx, token, milkteaapi.IndexUserRequest{
			Current:  1,
			PageSize: defaultMilkTeaQueryPageSize,
			Name:     name1,
			IsValid:  &milkTeaIsValidTrue,
		})
		if err == nil && len(indexBody.List) > 0 {
			return &indexBody.List[0]
		}
	}

	if name2 != "" {
		indexBody, err := mtClient.IndexUser(ctx, token, milkteaapi.IndexUserRequest{
			Current:  1,
			PageSize: defaultMilkTeaQueryPageSize,
			Name:     name2,
			IsValid:  &milkTeaIsValidTrue,
		})
		if err == nil && len(indexBody.List) > 0 {
			return &indexBody.List[0]
		}
	}

	return nil
}

// indexMilkTeaUser 查询奶茶账号，按 email -> nickName -> userName 三级兜底（空值时回退 user 对象中的值）
func (s *userService) indexMilkTeaUser(ctx context.Context, mtClient *milkteaapi.Client, token string, user *model.User, nickName, userName string) *milkteaapi.IndexUserItem {
	if nickName == "" {
		nickName = user.Nickname
	}
	if userName == "" {
		userName = user.Username
	}
	return s.indexMilkTeaUserByFields(ctx, mtClient, token, user.Email, nickName, userName)
}

// createBatchItem 批量导入内部创建方法（跳过用户名检查，奶茶同步延后批量处理）
func (s *userService) createBatchItem(ctx context.Context, req dto.UserCreateRequest) (uint, error) {
	password := PASSWORD
	if req.Password != "" {
		password = req.Password
	}
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return 0, err
	}
	user := &model.User{
		Username:      req.Username,
		Password:      hashedPassword,
		Nickname:      req.Nickname,
		Email:         req.Email,
		Phone:         req.Phone,
		UserIDCard:    strings.TrimSpace(req.UserIDCard),
		Status:        int(req.Status),
		DepartmentID:  req.DepartmentID,
		Qnos:          req.Qnos,
		SyncToMilkTea: false, // 批量同步成功后再更新
	}
	if err := s.getRepo().Create(ctx, user); err != nil {
		return 0, err
	}

	agentProfile := &model.AgentProfile{
		AuditModel:        model.AuditModel{CreatedBy: user.ID, UpdatedBy: user.ID},
		UserID:            user.ID,
		AcceptOrderSwitch: int(req.AcceptOrderSwitch),
	}
	if err := s.agentProfileRepo.Create(ctx, agentProfile); err != nil {
		log.Printf("创建用户坐席档案失败: userID=%d, err=%v", user.ID, err)
	}

	if len(req.RoleIDs) > 0 {
		if err := GetUserRoleService().AssignRolesToUser(ctx, user.ID, req.RoleIDs); err != nil {
			return user.ID, err
		}
	}

	if len(req.Qnos) > 0 {
		if err := s.syncToTi(ctx, user, req, password); err != nil {
			return user.ID, err
		}
	}

	if user.Phone != "" {
		msgID, smsErr := sms.SendPasswordResetSMS(ctx, user.Phone, password)
		log.Printf("创建用户发送初始密码短信: userID=%d phone=%s msgID=%s err=%v", user.ID, user.Phone, msgID, smsErr)
	}

	return user.ID, nil
}

//nolint:mnd
func (s *userService) syncToTi(ctx context.Context, user *model.User, req dto.UserCreateRequest, password string) error {
	extenNumber := fmt.Sprintf("%04d", user.ID)
	_, err := GetClinkService().CreateExten(ctx, &clinkcc.CreateExtenRequest{
		ExtenNumber: extenNumber,
		Password:    password,
		AreaCode:    "021",
		Type:        2,
		Allow:       6,
	})
	if err != nil {
		logger.ErrorfCtxf(ctx, "创建话机失败: userID=%d, exten=%s, err=%v", user.ID, extenNumber, err)
		return err
	}
	logger.InfofCtxf(ctx, "成功创建话机: userID=%d, exten=%s", user.ID, extenNumber)
	_, err = GetClinkService().CreateClient(ctx, &clinkcc.CreateClientRequest{
		Cno:      extenNumber,
		Name:     req.Username,
		AreaCode: "021",
		Password: "82a287575927febff7e71a1f330d8c75",
		Qnos:     req.Qnos,
	})
	if err != nil {
		logger.ErrorfCtxf(ctx, "创建天润坐席失败: userID=%d, cno=%s, err=%v", user.ID, extenNumber, err)
		return err
	}
	logger.InfofCtxf(ctx, "成功创建用户并同步到天润系统: userID=%d, username=%s", user.ID, req.Username)
	return nil
}

// Update 更新用户
//
//nolint:maintidx,mnd // 更新用户涉及多个子系统同步，逻辑集中在此处
func (s *userService) Update(ctx context.Context, user dto.UserUpdateRequest) error {
	// 业务逻辑：检查用户是否存在
	currentUser, err := s.getRepo().FindByID(ctx, user.ID)
	if err != nil {
		return err
	}

	newEmail := strings.TrimSpace(user.Email)
	currentEmail := strings.TrimSpace(currentUser.Email)
	if newEmail != "" && newEmail != currentEmail {
		existingEmailUser, findErr := s.getRepo().FindByEmail(ctx, newEmail)
		if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
			return findErr
		}
		if existingEmailUser != nil && existingEmailUser.ID != user.ID {
			return fmt.Errorf("邮箱已存在")
		}
	}
	if err := validateUserIDCard(user.UserIDCard); err != nil {
		return err
	}
	// 更新用户信息
	updatedUser := &model.User{
		Username:      user.Username,
		Nickname:      user.Nickname,
		Email:         newEmail,
		Phone:         user.Phone,
		UserIDCard:    strings.TrimSpace(user.UserIDCard),
		SeatLevel:     user.SeatLevel,
		Status:        int(user.Status),
		DepartmentID:  user.DepartmentID,
		Password:      currentUser.Password,
		SyncToMilkTea: currentUser.SyncToMilkTea,
		BaseModel: model.BaseModel{
			ID: user.ID,
		},
		Qnos: user.Qnos,
	}
	if user.SyncToMilkTea != nil {
		updatedUser.SyncToMilkTea = *user.SyncToMilkTea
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

	// 同步奶茶用户
	if user.SyncToMilkTea != nil && *user.SyncToMilkTea {
		if err := s.syncMilkTeaOnUpdate(ctx, currentUser, user); err != nil {
			return err
		}
	}

	return nil
}

// syncMilkTeaOnUpdate 编辑用户时同步奶茶：先查询奶茶账号，有则更新，无则创建
func (s *userService) syncMilkTeaOnUpdate(ctx context.Context, currentUser *model.User, req dto.UserUpdateRequest) error {
	claims, err := utils.ParseClaimsFromContext(ctx)
	if err != nil || claims == nil {
		return fmt.Errorf("同步奶茶失败: 无法获取当前操作人信息")
	}
	operator, err := s.FindByUsername(ctx, claims.Username)
	if err != nil || operator == nil {
		return fmt.Errorf("同步奶茶失败: 无法获取当前操作人邮箱")
	}

	mtClient := milkteaapi.NewClient("", nil)
	loginBody, err := utils.GetCachedSupportLoginToken(ctx, operator.Email)
	if err != nil {
		return fmt.Errorf("同步奶茶失败(登录): %w", err)
	}

	kefuLevel := 0
	if req.KefuLevel != nil {
		kefuLevel = *req.KefuLevel
	}

	// 查询奶茶账号
	mtUser := s.indexMilkTeaUser(ctx, mtClient, loginBody.Token, currentUser, req.Nickname, req.Username)

	if mtUser != nil {
		// 奶茶账号存在，更新
		editReq := mtUser.ToEditUserRequest()
		editReq.Name = req.Nickname
		editReq.PhoneNumber = req.Phone
		editReq.Email = req.Email
		editReq.KefuLevel = kefuLevel
		editReq.IsValid = true
		if _, err := mtClient.EditUser(ctx, loginBody.Token, editReq); err != nil {
			return fmt.Errorf("同步奶茶失败(更新): %w", err)
		}
	} else {
		// 奶茶账号不存在，创建
		password := PASSWORD
		if req.Password != "" {
			password = req.Password
		}
		if _, err := mtClient.CreateUser(ctx, loginBody.Token, milkteaapi.CreateUserRequest{
			Name:        req.Nickname,
			PhoneNumber: req.Phone,
			Email:       req.Email,
			Password:    password,
			Role:        milkteaapi.MilkTeaRoleCustomerService,
			KefuLevel:   kefuLevel,
			Pages:       []int{195, 205, 220, 217},
			IsValid:     true,
		}); err != nil {
			return fmt.Errorf("同步奶茶失败(创建): %w", err)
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
	// 2.根据角色查找权限，只返回角色实际分配的权限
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
// 默认返回角色为二线客服(secondLineSeat)的用户
// role=all 时返回全部用户；role=其他值时按角色编码筛选
func (s *userService) Search(ctx context.Context, req dto.UserSearchReq) (*dto.PageResp[dto.UserSearchItem], error) {
	role := strings.TrimSpace(req.Role)
	var (
		users []model.User
		err   error
	)

	switch {
	case role == "":
		users, err = s.roleRepo.FindUsersByRoleCode(ctx, "secondLineSeat")
	case strings.EqualFold(role, "all"):
		users, err = s.getRepo().FindAll(ctx)
	default:
		users, err = s.roleRepo.FindUsersByRoleCode(ctx, role)
	}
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

// SearchSeats 搜索坐席，支持按姓名、部门、角色筛选，返回未完结工单数
func (s *userService) SearchSeats(ctx context.Context, req dto.SeatSearchReq) (*dto.PageResp[dto.SeatSearchItem], error) {
	s.getRepo()

	role := strings.TrimSpace(req.Role)
	var (
		users []model.User
		err   error
	)
	switch {
	case role == "":
		users, err = s.roleRepo.FindUsersByRoleCode(ctx, "secondLineSeat")
	case strings.EqualFold(role, "all"):
		users, err = s.getRepo().FindAll(ctx)
	default:
		users, err = s.roleRepo.FindUsersByRoleCode(ctx, role)
	}
	if err != nil {
		return nil, err
	}

	var departmentIDs []uint
	if req.DepartmentID > 0 {
		departmentIDs, err = s.collectDepartmentIDs(ctx, req.DepartmentID)
		if err != nil {
			return nil, err
		}
	}
	deptSet := make(map[uint]struct{}, len(departmentIDs))
	for _, id := range departmentIDs {
		deptSet[id] = struct{}{}
	}

	name := strings.TrimSpace(req.Name)
	filtered := make([]model.User, 0, len(users))
	for _, user := range users {
		if name != "" && !strings.Contains(user.Nickname, name) {
			continue
		}
		if len(deptSet) > 0 {
			if _, ok := deptSet[user.DepartmentID]; !ok {
				continue
			}
		}
		filtered = append(filtered, user)
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > dto.PageSizeMax {
		pageSize = dto.PageSizeMax
	}

	total := int64(len(filtered))
	start := (page - 1) * pageSize
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	pageUsers := filtered[start:end]

	assigneeIDs := make([]uint64, 0, len(pageUsers))
	for _, user := range pageUsers {
		assigneeIDs = append(assigneeIDs, uint64(user.ID))
	}
	countMap, err := s.ticketRepo.CountUnfinishedByAssignees(ctx, assigneeIDs)
	if err != nil {
		return nil, err
	}

	items := make([]dto.SeatSearchItem, 0, len(pageUsers))
	for _, user := range pageUsers {
		items = append(items, dto.SeatSearchItem{
			ID:                    user.ID,
			Nickname:              user.Nickname,
			UnfinishedTicketCount: countMap[uint64(user.ID)],
		})
	}

	return &dto.PageResp[dto.SeatSearchItem]{
		List:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// BatchCreate 批量导入创建用户（先奶茶后本地，奶茶失败的本地不创建）
func (s *userService) BatchCreate(ctx context.Context, items []dto.UserBatchImportItem) (*dto.UserBatchImportResponse, error) {
	deptMap, roleMap, err := s.loadDeptAndRoleMaps(ctx)
	if err != nil {
		return nil, err
	}

	existingMap, err := s.findExistingUsernames(ctx, items)
	if err != nil {
		return nil, err
	}

	noSyncItems, syncItems := s.splitAndValidateItems(items, deptMap, roleMap, existingMap)

	// 不需要同步奶茶的，直接本地创建
	s.createLocalUsersNoSync(ctx, noSyncItems, deptMap, roleMap)

	// 需要同步奶茶的：先批量创建奶茶，成功的再本地创建
	if len(syncItems) > 0 {
		s.syncMilkTeaThenCreateLocal(ctx, syncItems, deptMap, roleMap)
	}

	resp := &dto.UserBatchImportResponse{Total: len(items)}
	for i := range items {
		if items[i].FailedReason != "" {
			resp.Failed++
		} else {
			resp.Success++
		}
	}
	if resp.Failed > 0 {
		resp.FileURL = s.uploadFailedExcel(ctx, items)
	}
	return resp, nil
}

// findExistingUsernames 批量查询已存在的用户名
func (s *userService) findExistingUsernames(ctx context.Context, items []dto.UserBatchImportItem) (map[string]bool, error) {
	var usernames []string
	for i := range items {
		if items[i].Username != "" {
			usernames = append(usernames, items[i].Username)
		}
	}
	existingMap := make(map[string]bool)
	if len(usernames) > 0 {
		existingUsers, err := s.getRepo().FindByUsernames(ctx, usernames)
		if err != nil {
			return nil, err
		}
		for _, u := range existingUsers {
			existingMap[u.Username] = true
		}
	}
	return existingMap, nil
}

// splitAndValidateItems 校验参数并分离需要/不需要同步奶茶的用户
func (s *userService) splitAndValidateItems(items []dto.UserBatchImportItem, deptMap, roleMap map[string]uint, existingMap map[string]bool) (noSync, sync []*dto.UserBatchImportItem) {
	for i := range items {
		item := &items[i]
		if existingMap[item.Username] {
			item.FailedReason = "用户名已存在"
			continue
		}
		req, errStr := s.buildCreateReq(item, deptMap, roleMap)
		if errStr != "" {
			item.FailedReason = errStr
			continue
		}
		if req.SyncToMilkTea {
			sync = append(sync, item)
		} else {
			noSync = append(noSync, item)
		}
	}
	return noSync, sync
}

// createLocalUsersNoSync 不需要同步奶茶的用户直接本地创建
func (s *userService) createLocalUsersNoSync(ctx context.Context, items []*dto.UserBatchImportItem, deptMap, roleMap map[string]uint) {
	for _, item := range items {
		req, _ := s.buildCreateReq(item, deptMap, roleMap)
		if _, err := s.createBatchItem(ctx, req); err != nil {
			item.FailedReason = err.Error()
		}
	}
}

// syncMilkTeaThenCreateLocal 先批量创建奶茶用户，成功的再创建本地用户
func (s *userService) syncMilkTeaThenCreateLocal(ctx context.Context, items []*dto.UserBatchImportItem, deptMap, roleMap map[string]uint) {
	// 1. 登录奶茶
	milkTeaToken := s.getMilkTeaToken(ctx)
	if milkTeaToken == "" {
		for _, item := range items {
			item.FailedReason = "同步奶茶失败: 登录奶茶平台失败"
		}
		return
	}

	// 2. 构建批量创建请求
	milkTeaReqs := make([]milkteaapi.CreateUserRequest, len(items))
	for i, item := range items {
		req, _ := s.buildCreateReq(item, deptMap, roleMap)
		password := PASSWORD
		if req.Password != "" {
			password = req.Password
		}
		milkTeaReqs[i] = milkteaapi.CreateUserRequest{
			Name:        req.Nickname,
			PhoneNumber: req.Phone,
			Email:       req.Email,
			Password:    password,
			Role:        milkteaapi.MilkTeaRoleCustomerService,
			KefuLevel:   req.KefuLevel,
			Pages:       []int{195, 205, 220, 207},
			IsValid:     true,
		}
	}

	// 3. 批量创建奶茶用户
	mtClient := milkteaapi.NewClient("", nil)
	batchResp, err := mtClient.BatchCreateUser(ctx, milkTeaToken, milkteaapi.BatchCreateUserRequest{Users: milkTeaReqs})

	// 4. 解析失败结果
	failedNameToReason := make(map[string]string)
	if err != nil || batchResp == nil || batchResp.Code != 0 {
		for _, item := range items {
			failedNameToReason[item.Username] = "同步奶茶失败"
		}
	} else {
		for _, e := range batchResp.Data.Errors {
			failedNameToReason[e.Name] = e.Reason
		}
	}

	// 5. 奶茶成功的才创建本地
	for _, item := range items {
		if reason, failed := failedNameToReason[item.Username]; failed {
			item.FailedReason = "同步奶茶失败: " + reason
			continue
		}
		req, _ := s.buildCreateReq(item, deptMap, roleMap)
		userID, err := s.createBatchItem(ctx, req)
		if err != nil {
			item.FailedReason = err.Error()
			continue
		}
		if updateErr := s.getRepo().UpdateSyncToMilkTea(ctx, userID, true); updateErr != nil {
			logger.ErrorfCtxf(ctx, "更新用户 sync_to_milk_tea 失败: userID=%d, err=%v", userID, updateErr)
		}
	}
}

// getMilkTeaToken 获取奶茶平台登录 token
func (s *userService) getMilkTeaToken(ctx context.Context) string {
	claims, err := utils.ParseClaimsFromContext(ctx)
	if err != nil || claims == nil {
		return ""
	}
	operator, err := s.FindByUsername(ctx, claims.Username)
	if err != nil || operator == nil || strings.TrimSpace(operator.Email) == "" {
		return ""
	}
	loginBody, err := utils.GetCachedSupportLoginToken(ctx, operator.Email)
	if err != nil {
		return ""
	}
	return loginBody.Token
}

func (s *userService) loadDeptAndRoleMaps(ctx context.Context) (map[string]uint, map[string]uint, error) {
	departments, err := s.departmentRepo.FindAll(ctx)
	if err != nil {
		return nil, nil, err
	}
	deptMap := make(map[string]uint, len(departments))
	for _, d := range departments {
		deptMap[d.Name] = d.ID
	}

	roles, err := s.roleRepo.FindAll(ctx)
	if err != nil {
		return nil, nil, err
	}
	roleMap := make(map[string]uint, len(roles))
	for _, r := range roles {
		roleMap[r.Name] = r.ID
	}
	return deptMap, roleMap, nil
}

func (s *userService) buildCreateReq(item *dto.UserBatchImportItem, deptMap, roleMap map[string]uint) (dto.UserCreateRequest, string) {
	if item.Username == "" {
		return dto.UserCreateRequest{}, "用户名为空"
	}
	if item.Phone == "" {
		return dto.UserCreateRequest{}, "手机号为空"
	}
	if item.Nickname == "" {
		return dto.UserCreateRequest{}, "姓名为空"
	}
	if item.Email == "" {
		return dto.UserCreateRequest{}, "邮箱为空"
	}
	if ok, msg := utils.CheckIDCard(item.UserIDCard); !ok {
		if msg == "" {
			msg = "身份证号不合法"
		}
		return dto.UserCreateRequest{}, msg
	}

	deptID, ok := deptMap[item.Department]
	if !ok {
		return dto.UserCreateRequest{}, "部门不存在"
	}

	var roleIDs []uint
	if item.Roles != "" {
		for _, rn := range strings.Split(item.Roles, ",") {
			rn = strings.TrimSpace(rn)
			if rn == "" {
				continue
			}
			rid, exists := roleMap[rn]
			if !exists {
				return dto.UserCreateRequest{}, fmt.Sprintf("角色 '%s' 不存在", rn)
			}
			roleIDs = append(roleIDs, rid)
		}
	}
	if len(roleIDs) == 0 {
		return dto.UserCreateRequest{}, "角色为空或不存在"
	}

	status := dto.BoolInt(1)
	if item.Status == "禁用" || item.Status == "0" || strings.ToLower(item.Status) == "false" {
		status = dto.BoolInt(0)
	}

	syncToTi := item.SyncToTi == "是" || item.SyncToTi == "1" || strings.ToLower(item.SyncToTi) == "true"
	var qnos []string
	if syncToTi && item.Qnos != "" {
		for _, q := range strings.Split(item.Qnos, ",") {
			q = strings.TrimSpace(q)
			if q != "" {
				qnos = append(qnos, q)
			}
		}
	}

	syncToMilkTea := item.SyncToMilkTea == "是" || item.SyncToMilkTea == "1" || strings.ToLower(item.SyncToMilkTea) == "true"
	kefuLevel := 0
	if syncToMilkTea {
		kefuLevel, _ = strconv.Atoi(item.KefuLevel)
	}

	return dto.UserCreateRequest{
		Username:      item.Username,
		Phone:         item.Phone,
		UserIDCard:    strings.TrimSpace(item.UserIDCard),
		Nickname:      item.Nickname,
		Email:         item.Email,
		DepartmentID:  deptID,
		Status:        status,
		RoleIDs:       roleIDs,
		SyncToTi:      syncToTi,
		Qnos:          qnos,
		SyncToMilkTea: syncToMilkTea,
		KefuLevel:     kefuLevel,
	}, ""
}

func (s *userService) uploadFailedExcel(ctx context.Context, items []dto.UserBatchImportItem) string {
	failedRows := make([]excel.FailedRow, 0)
	for _, item := range items {
		if item.FailedReason != "" {
			failedRows = append(failedRows, excel.FailedRow{
				RowNum:       item.RowNum,
				Username:     item.Username,
				Phone:        item.Phone,
				FailedReason: item.FailedReason,
			})
		}
	}
	return s.uploadFailedRowsExcel(ctx, failedRows)
}

func (s *userService) uploadFailedRowsExcel(ctx context.Context, failedRows []excel.FailedRow) string {
	if len(failedRows) == 0 {
		log.Printf("[uploadFailedExcel] 没有失败行，跳过生成Excel")
		return ""
	}
	xlsxBytes, err := excel.GenerateFailedDataExcel(failedRows)
	if err != nil {
		log.Printf("[uploadFailedExcel] 生成Excel失败: %v", err)
		return ""
	}
	cosClient := cos.GetClient()
	if cosClient == nil {
		log.Printf("[uploadFailedExcel] COS客户端未初始化，无法上传文件")
		return ""
	}
	now := time.Now()
	objectKey := fmt.Sprintf("user-batch-import/%d/%02d/%02d/failed_%d.xlsx", now.Year(), now.Month(), now.Day(), now.Unix())
	fileURL, err := cosClient.UploadFromBytes(ctx, xlsxBytes, objectKey, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	if err != nil {
		log.Printf("[uploadFailedExcel] 上传文件到COS失败: %v", err)
		return ""
	}
	return fileURL
}

// BatchImportFromExcel 从 Excel 文件解析并批量创建用户
//
//nolint:mnd // 包含Excel表头定义常量
func (s *userService) BatchImportFromExcel(ctx context.Context, reader io.Reader) (*dto.UserBatchImportResponse, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("打开 Excel 文件失败: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("excel 文件为空")
	}

	addResult, addSheetFound, err := getSheetImportResult(f, userBatchAddSheetName)
	if err != nil {
		return nil, err
	}

	updateResult, updateSheetFound, err := getSheetImportResult(f, userBatchUpdateSheetName)
	if err != nil {
		return nil, err
	}

	// 兼容旧模板：若未命中新模板sheet名，则回退到首个sheet作为“批量新增”。
	if !addSheetFound && !updateSheetFound {
		return nil, fmt.Errorf("excel sheet页未找到")
	}

	mergedResp := &dto.UserBatchImportResponse{}

	if addResult.TotalRows > 0 {
		expectedHeaders := []string{"用户名", "姓名", "身份证号", "邮箱", "手机号", "部门", "角色", "状态", "是否同步天润", "员工组Qnos", "是否同步奶茶", "客服级别"}
		if err := excel.ValidateHeaders(addResult.Headers, expectedHeaders); err != nil {
			return nil, err
		}

		if err := excel.ValidateRowCount(addResult.TotalRows, 5000); err != nil {
			return nil, err
		}

		addResp, addErr := s.BatchCreate(ctx, s.buildUserBatchImportItems(addResult.DataRows))
		if addErr != nil {
			return nil, addErr
		}
		mergeUserBatchImportResp(mergedResp, addResp)
	}

	if updateResult.TotalRows > 0 {
		updateResp, updateErr := s.batchUpdateUsersByID(ctx, updateResult)
		if updateErr != nil {
			return nil, updateErr
		}
		mergeUserBatchImportResp(mergedResp, updateResp)
	}

	return mergedResp, nil
}

func mergeUserBatchImportResp(dst, src *dto.UserBatchImportResponse) {
	if dst == nil || src == nil {
		return
	}
	dst.Total += src.Total
	dst.Success += src.Success
	dst.Failed += src.Failed
	if dst.FileURL == "" {
		dst.FileURL = src.FileURL
	}
}

func getSheetImportResult(f *excelize.File, sheetName string) (*excel.ImportResult, bool, error) {
	for _, sheet := range f.GetSheetList() {
		if sheet == sheetName {
			result, err := getSheetImportResultByName(f, sheetName)
			return result, true, err
		}
	}
	return &excel.ImportResult{}, false, nil
}

func getSheetImportResultByName(f *excelize.File, sheetName string) (*excel.ImportResult, error) {
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("读取 sheet %s 失败: %w", sheetName, err)
	}
	if len(rows) == 0 {
		return &excel.ImportResult{}, nil
	}

	return &excel.ImportResult{
		Headers:   rows[0],
		DataRows:  rows[1:],
		TotalRows: len(rows) - 1,
	}, nil
}

func (s *userService) buildUserBatchImportItems(dataRows [][]string) []dto.UserBatchImportItem {
	items := make([]dto.UserBatchImportItem, 0, len(dataRows))
	for i, row := range dataRows {
		item := dto.UserBatchImportItem{RowNum: i + 2}
		if len(row) >= 1 {
			item.Username = strings.TrimSpace(row[0])
		}
		if len(row) >= 2 {
			item.Nickname = strings.TrimSpace(row[1])
		}
		if len(row) >= 3 {
			item.UserIDCard = strings.TrimSpace(row[2])
		}
		if len(row) >= 4 {
			item.Email = strings.TrimSpace(row[3])
		}
		if len(row) >= 5 {
			item.Phone = strings.TrimSpace(row[4])
		}
		if len(row) >= 6 {
			item.Department = strings.TrimSpace(row[5])
		}
		if len(row) >= 7 {
			item.Roles = strings.TrimSpace(row[6])
		}
		if len(row) >= 8 {
			item.Status = strings.TrimSpace(row[7])
		}
		if len(row) >= 9 {
			item.SyncToTi = strings.TrimSpace(row[8])
		}
		if len(row) >= 10 {
			item.Qnos = strings.TrimSpace(row[9])
		}
		if len(row) >= 11 {
			item.SyncToMilkTea = strings.TrimSpace(row[10])
		}
		if len(row) >= 12 {
			item.KefuLevel = strings.TrimSpace(row[11])
		}
		items = append(items, item)
	}
	return items
}

type userUpdateByIDImportRow struct {
	RowNum    int
	UserID    uint
	Username  string
	Nickname  string
	Phone     string
	Email     string
	KefuLevel string
	Qnos      []string
	SeatLevel string
	Status    *int
	SyncToMT  *bool
}

func (s *userService) batchUpdateUsersByID(ctx context.Context, result *excel.ImportResult) (*dto.UserBatchImportResponse, error) {
	expectedHeaders := []string{"用户ID", "用户名", "姓名", "手机号", "邮箱", "客服级别(奶茶专用)", "坐席等级", "状态", "技能组名称", "是否同步奶茶"}
	if err := excel.ValidateHeaders(result.Headers, expectedHeaders); err != nil {
		return nil, err
	}
	if err := excel.ValidateRowCount(result.TotalRows, 5000); err != nil {
		return nil, err
	}

	validRows := make([]userUpdateByIDImportRow, 0, result.TotalRows)
	updatesByID := make(map[uint]map[string]interface{}, result.TotalRows)
	rowNumsByID := make(map[uint][]int, result.TotalRows)
	syncRowNumsByID := make(map[uint][]int, result.TotalRows)
	qnosRowNumsByID := make(map[uint][]int, result.TotalRows)
	latestRowByID := make(map[uint]userUpdateByIDImportRow, result.TotalRows)
	failedRows := make([]excel.FailedRow, 0)

	for i, row := range result.DataRows {
		rowNum := i + 2
		userIDText := ""
		username := ""
		nickname := ""
		phone := ""
		email := ""
		kefuLevelText := ""
		seatLevel := ""
		statusText := ""
		skillGroupNamesText := ""
		syncToMTText := ""
		if len(row) >= 1 {
			userIDText = strings.TrimSpace(row[0])
		}
		if len(row) >= 2 {
			username = strings.TrimSpace(row[1])
		}
		if len(row) >= 3 {
			nickname = strings.TrimSpace(row[2])
		}
		if len(row) >= 4 {
			phone = strings.TrimSpace(row[3])
		}
		if len(row) >= 5 {
			email = strings.TrimSpace(row[4])
		}
		if len(row) >= 6 {
			kefuLevelText = strings.TrimSpace(row[5])
		}
		if len(row) >= 7 {
			seatLevel = strings.TrimSpace(row[6])
		}
		if len(row) >= 8 {
			statusText = strings.TrimSpace(row[7])
		}
		if len(row) >= 9 {
			skillGroupNamesText = strings.TrimSpace(row[8])
		}
		if len(row) >= 10 {
			syncToMTText = strings.TrimSpace(row[9])
		}

		if userIDText == "" {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: username, Phone: phone, FailedReason: "用户ID不能为空"})
			continue
		}
		parsedID, parseErr := strconv.ParseUint(userIDText, 10, 64)
		if parseErr != nil || parsedID == 0 {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: username, Phone: phone, FailedReason: "用户ID格式错误"})
			continue
		}
		status, statusErr := parseUserStatusForBatchUpdate(statusText)
		if statusErr != nil {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: username, Phone: phone, FailedReason: statusErr.Error()})
			continue
		}
		syncToMT, syncToMTErr := parseSyncToMilkTeaForBatchUpdate(syncToMTText)
		if syncToMTErr != nil {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: username, Phone: phone, FailedReason: syncToMTErr.Error()})
			continue
		}
		kefuLevel, kefuErr := parseKefuLevelForBatchUpdate(kefuLevelText)
		if kefuErr != nil {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: username, Phone: phone, FailedReason: kefuErr.Error()})
			continue
		}
		qnos := parseQnosBySkillGroupNames(skillGroupNamesText)

		updates := make(map[string]interface{})
		if nickname != "" {
			updates["nickname"] = nickname
		}
		if phone != "" {
			updates["phone"] = phone
		}
		if email != "" {
			updates["email"] = email
		}
		if seatLevel != "" {
			updates["seat_level"] = seatLevel
		}
		if status != nil {
			updates["status"] = *status
		}
		if syncToMT != nil && !*syncToMT {
			updates["sync_to_milk_tea"] = false
		}
		if len(updates) == 0 {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: username, Phone: phone, FailedReason: "没有可更新字段"})
			continue
		}

		userID := uint(parsedID)
		kefuLevelValue := ""
		if kefuLevel != nil {
			kefuLevelValue = *kefuLevel
		}
		validRows = append(validRows, userUpdateByIDImportRow{RowNum: rowNum, UserID: userID, Username: username, Nickname: nickname, Phone: phone, Email: email, KefuLevel: kefuLevelValue, SeatLevel: seatLevel, Status: status, SyncToMT: syncToMT})
		validRows[len(validRows)-1].Qnos = qnos
		updatesByID[userID] = updates
		rowNumsByID[userID] = append(rowNumsByID[userID], rowNum)
		if len(qnos) > 0 {
			qnosRowNumsByID[userID] = append(qnosRowNumsByID[userID], rowNum)
		}
		if syncToMT != nil && *syncToMT {
			syncRowNumsByID[userID] = append(syncRowNumsByID[userID], rowNum)
		}
		latestRowByID[userID] = validRows[len(validRows)-1]
	}

	_, missingIDs, err := s.getRepo().BatchUpdateUserFieldsByID(ctx, updatesByID)
	if err != nil {
		return nil, err
	}

	missingSet := make(map[uint]struct{}, len(missingIDs))
	for _, id := range missingIDs {
		missingSet[id] = struct{}{}
		rowInfo := latestRowByID[id]
		for _, rowNum := range rowNumsByID[id] {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: rowInfo.Username, Phone: rowInfo.Phone, FailedReason: "用户不存在或已删除"})
		}
	}

	qnosFailedByUserID := s.syncQnosForBatchUpdatedUsers(ctx, latestRowByID, missingSet)
	for userID, reason := range qnosFailedByUserID {
		rowInfo := latestRowByID[userID]
		for _, rowNum := range qnosRowNumsByID[userID] {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: rowInfo.Username, Phone: rowInfo.Phone, FailedReason: reason})
		}
	}

	// 对“是否同步奶茶=是”的用户执行奶茶同步；成功后将本地 sync_to_milk_tea 标记为 true。
	syncFailedByUserID := s.syncMilkTeaForBatchUpdatedUsers(ctx, latestRowByID, missingSet)
	for userID, reason := range syncFailedByUserID {
		rowInfo := latestRowByID[userID]
		for _, rowNum := range syncRowNumsByID[userID] {
			failedRows = append(failedRows, excel.FailedRow{RowNum: rowNum, Username: rowInfo.Username, Phone: rowInfo.Phone, FailedReason: reason})
		}
	}

	syncFailedRowNums := make(map[int]struct{}, len(syncFailedByUserID))
	for userID := range syncFailedByUserID {
		for _, rowNum := range syncRowNumsByID[userID] {
			syncFailedRowNums[rowNum] = struct{}{}
		}
	}
	qnosFailedRowNums := make(map[int]struct{}, len(qnosFailedByUserID))
	for userID := range qnosFailedByUserID {
		for _, rowNum := range qnosRowNumsByID[userID] {
			qnosFailedRowNums[rowNum] = struct{}{}
		}
	}

	success := 0
	for _, row := range validRows {
		if _, missing := missingSet[row.UserID]; missing {
			continue
		}
		if _, failed := syncFailedRowNums[row.RowNum]; failed {
			continue
		}
		if _, failed := qnosFailedRowNums[row.RowNum]; failed {
			continue
		}
		success++
	}

	resp := &dto.UserBatchImportResponse{
		Total:   result.TotalRows,
		Success: success,
		Failed:  len(failedRows),
	}
	if resp.Failed > 0 {
		resp.FileURL = s.uploadFailedRowsExcel(ctx, failedRows)
	}
	return resp, nil
}

func parseUserStatusForBatchUpdate(raw string) (*int, error) {
	if raw == "" {
		return nil, nil
	}
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	s = strings.ToLower(s)
	if s == "启用" || s == "1" || s == "true" {
		v := 1
		return &v, nil
	}
	if s == "禁用" || s == "0" || s == "false" {
		v := 0
		return &v, nil
	}
	return nil, fmt.Errorf("状态仅支持启用/禁用")
}

func parseSyncToMilkTeaForBatchUpdate(raw string) (*bool, error) {
	if raw == "" {
		return nil, nil
	}
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	s = strings.ToLower(s)
	if s == "是" || s == "1" || s == "true" {
		v := true
		return &v, nil
	}
	if s == "否" || s == "0" || s == "false" {
		v := false
		return &v, nil
	}
	return nil, fmt.Errorf("是否同步奶茶仅支持是/否")
}

func parseKefuLevelForBatchUpdate(raw string) (*string, error) {
	if raw == "" {
		return nil, nil
	}
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	return &s, nil
}

func parseQnosBySkillGroupNames(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	normalized := strings.ReplaceAll(raw, "，", ",")
	parts := strings.Split(normalized, ",")
	q := make([]string, 0, len(parts))
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		q = append(q, name)
	}
	return uniqueExportStrings(q)
}

func (s *userService) syncQnosForBatchUpdatedUsers(
	ctx context.Context,
	latestRowByID map[uint]userUpdateByIDImportRow,
	missingSet map[uint]struct{},
) map[uint]string {
	failedByUserID := make(map[uint]string)
	toUpdateQnos := make(map[uint]userUpdateByIDImportRow)
	for userID, row := range latestRowByID {
		if _, missing := missingSet[userID]; missing {
			continue
		}
		if len(row.Qnos) == 0 {
			continue
		}
		toUpdateQnos[userID] = row
	}
	if len(toUpdateQnos) == 0 {
		logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] no users need qnos update")
		return failedByUserID
	}
	logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] start, candidates=%d", len(toUpdateQnos))

	queuesResp, err := GetClinkService().ListQueues(ctx)
	if err != nil {
		logger.ErrorfCtxf(ctx, "[syncQnosForBatchUpdatedUsers] list queues failed: %v", err)
		for userID := range toUpdateQnos {
			failedByUserID[userID] = "更新技能组失败: 获取技能组列表失败"
		}
		return failedByUserID
	}
	qnoByName := make(map[string]string, len(queuesResp.Queues))
	for _, queue := range queuesResp.Queues {
		name := strings.TrimSpace(queue.Name)
		qno := strings.TrimSpace(queue.QNo)
		if name == "" || qno == "" {
			continue
		}
		qnoByName[name] = qno
	}
	logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] loaded queues=%d, nameMap=%d", len(queuesResp.Queues), len(qnoByName))

	userIDs := make([]uint, 0, len(toUpdateQnos))
	for userID := range toUpdateQnos {
		userIDs = append(userIDs, userID)
	}
	users, err := s.getRepo().FindByIDs(ctx, userIDs)
	if err != nil {
		logger.ErrorfCtxf(ctx, "[syncQnosForBatchUpdatedUsers] query users failed, userIDs=%v err=%v", userIDs, err)
		for userID := range toUpdateQnos {
			failedByUserID[userID] = "更新技能组失败: 查询用户失败"
		}
		return failedByUserID
	}
	logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] loaded users=%d", len(users))
	userByID := make(map[uint]model.User, len(users))
	for _, user := range users {
		userByID[user.ID] = user
	}

	updatesByID := make(map[uint]map[string]interface{})
	for userID, row := range toUpdateQnos {
		user, ok := userByID[userID]
		if !ok {
			logger.ErrorfCtxf(ctx, "[syncQnosForBatchUpdatedUsers] user missing in db result: userID=%d", userID)
			failedByUserID[userID] = "用户不存在或已删除"
			continue
		}

		targetQnos := make([]string, 0, len(row.Qnos))
		for _, queueName := range row.Qnos {
			qno, exists := qnoByName[queueName]
			if !exists {
				logger.ErrorfCtxf(ctx, "[syncQnosForBatchUpdatedUsers] queue name not found: userID=%d queueName=%s", userID, queueName)
				failedByUserID[userID] = "更新技能组失败: 技能组不存在"
				targetQnos = nil
				break
			}
			targetQnos = append(targetQnos, qno)
		}
		if len(targetQnos) == 0 {
			continue
		}
		targetQnos = uniqueExportStrings(targetQnos)

		if _, err := GetClinkService().UpdateClient(ctx, &clinkcc.CreateClientRequest{
			Cno:      fmt.Sprintf("%04d", userID),
			Name:     firstNonEmptyUser(row.Username, user.Username),
			AreaCode: clinkAreaCode,
			Password: clinkClientPassword,
			Qnos:     targetQnos,
		}); err != nil {
			logger.ErrorfCtxf(ctx, "[syncQnosForBatchUpdatedUsers] clink update failed: userID=%d qnos=%v err=%v", userID, targetQnos, err)
			failedByUserID[userID] = "更新技能组失败: 同步天润坐席失败"
			continue
		}
		logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] clink update success: userID=%d qnos=%v", userID, targetQnos)

		updatesByID[userID] = map[string]interface{}{"qnos": targetQnos}
	}

	if len(updatesByID) > 0 {
		logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] update db qnos start: users=%d", len(updatesByID))
		if _, _, err := s.getRepo().BatchUpdateUserFieldsByID(ctx, updatesByID); err != nil {
			logger.ErrorfCtxf(ctx, "[syncQnosForBatchUpdatedUsers] update db qnos failed: err=%v payload=%v", err, updatesByID)
			for userID := range updatesByID {
				if _, failed := failedByUserID[userID]; !failed {
					failedByUserID[userID] = "更新技能组失败: 更新数据库Qnos失败"
				}
			}
		} else {
			logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] update db qnos success: users=%d", len(updatesByID))
		}
	}
	logger.InfofCtxf(ctx, "[syncQnosForBatchUpdatedUsers] done: failedUsers=%d", len(failedByUserID))

	return failedByUserID
}

func (s *userService) syncMilkTeaForBatchUpdatedUsers(
	ctx context.Context,
	latestRowByID map[uint]userUpdateByIDImportRow,
	missingSet map[uint]struct{},
) map[uint]string {
	failedByUserID := make(map[uint]string)

	toSync := make(map[uint]userUpdateByIDImportRow)
	for userID, row := range latestRowByID {
		if _, missing := missingSet[userID]; missing {
			continue
		}
		if row.SyncToMT == nil || !*row.SyncToMT {
			continue
		}
		toSync[userID] = row
	}
	if len(toSync) == 0 {
		return failedByUserID
	}

	milkTeaToken := s.getMilkTeaToken(ctx)
	if milkTeaToken == "" {
		for userID := range toSync {
			failedByUserID[userID] = "同步奶茶失败: 登录奶茶平台失败"
		}
		return failedByUserID
	}

	userIDs := make([]uint, 0, len(toSync))
	for userID := range toSync {
		userIDs = append(userIDs, userID)
	}
	existingUsers, err := s.getRepo().FindByIDs(ctx, userIDs)
	if err != nil {
		for userID := range toSync {
			failedByUserID[userID] = "同步奶茶失败: 查询用户失败"
		}
		return failedByUserID
	}
	existingByID := make(map[uint]model.User, len(existingUsers))
	for _, user := range existingUsers {
		existingByID[user.ID] = user
	}

	mtClient := milkteaapi.NewClient("", nil)
	for userID, row := range toSync {
		user, ok := existingByID[userID]
		if !ok {
			failedByUserID[userID] = "用户不存在或已删除"
			continue
		}

		nickname := firstNonEmptyUser(row.Nickname, user.Nickname)
		username := firstNonEmptyUser(row.Username, user.Username)
		phone := firstNonEmptyUser(row.Phone, user.Phone)
		email := firstNonEmptyUser(row.Email, user.Email)

		if strings.TrimSpace(nickname) == "" || strings.TrimSpace(phone) == "" || strings.TrimSpace(email) == "" {
			failedByUserID[userID] = "同步奶茶失败: 姓名/手机号/邮箱不能为空"
			continue
		}

		kefuLevel := 0
		if strings.TrimSpace(row.KefuLevel) != "" {
			parsedLevel, parseErr := strconv.Atoi(strings.TrimSpace(row.KefuLevel))
			if parseErr != nil {
				failedByUserID[userID] = "同步奶茶失败: 客服级别格式错误"
				continue
			}
			kefuLevel = parsedLevel
		}

		mtUser := s.indexMilkTeaUserByFields(ctx, mtClient, milkTeaToken, email, nickname, username)
		if mtUser != nil {
			if strings.TrimSpace(row.KefuLevel) == "" {
				kefuLevel = mtUser.KefuLevel
			}
			editReq := mtUser.ToEditUserRequest()
			editReq.Name = nickname
			editReq.PhoneNumber = phone
			editReq.Email = email
			editReq.KefuLevel = kefuLevel
			editReq.IsValid = true
			if _, editErr := mtClient.EditUser(ctx, milkTeaToken, editReq); editErr != nil {
				failedByUserID[userID] = "同步奶茶失败(更新): " + editErr.Error()
				continue
			}
		} else {
			if _, createErr := mtClient.CreateUser(ctx, milkTeaToken, milkteaapi.CreateUserRequest{
				Name:        nickname,
				PhoneNumber: phone,
				Email:       email,
				Password:    PASSWORD,
				Role:        milkteaapi.MilkTeaRoleCustomerService,
				KefuLevel:   kefuLevel,
				Pages:       []int{195, 205, 220, 217},
				IsValid:     true,
			}); createErr != nil {
				failedByUserID[userID] = "同步奶茶失败(创建): " + createErr.Error()
				continue
			}
		}

		if updateErr := s.getRepo().UpdateSyncToMilkTea(ctx, userID, true); updateErr != nil {
			failedByUserID[userID] = "更新同步奶茶标记失败"
		}
	}

	return failedByUserID
}

func firstNonEmptyUser(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

type seatLevelImportRow struct {
	RowNum    int
	Username  string
	SeatLevel string
}

// BatchUpdateSeatLevelFromExcel 按 Excel（两列：姓名、等级）批量更新 users.seat_level。
//
//nolint:all
func (s *userService) BatchUpdateSeatLevelFromExcel(ctx context.Context, reader io.Reader) (*dto.UserSeatLevelImportResponse, error) {
	result, err := excel.ParseImportFile(reader)
	if err != nil {
		return nil, fmt.Errorf("解析Excel失败: %w", err)
	}

	headers := result.Headers
	if len(headers) < 2 {
		return nil, fmt.Errorf("表头不正确，至少需要两列：姓名、等级")
	}
	if !((headers[0] == "姓名" || strings.EqualFold(headers[0], "username")) &&
		(headers[1] == "等级" || strings.EqualFold(headers[1], "seat_level"))) {
		return nil, fmt.Errorf("表头不一致，请使用“姓名,等级”或“username,seat_level”")
	}

	if err := excel.ValidateRowCount(result.TotalRows, 5000); err != nil {
		return nil, err
	}

	failed := make([]dto.UserSeatLevelImportFailedItem, 0)
	validRows := make([]seatLevelImportRow, 0, result.TotalRows)
	seatLevelByUsername := make(map[string]string, result.TotalRows)
	rowNumsByUsername := make(map[string][]int, result.TotalRows)

	for i, row := range result.DataRows {
		rowNum := i + 2
		username := ""
		seatLevel := ""
		if len(row) >= 1 {
			username = strings.TrimSpace(row[0])
		}
		if len(row) >= 2 {
			seatLevel = strings.TrimSpace(row[1])
		}

		if username == "" {
			failed = append(failed, dto.UserSeatLevelImportFailedItem{RowNum: rowNum, Username: username, FailedReason: "姓名不能为空"})
			continue
		}
		if seatLevel == "" {
			failed = append(failed, dto.UserSeatLevelImportFailedItem{RowNum: rowNum, Username: username, FailedReason: "等级不能为空"})
			continue
		}

		validRows = append(validRows, seatLevelImportRow{RowNum: rowNum, Username: username, SeatLevel: seatLevel})
		seatLevelByUsername[username] = seatLevel
		rowNumsByUsername[username] = append(rowNumsByUsername[username], rowNum)
	}

	_, missingUsernames, err := s.getRepo().BatchUpdateSeatLevelsByUsername(ctx, seatLevelByUsername)
	if err != nil {
		return nil, err
	}

	missingSet := make(map[string]struct{}, len(missingUsernames))
	for _, username := range missingUsernames {
		missingSet[username] = struct{}{}
		for _, rowNum := range rowNumsByUsername[username] {
			failed = append(failed, dto.UserSeatLevelImportFailedItem{RowNum: rowNum, Username: username, FailedReason: "用户不存在或已删除"})
		}
	}

	success := 0
	for _, row := range validRows {
		if _, missing := missingSet[row.Username]; missing {
			continue
		}
		success++
	}

	return &dto.UserSeatLevelImportResponse{
		Total:      result.TotalRows,
		Success:    success,
		Failed:     len(failed),
		FailedList: failed,
	}, nil
}

// ToggleTeamLeader 切换班组长状态
func (s *userService) ToggleTeamLeader(ctx context.Context, userID uint, isTeamLeader int) error {
	// 1. 查询用户是否存在
	user, err := s.getRepo().FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("用户不存在")
	}

	// 2. 更新数据库
	if err := s.getRepo().UpdateTeamLeader(ctx, userID, isTeamLeader); err != nil {
		return err
	}

	// 3. 同步天润系统（如果用户有 Qnos）
	if len(user.Qnos) > 0 {
		cno := fmt.Sprintf("%04d", userID)
		role := 0 // 普通座席
		if isTeamLeader == 1 {
			role = 1 // 班组长座席
		}
		_, err := GetClinkService().UpdateClient(ctx, &clinkcc.CreateClientRequest{
			Cno:      cno,
			Role:     &role,
			Name:     user.Username,
			Password: "82a287575927febff7e71a1f330d8c75", // 固定密码, 需和天润对接
			AreaCode: "021",
		})
		if err != nil {
			logger.ErrorfCtxf(ctx, "更新天润坐席角色失败: userID=%d, cno=%s, role=%d, err=%v", userID, cno, role, err)
			return fmt.Errorf("更新天润坐席角色失败: %w", err)
		}
		logger.InfofCtxf(ctx, "成功更新天润坐席角色: userID=%d, cno=%s, role=%d", userID, cno, role)
	}

	return nil
}
