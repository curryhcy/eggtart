package gormplugin

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/model"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// LogContextKey 日志上下文在 context 中的 key
type LogContextKey struct{}

// LogContext 日志上下文信息
type LogContext struct {
	OperatorID    uint64
	OperatorName  string
	IPAddress     string
	UserAgent     string
	RequestURL    string
	RequestMethod string
}

// OperationLogPlugin GORM 操作日志插件
type OperationLogPlugin struct {
	logChan       chan *model.OperationLog
	batchSize     int
	flushInterval time.Duration
	wg            sync.WaitGroup
	stopChan      chan struct{}
}

// NewOperationLogPlugin 创建操作日志插件
//
//nolint:mnd
func NewOperationLogPlugin() *OperationLogPlugin {
	plugin := &OperationLogPlugin{
		logChan:       make(chan *model.OperationLog, 1000),
		batchSize:     100,
		flushInterval: 5 * time.Second,
		stopChan:      make(chan struct{}),
	}

	// 启动异步消费协程
	plugin.wg.Add(1)
	go plugin.consume()

	return plugin
}

// Name 插件名称
func (p *OperationLogPlugin) Name() string {
	return "operation_log_plugin"
}

// Initialize 初始化插件
func (p *OperationLogPlugin) Initialize(db *gorm.DB) error {
	// 注册回调函数
	if err := db.Callback().Create().After("gorm:create").Register("operation_log:create", p.afterCreate); err != nil {
		return fmt.Errorf("register create callback failed: %w", err)
	}
	if err := db.Callback().Update().After("gorm:update").Register("operation_log:update", p.afterUpdate); err != nil {
		return fmt.Errorf("register update callback failed: %w", err)
	}
	if err := db.Callback().Delete().After("gorm:delete").Register("operation_log:delete", p.afterDelete); err != nil {
		return fmt.Errorf("register delete callback failed: %w", err)
	}

	return nil
}

// Close 关闭插件
func (p *OperationLogPlugin) Close() {
	close(p.stopChan)
	p.wg.Wait()
	close(p.logChan)
}

// afterCreate 创建后回调
func (p *OperationLogPlugin) afterCreate(db *gorm.DB) {
	log.Debug().Str("table", db.Statement.Table).Err(db.Error).Msg("operation_log afterCreate")

	if db.Error != nil {
		log.Debug().Msg("operation_log afterCreate skipped: db.Error != nil")
		return
	}

	// 检查是否是操作日志表本身，避免循环记录
	if p.isOperationLogTable(db.Statement.Table) {
		log.Debug().Msg("operation_log afterCreate skipped: operation_log table")
		return
	}

	logCtx := p.getLogContext(db.Statement.Context)
	if logCtx == nil {
		log.Debug().Msg("operation_log afterCreate skipped: logCtx nil")
		return
	}
	log.Debug().Str("operator_name", logCtx.OperatorName).Msg("operation_log afterCreate logCtx ok")

	// 获取可日志记录的模型（增强类型处理）
	// 优先使用 Model（Create/Update/Save 操作），其次使用 Dest（Find 操作）
	log.Debug().
		Bool("model_nil", db.Statement.Model == nil).
		Bool("dest_nil", db.Statement.Dest == nil).
		Msg("operation_log afterCreate check source")

	var target interface{}
	if db.Statement.Model != nil {
		target = db.Statement.Model
		log.Debug().Str("source", "Model").Msg("operation_log afterCreate use source")
	} else {
		target = db.Statement.Dest
		log.Debug().Str("source", "Dest").Msg("operation_log afterCreate use source")
	}

	loggables := p.extractLoggables(target)
	log.Debug().Int("loggables_count", len(loggables)).Msg("operation_log afterCreate extractLoggables")

	if len(loggables) == 0 {
		log.Debug().Msg("operation_log afterCreate skipped: no loggables found")
		return
	}

	for _, loggable := range loggables {
		log.Debug().
			Str("biz_id", loggable.GetBizID()).
			Str("module", string(loggable.GetModule())).
			Msg("operation_log afterCreate createLog")
		p.createLog(loggable, logCtx, model.LogActionCreate, "")
	}

	log.Debug().Msg("operation_log afterCreate completed")
}

// extractLoggables 从 Dest 中提取 Loggable 对象
func (p *OperationLogPlugin) extractLoggables(dest interface{}) []model.Loggable {
	log.Debug().Str("dest_type", fmt.Sprintf("%T", dest)).Msg("operation_log extractLoggables")
	if dest == nil {
		log.Debug().Msg("operation_log extractLoggables: dest nil")
		return nil
	}

	destVal := reflect.ValueOf(dest)
	log.Debug().Str("dest_kind", destVal.Kind().String()).Msg("operation_log extractLoggables kind")

	// 首先尝试直接对原始值（指针）进行类型断言
	// 因为 Loggable 接口的方法通常是指针接收者
	if l, ok := dest.(model.Loggable); ok {
		log.Debug().Msg("operation_log extractLoggables: direct assert ok")
		return []model.Loggable{l}
	}

	// 处理多层指针（如 **Ticket）
	for destVal.Kind() == reflect.Ptr {
		if destVal.IsNil() {
			log.Debug().Msg("operation_log extractLoggables: pointer nil")
			return nil
		}
		destVal = destVal.Elem()
		log.Debug().Str("deref_kind", destVal.Kind().String()).Msg("operation_log extractLoggables deref")

		// 每解引用一层后尝试断言（指针接收者方法）
		if destVal.CanInterface() {
			if l, ok := destVal.Interface().(model.Loggable); ok {
				log.Debug().Msg("operation_log extractLoggables: deref assert ok")
				return []model.Loggable{l}
			}
		}
	}

	// 处理切片类型
	if destVal.Kind() == reflect.Slice {
		log.Debug().Int("slice_len", destVal.Len()).Msg("operation_log extractLoggables slice")
		var loggables []model.Loggable
		for i := 0; i < destVal.Len(); i++ {
			elem := destVal.Index(i)
			if elem.CanInterface() {
				// 尝试直接类型断言（指针）
				if l, ok := elem.Interface().(model.Loggable); ok {
					loggables = append(loggables, l)
					continue
				}
				// 如果元素是指针，解引用为值后再尝试
				if elem.Kind() == reflect.Ptr && !elem.IsNil() {
					elemVal := elem.Elem()
					if elemVal.CanInterface() {
						if l, ok := elemVal.Interface().(model.Loggable); ok {
							loggables = append(loggables, l)
						}
					}
				}
			}
		}
		return loggables
	}

	// 最后尝试对值类型断言（值接收者方法）
	if destVal.CanInterface() {
		log.Debug().Msg("operation_log extractLoggables: try value assert")
		if l, ok := destVal.Interface().(model.Loggable); ok {
			log.Debug().Msg("operation_log extractLoggables: value assert ok")
			return []model.Loggable{l}
		}
		log.Debug().Str("iface_type", fmt.Sprintf("%T", destVal.Interface())).Msg("operation_log extractLoggables: assert failed")
	}

	log.Debug().Msg("operation_log extractLoggables: no Loggable")
	return nil
}

// createLog 创建日志记录
func (p *OperationLogPlugin) createLog(loggable model.Loggable, logCtx *LogContext, action model.LogAction, beforeData string) {
	afterJSON, _ := json.Marshal(loggable)
	afterData := string(afterJSON)

	log := &model.OperationLog{
		Module:        loggable.GetModule(),
		Action:        action,
		BizID:         loggable.GetBizID(),
		BizNo:         loggable.GetBizNo(),
		AfterData:     &afterData,
		OperatorID:    logCtx.OperatorID,
		OperatorName:  logCtx.OperatorName,
		IPAddress:     logCtx.IPAddress,
		UserAgent:     logCtx.UserAgent,
		RequestURL:    logCtx.RequestURL,
		RequestMethod: logCtx.RequestMethod,
		Status:        1,
		CreatedAt:     time.Now(),
	}

	if beforeData != "" {
		log.BeforeData = &beforeData
	}

	p.sendLog(log)
}

// afterUpdate 更新后回调
func (p *OperationLogPlugin) afterUpdate(db *gorm.DB) {
	if db.Error != nil {
		return
	}

	if p.isOperationLogTable(db.Statement.Table) {
		return
	}

	logCtx := p.getLogContext(db.Statement.Context)
	if logCtx == nil {
		return
	}

	// 获取变更前的数据
	beforeData := db.Statement.Context.Value("before_data")

	// 获取可日志记录的模型（增强类型处理）
	loggables := p.extractLoggables(db.Statement.Dest)
	for _, loggable := range loggables {
		beforeJSON := ""
		diffJSON := ""

		if beforeData != nil {
			beforeJSONBytes, _ := json.Marshal(beforeData)
			beforeJSON = string(beforeJSONBytes)
			diffJSON = p.calculateDiff(beforeData, loggable)
		}

		p.createUpdateLog(loggable, logCtx, beforeJSON, diffJSON)
	}
}

// createUpdateLog 创建更新日志记录
func (p *OperationLogPlugin) createUpdateLog(loggable model.Loggable, logCtx *LogContext, beforeData string, diffData string) {
	afterJSON, _ := json.Marshal(loggable)
	afterData := string(afterJSON)

	log := &model.OperationLog{
		Module:        loggable.GetModule(),
		Action:        model.LogActionUpdate,
		BizID:         loggable.GetBizID(),
		BizNo:         loggable.GetBizNo(),
		AfterData:     &afterData,
		OperatorID:    logCtx.OperatorID,
		OperatorName:  logCtx.OperatorName,
		IPAddress:     logCtx.IPAddress,
		UserAgent:     logCtx.UserAgent,
		RequestURL:    logCtx.RequestURL,
		RequestMethod: logCtx.RequestMethod,
		Status:        1,
		CreatedAt:     time.Now(),
	}

	if beforeData != "" {
		log.BeforeData = &beforeData
	}
	if diffData != "" {
		log.DiffData = &diffData
	}

	p.sendLog(log)
}

// afterDelete 删除后回调
func (p *OperationLogPlugin) afterDelete(db *gorm.DB) {
	if db.Error != nil {
		return
	}

	if p.isOperationLogTable(db.Statement.Table) {
		return
	}

	logCtx := p.getLogContext(db.Statement.Context)
	if logCtx == nil {
		return
	}

	// 获取可日志记录的模型（增强类型处理）
	loggables := p.extractLoggables(db.Statement.Dest)
	for _, loggable := range loggables {
		p.createDeleteLog(loggable, logCtx)
	}
}

// createDeleteLog 创建删除日志记录
func (p *OperationLogPlugin) createDeleteLog(loggable model.Loggable, logCtx *LogContext) {
	beforeJSON, _ := json.Marshal(loggable)
	beforeData := string(beforeJSON)

	log := &model.OperationLog{
		Module:        loggable.GetModule(),
		Action:        model.LogActionDelete,
		BizID:         loggable.GetBizID(),
		BizNo:         loggable.GetBizNo(),
		BeforeData:    &beforeData,
		OperatorID:    logCtx.OperatorID,
		OperatorName:  logCtx.OperatorName,
		IPAddress:     logCtx.IPAddress,
		UserAgent:     logCtx.UserAgent,
		RequestURL:    logCtx.RequestURL,
		RequestMethod: logCtx.RequestMethod,
		Status:        1,
		CreatedAt:     time.Now(),
	}

	p.sendLog(log)
}

// getLogContext 从 context 获取日志上下文
func (p *OperationLogPlugin) getLogContext(ctx context.Context) *LogContext {
	if ctx == nil {
		return nil
	}
	logCtx, ok := ctx.Value(LogContextKey{}).(*LogContext)
	if !ok {
		return nil
	}
	return logCtx
}

// isOperationLogTable 检查是否是操作日志表
func (p *OperationLogPlugin) isOperationLogTable(tableName string) bool {
	return tableName == "sys_operation_log" || strings.Contains(tableName, "operation_log")
}

// sendLog 发送日志到通道
func (p *OperationLogPlugin) sendLog(operationLog *model.OperationLog) {
	log.Debug().
		Str("module", string(operationLog.Module)).
		Str("biz_id", operationLog.BizID).
		Str("action", operationLog.Action.GetActionName()).
		Msg("operation_log sendLog")

	select {
	case p.logChan <- operationLog:
		log.Debug().Msg("operation_log sendLog: sent to channel")
	default:
		log.Warn().Msg("operation_log sendLog: channel full, log dropped")
		// 通道满了，丢弃日志（可以改为记录到文件或告警）
	}
}

// consume 消费日志队列
func (p *OperationLogPlugin) consume() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.flushInterval)
	defer ticker.Stop()

	batch := make([]*model.OperationLog, 0, p.batchSize)

	for {
		select {
		case log, ok := <-p.logChan:
			if !ok {
				// 通道关闭，刷新剩余日志
				if len(batch) > 0 {
					p.flush(batch)
				}
				return
			}
			batch = append(batch, log)
			if len(batch) >= p.batchSize {
				p.flush(batch)
				batch = make([]*model.OperationLog, 0, p.batchSize)
			}

		case <-ticker.C:
			if len(batch) > 0 {
				p.flush(batch)
				batch = make([]*model.OperationLog, 0, p.batchSize)
			}

		case <-p.stopChan:
			// 刷新剩余日志
			if len(batch) > 0 {
				p.flush(batch)
			}
			return
		}
	}
}

// flush 批量写入日志
func (p *OperationLogPlugin) flush(logs []*model.OperationLog) {
	if len(logs) == 0 {
		return
	}

	log.Debug().Int("count", len(logs)).Msg("operation_log flush start")

	// TODO: 这里需要获取数据库连接并批量插入
	// 由于插件无法直接访问 DAO，可以通过全局变量或回调函数方式实现
	// 简化起见，这里直接调用全局的日志插入方法
	for _, operationLog := range logs {
		GlobalLogInserter.Insert(operationLog)
	}

	log.Debug().Int("count", len(logs)).Msg("operation_log flush completed")
}

// calculateDiff 计算数据差异
func (p *OperationLogPlugin) calculateDiff(before, after interface{}) string {
	if before == nil || after == nil {
		return ""
	}

	beforeVal := reflect.ValueOf(before)
	afterVal := reflect.ValueOf(after)

	if beforeVal.Kind() == reflect.Ptr {
		beforeVal = beforeVal.Elem()
	}
	if afterVal.Kind() == reflect.Ptr {
		afterVal = afterVal.Elem()
	}

	if beforeVal.Kind() != reflect.Struct || afterVal.Kind() != reflect.Struct {
		return ""
	}

	diff := make(map[string]interface{})
	beforeType := beforeVal.Type()

	for i := 0; i < beforeVal.NumField(); i++ {
		field := beforeType.Field(i)
		beforeFieldVal := beforeVal.Field(i)
		afterFieldVal := afterVal.Field(i)

		if !beforeFieldVal.CanInterface() {
			continue
		}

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

// ==================== 全局日志插入器 ====================

// LogInserter 日志插入器接口
type LogInserter interface {
	Insert(log *model.OperationLog)
}

// GlobalLogInserter 全局日志插入器
var GlobalLogInserter LogInserter = &defaultLogInserter{}

// SetLogInserter 设置全局日志插入器
func SetLogInserter(inserter LogInserter) {
	GlobalLogInserter = inserter
}

// defaultLogInserter 默认日志插入器（空实现）
type defaultLogInserter struct{}

func (d *defaultLogInserter) Insert(log *model.OperationLog) {
	// 默认空实现，需要在初始化时设置实际的插入器
}

// ==================== Context 工具函数 ====================

// WithLogContext 将日志上下文添加到 context
func WithLogContext(ctx context.Context, logCtx *LogContext) context.Context {
	return context.WithValue(ctx, LogContextKey{}, logCtx)
}

// GetLogContext 从 context 获取日志上下文
func GetLogContext(ctx context.Context) *LogContext {
	if ctx == nil {
		return nil
	}
	logCtx, ok := ctx.Value(LogContextKey{}).(*LogContext)
	if !ok {
		return nil
	}
	return logCtx
}

// WithBeforeData 将更新前数据添加到 context
func WithBeforeData(ctx context.Context, beforeData interface{}) context.Context {
	return context.WithValue(ctx, "before_data", beforeData) //nolint:staticcheck
}
