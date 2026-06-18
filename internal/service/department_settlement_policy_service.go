package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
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
	repo           dao.DepartmentSettlementPolicyRepository
	departmentRepo dao.DepartmentRepository
	once           sync.Once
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
		s.departmentRepo = dao.NewDepartmentRepository(database.GetDB())
	})
	return s.repo
}

func (s *departmentSettlementPolicyService) getDepartmentRepo() dao.DepartmentRepository {
	s.getRepo()
	return s.departmentRepo
}

func (s *departmentSettlementPolicyService) Create(ctx context.Context, req dto.DepartmentSettlementPolicyCreateRequest) (*dto.DepartmentSettlementPolicyItem, error) {
	if len(req.DepartmentIDs) == 0 {
		return nil, fmt.Errorf("department_ids不能为空")
	}
	departmentIDsJSON, err := encodeDepartmentIDs(req.DepartmentIDs)
	if err != nil {
		return nil, err
	}

	start, end, err := parseEffectiveDateRange(req.EffectiveStart, req.EffectiveEnd)
	if err != nil {
		return nil, err
	}

	maxVersion, err := s.getRepo().GetMaxVersion(ctx)
	if err != nil {
		return nil, err
	}

	status := defaultPolicyStatus
	if req.Status != nil {
		status = *req.Status
	}

	now := time.Now()
	policy := &model.DepartmentSettlementPolicy{
		DepartmentIDs:  departmentIDsJSON,
		SupplierName:   req.SupplierName,
		SettlementMode: req.SettlementMode,
		MonthlySalary:  req.MonthlySalary,
		DailySalary:    req.DailySalary,
		HourlySalary:   req.HourlySalary,
		SupplierJSON:   string(req.SupplierJSON),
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
	if err := s.getRepo().CreateLog(ctx, &model.DepartmentSettlementPolicyLog{
		SettlementID:  policy.ID,
		DepartmentIDs: departmentIDsJSON,
		OpType:        logOpTypeCreate,
		AfterJSON:     &after,
		ChangeReason:  req.ChangeReason,
		OperatorID:    req.OperatorID,
		OperatorName:  req.OperatorName,
		OperatedAt:    time.Now(),
	}); err != nil {
		logger.ErrorfCtxf(ctx, "create settlement policy log failed: settlement_id=%d err=%v", policy.ID, err)
		return nil, fmt.Errorf("创建结算策略日志失败: %w", err)
	}

	return toDepartmentSettlementPolicyItem(policy), nil
}

func (s *departmentSettlementPolicyService) GetByID(ctx context.Context, id uint) (*dto.DepartmentSettlementPolicyItem, error) {
	policy, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	item := toDepartmentSettlementPolicyItem(policy)
	if item == nil {
		return nil, fmt.Errorf("结算策略不存在")
	}
	items := []dto.DepartmentSettlementPolicyItem{*item}
	s.fillDepartmentNames(ctx, items)
	return &items[0], nil
}

func (s *departmentSettlementPolicyService) List(ctx context.Context, req dto.DepartmentSettlementPolicyListRequest) (*dto.PageResp[dto.DepartmentSettlementPolicyItem], error) {
	readRepo := dao.NewDepartmentSettlementPolicyRepository(database.GetReadDB())
	list, total, err := readRepo.List(ctx, req.DepartmentIDs, req.Status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	items := make([]dto.DepartmentSettlementPolicyItem, 0, len(list))
	for i := range list {
		items = append(items, *toDepartmentSettlementPolicyItem(&list[i]))
	}

	// List 接口的部门名称补充也走读库，避免把查询压力打到主库。
	if len(items) > 0 {
		ids := make([]uint, 0)
		seen := make(map[uint]struct{})
		for i := range items {
			for _, id := range items[i].DepartmentIDs {
				if id == 0 {
					continue
				}
				if _, ok := seen[id]; ok {
					continue
				}
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
		}

		if len(ids) > 0 {
			readDepartmentRepo := dao.NewDepartmentRepository(database.GetReadDB())
			departments, err := readDepartmentRepo.FindByIDs(ctx, ids)
			if err != nil {
				logger.ErrorfCtxf(ctx, "batch query departments from read db failed: %v", err)
			} else {
				nameByID := make(map[uint]string, len(departments))
				for _, department := range departments {
					nameByID[department.ID] = department.Name
				}

				for i := range items {
					names := make([]string, 0, len(items[i].DepartmentIDs))
					for _, id := range items[i].DepartmentIDs {
						if name, ok := nameByID[id]; ok && name != "" {
							names = append(names, name)
						}
					}
					items[i].DepartmentNames = names
				}
			}
		}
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

func (s *departmentSettlementPolicyService) fillDepartmentNames(ctx context.Context, items []dto.DepartmentSettlementPolicyItem) {
	if len(items) == 0 {
		return
	}

	ids := make([]uint, 0)
	seen := make(map[uint]struct{})
	for i := range items {
		for _, id := range items[i].DepartmentIDs {
			if id == 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}

	departments, err := s.getDepartmentRepo().FindByIDs(ctx, ids)
	if err != nil {
		logger.ErrorfCtxf(ctx, "batch query departments failed: %v", err)
		return
	}

	nameByID := make(map[uint]string, len(departments))
	for _, department := range departments {
		nameByID[department.ID] = department.Name
	}

	for i := range items {
		names := make([]string, 0, len(items[i].DepartmentIDs))
		for _, id := range items[i].DepartmentIDs {
			if name, ok := nameByID[id]; ok && name != "" {
				names = append(names, name)
			}
		}
		items[i].DepartmentNames = names
	}
}

func (s *departmentSettlementPolicyService) Update(ctx context.Context, id uint, req dto.DepartmentSettlementPolicyUpdateRequest) (*dto.DepartmentSettlementPolicyItem, error) {
	if len(req.DepartmentIDs) == 0 {
		return nil, fmt.Errorf("department_ids不能为空")
	}
	departmentIDsJSON, err := encodeDepartmentIDs(req.DepartmentIDs)
	if err != nil {
		return nil, err
	}

	if !json.Valid(req.SupplierJSON) {
		return nil, fmt.Errorf("supplier_json必须是有效JSON")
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

	policy.DepartmentIDs = departmentIDsJSON
	policy.SupplierName = req.SupplierName
	policy.SettlementMode = req.SettlementMode
	policy.MonthlySalary = req.MonthlySalary
	policy.DailySalary = req.DailySalary
	policy.HourlySalary = req.HourlySalary
	policy.SupplierJSON = string(req.SupplierJSON)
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
	if err := s.getRepo().CreateLog(ctx, &model.DepartmentSettlementPolicyLog{
		SettlementID:  policy.ID,
		DepartmentIDs: departmentIDsJSON,
		OpType:        logOpTypeUpdate,
		BeforeJSON:    &before,
		AfterJSON:     &after,
		ChangeReason:  req.ChangeReason,
		OperatorID:    req.OperatorID,
		OperatorName:  req.OperatorName,
		OperatedAt:    time.Now(),
	}); err != nil {
		logger.ErrorfCtxf(ctx, "update settlement policy log failed: settlement_id=%d err=%v", policy.ID, err)
		return nil, fmt.Errorf("更新结算策略日志失败: %w", err)
	}

	return toDepartmentSettlementPolicyItem(policy), nil
}

func (s *departmentSettlementPolicyService) Delete(ctx context.Context, id uint, operatorID uint, operatorName string) error {
	policy, err := s.getRepo().FindByID(ctx, id)
	if err != nil {
		return err
	}

	before := string(mustJSON(policy))
	departmentIDsJSON := policy.DepartmentIDs
	if err := s.getRepo().Delete(ctx, id); err != nil {
		return err
	}

	if err := s.getRepo().CreateLog(ctx, &model.DepartmentSettlementPolicyLog{
		SettlementID:  policy.ID,
		DepartmentIDs: departmentIDsJSON,
		OpType:        logOpTypeDelete,
		BeforeJSON:    &before,
		OperatorID:    operatorID,
		OperatorName:  operatorName,
		OperatedAt:    time.Now(),
	}); err != nil {
		logger.ErrorfCtxf(ctx, "delete settlement policy log failed: settlement_id=%d err=%v", policy.ID, err)
		return fmt.Errorf("删除结算策略日志失败: %w", err)
	}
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
		SupplierName:   policy.SupplierName,
		SettlementMode: policy.SettlementMode,
		MonthlySalary:  policy.MonthlySalary,
		DailySalary:    policy.DailySalary,
		HourlySalary:   policy.HourlySalary,
		SupplierJSON:   json.RawMessage(policy.SupplierJSON),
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
	departmentIDs, err := decodeDepartmentIDs(policy.DepartmentIDs)
	if err != nil {
		departmentIDs = []uint{}
	}
	item.DepartmentIDs = departmentIDs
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
		ID:            log.ID,
		SettlementID:  log.SettlementID,
		DepartmentIDs: []uint{},
		OpType:        log.OpType,
		ChangeReason:  log.ChangeReason,
		OperatorID:    log.OperatorID,
		OperatorName:  log.OperatorName,
		TraceID:       log.TraceID,
		OperatedAt:    log.OperatedAt.Format(dateTimeLayout),
	}
	if log.BeforeJSON != nil {
		item.BeforeJSON = json.RawMessage(*log.BeforeJSON)
	}
	if log.AfterJSON != nil {
		item.AfterJSON = json.RawMessage(*log.AfterJSON)
	}
	departmentIDs, err := decodeDepartmentIDs(log.DepartmentIDs)
	if err == nil {
		item.DepartmentIDs = departmentIDs
	}
	return item
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func encodeDepartmentIDs(ids []uint) (string, error) {
	if len(ids) == 0 {
		return "", fmt.Errorf("department_ids不能为空")
	}
	dedup := make([]uint, 0, len(ids))
	seen := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		dedup = append(dedup, id)
	}
	if len(dedup) == 0 {
		return "", fmt.Errorf("department_ids不能为空")
	}
	b, err := json.Marshal(dedup)
	if err != nil {
		return "", fmt.Errorf("department_ids格式错误")
	}
	return string(b), nil
}

func decodeDepartmentIDs(raw string) ([]uint, error) {
	if raw == "" {
		return []uint{}, nil
	}
	var ids []uint
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil, fmt.Errorf("department_ids数据损坏")
	}
	return ids, nil
}
