package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
)

type CustomerServiceRuleService interface {
	Create(ctx context.Context, req dto.CustomerServiceRuleCreateReq) (*dto.CustomerServiceRuleDetailResp, error)
	Update(ctx context.Context, req dto.CustomerServiceRuleSaveReq) (*dto.CustomerServiceRuleDetailResp, error)
	GetByID(ctx context.Context, id uint) (*dto.CustomerServiceRuleDetailResp, error)
	List(ctx context.Context, req dto.CustomerServiceRuleListReq) ([]dto.CustomerServiceRuleListItem, int64, error)
	Delete(ctx context.Context, id uint) error
	Copy(ctx context.Context, id uint) (*dto.CustomerServiceRuleDetailResp, error)
	UpdatePriority(ctx context.Context, id uint, priority int) error
	BatchEnable(ctx context.Context, ids []uint) error
	BatchDisable(ctx context.Context, ids []uint) error
	BatchDelete(ctx context.Context, ids []uint) error
	GetDispatchUsers(ctx context.Context) ([]dto.UserSearchItem, error)
}

type customerServiceRuleService struct {
	repo     dao.CustomerServiceRuleRepository
	roleRepo dao.RoleRepository
	userRepo dao.UserRepository
	once     sync.Once
}

var (
	customerServiceRuleServiceInstance *customerServiceRuleService
	customerServiceRuleServiceOnce     sync.Once
)

const customerServiceRuleNameMaxLen = 50

func GetCustomerServiceRuleService() CustomerServiceRuleService {
	customerServiceRuleServiceOnce.Do(func() {
		customerServiceRuleServiceInstance = &customerServiceRuleService{}
	})
	return customerServiceRuleServiceInstance
}

func (s *customerServiceRuleService) getRepo() dao.CustomerServiceRuleRepository {
	s.once.Do(func() {
		db := database.GetDB()
		s.repo = dao.NewCustomerServiceRuleRepository(db)
		s.roleRepo = dao.NewRoleRepository(db)
		s.userRepo = dao.NewUserRepository(db)
	})
	return s.repo
}

func (s *customerServiceRuleService) Create(ctx context.Context, req dto.CustomerServiceRuleCreateReq) (*dto.CustomerServiceRuleDetailResp, error) {
	if err := validateCustomerServiceRuleReq(req); err != nil {
		return nil, err
	}
	status := int8(1)
	if req.Status != nil {
		status = *req.Status
	}
	if status != 0 && status != 1 {
		return nil, fmt.Errorf("status 仅支持 0/1")
	}

	priority := req.Priority
	if priority <= 0 {
		maxPriority, err := s.getRepo().GetMaxPriority(ctx)
		if err != nil {
			return nil, err
		}
		priority = maxPriority + 1
	}

	row := &model.CustomerServiceRule{
		RuleName:          strings.TrimSpace(req.RuleName),
		Priority:          priority,
		PriorityUpdatedAt: time.Now(),
		Status:            status,
		ConditionRelation: req.ConditionRelation,
		Conditions:        req.Conditions,
		DispatchType:      req.DispatchType,
		TargetUserID:      strings.TrimSpace(req.TargetUserID),
	}
	if err := s.getRepo().Create(ctx, row); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, row.ID)
}

func (s *customerServiceRuleService) Update(ctx context.Context, req dto.CustomerServiceRuleSaveReq) (*dto.CustomerServiceRuleDetailResp, error) {
	if req.ID == 0 {
		return nil, fmt.Errorf("id 不能为空")
	}
	if err := validateCustomerServiceRuleFields(req.RuleName, req.ConditionRelation, req.DispatchType, req.Conditions); err != nil {
		return nil, err
	}

	current, err := s.getRepo().FindByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	status := current.Status
	if req.Status != nil {
		if *req.Status != 0 && *req.Status != 1 {
			return nil, fmt.Errorf("status 仅支持 0/1")
		}
		status = *req.Status
	}
	priority := req.Priority
	if priority <= 0 {
		priority = current.Priority
	}

	err = s.getRepo().UpdateByID(ctx, req.ID, map[string]any{
		"rule_name": strings.TrimSpace(req.RuleName),
		"priority":  priority,
		"priority_updated_at": func() time.Time {
			if priority != current.Priority {
				return time.Now()
			}
			return current.PriorityUpdatedAt
		}(),
		"status":             status,
		"condition_relation": req.ConditionRelation,
		"conditions":         req.Conditions,
		"dispatch_type":      req.DispatchType,
		"target_user_id":     strings.TrimSpace(req.TargetUserID),
	})
	if err != nil {
		return nil, err
	}
	return s.GetByID(ctx, req.ID)
}

func (s *customerServiceRuleService) GetByID(ctx context.Context, id uint) (*dto.CustomerServiceRuleDetailResp, error) {
	row, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return buildCustomerServiceRuleResp(row), nil
}

func (s *customerServiceRuleService) List(ctx context.Context, req dto.CustomerServiceRuleListReq) ([]dto.CustomerServiceRuleListItem, int64, error) {
	rows, total, err := s.getRepo().ListByPage(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	list := make([]dto.CustomerServiceRuleListItem, 0, len(rows))
	for i := range rows {
		list = append(list, *buildCustomerServiceRuleResp(&rows[i]))
	}
	return list, total, nil
}

func (s *customerServiceRuleService) Delete(ctx context.Context, id uint) error {
	if id == 0 {
		return fmt.Errorf("id 不能为空")
	}
	return s.getRepo().SoftDeleteByID(ctx, id)
}

func (s *customerServiceRuleService) Copy(ctx context.Context, id uint) (*dto.CustomerServiceRuleDetailResp, error) {
	if id == 0 {
		return nil, fmt.Errorf("id 不能为空")
	}
	source, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	maxPriority, err := s.getRepo().GetMaxPriority(ctx)
	if err != nil {
		return nil, err
	}
	copyRow := &model.CustomerServiceRule{
		RuleName:          buildCopyName(source.RuleName),
		Priority:          maxPriority + 1,
		PriorityUpdatedAt: time.Now(),
		Status:            source.Status,
		ConditionRelation: source.ConditionRelation,
		Conditions:        source.Conditions,
		DispatchType:      source.DispatchType,
		TargetUserID:      source.TargetUserID,
	}
	if err := s.getRepo().Create(ctx, copyRow); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, copyRow.ID)
}

func (s *customerServiceRuleService) UpdatePriority(ctx context.Context, id uint, priority int) error {
	if id == 0 {
		return fmt.Errorf("id 不能为空")
	}
	if priority <= 0 {
		return fmt.Errorf("priority 必须大于 0")
	}
	return s.getRepo().UpdateByID(ctx, id, map[string]any{
		"priority":            priority,
		"priority_updated_at": time.Now(),
	})
}

func (s *customerServiceRuleService) BatchEnable(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return fmt.Errorf("ids 不能为空")
	}
	return s.getRepo().BatchUpdateStatus(ctx, ids, 1)
}

func (s *customerServiceRuleService) BatchDisable(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return fmt.Errorf("ids 不能为空")
	}
	return s.getRepo().BatchUpdateStatus(ctx, ids, 0)
}

func (s *customerServiceRuleService) BatchDelete(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return fmt.Errorf("ids 不能为空")
	}
	return s.getRepo().BatchSoftDelete(ctx, ids)
}

func (s *customerServiceRuleService) GetDispatchUsers(ctx context.Context) ([]dto.UserSearchItem, error) {
	s.getRepo()
	users, err := s.roleRepo.FindUsersByRoleCodes(ctx, []string{"secondLineSeat", "exkfgl"})
	if err != nil {
		return nil, err
	}
	items := make([]dto.UserSearchItem, 0, len(users))
	for _, user := range users {
		items = append(items, dto.UserSearchItem{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
			Phone:    user.Phone,
		})
	}
	return items, nil
}

func validateCustomerServiceRuleFields(
	ruleName string,
	conditionRelation int8,
	dispatchType int8,
	conditions json.RawMessage,
) error {
	name := strings.TrimSpace(ruleName)
	if name == "" {
		return fmt.Errorf("ruleName 不能为空")
	}
	if utf8.RuneCountInString(name) > customerServiceRuleNameMaxLen {
		return fmt.Errorf("ruleName 长度不能超过 50 个字符")
	}
	if conditionRelation != 0 && conditionRelation != 1 {
		return fmt.Errorf("conditionRelation 仅支持 0/1")
	}
	if dispatchType < 0 || dispatchType > 4 {
		return fmt.Errorf("dispatchType 仅支持 0-4")
	}
	if len(conditions) > 0 && !json.Valid(conditions) {
		return fmt.Errorf("conditions 不是合法 JSON")
	}
	return nil
}

func validateCustomerServiceRuleReq(req dto.CustomerServiceRuleCreateReq) error {
	name := strings.TrimSpace(req.RuleName)
	return validateCustomerServiceRuleFields(name, req.ConditionRelation, req.DispatchType, req.Conditions)
}

func buildCustomerServiceRuleResp(row *model.CustomerServiceRule) *dto.CustomerServiceRuleDetailResp {
	return &dto.CustomerServiceRuleDetailResp{
		ID:                row.ID,
		RuleName:          row.RuleName,
		Priority:          row.Priority,
		Status:            row.Status,
		ConditionRelation: row.ConditionRelation,
		Conditions:        row.Conditions,
		DispatchType:      row.DispatchType,
		TargetUserID:      row.TargetUserID,
		CreatedAt:         row.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         row.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}


func buildCopyName(name string) string {
	const suffix = " - 副本"
	base := strings.TrimSpace(name)
	if utf8.RuneCountInString(base+suffix) <= customerServiceRuleNameMaxLen {
		return base + suffix
	}
	allowed := customerServiceRuleNameMaxLen - utf8.RuneCountInString(suffix)
	if allowed <= 0 {
		return suffix
	}
	runes := []rune(base)
	if len(runes) > allowed {
		runes = runes[:allowed]
	}
	return string(runes) + suffix
}
