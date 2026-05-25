package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

const (
	defaultPolicyStatus = 1
	defaultPage         = 1
	defaultPageSize     = 20
	logOpTypeCreate     = 1
	logOpTypeUpdate     = 2
	logOpTypeDelete     = 4
	dateLayout          = "2006-01-02"
	dateTimeLayout      = "2006-01-02 15:04:05"
)

type DepartmentSettlementPolicyService interface {
	Create(ctx context.Context, req dto.DepartmentSettlementPolicyCreateRequest) (*dto.DepartmentSettlementPolicyItem, error)
	GetByID(ctx context.Context, id uint) (*dto.DepartmentSettlementPolicyItem, error)
	List(ctx context.Context, req dto.DepartmentSettlementPolicyListRequest) (*dto.PageResp[dto.DepartmentSettlementPolicyItem], error)
	Update(ctx context.Context, id uint, req dto.DepartmentSettlementPolicyUpdateRequest) (*dto.DepartmentSettlementPolicyItem, error)
	Delete(ctx context.Context, id uint, operatorID uint, operatorName string) error
	ListLogsByPolicyID(ctx context.Context, policyID uint, req dto.DepartmentSettlementPolicyLogListRequest) (*dto.PageResp[dto.DepartmentSettlementPolicyLogItem], error)
}

type departmentSettlementPolicyService struct {
	repo dao.DepartmentSettlementPolicyRepository
	once sync.Once
}

var (
	departmentSettlementPolicyServiceInstance DepartmentSettlementPolicyService
	departmentSettlementPolicyServiceOnce     sync.Once
)

func GetDepartmentSettlementPolicyService() DepartmentSettlementPolicyService {
	departmentSettlementPolicyServiceOnce.Do(func() {
		departmentSettlementPolicyServiceInstance = &departmentSettlementPolicyService{}
	})
	return departmentSettlementPolicyServiceInstance
}

func (s *departmentSettlementPolicyService) getRepo() dao.DepartmentSettlementPolicyRepository {
	s.once.Do(func() {
		s.repo = dao.NewDepartmentSettlementPolicyRepository(database.GetDB())
	})
	return s.repo
}

func (s *departmentSettlementPolicyService) Create(ctx context.Context, req dto.DepartmentSettlementPolicyCreateRequest) (*dto.DepartmentSettlementPolicyItem, error) {
	if !json.Valid(req.PolicyJSON) {
		return nil, fmt.Errorf("policy_json必须是有效JSON")
	}

	start, end, err := parseEffectiveDateRange(req.EffectiveStart, req.EffectiveEnd)
	if err != nil {
		return nil, err
	}

	maxVersion, err := s.getRepo().GetMaxVersionByDepartmentID(ctx, req.DepartmentID)
	if err != nil {
		return nil, err
	}

	status := defaultPolicyStatus
	if req.Status != nil {
		status = *req.Status
	}

	now := time.Now()
	policy := &model.DepartmentSettlementPolicy{
		DepartmentID:   req.DepartmentID,
		PolicyName:     req.PolicyName,
		SettlementMode: req.SettlementMode,
		PolicyJSON:     string(req.PolicyJSON),
		EffectiveStart: start,
		EffectiveEnd:   end,
		Status:         status,
		VersionNo:      maxVersion + 1,
		Remark:         req.Remark,
		CreatedBy:      req.OperatorID,
		CreatedByName:  req.OperatorName,
		UpdatedBy:      req.OperatorID,
		UpdatedByName:  req.OperatorName,
		BaseModel: model.BaseModel{
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	if err := s.getRepo().Create(ctx, policy); err != nil {
		return nil, err
	}

	after := string(mustJSON(policy))
	_ = s.getRepo().CreateLog(ctx, &model.DepartmentSettlementPolicyLog{
		PolicyID:     policy.ID,
		DepartmentID: policy.DepartmentID,
		OpType:       logOpTypeCreate,
		AfterJSON:    &after,
		ChangeReason: req.ChangeReason,
		OperatorID:   req.OperatorID,
		OperatorName: req.OperatorName,
		OperatedAt:   time.Now(),
	})

	return toDepartmentSettlementPolicyItem(policy), nil
}

func (s *departmentSettlementPolicyService) GetByID(ctx context.Context, id uint) (*dto.DepartmentSettlementPolicyItem, error) {
	policy, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDepartmentSettlementPolicyItem(policy), nil
}

func (s *departmentSettlementPolicyService) List(ctx context.Context, req dto.DepartmentSettlementPolicyListRequest) (*dto.PageResp[dto.DepartmentSettlementPolicyItem], error) {
	list, total, err := s.getRepo().List(ctx, req.DepartmentID, req.Status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	items := make([]dto.DepartmentSettlementPolicyItem, 0, len(list))
	for i := range list {
		items = append(items, *toDepartmentSettlementPolicyItem(&list[i]))
	}

	page := req.Page
	if page <= 0 {
		page = defaultPage
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}

	return &dto.PageResp[dto.DepartmentSettlementPolicyItem]{
		List:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *departmentSettlementPolicyService) Update(ctx context.Context, id uint, req dto.DepartmentSettlementPolicyUpdateRequest) (*dto.DepartmentSettlementPolicyItem, error) {
	if !json.Valid(req.PolicyJSON) {
		return nil, fmt.Errorf("policy_json必须是有效JSON")
	}

	start, end, err := parseEffectiveDateRange(req.EffectiveStart, req.EffectiveEnd)
	if err != nil {
		return nil, err
	}

	policy, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	before := string(mustJSON(policy))

	status := policy.Status
	if req.Status != nil {
		status = *req.Status
	}

	policy.PolicyName = req.PolicyName
	policy.SettlementMode = req.SettlementMode
	policy.PolicyJSON = string(req.PolicyJSON)
	policy.EffectiveStart = start
	policy.EffectiveEnd = end
	policy.Status = status
	policy.Remark = req.Remark
	policy.UpdatedBy = req.OperatorID
	policy.UpdatedByName = req.OperatorName

	if err := s.getRepo().Update(ctx, policy); err != nil {
		return nil, err
	}

	after := string(mustJSON(policy))
	_ = s.getRepo().CreateLog(ctx, &model.DepartmentSettlementPolicyLog{
		PolicyID:     policy.ID,
		DepartmentID: policy.DepartmentID,
		OpType:       logOpTypeUpdate,
		BeforeJSON:   &before,
		AfterJSON:    &after,
		ChangeReason: req.ChangeReason,
		OperatorID:   req.OperatorID,
		OperatorName: req.OperatorName,
		OperatedAt:   time.Now(),
	})

	return toDepartmentSettlementPolicyItem(policy), nil
}

func (s *departmentSettlementPolicyService) Delete(ctx context.Context, id uint, operatorID uint, operatorName string) error {
	policy, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return err
	}

	before := string(mustJSON(policy))
	if err := s.getRepo().Delete(ctx, id); err != nil {
		return err
	}

	_ = s.getRepo().CreateLog(ctx, &model.DepartmentSettlementPolicyLog{
		PolicyID:     policy.ID,
		DepartmentID: policy.DepartmentID,
		OpType:       logOpTypeDelete,
		BeforeJSON:   &before,
		OperatorID:   operatorID,
		OperatorName: operatorName,
		OperatedAt:   time.Now(),
	})
	return nil
}

func (s *departmentSettlementPolicyService) ListLogsByPolicyID(ctx context.Context, policyID uint, req dto.DepartmentSettlementPolicyLogListRequest) (*dto.PageResp[dto.DepartmentSettlementPolicyLogItem], error) {
	list, total, err := s.getRepo().ListLogsByPolicyID(ctx, policyID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	items := make([]dto.DepartmentSettlementPolicyLogItem, 0, len(list))
	for i := range list {
		items = append(items, *toDepartmentSettlementPolicyLogItem(&list[i]))
	}

	page := req.Page
	if page <= 0 {
		page = defaultPage
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}

	return &dto.PageResp[dto.DepartmentSettlementPolicyLogItem]{
		List:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func parseEffectiveDateRange(startText, endText string) (time.Time, *time.Time, error) {
	start, err := time.ParseInLocation(dateLayout, startText, time.Local)
	if err != nil {
		return time.Time{}, nil, fmt.Errorf("effective_start格式错误，应为yyyy-MM-dd")
	}

	if endText == "" {
		return start, nil, nil
	}
	end, err := time.ParseInLocation(dateLayout, endText, time.Local)
	if err != nil {
		return time.Time{}, nil, fmt.Errorf("effective_end格式错误，应为yyyy-MM-dd")
	}
	if end.Before(start) {
		return time.Time{}, nil, fmt.Errorf("effective_end不能早于effective_start")
	}
	return start, &end, nil
}

func toDepartmentSettlementPolicyItem(policy *model.DepartmentSettlementPolicy) *dto.DepartmentSettlementPolicyItem {
	if policy == nil {
		return nil
	}
	item := &dto.DepartmentSettlementPolicyItem{
		ID:             policy.ID,
		DepartmentID:   policy.DepartmentID,
		PolicyName:     policy.PolicyName,
		SettlementMode: policy.SettlementMode,
		PolicyJSON:     json.RawMessage(policy.PolicyJSON),
		EffectiveStart: policy.EffectiveStart.Format(dateLayout),
		Status:         policy.Status,
		VersionNo:      policy.VersionNo,
		Remark:         policy.Remark,
		CreatedBy:      policy.CreatedBy,
		CreatedByName:  policy.CreatedByName,
		UpdatedBy:      policy.UpdatedBy,
		UpdatedByName:  policy.UpdatedByName,
		CreatedAt:      policy.CreatedAt.Format(dateTimeLayout),
		UpdatedAt:      policy.UpdatedAt.Format(dateTimeLayout),
	}
	if policy.EffectiveEnd != nil {
		item.EffectiveEnd = policy.EffectiveEnd.Format(dateLayout)
	}
	return item
}

func toDepartmentSettlementPolicyLogItem(log *model.DepartmentSettlementPolicyLog) *dto.DepartmentSettlementPolicyLogItem {
	if log == nil {
		return nil
	}
	item := &dto.DepartmentSettlementPolicyLogItem{
		ID:           log.ID,
		PolicyID:     log.PolicyID,
		DepartmentID: log.DepartmentID,
		OpType:       log.OpType,
		ChangeReason: log.ChangeReason,
		OperatorID:   log.OperatorID,
		OperatorName: log.OperatorName,
		TraceID:      log.TraceID,
		OperatedAt:   log.OperatedAt.Format(dateTimeLayout),
	}
	if log.BeforeJSON != nil {
		item.BeforeJSON = json.RawMessage(*log.BeforeJSON)
	}
	if log.AfterJSON != nil {
		item.AfterJSON = json.RawMessage(*log.AfterJSON)
	}
	return item
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
