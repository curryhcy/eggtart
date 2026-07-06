package service

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

const (
	actionNameCreateTicket    = "创建工单"
	actionNameAssignTicket    = "分配工单"
	actionNameBatchAssign     = "批量分配工单"
	actionNameActivateTicket  = "激活工单"
	actionNameCloseTicket     = "关闭工单"
	actionNameSuspendTicket   = "挂起工单"
	actionNameUnsuspendTicket = "解挂工单"
	actionNameHandoverTicket  = "交接工单"
	actionNameTransferTicket  = "转单"
	actionNameResumeTicket    = "恢复工单"
	actionNameUpdateTicket    = "修改工单"
	actionNameUrgeTicket      = "催单"
	actionNameDeleteTicket    = "删除工单"
	recordTypeOutboundCall    = "外呼"
	logNilString              = "<nil>"
)

// OperationLogService 操作日志服务
type OperationLogService struct {
	dao *dao.OperationLogDAO
}

// NewOperationLogService 创建操作日志服务实例
func NewOperationLogService(dao *dao.OperationLogDAO) *OperationLogService {
	return &OperationLogService{dao: dao}
}

// LogContext 日志上下文信息
type LogContext struct {
	OperatorID    uint64
	OperatorName  string
	IPAddress     string
	UserAgent     string
	RequestURL    string
	RequestMethod string
}

// CreateLog 创建操作日志
func (s *OperationLogService) CreateLog(ctx context.Context, module model.LogModule, action model.LogAction, bizID, bizNo string, afterData interface{}, logCtx *LogContext) error {
	afterJSON, _ := json.Marshal(afterData)
	afterDataStr := string(afterJSON)

	log := &model.OperationLog{
		Module:        module,
		Action:        action,
		BizID:         bizID,
		BizNo:         bizNo,
		AfterData:     &afterDataStr,
		OperatorID:    logCtx.OperatorID,
		OperatorName:  logCtx.OperatorName,
		IPAddress:     logCtx.IPAddress,
		UserAgent:     logCtx.UserAgent,
		RequestURL:    logCtx.RequestURL,
		RequestMethod: logCtx.RequestMethod,
		Status:        1,
		CreatedAt:     time.Now(),
	}

	return s.dao.Create(ctx, log)
}

// UpdateLog 更新操作日志
func (s *OperationLogService) UpdateLog(ctx context.Context, module model.LogModule, bizID, bizNo string, beforeData, afterData interface{}, logCtx *LogContext) error {
	beforeJSON, _ := json.Marshal(beforeData)
	afterJSON, _ := json.Marshal(afterData)
	diffJSON := s.calculateDiff(beforeData, afterData)

	beforeDataStr := string(beforeJSON)
	afterDataStr := string(afterJSON)

	log := &model.OperationLog{
		Module:        module,
		Action:        model.LogActionUpdate,
		BizID:         bizID,
		BizNo:         bizNo,
		BeforeData:    &beforeDataStr,
		AfterData:     &afterDataStr,
		OperatorID:    logCtx.OperatorID,
		OperatorName:  logCtx.OperatorName,
		IPAddress:     logCtx.IPAddress,
		UserAgent:     logCtx.UserAgent,
		RequestURL:    logCtx.RequestURL,
		RequestMethod: logCtx.RequestMethod,
		Status:        1,
		CreatedAt:     time.Now(),
	}

	if diffJSON != "" {
		log.DiffData = &diffJSON
	}

	return s.dao.Create(ctx, log)
}

// DeleteLog 删除操作日志
func (s *OperationLogService) DeleteLog(ctx context.Context, module model.LogModule, bizID, bizNo string, beforeData interface{}, logCtx *LogContext) error {
	beforeJSON, _ := json.Marshal(beforeData)
	beforeDataStr := string(beforeJSON)

	log := &model.OperationLog{
		Module:        module,
		Action:        model.LogActionDelete,
		BizID:         bizID,
		BizNo:         bizNo,
		BeforeData:    &beforeDataStr,
		OperatorID:    logCtx.OperatorID,
		OperatorName:  logCtx.OperatorName,
		IPAddress:     logCtx.IPAddress,
		UserAgent:     logCtx.UserAgent,
		RequestURL:    logCtx.RequestURL,
		RequestMethod: logCtx.RequestMethod,
		Status:        1,
		CreatedAt:     time.Now(),
	}

	return s.dao.Create(ctx, log)
}

// GetByBizID 根据业务ID查询操作日志
func (s *OperationLogService) GetByBizID(ctx context.Context, module model.LogModule, bizID string) ([]*model.OperationLog, error) {
	return s.dao.GetByBizID(ctx, module, bizID)
}

// List 查询操作日志列表（内部使用）
func (s *OperationLogService) List(ctx context.Context, module model.LogModule, operatorID uint64, page, pageSize int) ([]*model.OperationLog, int64, error) {
	return s.dao.List(ctx, module, operatorID, page, pageSize)
}

// ListWithDTO 查询操作日志列表（返回DTO格式）
func (s *OperationLogService) ListWithDTO(ctx context.Context, module model.LogModule, bizID string, page, pageSize int) ([]dto.OperationLogItem, int64, error) {
	logs, total, err := s.dao.ListByModuleAndBizID(ctx, module, bizID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.OperationLogItem, 0, len(logs))
	for _, log := range logs {
		items = append(items, s.convertToDTO(log))
	}

	return items, total, nil
}

// ListTicketLogs 查询工单相关操作日志（含反馈间接查询，带分页）
func (s *OperationLogService) ListTicketLogs(ctx context.Context, ticketID uint64, page, pageSize int) ([]dto.OperationLogItem, int64, error) {
	logs, total, err := s.dao.ListByTicketLogs(ctx, ticketID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.OperationLogItem, 0, len(logs))
	for _, log := range logs {
		items = append(items, s.convertToDTO(log))
	}

	return items, total, nil
}

// GetDetail 获取日志详情
func (s *OperationLogService) GetDetail(ctx context.Context, logID uint64) (*dto.OperationLogDetailResp, error) {
	log, err := s.dao.GetByID(ctx, logID)
	if err != nil {
		return nil, err
	}

	return s.convertToDetailDTO(log), nil
}

// GetTicketAllLogs 获取工单的所有相关操作日志
func (s *OperationLogService) GetTicketAllLogs(ctx context.Context, ticketID uint64) ([]dto.OperationLogItem, error) {
	logs, err := s.dao.GetTicketAllLogs(ctx, ticketID)
	if err != nil {
		return nil, err
	}

	items := make([]dto.OperationLogItem, 0, len(logs))
	for _, log := range logs {
		items = append(items, s.convertToDTO(log))
	}

	return items, nil
}

// GetTicketLogsByType 根据类型获取工单操作日志
func (s *OperationLogService) GetTicketLogsByType(ctx context.Context, ticketID uint64, logType string) ([]dto.OperationLogItem, error) {
	var modules []model.LogModule

	switch logType {
	case "ticket":
		modules = []model.LogModule{model.LogModuleTicket}
	case "feedback":
		modules = []model.LogModule{model.LogModuleTicketFeedback}
	case "record":
		modules = []model.LogModule{model.LogModuleTicketRecord}
	case "policyholder_link":
		modules = []model.LogModule{model.LogModuleTicketPolicyholderLink}
	case "all":
		modules = []model.LogModule{
			model.LogModuleTicket,
			model.LogModuleTicketFeedback,
			model.LogModuleTicketRecord,
			model.LogModuleTicketPolicyholderLink,
		}
	default:
		modules = []model.LogModule{
			model.LogModuleTicket,
			model.LogModuleTicketFeedback,
			model.LogModuleTicketRecord,
			model.LogModuleTicketPolicyholderLink,
		}
	}

	logs, err := s.dao.GetTicketLogsByModules(ctx, ticketID, modules)
	if err != nil {
		return nil, err
	}

	items := make([]dto.OperationLogItem, 0, len(logs))
	for _, log := range logs {
		items = append(items, s.convertToDTO(log))
	}

	return items, nil
}

// convertToDTO 转换为列表DTO
func (s *OperationLogService) convertToDTO(log *model.OperationLog) dto.OperationLogItem {
	return dto.OperationLogItem{
		LogID:         log.ID,
		Module:        string(log.Module),
		ModuleName:    log.Module.GetModuleName(),
		Action:        int(log.Action),
		ActionName:    s.getDisplayActionName(log),
		BizID:         log.BizID,
		BizNo:         log.BizNo,
		OperatorID:    log.OperatorID,
		OperatorName:  log.OperatorName,
		OperationDesc: s.generateOperationDesc(log),
		BeforeData:    ptrToString(log.BeforeData),
		AfterData:     ptrToString(log.AfterData),
		DiffData:      ptrToString(log.DiffData),
		IPAddress:     log.IPAddress,
		RequestURL:    log.RequestURL,
		CreatedAt:     log.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// getDisplayActionName 获取展示用的操作类型名称
//
//nolint:exhaustive
func (s *OperationLogService) getDisplayActionName(log *model.OperationLog) string {
	switch log.Module {
	case model.LogModuleTicket:
		return s.getTicketDisplayActionName(log)
	case model.LogModuleTicketFeedback:
		return s.getFeedbackDisplayActionName(log)
	case model.LogModuleTicketRecord:
		return s.getTicketRecordDisplayActionName(log)
	case model.LogModuleTicketPolicyholderLink:
		switch log.Action {
		case model.LogActionCreate:
			return "关联投保人"
		case model.LogActionUpdate:
			return "解除关联投保人"
		case model.LogActionDelete:
			return log.Action.GetActionName()
		}
	case model.LogModuleUser, model.LogModuleRole, model.LogModuleDict,
		model.LogModuleDepartment, model.LogModulePermission, model.LogModuleAgentProfile,
		model.LogModuleInternalMsg, model.LogModuleSummaryTmpl, model.LogModuleSummaryField,
		model.LogModuleSlaRule:
		return log.Action.GetActionName()
	}
	return log.Action.GetActionName()
}

func (s *OperationLogService) getTicketDisplayActionName(log *model.OperationLog) string {
	switch log.Action {
	case model.LogActionCreate:
		return actionNameCreateTicket
	case model.LogActionUpdate:
		if name := getTicketActionNameFromURL(log.RequestURL); name != "" {
			return name
		}
		return s.getTicketUpdateActionNameFromLog(log)
	case model.LogActionDelete:
		return actionNameDeleteTicket
	default:
		return actionNameUpdateTicket
	}
}

func getTicketActionNameFromURL(requestURL string) string {
	switch {
	case strings.Contains(requestURL, "/batchAssignV2"):
		return actionNameBatchAssign
	case strings.Contains(requestURL, "/batchAssign"):
		return actionNameBatchAssign
	case strings.Contains(requestURL, "/activate"):
		return actionNameActivateTicket
	case strings.Contains(requestURL, "/close"):
		return actionNameCloseTicket
	case strings.Contains(requestURL, "/suspend"):
		return actionNameSuspendTicket
	case strings.Contains(requestURL, "/unsuspend"):
		return actionNameUnsuspendTicket
	case strings.Contains(requestURL, "/handover"):
		return actionNameHandoverTicket
	case strings.Contains(requestURL, "/assign"):
		return actionNameAssignTicket
	case strings.Contains(requestURL, "/transfer"):
		return actionNameTransferTicket
	case strings.Contains(requestURL, "/resume"):
		return actionNameResumeTicket
	case strings.Contains(requestURL, "/urge"):
		return actionNameUrgeTicket
	default:
		return ""
	}
}

func (s *OperationLogService) getTicketUpdateActionNameFromLog(log *model.OperationLog) string {
	if log.DiffData == nil {
		return actionNameUpdateTicket
	}
	var diff map[string]interface{}
	if err := json.Unmarshal([]byte(*log.DiffData), &diff); err != nil {
		return actionNameUpdateTicket
	}
	return s.getTicketUpdateActionNameFromDiff(diff)
}

func (s *OperationLogService) getTicketUpdateActionNameFromDiff(diff map[string]interface{}) string {
	if _, ok := diff["AssigneeID"]; ok {
		return actionNameAssignTicket
	}
	if suspendDiff, ok := diff["SuspendType"]; ok {
		suspendMap, ok := suspendDiff.(map[string]interface{})
		if !ok {
			return actionNameUnsuspendTicket
		}
		afterSuspend := suspendMap["after"]
		if afterSuspend != nil && afterSuspend != float64(0) {
			return actionNameSuspendTicket
		}
		return actionNameUnsuspendTicket
	}
	statusDiff, ok := diff["Status"]
	if !ok {
		return actionNameUpdateTicket
	}
	statusMap, ok := statusDiff.(map[string]interface{})
	if !ok {
		return actionNameUpdateTicket
	}
	beforeStatus := statusMap["before"]
	afterStatus := statusMap["after"]

	if isLogStatus(afterStatus, model.TicketStatusClosed) {
		return actionNameCloseTicket
	}
	if isLogStatus(afterStatus, model.TicketStatusHandover) {
		return actionNameHandoverTicket
	}
	if isLogStatus(beforeStatus, model.TicketStatusClosed) && isLogStatus(afterStatus, model.TicketStatusPending) {
		return actionNameActivateTicket
	}
	if isLogStatus(beforeStatus, model.TicketStatusPendingAssign) && isLogStatus(afterStatus, model.TicketStatusPending) {
		return actionNameAssignTicket
	}
	if isLogStatus(afterStatus, model.TicketStatusSuspended) {
		return actionNameSuspendTicket
	}
	return actionNameUpdateTicket
}

func (s *OperationLogService) getFeedbackDisplayActionName(log *model.OperationLog) string {
	switch log.Action {
	case model.LogActionCreate:
		return "追加反馈"
	case model.LogActionUpdate:
		return "修改反馈"
	case model.LogActionDelete:
		return "删除反馈"
	default:
		return "操作反馈"
	}
}

func (s *OperationLogService) getTicketRecordDisplayActionName(log *model.OperationLog) string {
	switch log.Action {
	case model.LogActionCreate:
		return s.getTicketRecordCreateActionName(log)
	case model.LogActionUpdate:
		return "编辑工单记录"
	case model.LogActionDelete:
		return "删除工单记录"
	default:
		return "操作工单记录"
	}
}

func (s *OperationLogService) getTicketRecordCreateActionName(log *model.OperationLog) string {
	var afterData map[string]interface{}
	if log.AfterData != nil {
		if err := json.Unmarshal([]byte(*log.AfterData), &afterData); err == nil {
			if rt, ok := afterData["RecordType"]; ok {
				recordTypeName := s.getRecordTypeName(rt)
				if recordTypeName == recordTypeOutboundCall {
					return recordTypeOutboundCall
				}
				if recordTypeName != model.StringUnknown {
					return "添加工单记录"
				}
			}
		}
	}
	return "添加工单记录"
}

// ptrToString 将 *string 转换为 string，nil 时返回空字符串
func ptrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// convertToDetailDTO 转换为详情DTO
func (s *OperationLogService) convertToDetailDTO(log *model.OperationLog) *dto.OperationLogDetailResp {
	var beforeData, afterData, diffData map[string]interface{}
	if log.BeforeData != nil {
		json.Unmarshal([]byte(*log.BeforeData), &beforeData) //nolint:errcheck
	}
	if log.AfterData != nil {
		json.Unmarshal([]byte(*log.AfterData), &afterData) //nolint:errcheck
	}
	if log.DiffData != nil {
		json.Unmarshal([]byte(*log.DiffData), &diffData) //nolint:errcheck
	}

	return &dto.OperationLogDetailResp{
		LogID:         log.ID,
		Module:        string(log.Module),
		ModuleName:    log.Module.GetModuleName(),
		Action:        int(log.Action),
		ActionName:    s.getDisplayActionName(log),
		BizID:         log.BizID,
		BizNo:         log.BizNo,
		OperatorID:    log.OperatorID,
		OperatorName:  log.OperatorName,
		OperationDesc: s.generateOperationDesc(log),
		BeforeData:    beforeData,
		AfterData:     afterData,
		DiffData:      diffData,
		IPAddress:     log.IPAddress,
		UserAgent:     log.UserAgent,
		RequestURL:    log.RequestURL,
		RequestMethod: log.RequestMethod,
		ExecuteTime:   log.ExecuteTime,
		Status:        log.Status,
		ErrorMsg:      log.ErrorMsg,
		CreatedAt:     log.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// generateOperationDesc 生成操作描述
//
//nolint:exhaustive
func (s *OperationLogService) generateOperationDesc(log *model.OperationLog) string {
	// 根据模块和操作类型生成描述
	switch log.Module {
	case model.LogModuleTicket:
		return s.generateTicketOperationDesc(log)
	case model.LogModuleTicketFeedback:
		return s.generateFeedbackOperationDesc(log)
	case model.LogModuleTicketRecord:
		return s.generateTicketRecordOperationDesc(log)
	case model.LogModuleTicketPolicyholderLink:
		return s.generateModuleOperationDesc(log, "工单关联投保人")
	case model.LogModuleSlaRule:
		return s.generateModuleOperationDesc(log, log.Module.GetModuleName())
	case model.LogModuleUser:
		return s.generateModuleOperationDesc(log, "用户")
	case model.LogModuleRole:
		return s.generateModuleOperationDesc(log, "角色")
	case model.LogModuleDict:
		return s.generateModuleOperationDesc(log, "字典")
	case model.LogModuleDepartment:
		return s.generateModuleOperationDesc(log, "部门")
	case model.LogModulePermission:
		return s.generateModuleOperationDesc(log, "权限")
	case model.LogModuleAgentProfile:
		return s.generateModuleOperationDesc(log, "坐席档案")
	case model.LogModuleInternalMsg:
		return s.generateModuleOperationDesc(log, "站内消息")
	case model.LogModuleSummaryTmpl:
		return s.generateModuleOperationDesc(log, "服务小结模板")
	case model.LogModuleSummaryField:
		return s.generateModuleOperationDesc(log, "服务小结字段")
	default:
		return log.Action.GetActionName() + "数据"
	}
}

// generateModuleOperationDesc 生成通用模块操作描述
func (s *OperationLogService) generateModuleOperationDesc(log *model.OperationLog, moduleName string) string {
	switch log.Action {
	case model.LogActionCreate:
		return "创建" + moduleName
	case model.LogActionUpdate:
		return "修改" + moduleName
	case model.LogActionDelete:
		return "删除" + moduleName
	default:
		return "操作" + moduleName
	}
}

// generateTicketOperationDesc 生成工单操作描述
func (s *OperationLogService) generateTicketOperationDesc(log *model.OperationLog) string {
	switch log.Action {
	case model.LogActionCreate:
		return s.generateTicketCreateDesc(log)
	case model.LogActionUpdate:
		return s.generateTicketUpdateDesc(log)
	case model.LogActionDelete:
		return "删除工单"
	default:
		return "操作工单"
	}
}

// generateTicketCreateDesc 生成创建工单描述
//
//nolint:mnd
func (s *OperationLogService) generateTicketCreateDesc(log *model.OperationLog) string {
	// 解析after_data获取创建详情
	var afterData map[string]interface{}
	if log.AfterData != nil {
		if err := json.Unmarshal([]byte(*log.AfterData), &afterData); err == nil {
			// 根据来源显示不同描述
			if source, ok := afterData["Source"]; ok {
				switch source {
				case float64(1), "1":
					return "一线工作台升级"
				case float64(2), "2":
					return "系统创建工单"
				case float64(3), "3":
					return "手动创建工单"
				}
			}
		}
	}
	return "创建工单"
}

// generateTicketUpdateDesc 生成工单更新描述
func (s *OperationLogService) generateTicketUpdateDesc(log *model.OperationLog) string {
	if log.DiffData == nil {
		return "修改工单"
	}
	var diff map[string]interface{}
	if err := json.Unmarshal([]byte(*log.DiffData), &diff); err != nil {
		return "修改工单"
	}
	return s.generateTicketUpdateDescFromDiff(diff, log)
}

func (s *OperationLogService) generateTicketUpdateDescFromDiff(diff map[string]interface{}, log *model.OperationLog) string {
	if _, ok := diff["AssigneeID"]; ok {
		return s.generateAssigneeUpdateDesc(diff)
	}
	if _, ok := diff["SuspendType"]; ok {
		return s.generateSuspendUpdateDesc(diff)
	}
	if _, ok := diff["Status"]; ok {
		return s.generateStatusUpdateDesc(diff, log)
	}
	return s.generateFieldChangesDesc(diff)
}

func (s *OperationLogService) generateAssigneeUpdateDesc(diff map[string]interface{}) string {
	assigneeDiff, ok := diff["AssigneeID"]
	if !ok {
		return actionNameAssignTicket
	}
	assigneeMap, ok := assigneeDiff.(map[string]interface{})
	if !ok {
		return actionNameAssignTicket
	}
	afterAssignee := assigneeMap["after"]
	if afterAssignee != nil && afterAssignee != "" {
		return fmt.Sprintf("工单分配坐席：%v", afterAssignee)
	}
	return actionNameAssignTicket
}

func (s *OperationLogService) generateSuspendUpdateDesc(diff map[string]interface{}) string {
	suspendDiff, ok := diff["SuspendType"]
	if !ok {
		return actionNameUnsuspendTicket
	}
	suspendMap, ok := suspendDiff.(map[string]interface{})
	if !ok {
		return actionNameUnsuspendTicket
	}
	afterSuspend := suspendMap["after"]
	if afterSuspend != nil && afterSuspend != float64(0) {
		suspendReason := pickLogDiffAfterString(diff, "SuspendReason")
		suspendTypeName := s.getSuspendTypeName(afterSuspend)
		if suspendReason != "" {
			return fmt.Sprintf("挂起类型：%s\n挂起原因：%s", suspendTypeName, suspendReason)
		}
		return fmt.Sprintf("挂起类型：%s", suspendTypeName)
	}
	return actionNameUnsuspendTicket
}

func (s *OperationLogService) generateStatusUpdateDesc(diff map[string]interface{}, log *model.OperationLog) string {
	statusDiff, ok := diff["Status"]
	if !ok {
		return "修改工单状态"
	}
	statusMap, ok := statusDiff.(map[string]interface{})
	if !ok {
		return "修改工单状态"
	}
	beforeStatus := statusMap["before"]
	afterStatus := statusMap["after"]

	if isLogStatus(afterStatus, model.TicketStatusClosed) {
		return s.generateTicketCloseDesc(log)
	}
	if isLogStatus(beforeStatus, model.TicketStatusPendingAssign) && isLogStatus(afterStatus, model.TicketStatusPending) {
		return actionNameAssignTicket
	}
	if isLogStatus(afterStatus, model.TicketStatusHandover) {
		return s.generateHandoverStatusDesc(diff)
	}
	if isLogStatus(beforeStatus, model.TicketStatusClosed) && isLogStatus(afterStatus, model.TicketStatusPending) {
		return s.generateActivateStatusDesc(diff)
	}
	return fmt.Sprintf("工单状态变更：%v → %v", s.getStatusName(beforeStatus), s.getStatusName(afterStatus))
}

func (s *OperationLogService) generateHandoverStatusDesc(diff map[string]interface{}) string {
	handoverReason := pickLogDiffAfterString(diff, "HandoverReason")
	if handoverReason != "" {
		return "交接原因：" + handoverReason
	}
	return ""
}

func (s *OperationLogService) generateActivateStatusDesc(diff map[string]interface{}) string {
	activateRemark := pickLogDiffAfterString(diff, "ActivateRemark")
	if activateRemark != "" {
		return "激活备注：" + activateRemark
	}
	return ""
}

func isLogStatus(status interface{}, expected model.TicketStatus) bool {
	expectedInt := int(expected)
	if f, ok := status.(float64); ok {
		return int(f) == expectedInt
	}
	if str, ok := status.(string); ok {
		return str == strconv.Itoa(expectedInt)
	}
	return false
}

// generateFieldChangesDesc 生成字段变更描述
func (s *OperationLogService) generateFieldChangesDesc(diff map[string]interface{}) string {
	// 需要跳过的审计字段
	skipFields := map[string]bool{
		"CreatedAt":  true,
		"UpdatedAt":  true,
		"CreatedBy":  true,
		"UpdatedBy":  true,
		"DeletedAt":  true,
		"AuditModel": true,
		"ID":         true,
	}

	changes := []string{}

	// 检查是否修改了一级分类或二级分类
	_, hasCategory1 := diff["Category1"]
	_, hasCategory2 := diff["Category2"]

	if hasCategory1 || hasCategory2 {
		// 修改了服务分类，直接展示"修改了服务分类"
		changes = append(changes, "修改了服务分类")
		// 标记为已处理
		skipFields["Category1"] = true
		skipFields["Category2"] = true
	}

	for fieldName, fieldDiff := range diff {
		// 跳过审计字段和已处理的分类字段
		if skipFields[fieldName] {
			continue
		}

		fieldMap, ok := fieldDiff.(map[string]interface{})
		if !ok {
			continue
		}
		beforeVal := fieldMap["before"]
		afterVal := fieldMap["after"]

		// 获取字段中文名
		fieldCN := s.getFieldChineseName(fieldName)

		// 格式化值
		beforeStr := s.formatFieldValue(fieldName, beforeVal)
		afterStr := s.formatFieldValue(fieldName, afterVal)

		if beforeStr != "" && afterStr != "" {
			changes = append(changes, fmt.Sprintf("%s：%s 改为了 %s", fieldCN, beforeStr, afterStr))
		} else if afterStr != "" {
			changes = append(changes, fmt.Sprintf("%s：%s", fieldCN, afterStr))
		} else {
			changes = append(changes, fmt.Sprintf("修改了%s", fieldCN))
		}
	}

	if len(changes) > 0 {
		return strings.Join(changes, "\n")
	}
	return "修改工单信息"
}

// getFieldChineseName 获取字段中文名
func (s *OperationLogService) getFieldChineseName(fieldName string) string {
	fieldNameMap := map[string]string{
		"Title":             "工单标题",
		"Description":       "工单描述",
		"Priority":          "优先级",
		"PriorityLevel":     "优先级",
		"CategoryID":        "工单分类",
		"Category1":         "一级分类",
		"Category2":         "二级分类",
		"ServiceCategoryID": "服务分类",
		"AssigneeID":        "处理人",
		"CustomerID":        "客户",
		"ContactPhone":      "联系电话",
		"ContactEmail":      "联系邮箱",
		"Source":            "来源",
		"Remark":            "人工记录",
		"SuspendType":       "挂起类型",
		"SuspendReason":     "挂起原因",
		"HandoverReason":    "交接原因",
		"ActivateRemark":    "激活备注",
		"CloseReason":       "关闭原因",
		"CloseTime":         "关闭时间",
		"Satisfaction":      "满意度",
		"Status":            "状态",
	}
	if name, ok := fieldNameMap[fieldName]; ok {
		return name
	}
	return fieldName
}

// formatFieldValue 格式化字段值
//
//nolint:mnd
func (s *OperationLogService) formatFieldValue(fieldName string, value interface{}) string {
	if value == nil {
		return ""
	}

	// 工单优先级（PriorityLevel）
	if fieldName == "PriorityLevel" {
		switch value {
		case float64(1), "1":
			return priorityLevelNameNormal
		case float64(2), "2":
			return priorityLevelNameUrgent
		case float64(3), "3":
			return priorityLevelNameCritical
		}
	}

	// 优先级（Priority）
	if fieldName == "Priority" {
		switch value {
		case float64(1), "1":
			return "低"
		case float64(2), "2":
			return "中"
		case float64(3), "3":
			return "高"
		case float64(4), "4":
			return "紧急"
		}
	}

	// 来源
	if fieldName == "Source" {
		switch value {
		case float64(1), "1":
			return "一线工作台"
		case float64(2), "2":
			return "系统"
		case float64(3), "3":
			return "手动"
		}
	}

	return fmt.Sprintf("%v", value)
}

// generateTicketCloseDesc 生成完结工单描述
func (s *OperationLogService) generateTicketCloseDesc(log *model.OperationLog) string {
	closeReason, closeTime, satisfaction := s.extractTicketCloseInfo(log)

	var lines []string
	if closeReason != "" {
		lines = append(lines, "关闭原因："+closeReason)
	}
	if closeTime != "" {
		lines = append(lines, "关闭时间："+closeTime)
	}
	if satisfaction > 0 {
		lines = append(lines, fmt.Sprintf("满意度：%d星", satisfaction))
	}
	return strings.Join(lines, "\n")
}

func (s *OperationLogService) extractTicketCloseInfo(log *model.OperationLog) (closeReason, closeTime string, satisfaction int) {
	var afterData map[string]interface{}
	if log.AfterData != nil {
		if err := json.Unmarshal([]byte(*log.AfterData), &afterData); err == nil {
			closeReason = pickLogStringField(afterData, "close_reason", "CloseReason")
			closeTime = pickLogStringField(afterData, "close_time", "CloseTime")
			satisfaction = pickLogIntField(afterData, "satisfaction", "Satisfaction")
		}
	}

	if closeReason != "" && closeTime != "" && satisfaction > 0 {
		return closeReason, closeTime, satisfaction
	}

	var diff map[string]interface{}
	if log.DiffData != nil {
		if err := json.Unmarshal([]byte(*log.DiffData), &diff); err == nil {
			if closeReason == "" {
				closeReason = pickLogDiffAfterString(diff, "CloseReason", "close_reason")
			}
			if closeTime == "" {
				closeTime = pickLogDiffAfterString(diff, "CloseTime", "close_time")
			}
			if satisfaction == 0 {
				satisfaction = pickLogDiffAfterInt(diff, "Satisfaction", "satisfaction")
			}
		}
	}
	return closeReason, closeTime, satisfaction
}

func formatLogStringValue(v interface{}) string {
	s := strings.TrimSpace(fmt.Sprintf("%v", v))
	if s == "" || s == logNilString {
		return ""
	}
	return s
}

func pickLogStringField(data map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		v, ok := data[key]
		if !ok || v == nil {
			continue
		}
		if s := formatLogStringValue(v); s != "" {
			return s
		}
	}
	return ""
}

func pickLogIntField(data map[string]interface{}, keys ...string) int {
	for _, key := range keys {
		v, ok := data[key]
		if !ok || v == nil {
			continue
		}
		switch n := v.(type) {
		case float64:
			return int(n)
		case int:
			return n
		case string:
			i, err := strconv.Atoi(strings.TrimSpace(n))
			if err == nil {
				return i
			}
		}
	}
	return 0
}

func pickLogDiffAfterString(diff map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		fieldDiff, ok := diff[key]
		if !ok {
			continue
		}
		fieldMap, ok := fieldDiff.(map[string]interface{})
		if !ok {
			continue
		}
		if after, ok := fieldMap["after"]; ok && after != nil {
			if s := formatLogStringValue(after); s != "" {
				return s
			}
		}
	}
	return ""
}

func pickLogDiffAfterInt(diff map[string]interface{}, keys ...string) int {
	for _, key := range keys {
		fieldDiff, ok := diff[key]
		if !ok {
			continue
		}
		fieldMap, ok := fieldDiff.(map[string]interface{})
		if !ok {
			continue
		}
		if after, ok := fieldMap["after"]; ok && after != nil {
			switch n := after.(type) {
			case float64:
				return int(n)
			case int:
				return n
			}
		}
	}
	return 0
}

// getSuspendTypeName 获取挂起类型名称
//
//nolint:mnd
func (s *OperationLogService) getSuspendTypeName(suspendType interface{}) string {
	switch suspendType {
	case float64(1), "1":
		return "常规挂起"
	case float64(2), "2":
		return "保司/系统异常挂起"
	default:
		return "其他"
	}
}

// getStatusName 获取状态名称
//
//nolint:mnd
func (s *OperationLogService) getStatusName(status interface{}) string {
	switch status {
	case float64(1), "1":
		return "待分配"
	case float64(2), "2":
		return "待处理"
	case float64(3), "3":
		return "处理中"
	case float64(4), "4":
		return "已挂起"
	case float64(5), "5":
		return "已关闭"
	case float64(6), "6":
		return "待交接"
	default:
		return model.StringUnknown
	}
}

// generateFeedbackOperationDesc 生成反馈操作描述
func (s *OperationLogService) generateFeedbackOperationDesc(log *model.OperationLog) string {
	switch log.Action {
	case model.LogActionCreate:
		return "追加反馈"
	case model.LogActionUpdate:
		return "修改反馈"
	case model.LogActionDelete:
		return "删除反馈"
	default:
		return "操作反馈"
	}
}

// generateTicketRecordOperationDesc 生成工单记录操作描述
func (s *OperationLogService) generateTicketRecordOperationDesc(log *model.OperationLog) string {
	switch log.Action {
	case model.LogActionCreate:
		return s.generateTicketRecordCreateDesc(log)
	case model.LogActionUpdate:
		return s.generateTicketRecordUpdateDesc(log)
	case model.LogActionDelete:
		return "删除工单记录"
	default:
		return "操作工单记录"
	}
}

// generateTicketRecordCreateDesc 生成创建工单记录描述
//
//nolint:mnd
func (s *OperationLogService) generateTicketRecordCreateDesc(log *model.OperationLog) string {
	// 解析after_data获取记录详情
	var afterData map[string]interface{}
	if log.AfterData != nil {
		if err := json.Unmarshal([]byte(*log.AfterData), &afterData); err == nil {
			recordType := ""
			if rt, ok := afterData["RecordType"]; ok {
				switch rt {
				case float64(1), "1":
					recordType = "手动记录"
				case float64(2), "2":
					recordType = "上传录音"
				case float64(3), "3":
					recordType = recordTypeOutboundCall
				}
			}
			if recordType != "" {
				// 外呼单独展示，其他显示"添加服务记录"
				if recordType == recordTypeOutboundCall {
					return "外呼"
				}
				return fmt.Sprintf("添加工单记录\n类型：%s", recordType)
			}
		}
	}
	return "外呼/保存记录"
}

// generateTicketRecordUpdateDesc 生成更新工单记录描述
func (s *OperationLogService) generateTicketRecordUpdateDesc(log *model.OperationLog) string {
	// 解析diff_data获取变更详情
	var diff map[string]interface{}
	if log.DiffData != nil {
		if err := json.Unmarshal([]byte(*log.DiffData), &diff); err == nil {
			// 检查是否有服务分类变更
			if categoryDiff, ok := diff["ServiceCategoryID"]; ok {
				categoryMap, _ := categoryDiff.(map[string]interface{})
				beforeCategory := categoryMap["before"]
				afterCategory := categoryMap["after"]
				return fmt.Sprintf("编辑服务分类\n变更为：%v → %v", beforeCategory, afterCategory)
			}

			// 检查记录类型变更
			if typeDiff, ok := diff["RecordType"]; ok {
				typeMap, _ := typeDiff.(map[string]interface{})
				beforeType := typeMap["before"]
				afterType := typeMap["after"]
				beforeTypeName := s.getRecordTypeName(beforeType)
				afterTypeName := s.getRecordTypeName(afterType)
				return fmt.Sprintf("编辑工单记录\n变更为：%s → %s", beforeTypeName, afterTypeName)
			}

			// 检查 Remark 变更
			if remarkDiff, ok := diff["Remark"]; ok {
				remarkMap, _ := remarkDiff.(map[string]interface{})
				beforeRemark := remarkMap["before"]
				afterRemark := remarkMap["after"]
				beforeStr := formatLogStringValue(beforeRemark)
				afterStr := formatLogStringValue(afterRemark)
				if beforeStr == "" {
					return fmt.Sprintf("编辑工单记录\n人工记录：%s", afterStr)
				}
				return fmt.Sprintf("编辑工单记录\n人工记录：%s 改为了 %s", beforeStr, afterStr)
			}

			// 其他字段变更
			changes := []string{}
			for field := range diff {
				switch field {
				case "Duration":
					changes = append(changes, "通话时长")
				case "RecordingURL":
					changes = append(changes, "录音文件")
				}
			}
			if len(changes) > 0 {
				return fmt.Sprintf("编辑工单记录\n变更为：%s", strings.Join(changes, "、"))
			}
			return "编辑服务记录"
		}
	}
	return "修改工单记录"
}

// getRecordTypeName 获取记录类型名称
//
//nolint:mnd
func (s *OperationLogService) getRecordTypeName(recordType interface{}) string {
	switch recordType {
	case float64(1), "1":
		return "手动记录"
	case float64(2), "2":
		return "上传录音"
	case float64(3), "3":
		return "外呼"
	default:
		return model.StringUnknown
	}
}

// calculateDiff 计算数据差异
func (s *OperationLogService) calculateDiff(before, after interface{}) string {
	if before == nil || after == nil {
		return ""
	}

	beforeVal := reflect.ValueOf(before)
	afterVal := reflect.ValueOf(after)

	// 处理指针类型
	if beforeVal.Kind() == reflect.Ptr {
		beforeVal = beforeVal.Elem()
	}
	if afterVal.Kind() == reflect.Ptr {
		afterVal = afterVal.Elem()
	}

	// 如果不是结构体，直接返回空
	if beforeVal.Kind() != reflect.Struct || afterVal.Kind() != reflect.Struct {
		return ""
	}

	diff := make(map[string]interface{})
	beforeType := beforeVal.Type()

	// 需要跳过的审计字段
	skipFields := map[string]bool{
		"CreatedAt":  true,
		"UpdatedAt":  true,
		"CreatedBy":  true,
		"UpdatedBy":  true,
		"DeletedAt":  true,
		"AuditModel": true,
	}

	for i := 0; i < beforeVal.NumField(); i++ {
		field := beforeType.Field(i)
		beforeFieldVal := beforeVal.Field(i)
		afterFieldVal := afterVal.Field(i)

		// 跳过未导出的字段
		if !beforeFieldVal.CanInterface() {
			continue
		}

		// 跳过审计字段
		if skipFields[field.Name] {
			continue
		}

		// 跳过嵌套的 AuditModel 结构体
		if field.Type.Kind() == reflect.Struct && field.Name == "AuditModel" {
			continue
		}

		// 比较字段值
		if !reflect.DeepEqual(beforeFieldVal.Interface(), afterFieldVal.Interface()) {
			diff[field.Name] = map[string]interface{}{
				"before": beforeFieldVal.Interface(),
				"after":  afterFieldVal.Interface(),
			}
		}
	}

	diffJSON, _ := json.Marshal(diff)
	return string(diffJSON)
}

// ==================== GORM Hook 实现 ====================

// DBWithLogContext 带日志上下文的DB包装器
type DBWithLogContext struct {
	*gorm.DB
	logService *OperationLogService
	logCtx     *LogContext
}

// NewDBWithLogContext 创建带日志上下文的DB
func NewDBWithLogContext(db *gorm.DB, logService *OperationLogService, logCtx *LogContext) *DBWithLogContext {
	return &DBWithLogContext{
		DB:         db,
		logService: logService,
		logCtx:     logCtx,
	}
}

// CreateWithLog 创建并记录日志
func (d *DBWithLogContext) CreateWithLog(value interface{}, module model.LogModule, bizIDField, bizNoField string) error {
	return d.Transaction(func(tx *gorm.DB) error {
		// 先创建数据
		if err := tx.Create(value).Error; err != nil {
			return err
		}

		// 获取业务ID和编号
		bizID := getFieldValue(value, bizIDField)
		bizNo := getFieldValue(value, bizNoField)

		// 异步记录日志（不阻塞主流程）
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) //nolint:mnd
			defer cancel()

			d.logService.CreateLog(ctx, module, model.LogActionCreate, bizID, bizNo, value, d.logCtx) //nolint:errcheck
		}()

		return nil
	})
}

// UpdateWithLog 更新并记录日志
func (d *DBWithLogContext) UpdateWithLog(value interface{}, module model.LogModule, bizIDField, bizNoField string, beforeData interface{}) error {
	return d.Transaction(func(tx *gorm.DB) error {
		// 先更新数据
		if err := tx.Save(value).Error; err != nil {
			return err
		}

		// 获取业务ID和编号
		bizID := getFieldValue(value, bizIDField)
		bizNo := getFieldValue(value, bizNoField)

		// 异步记录日志
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) //nolint:mnd
			defer cancel()

			d.logService.UpdateLog(ctx, module, bizID, bizNo, beforeData, value, d.logCtx) //nolint:errcheck
		}()

		return nil
	})
}

// DeleteWithLog 删除并记录日志
func (d *DBWithLogContext) DeleteWithLog(value interface{}, module model.LogModule, bizID, bizNo string, beforeData interface{}) error {
	return d.Transaction(func(tx *gorm.DB) error {
		// 先删除数据
		if err := tx.Delete(value).Error; err != nil {
			return err
		}

		// 异步记录日志
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) //nolint:mnd
			defer cancel()

			d.logService.DeleteLog(ctx, module, bizID, bizNo, beforeData, d.logCtx) //nolint:errcheck
		}()

		return nil
	})
}

// getFieldValue 通过反射获取字段值
func getFieldValue(obj interface{}, fieldName string) string {
	if fieldName == "" {
		return ""
	}

	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	field := val.FieldByName(fieldName)
	if !field.IsValid() {
		return ""
	}

	return reflect.ValueOf(field.Interface()).String()
}
