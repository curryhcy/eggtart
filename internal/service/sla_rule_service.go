package service

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
)

const (
	slaRuleNameMaxLen = 64
	slaPriorityMin    = 1
	slaPriorityMax    = 10

	slaRuleOperationRecordLimit = 20

	slaConditionValueTypeEnum = "enum"

	slaDictKeyBusinessType       = "business_type"
	slaDictKeyCategoryL1         = "serviceCategoryL1"
	slaDictKeyCategoryL2         = "serviceCategoryL2"
	slaDictKeyComplaintSource    = "complaint_source"
	slaDictKeyComplaintSourceOld = "complain_source"

	slaBusinessTypeFilterCandidateCap = 2
	slaRuleOperatorIDFieldsPerRow     = 2
	slaSecondsPerMinute               = 60
	slaMinutesPerHour                 = 60
	slaHoursPerDay                    = 24
)

type SlaRuleService interface {
	ValidateCreateReq(req dto.SlaRuleCreateReq) error
	ValidateUpdateReq(req dto.SlaRuleUpdateReq) error
	ConditionOptions(ctx context.Context) (*dto.SlaConditionOptionsResp, error)
	List(ctx context.Context, req dto.SlaRuleListReq) ([]dto.SlaRuleListItem, int64, error)
	GetByID(ctx context.Context, id uint) (*dto.SlaRuleDetailResp, error)
	Create(ctx context.Context, req dto.SlaRuleCreateReq, operatorID uint) (*dto.SlaRuleDetailResp, error)
	Update(ctx context.Context, req dto.SlaRuleUpdateReq, operatorID uint) (*dto.SlaRuleDetailResp, error)
	ChangeStatus(ctx context.Context, req dto.SlaRuleChangeStatusReq, operatorID uint) (*dto.SlaRuleDetailResp, error)
	SwapPriority(ctx context.Context, req dto.SlaRuleSwapPriorityReq, operatorID uint) error
}

type slaUserRepository interface {
	FindByIDs(ctx context.Context, ids []uint) ([]model.User, error)
}

type slaRuleService struct {
	dictRepo         dao.DictRepository
	ruleRepo         dao.SlaRuleRepository
	operationLogRepo dao.SlaRuleOperationLogRepository
	userRepo         slaUserRepository
	once             sync.Once
}

var _ SlaRuleService = (*slaRuleService)(nil)

var (
	slaRuleServiceInstance SlaRuleService
	slaRuleServiceOnce     sync.Once
)

func GetSlaRuleService() SlaRuleService {
	slaRuleServiceOnce.Do(func() {
		slaRuleServiceInstance = &slaRuleService{}
	})
	return slaRuleServiceInstance
}

func (s *slaRuleService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		if db == nil {
			return
		}
		if s.dictRepo == nil {
			s.dictRepo = dao.NewDictRepository(db)
		}
		if s.ruleRepo == nil {
			s.ruleRepo = dao.NewSlaRuleRepository(db)
		}
		if s.operationLogRepo == nil {
			s.operationLogRepo = dao.NewSlaRuleOperationLogRepository(db)
		}
		if s.userRepo == nil {
			s.userRepo = dao.NewUserRepository(db)
		}
	})
}

func (s *slaRuleService) ValidateCreateReq(req dto.SlaRuleCreateReq) error {
	return validateSlaRulePayload(
		req.RuleName,
		req.Urgency,
		req.Conditions,
		req.OverallDuration,
		req.FirstResponseDuration,
		req.HandlingDuration,
		req.ReminderConfig,
	)
}

func (s *slaRuleService) ValidateUpdateReq(req dto.SlaRuleUpdateReq) error {
	if req.ID == 0 {
		return fmt.Errorf("id 不能为空")
	}
	return validateSlaRulePayload(
		req.RuleName,
		req.Urgency,
		req.Conditions,
		req.OverallDuration,
		req.FirstResponseDuration,
		req.HandlingDuration,
		req.ReminderConfig,
	)
}

func (s *slaRuleService) Create(ctx context.Context, req dto.SlaRuleCreateReq, operatorID uint) (*dto.SlaRuleDetailResp, error) {
	s.initRepos()
	if err := s.ValidateCreateReq(req); err != nil {
		return nil, err
	}
	conditionsJSON, err := marshalSlaConditions(req.Conditions)
	if err != nil {
		return nil, err
	}
	if err := validateTicketDictConditionValues(ctx, s.dictRepo, ticketDictConditionValueSlices(extractTicketDictConditionValues(conditionsJSON))); err != nil {
		return nil, err
	}
	nameKey := normalizeSlaRuleNameKey(req.RuleName)
	exists, err := s.ruleRepo.ExistsActiveName(ctx, nameKey, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("SLA 名称已存在")
	}
	maxPriority, err := s.ruleRepo.GetMaxActivePriority(ctx)
	if err != nil {
		return nil, err
	}
	priority := maxPriority + 1
	if priority > slaPriorityMax {
		return nil, fmt.Errorf("规则数量已达上限")
	}
	businessTypeValuesJSON, err := marshalSlaBusinessTypeValues(req.Conditions)
	if err != nil {
		return nil, err
	}
	reminderJSON, err := marshalSlaReminderConfig(req.ReminderConfig)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	row := &model.SlaRule{
		RuleName:                     nameKey,
		ActiveRuleNameKey:            ptrString(nameKey),
		Priority:                     priority,
		ActivePriorityKey:            ptrInt(priority),
		Urgency:                      req.Urgency,
		Status:                       dto.SlaRuleStatusDisabled,
		Version:                      1,
		ConditionsJSON:               conditionsJSON,
		BusinessTypeValuesJSON:       businessTypeValuesJSON,
		OverallDurationSeconds:       slaDurationToSeconds(req.OverallDuration),
		FirstResponseDurationSeconds: slaDurationToSeconds(req.FirstResponseDuration),
		HandlingDurationSeconds:      slaDurationToSeconds(req.HandlingDuration),
		ReminderConfigJSON:           reminderJSON,
		CreatedBy:                    operatorID,
		UpdatedBy:                    operatorID,
	}
	row.CreatedAt = now
	row.UpdatedAt = now
	if err := s.ruleRepo.Create(ctx, row); err != nil {
		return nil, err
	}
	s.writeSlaRuleOperationLog(ctx, model.LogActionCreate, nil, row, operatorID)
	return s.GetByID(ctx, row.ID)
}

func (s *slaRuleService) Update(ctx context.Context, req dto.SlaRuleUpdateReq, operatorID uint) (*dto.SlaRuleDetailResp, error) {
	s.initRepos()
	if req.ID == 0 {
		return nil, fmt.Errorf("id 不能为空")
	}
	current, err := s.ruleRepo.FindByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if err := s.ValidateUpdateReq(req); err != nil {
		return nil, err
	}
	conditionsJSON, err := marshalSlaConditions(req.Conditions)
	if err != nil {
		return nil, err
	}
	newValues := extractTicketDictConditionValues(conditionsJSON)
	oldValues := extractTicketDictConditionValues(current.ConditionsJSON)
	if err := validateTicketDictConditionValues(ctx, s.dictRepo, diffNewDictValues(oldValues, newValues)); err != nil {
		return nil, err
	}
	nameKey := normalizeSlaRuleNameKey(req.RuleName)
	if nameKey != current.RuleName {
		exists, err := s.ruleRepo.ExistsActiveName(ctx, nameKey, req.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("SLA 名称已存在")
		}
	}
	businessTypeValuesJSON, err := marshalSlaBusinessTypeValues(req.Conditions)
	if err != nil {
		return nil, err
	}
	reminderJSON, err := marshalSlaReminderConfig(req.ReminderConfig)
	if err != nil {
		return nil, err
	}
	if err := s.ruleRepo.UpdateByID(ctx, req.ID, map[string]any{
		"rule_name":                       nameKey,
		"active_rule_name_key":            ptrString(nameKey),
		"urgency":                         req.Urgency,
		"version":                         current.Version + 1,
		"conditions_json":                 conditionsJSON,
		"business_type_values_json":       businessTypeValuesJSON,
		"overall_duration_seconds":        slaDurationToSeconds(req.OverallDuration),
		"first_response_duration_seconds": slaDurationToSeconds(req.FirstResponseDuration),
		"handling_duration_seconds":       slaDurationToSeconds(req.HandlingDuration),
		"reminder_config_json":            reminderJSON,
		"updated_by":                      operatorID,
	}); err != nil {
		return nil, err
	}
	updated, err := s.ruleRepo.FindByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	s.writeSlaRuleOperationLog(ctx, model.LogActionUpdate, current, updated, operatorID)
	return s.GetByID(ctx, req.ID)
}

func (s *slaRuleService) ChangeStatus(ctx context.Context, req dto.SlaRuleChangeStatusReq, operatorID uint) (*dto.SlaRuleDetailResp, error) {
	s.initRepos()
	if req.ID == 0 {
		return nil, fmt.Errorf("id 不能为空")
	}
	if req.Status != dto.SlaRuleStatusDisabled && req.Status != dto.SlaRuleStatusEnabled {
		return nil, fmt.Errorf("status 仅支持 0/1")
	}
	current, err := s.ruleRepo.FindByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if current.Status == req.Status {
		return s.GetByID(ctx, req.ID)
	}
	if req.Status == dto.SlaRuleStatusEnabled {
		payload, err := buildSlaRuleUpdateReqFromRow(current)
		if err != nil {
			return nil, err
		}
		if err := s.ValidateUpdateReq(payload); err != nil {
			return nil, err
		}
	}
	if err := s.ruleRepo.UpdateByID(ctx, req.ID, map[string]any{
		"status":     req.Status,
		"updated_by": operatorID,
	}); err != nil {
		return nil, err
	}
	updated, err := s.ruleRepo.FindByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	s.writeSlaRuleOperationLog(ctx, model.LogActionUpdate, current, updated, operatorID)
	return s.GetByID(ctx, req.ID)
}

func (s *slaRuleService) SwapPriority(ctx context.Context, req dto.SlaRuleSwapPriorityReq, operatorID uint) error {
	s.initRepos()
	if req.SourceID == 0 {
		return fmt.Errorf("sourceId 不能为空")
	}
	if req.TargetID == 0 {
		return fmt.Errorf("targetId 不能为空")
	}
	if req.SourceID == req.TargetID {
		return nil
	}
	sourceBefore, err := s.ruleRepo.FindByID(ctx, req.SourceID)
	if err != nil {
		return err
	}
	targetBefore, err := s.ruleRepo.FindByID(ctx, req.TargetID)
	if err != nil {
		return err
	}
	if err := s.ruleRepo.SwapPriority(ctx, req.SourceID, req.TargetID, operatorID); err != nil {
		return err
	}
	if sourceAfter, err := s.ruleRepo.FindByID(ctx, req.SourceID); err != nil {
		logger.Errorf(nil, "查询SLA规则优先级调整后源规则失败: rule_id=%d err=%v", req.SourceID, err)
	} else {
		s.writeSlaRuleOperationLog(ctx, model.LogActionUpdate, sourceBefore, sourceAfter, operatorID)
	}
	if targetAfter, err := s.ruleRepo.FindByID(ctx, req.TargetID); err != nil {
		logger.Errorf(nil, "查询SLA规则优先级调整后目标规则失败: rule_id=%d err=%v", req.TargetID, err)
	} else {
		s.writeSlaRuleOperationLog(ctx, model.LogActionUpdate, targetBefore, targetAfter, operatorID)
	}
	return nil
}

func (s *slaRuleService) GetByID(ctx context.Context, id uint) (*dto.SlaRuleDetailResp, error) {
	s.initRepos()
	if id == 0 {
		return nil, fmt.Errorf("id 不能为空")
	}
	row, err := s.ruleRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp, err := buildSlaRuleDetailResp(row)
	if err != nil {
		return nil, err
	}
	records, err := s.listSlaRuleOperationRecords(ctx, row.ID)
	if err != nil {
		logger.Errorf(nil, "查询SLA规则操作记录失败: rule_id=%d err=%v", row.ID, err)
	} else {
		resp.OperationRecords = records
	}
	nameByID, err := s.loadSlaOperatorNames(ctx, row.CreatedBy, row.UpdatedBy)
	if err != nil {
		return nil, err
	}
	fillSlaDetailOperatorNames(resp, nameByID)
	return resp, nil
}

func (s *slaRuleService) List(ctx context.Context, req dto.SlaRuleListReq) ([]dto.SlaRuleListItem, int64, error) {
	s.initRepos()
	start, end, err := parseSlaRuleListTimeRange(req.StartTime, req.EndTime)
	if err != nil {
		return nil, 0, err
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	businessTypes := s.resolveSlaBusinessTypeFilterCandidates(ctx, req.BusinessType)
	businessType := ""
	if len(businessTypes) > 0 {
		businessType = businessTypes[0]
	}
	rows, total, err := s.ruleRepo.ListByPage(ctx, dao.SlaRuleListQuery{
		RuleName:      strings.TrimSpace(req.RuleName),
		BusinessType:  businessType,
		BusinessTypes: businessTypes,
		Status:        req.Status,
		Urgency:       req.Urgency,
		CreatedBy:     req.CreatedBy,
		StartTime:     start,
		EndTime:       end,
		Page:          req.Page,
		PageSize:      req.PageSize,
	})
	if err != nil {
		return nil, 0, err
	}
	list := make([]dto.SlaRuleListItem, 0, len(rows))
	for i := range rows {
		list = append(list, buildSlaRuleListItem(&rows[i]))
	}
	nameByID, err := s.loadSlaOperatorNamesFromRows(ctx, rows)
	if err != nil {
		return nil, 0, err
	}
	fillSlaListOperatorNames(list, nameByID)
	return list, total, nil
}

func (s *slaRuleService) resolveSlaBusinessTypeFilterCandidates(ctx context.Context, businessType string) []string {
	businessType = strings.TrimSpace(businessType)
	if businessType == "" {
		return nil
	}

	added := make(map[string]struct{}, slaBusinessTypeFilterCandidateCap)
	out := make([]string, 0, slaBusinessTypeFilterCandidateCap)
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		if _, ok := added[value]; ok {
			return
		}
		added[value] = struct{}{}
		out = append(out, value)
	}

	if s.dictRepo == nil {
		s.initRepos()
	}
	if s.dictRepo != nil {
		if items, err := s.dictRepo.ListByDictKey(ctx, slaDictKeyBusinessType); err == nil {
			for _, item := range items {
				if item == nil {
					continue
				}
				label := strings.TrimSpace(item.Label)
				value := strings.TrimSpace(item.Value)
				if businessType == label || businessType == value {
					add(label)
					add(value)
				}
			}
		}
	}
	add(businessType)
	return out
}

func (s *slaRuleService) loadSlaOperatorNamesFromRows(ctx context.Context, rows []model.SlaRule) (map[uint]string, error) {
	ids := make([]uint, 0, len(rows)*slaRuleOperatorIDFieldsPerRow)
	for i := range rows {
		ids = append(ids, rows[i].CreatedBy, rows[i].UpdatedBy)
	}
	return s.loadSlaOperatorNames(ctx, ids...)
}

func (s *slaRuleService) loadSlaOperatorNames(ctx context.Context, ids ...uint) (map[uint]string, error) {
	if s.userRepo == nil {
		s.initRepos()
	}
	if s.userRepo == nil {
		return map[uint]string{}, nil
	}
	uniqueIDs := make([]uint, 0, len(ids))
	seen := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	if len(uniqueIDs) == 0 {
		return map[uint]string{}, nil
	}
	users, err := s.userRepo.FindByIDs(ctx, uniqueIDs)
	if err != nil {
		return nil, err
	}
	nameByID := make(map[uint]string, len(users))
	for _, user := range users {
		nameByID[user.ID] = slaOperatorDisplayName(user)
	}
	return nameByID, nil
}

func slaOperatorDisplayName(user model.User) string {
	if name := strings.TrimSpace(user.Nickname); name != "" {
		return name
	}
	return strings.TrimSpace(user.Username)
}

func fillSlaListOperatorNames(list []dto.SlaRuleListItem, nameByID map[uint]string) {
	for i := range list {
		list[i].CreatedByName = nameByID[list[i].CreatedBy]
		list[i].UpdatedByName = nameByID[list[i].UpdatedBy]
	}
}

func fillSlaDetailOperatorNames(detail *dto.SlaRuleDetailResp, nameByID map[uint]string) {
	if detail == nil {
		return
	}
	detail.CreatedByName = nameByID[detail.CreatedBy]
	detail.UpdatedByName = nameByID[detail.UpdatedBy]
}

func validateSlaRulePayload(
	ruleName string,
	urgency int8,
	conditions dto.SlaConditionExpression,
	overall dto.SlaTargetDurationDTO,
	firstResponse dto.SlaTargetDurationDTO,
	handling dto.SlaTargetDurationDTO,
	reminders dto.SlaReminderConfigDTO,
) error {
	if strings.TrimSpace(ruleName) == "" {
		return fmt.Errorf("请输入 SLA 名称")
	}
	if utf8.RuneCountInString(strings.TrimSpace(ruleName)) > slaRuleNameMaxLen {
		return fmt.Errorf("SLA 名称不能超过 64 个字符")
	}
	if !isAllowedSlaUrgency(urgency) {
		return fmt.Errorf("紧急程度不正确")
	}
	if err := validateSlaConditions(conditions); err != nil {
		return err
	}
	if err := validateSlaTargetDuration(overall); err != nil {
		return err
	}
	if err := validateSlaTargetDuration(firstResponse); err != nil {
		return err
	}
	if err := validateSlaTargetDuration(handling); err != nil {
		return err
	}
	return validateSlaReminderConfig(reminders)
}

func isAllowedSlaUrgency(v int8) bool {
	return v == dto.SlaUrgencyNormal ||
		v == dto.SlaUrgencyUrgent ||
		v == dto.SlaUrgencyCritical
}

func validateSlaTargetDuration(d dto.SlaTargetDurationDTO) error {
	total, err := durationSeconds(d.Days, d.Hours, d.Minutes)
	if err != nil {
		return err
	}
	if total <= 0 {
		return fmt.Errorf("SLA 目标时长必须大于 0")
	}
	return nil
}

func validateSlaReminderOffset(offset dto.SlaReminderOffsetDTO) (int, error) {
	return durationSeconds(offset.Days, offset.Hours, offset.Minutes)
}

func durationSeconds(days, hours, minutes int) (int, error) {
	if days < 0 {
		return 0, fmt.Errorf("SLA 目标时长必须大于 0")
	}
	if hours < 0 || hours > 23 {
		return 0, fmt.Errorf("SLA 目标时长必须大于 0")
	}
	if minutes < 0 || minutes > 59 {
		return 0, fmt.Errorf("SLA 目标时长必须大于 0")
	}
	return days*24*60*60 + hours*60*60 + minutes*60, nil
}

func validateSlaConditions(expr dto.SlaConditionExpression) error {
	for _, group := range expr.Groups {
		for _, cond := range group.Conditions {
			field := strings.TrimSpace(cond.Field)
			operator := strings.TrimSpace(cond.Operator)
			if field == dto.SlaConditionFieldPriorityLevel {
				return fmt.Errorf("紧急程度请在基础信息中配置")
			}
			if !allowedSlaConditionFields()[field] {
				return fmt.Errorf("触发条件字段不支持")
			}
			if !allowedSlaConditionOperators()[operator] {
				return fmt.Errorf("触发条件操作符不支持")
			}
			if err := validateSlaConditionValues(operator, cond.Values); err != nil {
				return err
			}
		}
	}
	return nil
}

func allowedSlaConditionFields() map[string]bool {
	return map[string]bool{
		dto.SlaConditionFieldBusinessType:    true,
		dto.SlaConditionFieldSource:          true,
		dto.SlaConditionFieldCategory1:       true,
		dto.SlaConditionFieldCategory2:       true,
		dto.SlaConditionFieldComplaintSource: true,
		dto.SlaConditionFieldInitiator:       true,
	}
}

func allowedSlaConditionOperators() map[string]bool {
	return map[string]bool{
		dto.SlaConditionOperatorEq:    true,
		dto.SlaConditionOperatorNeq:   true,
		dto.SlaConditionOperatorIn:    true,
		dto.SlaConditionOperatorNotIn: true,
	}
}

func validateSlaConditionValues(operator string, values []string) error {
	switch operator {
	case dto.SlaConditionOperatorEq, dto.SlaConditionOperatorNeq:
		if len(nonEmptyStrings(values)) != 1 {
			return fmt.Errorf("触发条件值不正确")
		}
	case dto.SlaConditionOperatorIn, dto.SlaConditionOperatorNotIn:
		if len(nonEmptyStrings(values)) == 0 {
			return fmt.Errorf("触发条件值不正确")
		}
	}
	return nil
}

func validateSlaReminderConfig(config dto.SlaReminderConfigDTO) error {
	for _, node := range config.FirstResponse {
		if err := validateSlaReminderNode(node); err != nil {
			return err
		}
	}
	for _, node := range config.Handling {
		if err := validateSlaReminderNode(node); err != nil {
			return err
		}
	}
	return nil
}

func validateSlaReminderNode(node dto.SlaReminderNodeDTO) error {
	offsetSeconds, err := validateSlaReminderOffset(node.Offset)
	if err != nil {
		return err
	}
	switch node.RemindType {
	case dto.SlaReminderTypeBeforeDue, dto.SlaReminderTypeAfterDue:
		if offsetSeconds <= 0 {
			return fmt.Errorf("提醒时间配置不正确")
		}
	case dto.SlaReminderTypeAtDue:
		if offsetSeconds != 0 {
			return fmt.Errorf("提醒时间配置不正确")
		}
	default:
		return fmt.Errorf("提醒类型不正确")
	}
	if len(node.TargetTypes) == 0 {
		return fmt.Errorf("请选择通知对象")
	}
	hasSpecifiedUser := false
	for _, targetType := range node.TargetTypes {
		switch strings.TrimSpace(targetType) {
		case dto.SlaReminderTargetCurrentHandler:
		case dto.SlaReminderTargetSpecifiedUser:
			hasSpecifiedUser = true
		default:
			return fmt.Errorf("通知对象不正确")
		}
	}
	if hasSpecifiedUser && len(node.SpecifiedUserIDs) == 0 {
		return fmt.Errorf("请选择指定通知人")
	}
	if len(node.Channels) == 0 {
		return fmt.Errorf("请选择通知渠道")
	}
	for _, channel := range node.Channels {
		switch strings.TrimSpace(channel) {
		case dto.SlaReminderChannelInternalMessage:
		default:
			return fmt.Errorf("通知渠道不正确")
		}
	}
	return nil
}

func nonEmptyStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}
		out = append(out, strings.TrimSpace(value))
	}
	return out
}

func normalizeSlaRuleNameKey(name string) string {
	return strings.TrimSpace(name)
}

func ptrString(v string) *string {
	return &v
}

func ptrInt(v int) *int {
	return &v
}

func slaDurationToSeconds(d dto.SlaTargetDurationDTO) int {
	total, _ := durationSeconds(d.Days, d.Hours, d.Minutes)
	return total
}

func slaSecondsToDuration(seconds int) dto.SlaTargetDurationDTO {
	if seconds < 0 {
		seconds = 0
	}
	secondsPerHour := slaMinutesPerHour * slaSecondsPerMinute
	secondsPerDay := slaHoursPerDay * secondsPerHour
	days := seconds / secondsPerDay
	seconds %= secondsPerDay
	hours := seconds / secondsPerHour
	seconds %= secondsPerHour
	minutes := seconds / slaSecondsPerMinute
	return dto.SlaTargetDurationDTO{Days: days, Hours: hours, Minutes: minutes}
}

func marshalSlaConditions(conditions dto.SlaConditionExpression) (json.RawMessage, error) {
	b, err := json.Marshal(conditions)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func marshalSlaReminderConfig(config dto.SlaReminderConfigDTO) (json.RawMessage, error) {
	b, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func marshalSlaBusinessTypeValues(conditions dto.SlaConditionExpression) (json.RawMessage, error) {
	b, err := json.Marshal(extractSlaBusinessTypeValues(conditions))
	if err != nil {
		return nil, err
	}
	return json.RawMessage(b), nil
}

func extractSlaBusinessTypeValues(conditions dto.SlaConditionExpression) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0)
	for _, group := range conditions.Groups {
		for _, cond := range group.Conditions {
			if strings.TrimSpace(cond.Field) != dto.SlaConditionFieldBusinessType {
				continue
			}
			for _, value := range cond.Values {
				value = strings.TrimSpace(value)
				if value == "" {
					continue
				}
				if _, ok := seen[value]; ok {
					continue
				}
				seen[value] = struct{}{}
				out = append(out, value)
			}
		}
	}
	return out
}

func buildSlaRuleUpdateReqFromRow(row *model.SlaRule) (dto.SlaRuleUpdateReq, error) {
	detail, err := buildSlaRuleDetailResp(row)
	if err != nil {
		return dto.SlaRuleUpdateReq{}, err
	}
	return dto.SlaRuleUpdateReq{
		ID:                    detail.ID,
		RuleName:              detail.RuleName,
		Urgency:               detail.Urgency,
		Conditions:            detail.Conditions,
		OverallDuration:       detail.OverallDuration,
		FirstResponseDuration: detail.FirstResponseDuration,
		HandlingDuration:      detail.HandlingDuration,
		ReminderConfig:        detail.ReminderConfig,
	}, nil
}

func (s *slaRuleService) writeSlaRuleOperationLog(ctx context.Context, action model.LogAction, before *model.SlaRule, after *model.SlaRule, operatorID uint) {
	if after == nil {
		return
	}
	if s.operationLogRepo == nil {
		s.initRepos()
	}
	if s.operationLogRepo == nil {
		logger.Errorf(nil, "SLA规则操作日志repository未初始化: rule_id=%d action=%d", after.ID, action)
		return
	}

	beforeJSON := marshalSlaRuleLogPayload(before)
	afterJSON := marshalSlaRuleLogPayload(after)
	diffJSON := buildSlaRuleLogDiff(before, after)
	row := &model.OperationLog{
		Module:       model.LogModuleSlaRule,
		Action:       action,
		BizID:        fmt.Sprintf("%d", after.ID),
		BizNo:        after.RuleName,
		OperatorID:   uint64(operatorID),
		OperatorName: s.slaRuleOperatorName(ctx, operatorID),
		Status:       1,
		CreatedAt:    time.Now(),
	}

	if logCtx := gormplugin.GetLogContext(ctx); logCtx != nil {
		row.IPAddress = logCtx.IPAddress
		row.UserAgent = logCtx.UserAgent
		row.RequestURL = logCtx.RequestURL
		row.RequestMethod = logCtx.RequestMethod
	}
	if beforeJSON != "" {
		row.BeforeData = &beforeJSON
	}
	if afterJSON != "" {
		row.AfterData = &afterJSON
	}
	if diffJSON != "" {
		row.DiffData = &diffJSON
	}

	if err := s.operationLogRepo.Create(ctx, row); err != nil {
		logger.Errorf(nil, "写入SLA规则操作日志失败: rule_id=%d action=%d err=%v", after.ID, action, err)
	}
}

func (s *slaRuleService) slaRuleOperatorName(ctx context.Context, operatorID uint) string {
	if logCtx := gormplugin.GetLogContext(ctx); logCtx != nil {
		if name := strings.TrimSpace(logCtx.OperatorName); name != "" {
			return name
		}
	}
	nameByID, err := s.loadSlaOperatorNames(ctx, operatorID)
	if err != nil {
		return ""
	}
	return nameByID[operatorID]
}

func marshalSlaRuleLogPayload(row *model.SlaRule) string {
	if row == nil {
		return ""
	}
	payload := map[string]any{
		"ID":                           row.ID,
		"RuleName":                     row.RuleName,
		"Priority":                     row.Priority,
		"Urgency":                      row.Urgency,
		"Status":                       row.Status,
		"Version":                      row.Version,
		"Conditions":                   slaRuleRawJSONForLog(row.ConditionsJSON),
		"BusinessTypeValues":           slaRuleRawJSONForLog(row.BusinessTypeValuesJSON),
		"OverallDurationSeconds":       row.OverallDurationSeconds,
		"FirstResponseDurationSeconds": row.FirstResponseDurationSeconds,
		"HandlingDurationSeconds":      row.HandlingDurationSeconds,
		"ReminderConfig":               slaRuleRawJSONForLog(row.ReminderConfigJSON),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(raw)
}

func buildSlaRuleLogDiff(before *model.SlaRule, after *model.SlaRule) string {
	if before == nil || after == nil {
		return ""
	}
	diff := map[string]map[string]any{}
	addDiff := func(field string, oldValue any, newValue any) {
		if !reflect.DeepEqual(oldValue, newValue) {
			diff[field] = map[string]any{"before": oldValue, "after": newValue}
		}
	}
	addDiff("RuleName", before.RuleName, after.RuleName)
	addDiff("Priority", before.Priority, after.Priority)
	addDiff("Urgency", before.Urgency, after.Urgency)
	addDiff("Status", before.Status, after.Status)
	addDiff("Version", before.Version, after.Version)
	addDiff("Conditions", slaRuleRawJSONForLog(before.ConditionsJSON), slaRuleRawJSONForLog(after.ConditionsJSON))
	addDiff("BusinessTypeValues", slaRuleRawJSONForLog(before.BusinessTypeValuesJSON), slaRuleRawJSONForLog(after.BusinessTypeValuesJSON))
	addDiff("OverallDurationSeconds", before.OverallDurationSeconds, after.OverallDurationSeconds)
	addDiff("FirstResponseDurationSeconds", before.FirstResponseDurationSeconds, after.FirstResponseDurationSeconds)
	addDiff("HandlingDurationSeconds", before.HandlingDurationSeconds, after.HandlingDurationSeconds)
	addDiff("ReminderConfig", slaRuleRawJSONForLog(before.ReminderConfigJSON), slaRuleRawJSONForLog(after.ReminderConfigJSON))
	if len(diff) == 0 {
		return ""
	}
	raw, err := json.Marshal(diff)
	if err != nil {
		return ""
	}
	return string(raw)
}

func slaRuleRawJSONForLog(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return string(raw)
	}
	return out
}

func (s *slaRuleService) listSlaRuleOperationRecords(ctx context.Context, ruleID uint) ([]dto.SlaRuleOperationItem, error) {
	if s.operationLogRepo == nil {
		s.initRepos()
	}
	if s.operationLogRepo == nil {
		return nil, fmt.Errorf("sla rule operation log repository is nil")
	}
	rows, err := s.operationLogRepo.ListByRuleID(ctx, ruleID, slaRuleOperationRecordLimit)
	if err != nil {
		return nil, err
	}
	items := make([]dto.SlaRuleOperationItem, 0, len(rows))
	for i := range rows {
		items = append(items, buildSlaRuleOperationItem(&rows[i]))
	}
	return items, nil
}

func buildSlaRuleOperationItem(row *model.OperationLog) dto.SlaRuleOperationItem {
	version := extractSlaRuleLogVersion(row)
	return dto.SlaRuleOperationItem{
		LogID:         row.ID,
		OperatorID:    row.OperatorID,
		OperatorName:  row.OperatorName,
		Action:        int(row.Action),
		ActionName:    slaRuleOperationActionName(row),
		OperationDesc: slaRuleOperationDesc(row, version),
		Version:       version,
		CreatedAt:     row.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func slaRuleOperationActionName(row *model.OperationLog) string {
	if row == nil {
		return ""
	}
	if row.Action == model.LogActionCreate {
		return "新增 SLA 规则"
	}
	diff := parseSlaRuleLogDiff(row)
	if status, ok := diff["Status"]; ok {
		if after, ok := status["after"].(float64); ok && int(after) == int(dto.SlaRuleStatusEnabled) {
			return "启用 SLA 规则"
		}
		return "禁用 SLA 规则"
	}
	if _, ok := diff["Priority"]; ok {
		return "调整优先级"
	}
	return "编辑 SLA 规则"
}

func slaRuleOperationDesc(row *model.OperationLog, version int) string {
	actionName := slaRuleOperationActionName(row)
	diff := parseSlaRuleLogDiff(row)
	if versionDiff, ok := diff["Version"]; ok {
		before, beforeOK := versionDiff["before"].(float64)
		after, afterOK := versionDiff["after"].(float64)
		if beforeOK && afterOK {
			return fmt.Sprintf("%s，版本：V%d -> V%d", actionName, int(before), int(after))
		}
	}
	if priorityDiff, ok := diff["Priority"]; ok {
		before, beforeOK := priorityDiff["before"].(float64)
		after, afterOK := priorityDiff["after"].(float64)
		if beforeOK && afterOK {
			return fmt.Sprintf("%s：%d -> %d，当前版本：V%d", actionName, int(before), int(after), version)
		}
	}
	if version > 0 {
		return fmt.Sprintf("%s，当前版本：V%d", actionName, version)
	}
	return actionName
}

func parseSlaRuleLogDiff(row *model.OperationLog) map[string]map[string]any {
	out := map[string]map[string]any{}
	if row == nil || row.DiffData == nil || strings.TrimSpace(*row.DiffData) == "" {
		return out
	}
	_ = json.Unmarshal([]byte(*row.DiffData), &out)
	return out
}

func extractSlaRuleLogVersion(row *model.OperationLog) int {
	if row == nil || row.AfterData == nil {
		return 0
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(*row.AfterData), &payload); err != nil {
		return 0
	}
	version, ok := payload["Version"].(float64)
	if !ok {
		return 0
	}
	return int(version)
}

func buildSlaRuleDetailResp(row *model.SlaRule) (*dto.SlaRuleDetailResp, error) {
	if row == nil {
		return nil, fmt.Errorf("规则不存在")
	}
	conditions := dto.SlaConditionExpression{}
	if len(row.ConditionsJSON) > 0 {
		if err := json.Unmarshal(row.ConditionsJSON, &conditions); err != nil {
			return nil, err
		}
	}
	reminderConfig := dto.SlaReminderConfigDTO{}
	if len(row.ReminderConfigJSON) > 0 {
		if err := json.Unmarshal(row.ReminderConfigJSON, &reminderConfig); err != nil {
			return nil, err
		}
	}
	if conditions.Groups == nil {
		conditions.Groups = []dto.SlaConditionGroupDTO{}
	}
	if reminderConfig.FirstResponse == nil {
		reminderConfig.FirstResponse = []dto.SlaReminderNodeDTO{}
	}
	if reminderConfig.Handling == nil {
		reminderConfig.Handling = []dto.SlaReminderNodeDTO{}
	}
	return &dto.SlaRuleDetailResp{
		ID:                    row.ID,
		RuleName:              row.RuleName,
		Priority:              row.Priority,
		Urgency:               row.Urgency,
		UrgencyName:           slaUrgencyName(row.Urgency),
		Status:                row.Status,
		StatusName:            slaRuleStatusName(row.Status),
		Version:               row.Version,
		Conditions:            conditions,
		OverallDuration:       slaSecondsToDuration(row.OverallDurationSeconds),
		FirstResponseDuration: slaSecondsToDuration(row.FirstResponseDurationSeconds),
		HandlingDuration:      slaSecondsToDuration(row.HandlingDurationSeconds),
		ReminderConfig:        reminderConfig,
		OperationRecords:      []dto.SlaRuleOperationItem{},
		CreatedBy:             row.CreatedBy,
		CreatedByName:         "",
		UpdatedBy:             row.UpdatedBy,
		UpdatedByName:         "",
		CreatedAt:             dto.FormatTime(&row.CreatedAt),
		UpdatedAt:             dto.FormatTime(&row.UpdatedAt),
	}, nil
}

func buildSlaRuleListItem(row *model.SlaRule) dto.SlaRuleListItem {
	return dto.SlaRuleListItem{
		ID:            row.ID,
		RuleName:      row.RuleName,
		Priority:      row.Priority,
		Urgency:       row.Urgency,
		UrgencyName:   slaUrgencyName(row.Urgency),
		Status:        row.Status,
		StatusName:    slaRuleStatusName(row.Status),
		Version:       row.Version,
		CreatedBy:     row.CreatedBy,
		CreatedByName: "",
		UpdatedBy:     row.UpdatedBy,
		UpdatedByName: "",
		CreatedAt:     dto.FormatTime(&row.CreatedAt),
		UpdatedAt:     dto.FormatTime(&row.UpdatedAt),
	}
}

func slaUrgencyName(v int8) string {
	switch v {
	case dto.SlaUrgencyNormal:
		return "普通"
	case dto.SlaUrgencyUrgent:
		return "紧急"
	case dto.SlaUrgencyCritical:
		return "特急"
	default:
		return ""
	}
}

func slaRuleStatusName(v int8) string {
	switch v {
	case dto.SlaRuleStatusDisabled:
		return "禁用"
	case dto.SlaRuleStatusEnabled:
		return "启用"
	default:
		return ""
	}
}

func parseSlaRuleListTimeRange(start, end string) (*time.Time, *time.Time, error) {
	startTime, err := parseSlaRuleListTime(strings.TrimSpace(start), false)
	if err != nil {
		return nil, nil, err
	}
	endTime, err := parseSlaRuleListTime(strings.TrimSpace(end), true)
	if err != nil {
		return nil, nil, err
	}
	return startTime, endTime, nil
}

//nolint:nilnil // Empty time filters are represented by a nil time and nil error.
func parseSlaRuleListTime(value string, endOfDay bool) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", value, time.Local); err == nil {
		return &t, nil
	}
	t, err := time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return nil, fmt.Errorf("时间格式不正确")
	}
	if endOfDay {
		t = t.Add(24*time.Hour - time.Second)
	}
	return &t, nil
}

func (s *slaRuleService) ConditionOptions(ctx context.Context) (*dto.SlaConditionOptionsResp, error) {
	if s.dictRepo == nil {
		s.initRepos()
	}
	return buildSlaConditionOptions(ctx, s.dictRepo)
}

func buildSlaConditionOptions(ctx context.Context, dictRepo dao.DictRepository) (*dto.SlaConditionOptionsResp, error) {
	fields := []dto.SlaConditionFieldOption{
		{
			Field:     dto.SlaConditionFieldBusinessType,
			Label:     "业务主体",
			ValueType: slaConditionValueTypeEnum,
			Operators: slaConditionOperators(),
		},
		{
			Field:     dto.SlaConditionFieldSource,
			Label:     "工单来源",
			ValueType: slaConditionValueTypeEnum,
			Operators: slaConditionOperators(),
			Options: []dto.SlaConditionValueOption{
				{Label: "一线升级", Value: "1"},
				{Label: "系统自动创建", Value: "2"},
				{Label: "手动创建", Value: "3"},
				{Label: "调单", Value: "4"},
				{Label: "机器人", Value: "5"},
				{Label: "退款异常", Value: "6"},
			},
		},
		{
			Field:     dto.SlaConditionFieldCategory1,
			Label:     "一级分类",
			ValueType: slaConditionValueTypeEnum,
			Operators: slaConditionOperators(),
		},
		{
			Field:       dto.SlaConditionFieldCategory2,
			Label:       "二级分类",
			ValueType:   slaConditionValueTypeEnum,
			ParentField: dto.SlaConditionFieldCategory1,
			Operators:   slaConditionOperators(),
		},
		{
			Field:     dto.SlaConditionFieldComplaintSource,
			Label:     "投诉来源",
			ValueType: slaConditionValueTypeEnum,
			Operators: slaConditionOperators(),
		},
		{
			Field:     dto.SlaConditionFieldInitiator,
			Label:     "发起方",
			ValueType: slaConditionValueTypeEnum,
			Operators: slaConditionOperators(),
			Options: []dto.SlaConditionValueOption{
				{Label: "内部-一线升级", Value: "11"},
				{Label: "内部-AI升级", Value: "12"},
				{Label: "内部-其他", Value: "13"},
				{Label: "外部-AI升级", Value: "21"},
				{Label: "外部-邮件", Value: "22"},
				{Label: "外部-其他", Value: "23"},
			},
		},
	}

	businessTypeOptions, err := listSlaDictOptions(ctx, dictRepo, slaDictKeyBusinessType, true, false)
	if err != nil {
		return nil, err
	}
	category1Options, err := listSlaDictOptions(ctx, dictRepo, slaDictKeyCategoryL1, false, false)
	if err != nil {
		return nil, err
	}
	category2Options, err := listSlaDictOptions(ctx, dictRepo, slaDictKeyCategoryL2, false, true)
	if err != nil {
		return nil, err
	}
	complaintSourceOptions, err := listSlaDictOptions(ctx, dictRepo, slaDictKeyComplaintSource, false, false)
	if err != nil {
		return nil, err
	}

	for i := range fields {
		switch fields[i].Field {
		case dto.SlaConditionFieldBusinessType:
			fields[i].Options = businessTypeOptions
		case dto.SlaConditionFieldCategory1:
			fields[i].Options = category1Options
		case dto.SlaConditionFieldCategory2:
			fields[i].Options = category2Options
		case dto.SlaConditionFieldComplaintSource:
			fields[i].Options = complaintSourceOptions
		}
	}

	return &dto.SlaConditionOptionsResp{Fields: fields}, nil
}

func slaConditionOperators() []string {
	return []string{
		dto.SlaConditionOperatorEq,
		dto.SlaConditionOperatorNeq,
		dto.SlaConditionOperatorIn,
		dto.SlaConditionOperatorNotIn,
	}
}

func listSlaDictOptions(
	ctx context.Context,
	dictRepo dao.DictRepository,
	dictKey string,
	useLabelAsValue bool,
	includeParentValue bool,
) ([]dto.SlaConditionValueOption, error) {
	var items []*dao.SysDictItem
	var err error
	if dictKey == slaDictKeyComplaintSource {
		items, err = listComplaintSourceItems(ctx, dictRepo, true)
	} else if dictKey == slaDictKeyCategoryL2 {
		items, err = listSlaCategoryL2Items(ctx, dictRepo)
	} else if dictKey == slaDictKeyCategoryL1 {
		items, err = dictRepo.ListAllByDictKey(ctx, dictKey)
	} else {
		items, err = dictRepo.ListByDictKey(ctx, dictKey)
	}
	if err != nil {
		return nil, err
	}
	out := make([]dto.SlaConditionValueOption, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		label := strings.TrimSpace(item.Label)
		value := strings.TrimSpace(item.Value)
		if label == "" {
			continue
		}
		if useLabelAsValue {
			value = label
		}
		if value == "" {
			continue
		}
		option := dto.SlaConditionValueOption{
			Label:  label,
			Value:  value,
			Enable: ptrInt(item.Enable),
		}
		if includeParentValue {
			option.ParentValue = strings.TrimSpace(item.Group)
		}
		out = append(out, option)
	}
	return out, nil
}

func listSlaCategoryL2Items(ctx context.Context, dictRepo dao.DictRepository) ([]*dao.SysDictItem, error) {
	parents, err := dictRepo.ListAllByDictKey(ctx, slaDictKeyCategoryL1)
	if err != nil {
		return nil, err
	}
	parentValues := make(map[string]struct{}, len(parents))
	for _, parent := range parents {
		if parent == nil {
			continue
		}
		value := strings.TrimSpace(parent.Value)
		if value != "" {
			parentValues[value] = struct{}{}
		}
	}

	children, err := dictRepo.ListAllByDictKey(ctx, slaDictKeyCategoryL2)
	if err != nil {
		return nil, err
	}
	out := make([]*dao.SysDictItem, 0, len(children))
	for _, child := range children {
		if child == nil {
			continue
		}
		if _, ok := parentValues[strings.TrimSpace(child.Group)]; !ok {
			continue
		}
		out = append(out, child)
	}
	return out, nil
}
