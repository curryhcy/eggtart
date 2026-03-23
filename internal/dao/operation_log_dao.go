package dao

import (
	"context"
	"fmt"
	"strings"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

// OperationLogDAO 操作日志数据访问层
type OperationLogDAO struct {
	db *gorm.DB
}

// NewOperationLogDAO 创建操作日志DAO实例
func NewOperationLogDAO(db *gorm.DB) *OperationLogDAO {
	return &OperationLogDAO{db: db}
}

// Create 创建操作日志
func (d *OperationLogDAO) Create(ctx context.Context, log *model.OperationLog) error {
	return d.db.WithContext(ctx).Create(log).Error
}

// BatchCreate 批量创建操作日志
func (d *OperationLogDAO) BatchCreate(ctx context.Context, logs []*model.OperationLog) error {
	return d.db.WithContext(ctx).CreateInBatches(logs, 100).Error //nolint:mnd
}

// GetByBizID 根据业务ID查询操作日志
func (d *OperationLogDAO) GetByBizID(ctx context.Context, module model.LogModule, bizID string) ([]*model.OperationLog, error) {
	var logs []*model.OperationLog
	err := d.db.WithContext(ctx).
		Where("module = ? AND biz_id = ?", module, bizID).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}

// List 查询操作日志列表
func (d *OperationLogDAO) List(ctx context.Context, module model.LogModule, operatorID uint64, page, pageSize int) ([]*model.OperationLog, int64, error) {
	var logs []*model.OperationLog
	var total int64

	db := d.db.WithContext(ctx).Model(&model.OperationLog{})

	if module != "" {
		db = db.Where("module = ?", module)
	}
	if operatorID > 0 {
		db = db.Where("operator_id = ?", operatorID)
	}

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = db.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error

	return logs, total, err
}

// ListByModuleAndBizID 根据模块和业务ID查询操作日志
func (d *OperationLogDAO) ListByModuleAndBizID(ctx context.Context, module model.LogModule, bizID string, page, pageSize int) ([]*model.OperationLog, int64, error) {
	var logs []*model.OperationLog
	var total int64

	db := d.db.WithContext(ctx).Model(&model.OperationLog{}).
		Where("module = ? AND biz_id = ?", module, bizID)

	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = db.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error

	return logs, total, err
}

// GetByID 根据ID查询操作日志
func (d *OperationLogDAO) GetByID(ctx context.Context, id uint64) (*model.OperationLog, error) {
	var log model.OperationLog
	err := d.db.WithContext(ctx).First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

// GetTicketAllLogs 获取工单相关的所有操作日志（包括工单本身、反馈、记录）
func (d *OperationLogDAO) GetTicketAllLogs(ctx context.Context, ticketID uint64) ([]*model.OperationLog, error) {
	var logs []*model.OperationLog
	ticketIDStr := fmt.Sprintf("%d", ticketID)
	err := d.db.WithContext(ctx).
		Where("(module = ? AND biz_id = ?) OR (module = ? AND biz_id IN (SELECT CONVERT(id, CHAR) FROM t_ticket_feedback_firstline WHERE ticket_id = ?)) OR (module = ? AND biz_id IN (SELECT CONVERT(id, CHAR) FROM t_ticket_feedback_text WHERE ticket_id = ?)) OR (module = ? AND biz_id IN (SELECT CONVERT(id, CHAR) FROM t_ticket_record WHERE ticket_id = ?))",
			model.LogModuleTicket, ticketIDStr,
			model.LogModuleTicketFeedback, ticketID,
			model.LogModuleTicketFeedback, ticketID,
			model.LogModuleTicketRecord, ticketID).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}

// GetTicketLogsByModules 根据多个模块查询工单相关日志
func (d *OperationLogDAO) GetTicketLogsByModules(ctx context.Context, ticketID uint64, modules []model.LogModule) ([]*model.OperationLog, error) {
	var logs []*model.OperationLog
	db := d.db.WithContext(ctx).Model(&model.OperationLog{})

	// 构建查询条件
	conditions := []string{}
	params := []interface{}{}

	for _, module := range modules {
		switch module {
		case model.LogModuleTicket:
			conditions = append(conditions, "(module = ? AND biz_id = ?)")
			params = append(params, model.LogModuleTicket, ticketID)
		case model.LogModuleTicketFeedback:
			// 使用 CONVERT 确保字符集一致
			conditions = append(conditions, "(module = ? AND biz_id IN (SELECT CONVERT(id, CHAR) FROM t_ticket_feedback_firstline WHERE ticket_id = ?))")
			params = append(params, model.LogModuleTicketFeedback, ticketID)
			conditions = append(conditions, "(module = ? AND biz_id IN (SELECT CONVERT(id, CHAR) FROM t_ticket_feedback_text WHERE ticket_id = ?))")
			params = append(params, model.LogModuleTicketFeedback, ticketID)
		case model.LogModuleTicketRecord:
			conditions = append(conditions, "(module = ? AND biz_id IN (SELECT CONVERT(id, CHAR) FROM t_ticket_record WHERE ticket_id = ?))")
			params = append(params, model.LogModuleTicketRecord, ticketID)
		}
	}

	if len(conditions) > 0 {
		db = db.Where(strings.Join(conditions, " OR "), params...)
	}

	err := db.Order("created_at DESC").Find(&logs).Error
	return logs, err
}
