package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
)

const (
	ticketDictKeyComplaintSourceStandard = "complaint_source"

	ticketDictEnableDisabled = 0
	ticketDictEnableEnabled  = 1
	ticketDictCategoryLevel1 = 1
	ticketDictCategoryLevel2 = 2

	ticketDictAdminRoleCode = "admin"
)

type TicketDictService interface {
	List(ctx context.Context, req dto.TicketDictListReq) (*dto.TicketDictListResp, error)
	CreateCategory(ctx context.Context, req dto.TicketDictCategoryCreateReq, operatorID uint) error
	UpdateCategory(ctx context.Context, req dto.TicketDictCategoryUpdateReq, operatorID uint) error
	ChangeCategoryStatus(ctx context.Context, req dto.TicketDictStatusReq, operatorID uint) error
	ReorderCategory(ctx context.Context, req dto.TicketDictReorderReq, operatorID uint) error
	CreateComplaintSource(ctx context.Context, req dto.TicketDictComplaintSourceCreateReq, operatorID uint) error
	UpdateComplaintSource(ctx context.Context, req dto.TicketDictComplaintSourceUpdateReq, operatorID uint) error
	ChangeComplaintSourceStatus(ctx context.Context, req dto.TicketDictStatusReq, operatorID uint) error
	ReorderComplaintSource(ctx context.Context, req dto.TicketDictReorderReq, operatorID uint) error
	FormOptions(ctx context.Context, req dto.TicketDictFormOptionsReq, userID uint) (*dto.TicketDictFormOptionsResp, error)
	FilterOptions(ctx context.Context) (*dto.TicketDictFilterOptionsResp, error)
	ValidateManualTicketCreate(ctx context.Context, req dto.CreateTicketReq, userID uint) error
	ValidateManualTicketUpdate(ctx context.Context, req dto.UpdateTicketReq, userID uint) error
}

type ticketDictRoleFinder interface {
	FindByID(ctx context.Context, id uint) (*model.Role, error)
}

type ticketDictTicketFinder interface {
	FindByID(ctx context.Context, id uint64) (*model.Ticket, error)
}

type ticketDictService struct {
	dictRepo            dao.DictRepository
	ticketDictRepo      dao.TicketDictRepository
	operationLogService *OperationLogService
	roleRepo            ticketDictRoleFinder
	ticketRepo          ticketDictTicketFinder
	userRoleService     UserRoleService
	once                sync.Once
}

var _ TicketDictService = (*ticketDictService)(nil)

var (
	ticketDictServiceInstance TicketDictService
	ticketDictServiceOnce     sync.Once
)

func GetTicketDictService() TicketDictService {
	ticketDictServiceOnce.Do(func() {
		ticketDictServiceInstance = &ticketDictService{}
	})
	return ticketDictServiceInstance
}

func (s *ticketDictService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		if db == nil {
			return
		}
		if s.dictRepo == nil {
			s.dictRepo = dao.NewDictRepository(db)
		}
		if s.ticketDictRepo == nil {
			s.ticketDictRepo = dao.NewTicketDictRepository(db)
		}
		if s.operationLogService == nil {
			s.operationLogService = NewOperationLogService(dao.NewOperationLogDAO(db))
		}
		if s.roleRepo == nil {
			s.roleRepo = dao.NewRoleRepository(db)
		}
		if s.ticketRepo == nil {
			s.ticketRepo = dao.NewTicketRepository(db)
		}
		if s.userRoleService == nil {
			s.userRoleService = GetUserRoleService()
		}
	})
}

func (s *ticketDictService) List(ctx context.Context, req dto.TicketDictListReq) (*dto.TicketDictListResp, error) {
	s.initRepos()
	switch req.Type {
	case dto.TicketDictKindCategory:
		categories, err := s.listCategoryItems(ctx, req)
		if err != nil {
			return nil, err
		}
		return &dto.TicketDictListResp{Type: req.Type, Categories: categories}, nil
	case dto.TicketDictKindComplaintSource:
		items, err := s.listComplaintSourceManageItems(ctx, req)
		if err != nil {
			return nil, err
		}
		return &dto.TicketDictListResp{Type: req.Type, ComplaintSources: items}, nil
	default:
		return nil, fmt.Errorf("字典类型不支持")
	}
}

func (s *ticketDictService) CreateCategory(ctx context.Context, req dto.TicketDictCategoryCreateReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	label, err := normalizeTicketDictLabel(req.Label)
	if err != nil {
		return err
	}

	switch req.Level {
	case ticketDictCategoryLevel1:
		if strings.TrimSpace(req.ParentValue) != "" {
			return fmt.Errorf("一级分类不支持父级分类")
		}
		roleIDs, err := s.validateRoleIDs(ctx, req.RoleIDs)
		if err != nil {
			return err
		}
		if err := s.createCategoryItem(ctx, ticketDictKeyCategoryL1, "", label, roleIDs, operatorID); err != nil {
			return err
		}
	case ticketDictCategoryLevel2:
		parentValue := strings.TrimSpace(req.ParentValue)
		if parentValue == "" {
			return fmt.Errorf("一级分类不能为空")
		}
		if len(compactTicketDictRoleIDs(req.RoleIDs)) > 0 {
			return fmt.Errorf("二级分类不支持配置展示角色")
		}
		if _, err := s.ticketDictRepo.FindItemByKeyValue(ctx, ticketDictKeyCategoryL1, parentValue, ""); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("一级分类不存在")
			}
			return err
		}
		if err := s.createCategoryItem(ctx, ticketDictKeyCategoryL2, parentValue, label, nil, operatorID); err != nil {
			return err
		}
	default:
		return fmt.Errorf("分类层级不支持")
	}
	return nil
}

func (s *ticketDictService) UpdateCategory(ctx context.Context, req dto.TicketDictCategoryUpdateReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	label, err := normalizeTicketDictLabel(req.Label)
	if err != nil {
		return err
	}
	item, err := s.ticketDictRepo.FindItemByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if item.DictKey != ticketDictKeyCategoryL1 && item.DictKey != ticketDictKeyCategoryL2 {
		return fmt.Errorf("字典项不是工单分类")
	}
	if item.DictKey == ticketDictKeyCategoryL2 && req.RoleIDs != nil {
		return fmt.Errorf("二级分类不支持配置展示角色")
	}
	var beforeRoleIDs []uint
	var roleIDsForUpdate []uint
	if item.DictKey == ticketDictKeyCategoryL1 && req.RoleIDs != nil {
		roleIDsForUpdate, err = s.validateRoleIDs(ctx, *req.RoleIDs)
		if err != nil {
			return err
		}
		beforeRoleIDs, err = s.ticketDictRepo.ListRoleIDsByDictValue(ctx, item.DictKey, item.Value)
		if err != nil {
			return err
		}
	}
	exists, err := s.ticketDictRepo.ExistsLabel(ctx, item.DictKey, item.Group, label, item.ID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("分类名称已存在")
	}
	updates := map[string]any{
		"label":    label,
		"operator": int(operatorID),
	}
	if item.DictKey == ticketDictKeyCategoryL1 && req.RoleIDs != nil {
		err = s.ticketDictRepo.UpdateItemWithRoleBindings(
			ctx,
			item.ID,
			updates,
			item.DictKey,
			item.Value,
			roleIDsForUpdate,
		)
	} else {
		err = s.ticketDictRepo.UpdateItem(ctx, item.ID, updates)
	}
	if err != nil {
		return err
	}
	afterItem := *item
	afterItem.Label = label
	afterItem.Operator = int(operatorID)
	s.writeTicketDictOperationLog(
		ctx,
		model.LogActionUpdate,
		ticketDictItemLogBizID(item),
		ticketDictItemLogPayload(item, beforeRoleIDs),
		ticketDictItemLogPayload(&afterItem, beforeRoleIDs),
	)
	if item.DictKey == ticketDictKeyCategoryL1 && req.RoleIDs != nil {
		s.writeTicketDictOperationLog(
			ctx,
			model.LogActionUpdate,
			ticketDictScopeLogBizID(item.DictKey, item.Value)+":roles",
			ticketDictRoleBindingLogPayload(item.DictKey, item.Value, beforeRoleIDs),
			ticketDictRoleBindingLogPayload(item.DictKey, item.Value, roleIDsForUpdate),
		)
		return nil
	}
	if item.DictKey == ticketDictKeyCategoryL2 && req.RoleIDs != nil {
		return fmt.Errorf("二级分类不支持配置展示角色")
	}
	return nil
}

func (s *ticketDictService) ChangeCategoryStatus(ctx context.Context, req dto.TicketDictStatusReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	if req.Enable == nil {
		return fmt.Errorf("状态不能为空")
	}
	if *req.Enable != ticketDictEnableDisabled && *req.Enable != ticketDictEnableEnabled {
		return fmt.Errorf("状态值不支持")
	}
	item, err := s.ticketDictRepo.FindItemByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if item.DictKey != ticketDictKeyCategoryL1 && item.DictKey != ticketDictKeyCategoryL2 {
		return fmt.Errorf("字典项不是工单分类")
	}
	if item.DictKey == ticketDictKeyCategoryL1 && *req.Enable == ticketDictEnableDisabled {
		err = s.ticketDictRepo.SetItemEnableWithChildren(ctx, item.ID, *req.Enable, ticketDictKeyCategoryL2, item.Value, operatorID)
	} else {
		err = s.ticketDictRepo.SetItemEnable(ctx, item.ID, *req.Enable, operatorID)
	}
	if err != nil {
		return err
	}
	afterItem := *item
	afterItem.Enable = *req.Enable
	afterItem.Operator = int(operatorID)
	s.writeTicketDictOperationLog(ctx, model.LogActionUpdate, ticketDictItemLogBizID(item), ticketDictItemLogPayload(item, nil), ticketDictItemLogPayload(&afterItem, nil))
	return nil
}

func (s *ticketDictService) ReorderCategory(ctx context.Context, req dto.TicketDictReorderReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	parentValue := strings.TrimSpace(req.ParentValue)
	if parentValue == "" {
		if err := s.ticketDictRepo.ReorderItems(ctx, ticketDictKeyCategoryL1, "", req.IDs, operatorID); err != nil {
			return err
		}
		s.writeTicketDictOperationLog(ctx, model.LogActionUpdate, ticketDictScopeLogBizID(ticketDictKeyCategoryL1, "reorder"), nil, ticketDictReorderLogPayload(ticketDictKeyCategoryL1, "", req.IDs))
		return nil
	}
	if _, err := s.ticketDictRepo.FindItemByKeyValue(ctx, ticketDictKeyCategoryL1, parentValue, ""); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("一级分类不存在")
		}
		return err
	}
	if err := s.ticketDictRepo.ReorderItems(ctx, ticketDictKeyCategoryL2, parentValue, req.IDs, operatorID); err != nil {
		return err
	}
	s.writeTicketDictOperationLog(ctx, model.LogActionUpdate, ticketDictScopeLogBizID(ticketDictKeyCategoryL2, parentValue+":reorder"), nil, ticketDictReorderLogPayload(ticketDictKeyCategoryL2, parentValue, req.IDs))
	return nil
}

func (s *ticketDictService) CreateComplaintSource(ctx context.Context, req dto.TicketDictComplaintSourceCreateReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	label, err := normalizeTicketDictLabel(req.Label)
	if err != nil {
		return err
	}
	exists, err := s.complaintSourceLabelExists(ctx, label, 0)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("投诉来源名称已存在")
	}
	category1, err := s.normalizeComplaintSourceCategoryGroup(ctx, req.Category1)
	if err != nil {
		return err
	}
	value := generateTicketDictValue(label, func(candidate string) bool {
		return s.complaintSourceValueExists(ctx, candidate)
	})
	maxSort, err := s.ticketDictRepo.GetMaxSortByDictKey(ctx, ticketDictKeyComplaintSourceStandard)
	if err != nil {
		return err
	}
	item := &dao.SysDictItem{
		DictKey:  ticketDictKeyComplaintSourceStandard,
		Label:    label,
		Value:    value,
		Group:    category1,
		Sort:     maxSort + 1,
		Operator: int(operatorID),
		Enable:   ticketDictEnableEnabled,
	}
	if err := s.ticketDictRepo.CreateItem(ctx, item); err != nil {
		return err
	}
	s.writeTicketDictOperationLog(ctx, model.LogActionCreate, ticketDictItemLogBizID(item), nil, ticketDictItemLogPayload(item, nil))
	return nil
}

func (s *ticketDictService) UpdateComplaintSource(ctx context.Context, req dto.TicketDictComplaintSourceUpdateReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	label, err := normalizeTicketDictLabel(req.Label)
	if err != nil {
		return err
	}
	item, err := s.ticketDictRepo.FindItemByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if item.DictKey != ticketDictKeyComplaintSourceStandard {
		return fmt.Errorf("字典项不是投诉来源")
	}
	exists, err := s.complaintSourceLabelExists(ctx, label, item.ID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("投诉来源名称已存在")
	}
	updates := map[string]any{
		"label":    label,
		"operator": int(operatorID),
	}
	if req.Category1 != nil {
		category1, err := s.normalizeComplaintSourceCategoryGroup(ctx, *req.Category1)
		if err != nil {
			return err
		}
		updates["group"] = category1
	}
	if err := s.ticketDictRepo.UpdateItem(ctx, item.ID, updates); err != nil {
		return err
	}
	afterItem := *item
	afterItem.Label = label
	if group, ok := updates["group"].(string); ok {
		afterItem.Group = group
	}
	afterItem.Operator = int(operatorID)
	s.writeTicketDictOperationLog(ctx, model.LogActionUpdate, ticketDictItemLogBizID(item), ticketDictItemLogPayload(item, nil), ticketDictItemLogPayload(&afterItem, nil))
	return nil
}

func (s *ticketDictService) ChangeComplaintSourceStatus(ctx context.Context, req dto.TicketDictStatusReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	if req.Enable == nil {
		return fmt.Errorf("状态不能为空")
	}
	if *req.Enable != ticketDictEnableDisabled && *req.Enable != ticketDictEnableEnabled {
		return fmt.Errorf("状态值不支持")
	}
	item, err := s.ticketDictRepo.FindItemByID(ctx, req.ID)
	if err != nil {
		return err
	}
	if item.DictKey != ticketDictKeyComplaintSourceStandard {
		return fmt.Errorf("字典项不是投诉来源")
	}
	if err := s.ticketDictRepo.SetItemEnable(ctx, item.ID, *req.Enable, operatorID); err != nil {
		return err
	}
	afterItem := *item
	afterItem.Enable = *req.Enable
	afterItem.Operator = int(operatorID)
	s.writeTicketDictOperationLog(ctx, model.LogActionUpdate, ticketDictItemLogBizID(item), ticketDictItemLogPayload(item, nil), ticketDictItemLogPayload(&afterItem, nil))
	return nil
}

func (s *ticketDictService) ReorderComplaintSource(ctx context.Context, req dto.TicketDictReorderReq, operatorID uint) error {
	s.initRepos()
	if s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	if strings.TrimSpace(req.ParentValue) != "" {
		return fmt.Errorf("投诉来源不支持父级分类")
	}
	if err := s.ticketDictRepo.ReorderItemsAcrossGroups(ctx, ticketDictKeyComplaintSourceStandard, req.IDs, operatorID); err != nil {
		return err
	}
	s.writeTicketDictOperationLog(ctx, model.LogActionUpdate, ticketDictScopeLogBizID(ticketDictKeyComplaintSourceStandard, "reorder"), nil, ticketDictReorderLogPayload(ticketDictKeyComplaintSourceStandard, "", req.IDs))
	return nil
}

func (s *ticketDictService) FormOptions(ctx context.Context, req dto.TicketDictFormOptionsReq, userID uint) (*dto.TicketDictFormOptionsResp, error) {
	s.initRepos()
	if s.dictRepo == nil || s.ticketDictRepo == nil || s.userRoleService == nil {
		return nil, fmt.Errorf("工单字典服务未初始化")
	}
	categories, err := s.formCategoryOptions(ctx, userID)
	if err != nil {
		return nil, err
	}
	complaintSources, err := s.formComplaintSourceOptions(ctx, req.Category1)
	if err != nil {
		return nil, err
	}
	currentLabels, err := s.currentLabels(ctx, req)
	if err != nil {
		return nil, err
	}
	return &dto.TicketDictFormOptionsResp{
		Categories:       categories,
		ComplaintSources: complaintSources,
		CurrentLabels:    currentLabels,
	}, nil
}

func (s *ticketDictService) FilterOptions(ctx context.Context) (*dto.TicketDictFilterOptionsResp, error) {
	s.initRepos()
	if s.dictRepo == nil {
		return nil, fmt.Errorf("工单字典服务未初始化")
	}
	categories, err := s.filterCategoryOptions(ctx)
	if err != nil {
		return nil, err
	}
	complaintSources, err := s.filterComplaintSourceOptions(ctx)
	if err != nil {
		return nil, err
	}
	return &dto.TicketDictFilterOptionsResp{
		Categories:       categories,
		ComplaintSources: complaintSources,
	}, nil
}

func (s *ticketDictService) ValidateManualTicketCreate(ctx context.Context, req dto.CreateTicketReq, userID uint) error {
	s.initRepos()
	if req.CreateType != int(model.TicketCreateTypeManual) {
		return nil
	}
	return s.validateManualTicketSelection(ctx, strings.TrimSpace(req.Category1), strings.TrimSpace(req.Category2), strings.TrimSpace(req.ComplaintSource), userID)
}

func (s *ticketDictService) ValidateManualTicketUpdate(ctx context.Context, req dto.UpdateTicketReq, userID uint) error {
	s.initRepos()
	category1Touched := updateFieldChanged(req, "category1")
	category2Touched := updateFieldChanged(req, "category2")
	complaintSourceTouched := updateFieldChanged(req, "complaintSource")
	if !category1Touched && !category2Touched && !complaintSourceTouched {
		return nil
	}
	if s.ticketRepo == nil {
		return fmt.Errorf("工单服务未初始化")
	}
	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}
	if ticket.CreateType != model.TicketCreateTypeManual {
		return nil
	}

	if category1Touched {
		if !req.HasChangedFields && req.SubmittedFields != nil &&
			req.SubmittedFields["category1"] && !req.SubmittedFields["category2"] {
			return fmt.Errorf("修改一级分类时必须同时提交二级分类的最终值")
		}
		category1 := strings.TrimSpace(req.Category1)
		category2 := strings.TrimSpace(req.Category2)
		if category1 == "" {
			return fmt.Errorf("一级分类不能为空")
		}
		if category1 != strings.TrimSpace(ticket.Category1) || category2 != strings.TrimSpace(ticket.Category2) {
			if err := s.validateManualTicketSelection(ctx, category1, category2, "", userID); err != nil {
				return err
			}
		}
	} else if category2Touched {
		category1 := strings.TrimSpace(ticket.Category1)
		category2 := strings.TrimSpace(req.Category2)
		if category2 != "" && category2 != strings.TrimSpace(ticket.Category2) {
			if err := s.validateManualTicketSelection(ctx, category1, category2, "", userID); err != nil {
				return err
			}
		}
	}

	if complaintSourceTouched {
		complaintSource := strings.TrimSpace(req.ComplaintSource)
		if complaintSource != "" && complaintSource != strings.TrimSpace(ticket.ComplaintSource) {
			item, err := s.findComplaintSourceItem(ctx, complaintSource, true)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("投诉来源不存在")
				}
				return err
			}
			if item.Enable != ticketDictEnableEnabled {
				return fmt.Errorf("投诉来源已禁用")
			}
		}
	}
	if err := s.validateManualTicketComplaintSourceFinalSelection(ctx, req, ticket); err != nil {
		return err
	}
	return nil
}

func (s *ticketDictService) validateManualTicketComplaintSourceFinalSelection(ctx context.Context, req dto.UpdateTicketReq, ticket *model.Ticket) error {
	category1Touched := updateFieldChanged(req, "category1")
	complaintSourceTouched := updateFieldChanged(req, "complaintSource")
	categoryChanged := category1Touched && strings.TrimSpace(req.Category1) != strings.TrimSpace(ticket.Category1)
	sourceChanged := complaintSourceTouched && strings.TrimSpace(req.ComplaintSource) != strings.TrimSpace(ticket.ComplaintSource)
	if !categoryChanged && !sourceChanged {
		return nil
	}

	category1 := strings.TrimSpace(ticket.Category1)
	if category1Touched {
		category1 = strings.TrimSpace(req.Category1)
	}
	complaintSource := strings.TrimSpace(ticket.ComplaintSource)
	if complaintSourceTouched {
		complaintSource = strings.TrimSpace(req.ComplaintSource)
	}
	if complaintSource == "" {
		return nil
	}

	item, err := s.findComplaintSourceItem(ctx, complaintSource, true)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("投诉来源不存在")
		}
		return err
	}
	if item.Enable != ticketDictEnableEnabled {
		return fmt.Errorf("投诉来源已禁用")
	}
	return s.validateComplaintSourceItemForCategory(ctx, category1, item)
}

func (s *ticketDictService) listCategoryItems(ctx context.Context, req dto.TicketDictListReq) ([]dto.TicketDictCategoryItem, error) {
	if s.ticketDictRepo == nil || s.dictRepo == nil {
		return nil, fmt.Errorf("工单字典服务未初始化")
	}
	parents, err := s.ticketDictRepo.ListItems(ctx, dao.TicketDictListQuery{DictKey: ticketDictKeyCategoryL1, Group: ""})
	if err != nil {
		return nil, err
	}
	children, err := s.dictRepo.ListAllByDictKey(ctx, ticketDictKeyCategoryL2)
	if err != nil {
		return nil, err
	}

	parentByValue := make(map[string]dao.SysDictItem, len(parents))
	childrenByParent := make(map[string][]dao.SysDictItem)
	for _, parent := range parents {
		parentByValue[parent.Value] = parent
	}
	for _, child := range children {
		if _, ok := parentByValue[child.Group]; !ok {
			continue
		}
		childrenByParent[child.Group] = append(childrenByParent[child.Group], *child)
	}
	for parentValue := range childrenByParent {
		sort.SliceStable(childrenByParent[parentValue], func(i, j int) bool {
			if childrenByParent[parentValue][i].Sort == childrenByParent[parentValue][j].Sort {
				return childrenByParent[parentValue][i].ID < childrenByParent[parentValue][j].ID
			}
			return childrenByParent[parentValue][i].Sort < childrenByParent[parentValue][j].Sort
		})
	}

	list := make([]dto.TicketDictCategoryItem, 0, len(parents)+len(children))
	for _, parent := range parents {
		if ticketDictItemMatches(parent, req.Keyword, req.Status) {
			roleIDs, err := s.ticketDictRepo.ListRoleIDsByDictValue(ctx, ticketDictKeyCategoryL1, parent.Value)
			if err != nil {
				return nil, err
			}
			roleNames, err := s.roleNamesByIDs(ctx, roleIDs)
			if err != nil {
				return nil, err
			}
			list = append(list, dto.TicketDictCategoryItem{
				ID:        parent.ID,
				Level:     ticketDictCategoryLevel1,
				Value:     parent.Value,
				Label:     parent.Label,
				Sort:      parent.Sort,
				Enable:    parent.Enable,
				RoleIDs:   roleIDs,
				RoleNames: roleNames,
			})
		}
		for _, child := range childrenByParent[parent.Value] {
			if !ticketDictItemMatches(child, req.Keyword, req.Status) {
				continue
			}
			list = append(list, dto.TicketDictCategoryItem{
				ID:          child.ID,
				Level:       ticketDictCategoryLevel2,
				ParentValue: parent.Value,
				ParentLabel: parent.Label,
				Value:       child.Value,
				Label:       child.Label,
				Sort:        child.Sort,
				Enable:      child.Enable,
			})
		}
	}
	return list, nil
}

func (s *ticketDictService) listComplaintSourceManageItems(ctx context.Context, req dto.TicketDictListReq) ([]dto.TicketDictComplaintSourceItem, error) {
	if s.dictRepo == nil {
		return nil, fmt.Errorf("工单字典服务未初始化")
	}
	items, err := s.dictRepo.ListAllByDictKey(ctx, ticketDictKeyComplaintSourceStandard)
	if err != nil {
		return nil, err
	}
	categoryLabels, err := s.categoryL1LabelMap(ctx)
	if err != nil {
		return nil, err
	}
	resp := make([]dto.TicketDictComplaintSourceItem, 0, len(items))
	for _, item := range items {
		if item == nil || !ticketDictItemMatches(*item, req.Keyword, req.Status) {
			continue
		}
		resp = append(resp, dto.TicketDictComplaintSourceItem{
			ID:         item.ID,
			Value:      item.Value,
			Label:      item.Label,
			Group:      item.Group,
			GroupLabel: categoryLabels[item.Group],
			Sort:       item.Sort,
			Enable:     item.Enable,
		})
	}
	return resp, nil
}

func (s *ticketDictService) createCategoryItem(ctx context.Context, dictKey, group, label string, roleIDs []uint, operatorID uint) error {
	exists, err := s.ticketDictRepo.ExistsLabel(ctx, dictKey, group, label, 0)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("分类名称已存在")
	}
	value := generateTicketDictValue(label, func(candidate string) bool {
		return s.categoryValueExists(ctx, dictKey, group, candidate)
	})
	maxSort, err := s.ticketDictRepo.GetMaxSort(ctx, dictKey, group)
	if err != nil {
		return err
	}
	item := &dao.SysDictItem{
		DictKey:  dictKey,
		Label:    label,
		Value:    value,
		Group:    group,
		Sort:     maxSort + 1,
		Operator: int(operatorID),
		Enable:   ticketDictEnableEnabled,
	}
	if dictKey == ticketDictKeyCategoryL1 {
		err = s.ticketDictRepo.CreateItemWithRoleBindings(ctx, item, roleIDs)
	} else {
		err = s.ticketDictRepo.CreateItem(ctx, item)
	}
	if err != nil {
		return err
	}
	if dictKey == ticketDictKeyCategoryL1 {
		roleIDs = compactTicketDictRoleIDs(roleIDs)
	}
	s.writeTicketDictOperationLog(ctx, model.LogActionCreate, ticketDictItemLogBizID(item), nil, ticketDictItemLogPayload(item, roleIDs))
	return nil
}

func (s *ticketDictService) validateManualTicketSelection(ctx context.Context, category1, category2, complaintSource string, userID uint) error {
	if s.dictRepo == nil || s.ticketDictRepo == nil {
		return fmt.Errorf("工单字典服务未初始化")
	}
	if category2 != "" && category1 == "" {
		return fmt.Errorf("请选择一级分类")
	}
	if category1 != "" {
		parent, err := s.findCategoryItem(ctx, ticketDictKeyCategoryL1, category1, "")
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("工单分类不存在")
			}
			return err
		}
		if parent.Enable != ticketDictEnableEnabled {
			return fmt.Errorf("工单分类已禁用")
		}
		visible, err := s.isCategoryVisible(ctx, category1, userID)
		if err != nil {
			return err
		}
		if !visible {
			return fmt.Errorf("当前角色不可选择该工单分类")
		}
	}
	if category2 != "" {
		child, err := s.findCategoryItem(ctx, ticketDictKeyCategoryL2, category2, category1)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if s.categoryValueExistsInAnyGroup(ctx, ticketDictKeyCategoryL2, category2) {
					return fmt.Errorf("二级分类不属于所选一级分类")
				}
				return fmt.Errorf("二级分类不存在")
			}
			return err
		}
		if child.Enable != ticketDictEnableEnabled {
			return fmt.Errorf("二级分类已禁用")
		}
	}
	if complaintSource != "" {
		item, err := s.findComplaintSourceItem(ctx, complaintSource, true)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("投诉来源不存在")
			}
			return err
		}
		if item.Enable != ticketDictEnableEnabled {
			return fmt.Errorf("投诉来源已禁用")
		}
		if err := s.validateComplaintSourceItemForCategory(ctx, category1, item); err != nil {
			return err
		}
	}
	return nil
}

func (s *ticketDictService) findCategoryItem(ctx context.Context, dictKey, value, group string) (*dao.SysDictItem, error) {
	items, err := s.dictRepo.ListAllByDictKey(ctx, dictKey)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.Value == value && item.Group == group {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *ticketDictService) findComplaintSourceItem(ctx context.Context, value string, includeDisabled bool) (*dao.SysDictItem, error) {
	items, err := s.listComplaintSourceItems(ctx, includeDisabled)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.Value == value {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *ticketDictService) categoryValueExists(ctx context.Context, dictKey, group, value string) bool {
	if dictKey == ticketDictKeyCategoryL2 && s.dictRepo != nil {
		if s.categoryValueExistsInAnyGroup(ctx, dictKey, value) {
			return true
		}
	}
	exists, err := s.ticketDictRepo.ExistsValue(ctx, dictKey, group, value, 0)
	return err == nil && exists
}

func (s *ticketDictService) categoryValueExistsInAnyGroup(ctx context.Context, dictKey, value string) bool {
	if s.dictRepo == nil {
		return false
	}
	items, err := s.dictRepo.ListAllByDictKey(ctx, dictKey)
	if err != nil {
		return false
	}
	for _, item := range items {
		if item.Value == value {
			return true
		}
	}
	return false
}

func (s *ticketDictService) complaintSourceValueExists(ctx context.Context, value string) bool {
	if s.dictRepo != nil {
		items, err := s.listComplaintSourceItems(ctx, true)
		if err == nil {
			for _, item := range items {
				if item.Value == value {
					return true
				}
			}
		}
	}
	exists, err := s.ticketDictRepo.ExistsValue(ctx, ticketDictKeyComplaintSourceStandard, "", value, 0)
	return err == nil && exists
}

func (s *ticketDictService) complaintSourceLabelExists(ctx context.Context, label string, excludeID int) (bool, error) {
	label = strings.TrimSpace(label)
	if s.dictRepo != nil {
		items, err := s.listComplaintSourceItems(ctx, true)
		if err != nil {
			return false, err
		}
		for _, item := range items {
			if item == nil || item.ID == excludeID {
				continue
			}
			if strings.TrimSpace(item.Label) == label {
				return true, nil
			}
		}
		return false, nil
	}
	return s.ticketDictRepo.ExistsLabel(ctx, ticketDictKeyComplaintSourceStandard, "", label, excludeID)
}

func (s *ticketDictService) formCategoryOptions(ctx context.Context, userID uint) ([]dto.TicketDictOption, error) {
	parents, err := s.listCategoryL1Items(ctx, false)
	if err != nil {
		return nil, err
	}
	children, err := s.dictRepo.ListByDictKey(ctx, ticketDictKeyCategoryL2)
	if err != nil {
		return nil, err
	}
	childrenByParent := make(map[string][]*dao.SysDictItem)
	for _, child := range children {
		childrenByParent[child.Group] = append(childrenByParent[child.Group], child)
	}
	options := make([]dto.TicketDictOption, 0, len(parents))
	for _, parent := range parents {
		visible, err := s.isCategoryVisible(ctx, parent.Value, userID)
		if err != nil {
			return nil, err
		}
		if !visible {
			continue
		}
		option := dto.TicketDictOption{Value: parent.Value, Label: parent.Label}
		for _, child := range childrenByParent[parent.Value] {
			option.Children = append(option.Children, dto.TicketDictOption{
				Value: child.Value,
				Label: child.Label,
			})
		}
		options = append(options, option)
	}
	return options, nil
}

func (s *ticketDictService) formComplaintSourceOptions(ctx context.Context, category1 string) ([]dto.TicketDictOption, error) {
	items, err := s.listComplaintSourceItems(ctx, false)
	if err != nil {
		return nil, err
	}
	items = complaintSourceItemsForCategory(items, category1)
	options := make([]dto.TicketDictOption, 0, len(items))
	for _, item := range items {
		options = append(options, dto.TicketDictOption{Value: item.Value, Label: item.Label})
	}
	return options, nil
}

func (s *ticketDictService) filterCategoryOptions(ctx context.Context) ([]dto.TicketDictFilterOption, error) {
	parents, err := s.listCategoryL1Items(ctx, true)
	if err != nil {
		return nil, err
	}
	children, err := s.dictRepo.ListAllByDictKey(ctx, ticketDictKeyCategoryL2)
	if err != nil {
		return nil, err
	}
	childrenByParent := make(map[string][]*dao.SysDictItem)
	for _, parent := range parents {
		childrenByParent[parent.Value] = nil
	}
	for _, child := range children {
		if _, ok := childrenByParent[child.Group]; !ok {
			continue
		}
		childrenByParent[child.Group] = append(childrenByParent[child.Group], child)
	}
	options := make([]dto.TicketDictFilterOption, 0, len(parents))
	for _, parent := range parents {
		option := dto.TicketDictFilterOption{
			Value:  parent.Value,
			Label:  parent.Label,
			Enable: parent.Enable,
		}
		for _, child := range childrenByParent[parent.Value] {
			option.Children = append(option.Children, dto.TicketDictFilterOption{
				Value:  child.Value,
				Label:  child.Label,
				Enable: child.Enable,
			})
		}
		options = append(options, option)
	}
	return options, nil
}

func (s *ticketDictService) filterComplaintSourceOptions(ctx context.Context) ([]dto.TicketDictFilterOption, error) {
	items, err := s.listComplaintSourceItems(ctx, true)
	if err != nil {
		return nil, err
	}
	options := make([]dto.TicketDictFilterOption, 0, len(items))
	for _, item := range items {
		options = append(options, dto.TicketDictFilterOption{
			Value:  item.Value,
			Label:  item.Label,
			Enable: item.Enable,
		})
	}
	return options, nil
}

func (s *ticketDictService) currentLabels(ctx context.Context, req dto.TicketDictFormOptionsReq) (dto.TicketDictCurrentLabels, error) {
	var labels dto.TicketDictCurrentLabels
	if value := strings.TrimSpace(req.Category1); value != "" {
		item, err := s.findCategoryItem(ctx, ticketDictKeyCategoryL1, value, "")
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return labels, err
		}
		labels.Category1 = currentOptionFromItem(value, item)
	}
	if value := strings.TrimSpace(req.Category2); value != "" {
		item, err := s.findCategoryItem(ctx, ticketDictKeyCategoryL2, value, strings.TrimSpace(req.Category1))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			item = s.findCategoryItemInAnyGroup(ctx, ticketDictKeyCategoryL2, value)
		} else if err != nil {
			return labels, err
		}
		labels.Category2 = currentOptionFromItem(value, item)
	}
	if value := strings.TrimSpace(req.ComplaintSource); value != "" {
		item, err := s.findComplaintSourceItem(ctx, value, true)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return labels, err
		}
		labels.ComplaintSource = currentOptionFromItem(value, item)
	}
	return labels, nil
}

func (s *ticketDictService) findCategoryItemInAnyGroup(ctx context.Context, dictKey, value string) *dao.SysDictItem {
	items, err := s.dictRepo.ListAllByDictKey(ctx, dictKey)
	if err != nil {
		return nil
	}
	for _, item := range items {
		if item.Value == value {
			return item
		}
	}
	return nil
}

func (s *ticketDictService) listCategoryL1Items(ctx context.Context, includeDisabled bool) ([]*dao.SysDictItem, error) {
	items, err := s.listDictItemsByScope(ctx, ticketDictKeyCategoryL1, includeDisabled)
	if err != nil {
		return nil, err
	}
	result := make([]*dao.SysDictItem, 0, len(items))
	for _, item := range items {
		if item.Group == "" {
			result = append(result, item)
		}
	}
	return result, nil
}

func (s *ticketDictService) listComplaintSourceItems(ctx context.Context, includeDisabled bool) ([]*dao.SysDictItem, error) {
	return listComplaintSourceItems(ctx, s.dictRepo, includeDisabled)
}

func (s *ticketDictService) categoryL1LabelMap(ctx context.Context) (map[string]string, error) {
	items, err := s.dictRepo.ListAllByDictKey(ctx, ticketDictKeyCategoryL1)
	if err != nil {
		return nil, err
	}
	labels := make(map[string]string, len(items))
	for _, item := range items {
		if item == nil || item.Group != "" {
			continue
		}
		labels[item.Value] = item.Label
	}
	return labels, nil
}

func (s *ticketDictService) normalizeComplaintSourceCategoryGroup(ctx context.Context, category1 string) (string, error) {
	category1 = strings.TrimSpace(category1)
	if category1 == "" {
		return "", nil
	}
	if _, err := s.ticketDictRepo.FindItemByKeyValue(ctx, ticketDictKeyCategoryL1, category1, ""); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", fmt.Errorf("一级分类不存在")
		}
		return "", err
	}
	return category1, nil
}

func complaintSourceItemsForCategory(items []*dao.SysDictItem, category1 string) []*dao.SysDictItem {
	category1 = strings.TrimSpace(category1)
	if category1 == "" {
		return items
	}
	filtered := make([]*dao.SysDictItem, 0, len(items))
	for _, item := range items {
		if item != nil && item.Group == category1 {
			filtered = append(filtered, item)
		}
	}
	if len(filtered) == 0 {
		return items
	}
	return filtered
}

func (s *ticketDictService) validateComplaintSourceItemForCategory(ctx context.Context, category1 string, source *dao.SysDictItem) error {
	category1 = strings.TrimSpace(category1)
	if category1 == "" || source == nil {
		return nil
	}
	items, err := s.listComplaintSourceItems(ctx, false)
	if err != nil {
		return err
	}
	allowed := complaintSourceItemsForCategory(items, category1)
	for _, item := range allowed {
		if item != nil && item.Value == source.Value {
			return nil
		}
	}
	return fmt.Errorf("投诉来源不属于所选工单分类")
}

func (s *ticketDictService) listDictItemsByScope(ctx context.Context, dictKey string, includeDisabled bool) ([]*dao.SysDictItem, error) {
	if includeDisabled {
		return s.dictRepo.ListAllByDictKey(ctx, dictKey)
	}
	return s.dictRepo.ListByDictKey(ctx, dictKey)
}

func (s *ticketDictService) isCategoryVisible(ctx context.Context, categoryValue string, userID uint) (bool, error) {
	if s.ticketDictRepo == nil {
		return false, fmt.Errorf("工单字典服务未初始化")
	}
	roleIDs, err := s.ticketDictRepo.ListRoleIDsByDictValue(ctx, ticketDictKeyCategoryL1, categoryValue)
	if err != nil {
		return false, err
	}
	if len(roleIDs) == 0 {
		return true, nil
	}
	if s.userRoleService == nil {
		return false, fmt.Errorf("用户角色服务未初始化")
	}
	roles, err := s.userRoleService.GetUserRoles(ctx, userID)
	if err != nil {
		return false, err
	}
	if hasTicketDictAdminRole(roles) {
		return true, nil
	}
	allowed := make(map[uint]struct{}, len(roleIDs))
	for _, roleID := range roleIDs {
		allowed[roleID] = struct{}{}
	}
	for _, role := range roles {
		if _, ok := allowed[role.ID]; ok {
			return true, nil
		}
	}
	return false, nil
}

func (s *ticketDictService) validateRoleIDs(ctx context.Context, roleIDs []uint) ([]uint, error) {
	roleIDs = compactTicketDictRoleIDs(roleIDs)
	if len(roleIDs) == 0 {
		return roleIDs, nil
	}
	if s.roleRepo == nil {
		return nil, fmt.Errorf("角色服务未初始化")
	}
	for _, roleID := range roleIDs {
		if _, err := s.roleRepo.FindByID(ctx, roleID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("角色不存在")
			}
			return nil, err
		}
	}
	return roleIDs, nil
}

func (s *ticketDictService) roleNamesByIDs(ctx context.Context, roleIDs []uint) ([]string, error) {
	roleIDs = compactTicketDictRoleIDs(roleIDs)
	if len(roleIDs) == 0 {
		return nil, nil
	}
	if s.roleRepo == nil {
		return nil, fmt.Errorf("角色服务未初始化")
	}
	names := make([]string, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		role, err := s.roleRepo.FindByID(ctx, roleID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return nil, err
		}
		names = append(names, role.Name)
	}
	return names, nil
}

func convertTicketDictOperationLogContext(logCtx *gormplugin.LogContext) *LogContext {
	if logCtx == nil {
		return nil
	}
	return &LogContext{
		OperatorID:    logCtx.OperatorID,
		OperatorName:  logCtx.OperatorName,
		IPAddress:     logCtx.IPAddress,
		UserAgent:     logCtx.UserAgent,
		RequestURL:    logCtx.RequestURL,
		RequestMethod: logCtx.RequestMethod,
	}
}

func (s *ticketDictService) writeTicketDictOperationLog(ctx context.Context, action model.LogAction, bizID string, before any, after any) {
	if s.operationLogService == nil {
		return
	}
	logCtx := convertTicketDictOperationLogContext(gormplugin.GetLogContext(ctx))
	if logCtx == nil {
		return
	}

	var err error
	switch action {
	case model.LogActionCreate:
		err = s.operationLogService.CreateLog(ctx, model.LogModuleDict, action, bizID, bizID, after, logCtx)
	case model.LogActionUpdate:
		err = s.operationLogService.UpdateLog(ctx, model.LogModuleDict, bizID, bizID, before, after, logCtx)
	case model.LogActionDelete:
		return
	default:
		return
	}
	if err != nil {
		logger.Errorf(nil, "写入工单字典操作日志失败: biz_id=%s action=%d err=%v", bizID, action, err)
	}
}

func ticketDictItemLogBizID(item *dao.SysDictItem) string {
	if item == nil {
		return ""
	}
	return ticketDictScopeLogBizID(item.DictKey, item.Value)
}

func ticketDictScopeLogBizID(dictKey, value string) string {
	if value == "" {
		return dictKey
	}
	return dictKey + ":" + value
}

func ticketDictItemLogPayload(item *dao.SysDictItem, roleIDs []uint) map[string]any {
	if item == nil {
		return nil
	}
	return map[string]any{
		"id":       item.ID,
		"dictKey":  item.DictKey,
		"label":    item.Label,
		"value":    item.Value,
		"group":    item.Group,
		"sort":     item.Sort,
		"enable":   item.Enable,
		"operator": item.Operator,
		"roleIDs":  sortedTicketDictRoleIDs(roleIDs),
	}
}

func ticketDictRoleBindingLogPayload(dictKey, value string, roleIDs []uint) map[string]any {
	return map[string]any{
		"dictKey": dictKey,
		"value":   value,
		"roleIDs": sortedTicketDictRoleIDs(roleIDs),
	}
}

func ticketDictReorderLogPayload(dictKey, group string, ids []int) map[string]any {
	return map[string]any{
		"dictKey": dictKey,
		"group":   group,
		"ids":     append([]int(nil), ids...),
	}
}

func sortedTicketDictRoleIDs(roleIDs []uint) []uint {
	result := compactTicketDictRoleIDs(roleIDs)
	sort.Slice(result, func(i, j int) bool {
		return result[i] < result[j]
	})
	return result
}

func normalizeTicketDictLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return "", fmt.Errorf("名称不能为空")
	}
	return label, nil
}

func ticketDictItemMatches(item dao.SysDictItem, keyword string, status *int) bool {
	if status != nil && item.Enable != *status {
		return false
	}
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return true
	}
	return strings.Contains(item.Label, keyword) || strings.Contains(item.Value, keyword)
}

func currentOptionFromItem(value string, item *dao.SysDictItem) *dto.TicketDictOption {
	if item == nil {
		return &dto.TicketDictOption{
			Value:       value,
			Label:       value,
			CurrentOnly: true,
			Reason:      "字典已缺失",
		}
	}
	return &dto.TicketDictOption{
		Value:       item.Value,
		Label:       item.Label,
		Disabled:    item.Enable != ticketDictEnableEnabled,
		CurrentOnly: item.Enable != ticketDictEnableEnabled,
		Reason:      ticketDictDisabledReason(item.Enable),
	}
}

func ticketDictDisabledReason(enable int) string {
	if enable == ticketDictEnableEnabled {
		return ""
	}
	return "字典已禁用"
}

func compactTicketDictRoleIDs(roleIDs []uint) []uint {
	result := make([]uint, 0, len(roleIDs))
	seen := make(map[uint]struct{}, len(roleIDs))
	for _, roleID := range roleIDs {
		if roleID == 0 {
			continue
		}
		if _, ok := seen[roleID]; ok {
			continue
		}
		seen[roleID] = struct{}{}
		result = append(result, roleID)
	}
	return result
}

func hasTicketDictAdminRole(roles []model.Role) bool {
	for _, role := range roles {
		if strings.EqualFold(strings.TrimSpace(role.Code), ticketDictAdminRoleCode) {
			return true
		}
	}
	return false
}
