package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"fmt"
	"sync"
	"time"
)

// AgentProfileService 坐席档案服务接口
type AgentProfileService interface {
	// GetByUserID 根据用户ID获取坐席档案
	GetByUserID(ctx context.Context, userID uint) (*dto.AgentProfileResp, error)
	// List 获取坐席档案列表
	List(ctx context.Context, req dto.AgentProfileQueryReq) (*dto.AgentProfileListResp, error)
	// CreateOrUpdate 创建或更新坐席档案
	CreateOrUpdate(ctx context.Context, req dto.AgentProfileUpdateReq, operatorID uint) error
	// BatchUpdate 批量更新坐席档案
	BatchUpdate(ctx context.Context, userIDs []uint, req dto.AgentProfileUpdateReq, operatorID uint) error
}

type agentProfileService struct {
	profileRepo dao.AgentProfileRepository
	userRepo    dao.UserRepository
	once        sync.Once
}

var (
	agentProfileServiceInstance AgentProfileService
	agentProfileServiceOnce     sync.Once
)

// GetAgentProfileService 获取坐席档案服务单例
func GetAgentProfileService() AgentProfileService {
	agentProfileServiceOnce.Do(func() {
		agentProfileServiceInstance = &agentProfileService{}
	})
	return agentProfileServiceInstance
}

// initRepos 懒加载获取 Repository
func (s *agentProfileService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.profileRepo = dao.NewAgentProfileRepository(db)
		s.userRepo = dao.NewUserRepository(db)
	})
}

// GetByUserID 根据用户ID获取坐席档案
func (s *agentProfileService) GetByUserID(ctx context.Context, userID uint) (*dto.AgentProfileResp, error) {
	s.initRepos()

	// 获取坐席档案
	profile, err := s.profileRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find agent profile by user id failed: %w", err)
	}

	// 获取用户信息
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user by id failed: %w", err)
	}

	return s.convertToResp(profile, user), nil
}

// List 获取坐席档案列表
func (s *agentProfileService) List(ctx context.Context, req dto.AgentProfileQueryReq) (*dto.AgentProfileListResp, error) {
	s.initRepos()

	// 先查询用户列表
	userReq := dto.UserRequest{
		PageReq: req.PageReq,
	}
	if req.Username != "" {
		userReq.Name = req.Username
	}

	users, total, err := s.userRepo.FindAllByParams(ctx, userReq)
	if err != nil {
		return nil, fmt.Errorf("find users by params failed: %w", err)
	}

	// 批量获取用户ID
	var userIDs []uint
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
	}

	// 批量查询坐席档案
	profiles, err := s.profileRepo.FindByUserIDs(ctx, userIDs)
	if err != nil {
		profiles = []model.AgentProfile{}
	}
	profileMap := make(map[uint]*model.AgentProfile)
	for i := range profiles {
		profileMap[profiles[i].UserID] = &profiles[i]
	}

	var list []dto.AgentProfileResp
	for _, user := range users {
		// 根据接单开关筛选
		if req.AcceptOrderSwitch != 0 {
			profile, exists := profileMap[user.ID]
			if !exists || profile.AcceptOrderSwitch != req.AcceptOrderSwitch {
				continue
			}
		}

		// 根据昵称筛选
		if req.Nickname != "" && user.Nickname != req.Nickname {
			continue
		}

		profile, exists := profileMap[user.ID]
		if !exists {
			// 使用默认档案
			profile = &model.AgentProfile{
				UserID:               user.ID,
				AcceptOrderSwitch:    0,
				MaxUnfinishedTickets: 10, //nolint:mnd
				EmergencyPriority:    1,
				DailyMaxTickets:      50, //nolint:mnd
				AutoAssignEnabled:    1,
			}
		}

		list = append(list, *s.convertToResp(profile, &user))
	}

	return &dto.AgentProfileListResp{
		List:  list,
		Total: total,
	}, nil
}

// CreateOrUpdate 创建或更新坐席档案
func (s *agentProfileService) CreateOrUpdate(ctx context.Context, req dto.AgentProfileUpdateReq, operatorID uint) error {
	s.initRepos()

	// 验证用户是否存在
	_, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("用户不存在: %w", err)
	}

	// 获取现有档案
	existing, err := s.profileRepo.FindByUserID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("find agent profile by userID: %w", err)
	}

	// 更新字段（只更新传入的字段）
	profile := &model.AgentProfile{
		UserID:               req.UserID,
		AcceptOrderSwitch:    existing.AcceptOrderSwitch,
		MaxUnfinishedTickets: existing.MaxUnfinishedTickets,
		EmergencyPriority:    existing.EmergencyPriority,
		DailyMaxTickets:      existing.DailyMaxTickets,
		AutoAssignEnabled:    existing.AutoAssignEnabled,
	}

	if req.AcceptOrderSwitch != nil {
		profile.AcceptOrderSwitch = *req.AcceptOrderSwitch
	}
	if req.MaxUnfinishedTickets != nil {
		profile.MaxUnfinishedTickets = *req.MaxUnfinishedTickets
	}
	if req.EmergencyPriority != nil {
		profile.EmergencyPriority = *req.EmergencyPriority
	}
	if req.DailyMaxTickets != nil {
		profile.DailyMaxTickets = *req.DailyMaxTickets
	}
	if req.AutoAssignEnabled != nil {
		profile.AutoAssignEnabled = *req.AutoAssignEnabled
	}

	// 设置ID（如果是更新）
	if existing.ID > 0 {
		profile.ID = existing.ID
		profile.BaseModel = existing.BaseModel
		// 更新时设置 updated_by
		profile.UpdatedBy = operatorID
	} else {
		// 创建时设置 created_by 和 updated_by
		profile.CreatedBy = operatorID
		profile.UpdatedBy = operatorID
	}

	if err := s.profileRepo.CreateOrUpdate(ctx, profile); err != nil {
		return fmt.Errorf("create or update agent profile: %w", err)
	}
	return nil
}

// BatchUpdate 批量更新坐席档案
func (s *agentProfileService) BatchUpdate(ctx context.Context, userIDs []uint, req dto.AgentProfileUpdateReq, operatorID uint) error {
	s.initRepos()

	for _, userID := range userIDs {
		req.UserID = userID
		if err := s.CreateOrUpdate(ctx, req, operatorID); err != nil {
			return fmt.Errorf("更新用户 %d 的坐席档案失败: %w", userID, err)
		}
	}

	return nil
}

// convertToResp 转换为响应DTO
func (s *agentProfileService) convertToResp(profile *model.AgentProfile, user *model.User) *dto.AgentProfileResp {
	return &dto.AgentProfileResp{
		ID:                   profile.ID,
		UserID:               profile.UserID,
		Username:             user.Username,
		Nickname:             user.Nickname,
		AcceptOrderSwitch:    profile.AcceptOrderSwitch,
		MaxUnfinishedTickets: profile.MaxUnfinishedTickets,
		EmergencyPriority:    profile.EmergencyPriority,
		DailyMaxTickets:      profile.DailyMaxTickets,
		AutoAssignEnabled:    profile.AutoAssignEnabled,
		CreatedAt:            profile.CreatedAt.Format(time.RFC3339),
		UpdatedAt:            profile.UpdatedAt.Format(time.RFC3339),
	}
}
