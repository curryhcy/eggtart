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
	UpdatePriority(ctx context.Context, req dto.CustomerServiceRulePriorityReq) error
	BatchEnable(ctx context.Context, ids []uint) error
	BatchDisable(ctx context.Context, ids []uint) error
	BatchDelete(ctx context.Context, ids []uint) error
	GetDispatchUsers(ctx context.Context, req dto.CustomerServiceRuleDispatchUsersReq) ([]dto.UserSearchItem, int64, error)
	ChangeStatus(ctx context.Context, req dto.CustomerServiceRuleChangeStatusReq) (*dto.CustomerServiceRuleDetailResp, error)
}

type customerServiceRuleService struct {
	repo     dao.CustomerServiceRuleRepository
	roleRepo dao.RoleRepository
	userRepo dao.UserRepository
	once     sync.Once
}

// 编译期校验：接口变更时若未同步实现会无法通过编译
var _ CustomerServiceRuleService = (*customerServiceRuleService)(nil)

var (
	customerServiceRuleServiceInstance *customerServiceRuleService
	customerServiceRuleServiceOnce     sync.Once
)

const (
	customerServiceRuleNameMaxLen    = 50
	customerServiceRuleDefaultRuleID uint = 1 // 兜底规则，调整优先级时不参与 priority 加减
)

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
	if req.DispatchType == 0 {
		req.DispatchType = 1
	}
	if err := validateCustomerServiceRuleReq(req); err != nil {
		return nil, err
	}
	status := int8(0) // 新建默认禁用，显式传 status 时以请求为准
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

	condRel := int8(0)
	if req.ConditionRelation != nil {
		condRel = *req.ConditionRelation
	}

	row := &model.CustomerServiceRule{
		RuleName:          strings.TrimSpace(req.RuleName),
		Priority:          priority,
		PriorityUpdatedAt: time.Now(),
		Status:            status,
		ConditionRelation: condRel,
		Conditions:        req.Conditions,
		DispatchType:      req.DispatchType,
		TargetUserID:      strings.TrimSpace(string(req.TargetUserID)),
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

	current, err := s.getRepo().FindByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	condRel := current.ConditionRelation
	if req.ConditionRelation != nil {
		condRel = *req.ConditionRelation
	}
	dispatchType := current.DispatchType
	if req.DispatchType != nil {
		dispatchType = *req.DispatchType
	}
	conditions := req.Conditions
	if len(conditions) == 0 {
		conditions = current.Conditions
	}

	if err := validateCustomerServiceRuleFields(req.RuleName, condRel, dispatchType, conditions); err != nil {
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

	targetUserID := current.TargetUserID
	if ts := strings.TrimSpace(string(req.TargetUserID)); ts != "" {
		targetUserID = ts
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
		"condition_relation": condRel,
		"conditions":         conditions,
		"dispatch_type":      dispatchType,
		"target_user_id":     targetUserID,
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
	resp := buildCustomerServiceRuleResp(row)
	if err := enrichCustomerServiceRuleTargetUsers(ctx, s.userRepo, resp); err != nil {
		return nil, err
	}
	return resp, nil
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
	if err := enrichCustomerServiceRuleListTargetUsers(ctx, s.userRepo, list); err != nil {
		return nil, 0, err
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
		Status:            0, // 复制后默认禁用，与新建一致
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

func (s *customerServiceRuleService) UpdatePriority(ctx context.Context, req dto.CustomerServiceRulePriorityReq) error {
	if req.ID == 0 {
		return fmt.Errorf("id 不能为空")
	}
	if req.NextID == 0 {
		return fmt.Errorf("nextId 不能为空")
	}
	if req.ID == req.NextID {
		return fmt.Errorf("nextId 不能与 id 相同")
	}
	if req.ID == customerServiceRuleDefaultRuleID {
		return fmt.Errorf("兜底规则不支持调整优先级")
	}

	current, err := s.getRepo().FindByID(ctx, req.ID)
	if err != nil {
		return err
	}
	next, err := s.getRepo().FindByID(ctx, req.NextID)
	if err != nil {
		return err
	}

	currentPri := current.Priority
	nextPri := next.Priority
	if currentPri == nextPri {
		return nil
	}

	targetPri := nextPri
	now := time.Now()

	if currentPri < nextPri {
		// nextId 为落位后下方那条：目标槽位在 next 之上，跨多格时 target = nextPri-1（如 1 拖到 3：nextPri=4 → target=3）
		if currentPri < nextPri-1 {
			targetPri = nextPri - 1
		}
		// 向后拖：(current, target] 内 -1，当前占 targetPri
		if err := s.getRepo().DecrementPriorityBetween(ctx, currentPri, targetPri, req.ID, now); err != nil {
			return err
		}
	} else {
		// 向前拖：区间 [nextPri, currentPri) 内 +1，当前占 nextPri
		if err := s.getRepo().IncrementPriorityRange(ctx, targetPri, currentPri, req.ID, now); err != nil {
			return err
		}
	}

	return s.getRepo().UpdateByID(ctx, req.ID, map[string]any{
		"priority":            targetPri,
		"priority_updated_at": now,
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

func (s *customerServiceRuleService) GetDispatchUsers(ctx context.Context, req dto.CustomerServiceRuleDispatchUsersReq) ([]dto.UserSearchItem, int64, error) {
	s.getRepo()
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > dto.PageSizeMax {
		pageSize = dto.PageSizeMax
	}
	users, total, err := s.roleRepo.FindUsersByRoleCodesPaged(ctx, []string{"secondLineSeat", "exkfgl"}, strings.TrimSpace(req.Keyword), page, pageSize)
	if err != nil {
		return nil, 0, err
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
	return items, total, nil
}

func (s *customerServiceRuleService) ChangeStatus(ctx context.Context, req dto.CustomerServiceRuleChangeStatusReq) (*dto.CustomerServiceRuleDetailResp, error) {
	if req.ID == 0 {
		return nil, fmt.Errorf("id 不能为空")
	}
	if req.Status != 0 && req.Status != 1 {
		return nil, fmt.Errorf("status 仅支持 0/1")
	}
	if err := s.getRepo().UpdateByID(ctx, req.ID, map[string]any{"status": req.Status}); err != nil {
		return nil, err
	}
	return s.GetByID(ctx, req.ID)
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
	condRel := int8(0)
	if req.ConditionRelation != nil {
		condRel = *req.ConditionRelation
	}
	dispatch := req.DispatchType
	if dispatch == 0 {
		dispatch = 1
	}
	return validateCustomerServiceRuleFields(name, condRel, dispatch, req.Conditions)
}

func buildCustomerServiceRuleResp(row *model.CustomerServiceRule) *dto.CustomerServiceRuleDetailResp {
	ids := parseTargetUserIDs(row.TargetUserID)
	if ids == nil {
		ids = []uint64{}
	}
	return &dto.CustomerServiceRuleDetailResp{
		ID:                row.ID,
		RuleName:          row.RuleName,
		Priority:          row.Priority,
		Status:            row.Status,
		ConditionRelation: row.ConditionRelation,
		Conditions:        row.Conditions,
		DispatchType:      row.DispatchType,
		TargetUserID:      ids,
		TargetUserName:    nil,
		CreatedAt:         row.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         row.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func ruleTargetUserDisplayName(u *model.User) string {
	if u == nil {
		return ""
	}
	if n := strings.TrimSpace(u.Nickname); n != "" {
		return n
	}
	return strings.TrimSpace(u.Username)
}

func dedupeUintIDsForQuery(ids []uint) []uint {
	seen := make(map[uint]struct{}, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func enrichCustomerServiceRuleTargetUsers(ctx context.Context, userRepo dao.UserRepository, resp *dto.CustomerServiceRuleDetailResp) error {
	if len(resp.TargetUserID) == 0 {
		resp.TargetUserName = []string{}
		return nil
	}
	queryIDs := make([]uint, 0, len(resp.TargetUserID))
	for _, id64 := range resp.TargetUserID {
		if id64 != 0 {
			queryIDs = append(queryIDs, uint(id64))
		}
	}
	queryIDs = dedupeUintIDsForQuery(queryIDs)
	if len(queryIDs) == 0 {
		resp.TargetUserName = make([]string, len(resp.TargetUserID))
		return nil
	}
	users, err := userRepo.FindByIDs(ctx, queryIDs)
	if err != nil {
		return err
	}
	nameBy := make(map[uint]string, len(users))
	for i := range users {
		u := &users[i]
		nameBy[u.ID] = ruleTargetUserDisplayName(u)
	}
	names := make([]string, len(resp.TargetUserID))
	for i, id64 := range resp.TargetUserID {
		names[i] = nameBy[uint(id64)]
	}
	resp.TargetUserName = names
	return nil
}

func enrichCustomerServiceRuleListTargetUsers(ctx context.Context, userRepo dao.UserRepository, list []dto.CustomerServiceRuleListItem) error {
	if len(list) == 0 {
		return nil
	}
	queryIDs := make([]uint, 0)
	for i := range list {
		for _, id64 := range list[i].TargetUserID {
			if id64 != 0 {
				queryIDs = append(queryIDs, uint(id64))
			}
		}
	}
	queryIDs = dedupeUintIDsForQuery(queryIDs)
	if len(queryIDs) == 0 {
		for i := range list {
			list[i].TargetUserName = make([]string, len(list[i].TargetUserID))
		}
		return nil
	}
	users, err := userRepo.FindByIDs(ctx, queryIDs)
	if err != nil {
		return err
	}
	nameBy := make(map[uint]string, len(users))
	for i := range users {
		u := &users[i]
		nameBy[u.ID] = ruleTargetUserDisplayName(u)
	}
	for i := range list {
		names := make([]string, len(list[i].TargetUserID))
		for j, id64 := range list[i].TargetUserID {
			names[j] = nameBy[uint(id64)]
		}
		list[i].TargetUserName = names
	}
	return nil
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
