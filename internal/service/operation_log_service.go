package service

import (
	"context"
	"encoding/json"
	"reflect"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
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

	log := &model.OperationLog{
		Module:        module,
		Action:        action,
		BizID:         bizID,
		BizNo:         bizNo,
		AfterData:     string(afterJSON),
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

	log := &model.OperationLog{
		Module:        module,
		Action:        model.LogActionUpdate,
		BizID:         bizID,
		BizNo:         bizNo,
		BeforeData:    string(beforeJSON),
		AfterData:     string(afterJSON),
		DiffData:      diffJSON,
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

// DeleteLog 删除操作日志
func (s *OperationLogService) DeleteLog(ctx context.Context, module model.LogModule, bizID, bizNo string, beforeData interface{}, logCtx *LogContext) error {
	beforeJSON, _ := json.Marshal(beforeData)

	log := &model.OperationLog{
		Module:        module,
		Action:        model.LogActionDelete,
		BizID:         bizID,
		BizNo:         bizNo,
		BeforeData:    string(beforeJSON),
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

// GetDetail 获取日志详情
func (s *OperationLogService) GetDetail(ctx context.Context, logID uint64) (*dto.OperationLogDetailResp, error) {
	log, err := s.dao.GetByID(ctx, logID)
	if err != nil {
		return nil, err
	}

	return s.convertToDetailDTO(log), nil
}

// convertToDTO 转换为列表DTO
func (s *OperationLogService) convertToDTO(log *model.OperationLog) dto.OperationLogItem {
	return dto.OperationLogItem{
		LogID:         log.ID,
		Module:        string(log.Module),
		ModuleName:    log.Module.GetModuleName(),
		Action:        int(log.Action),
		ActionName:    log.Action.GetActionName(),
		BizID:         log.BizID,
		BizNo:         log.BizNo,
		OperatorID:    log.OperatorID,
		OperatorName:  log.OperatorName,
		OperationDesc: s.generateOperationDesc(log),
		BeforeData:    log.BeforeData,
		AfterData:     log.AfterData,
		DiffData:      log.DiffData,
		IPAddress:     log.IPAddress,
		RequestURL:    log.RequestURL,
		CreatedAt:     log.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

// convertToDetailDTO 转换为详情DTO
func (s *OperationLogService) convertToDetailDTO(log *model.OperationLog) *dto.OperationLogDetailResp {
	var beforeData, afterData, diffData map[string]interface{}
	json.Unmarshal([]byte(log.BeforeData), &beforeData) //nolint:errcheck
	json.Unmarshal([]byte(log.AfterData), &afterData)   //nolint:errcheck
	json.Unmarshal([]byte(log.DiffData), &diffData)     //nolint:errcheck

	return &dto.OperationLogDetailResp{
		LogID:         log.ID,
		Module:        string(log.Module),
		ModuleName:    log.Module.GetModuleName(),
		Action:        int(log.Action),
		ActionName:    log.Action.GetActionName(),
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
func (s *OperationLogService) generateOperationDesc(log *model.OperationLog) string {
	// 根据模块和操作类型生成描述
	//nolint:exhaustive
	switch log.Module {
	case model.LogModuleTicket:
		return s.generateTicketOperationDesc(log)
	case model.LogModuleTicketFeedback:
		return s.generateFeedbackOperationDesc(log)
	case model.LogModuleTicketRecord:
		return s.generateTicketRecordOperationDesc(log)
	default:
		return log.Action.GetActionName() + "数据"
	}
}

// generateTicketOperationDesc 生成工单操作描述
func (s *OperationLogService) generateTicketOperationDesc(log *model.OperationLog) string {
	switch log.Action {
	case model.LogActionCreate:
		return "创建工单"
	case model.LogActionUpdate:
		// 解析diff_data获取具体变更内容
		var diff map[string]interface{}
		if err := json.Unmarshal([]byte(log.DiffData), &diff); err == nil {
			// 根据变更字段生成描述
			if _, ok := diff["Status"]; ok {
				return "修改工单状态"
			}
			if _, ok := diff["AssigneeID"]; ok {
				return "分配工单"
			}
			if _, ok := diff["SuspendType"]; ok {
				return "挂起工单"
			}
			return "修改工单信息"
		}
		return "修改工单"
	case model.LogActionDelete:
		return "删除工单"
	default:
		return "操作工单"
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
		return "保存工单记录"
	case model.LogActionUpdate:
		return "修改工单记录"
	case model.LogActionDelete:
		return "删除工单记录"
	default:
		return "操作工单记录"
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

	for i := 0; i < beforeVal.NumField(); i++ {
		field := beforeType.Field(i)
		beforeFieldVal := beforeVal.Field(i)
		afterFieldVal := afterVal.Field(i)

		// 跳过未导出的字段
		if !beforeFieldVal.CanInterface() {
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
