package dao

import (
	"context"
	"fmt"
	"sort"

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

// GetTicketAllLogs 获取工单相关的所有操作日志（分步查询）
func (d *OperationLogDAO) GetTicketAllLogs(ctx context.Context, ticketID uint64) ([]*model.OperationLog, error) {
	allLogs := make([]*model.OperationLog, 0)

	// 1. 查询工单本身的操作日志
	ticketIDStr := fmt.Sprintf("%d", ticketID)
	var ticketLogs []*model.OperationLog
	err := d.db.WithContext(ctx).
		Where("module = ? AND biz_id = ?", model.LogModuleTicket, ticketIDStr).
		Find(&ticketLogs).Error
	if err != nil {
		return nil, err
	}
	allLogs = append(allLogs, ticketLogs...)

	// 2. 查询工单反馈表的相关记录ID，再查询对应的操作日志
	// 2.1 查询一线反馈记录
	var feedbackFirstLineIDs []uint64
	err = d.db.WithContext(ctx).Table("t_ticket_feedback_firstline").
		Select("id").
		Where("ticket_id = ?", ticketID).
		Pluck("id", &feedbackFirstLineIDs).Error
	if err == nil && len(feedbackFirstLineIDs) > 0 {
		feedbackLogs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketFeedback, feedbackFirstLineIDs)
		if err == nil {
			allLogs = append(allLogs, feedbackLogs...)
		}
	}

	// 2.2 查询文本反馈记录
	var feedbackTextIDs []uint64
	err = d.db.WithContext(ctx).Table("t_ticket_feedback_text").
		Select("id").
		Where("ticket_id = ?", ticketID).
		Pluck("id", &feedbackTextIDs).Error
	if err == nil && len(feedbackTextIDs) > 0 {
		feedbackLogs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketFeedback, feedbackTextIDs)
		if err == nil {
			allLogs = append(allLogs, feedbackLogs...)
		}
	}

	// 3. 查询工单记录表的相关记录ID，再查询对应的操作日志
	var recordIDs []uint64
	err = d.db.WithContext(ctx).Table("t_ticket_record").
		Select("id").
		Where("ticket_id = ?", ticketID).
		Pluck("id", &recordIDs).Error
	if err == nil && len(recordIDs) > 0 {
		recordLogs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketRecord, recordIDs)
		if err == nil {
			allLogs = append(allLogs, recordLogs...)
		}
	}

	// 4. 查询工单关联投保人表的相关记录ID，再查询对应的操作日志
	var linkIDs []uint64
	err = d.db.WithContext(ctx).Table("t_ticket_policyholder_link").
		Select("id").
		Where("ticket_id = ?", ticketID).
		Pluck("id", &linkIDs).Error
	if err == nil && len(linkIDs) > 0 {
		linkLogs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketPolicyholderLink, linkIDs)
		if err == nil {
			allLogs = append(allLogs, linkLogs...)
		}
	}

	// 按时间倒序排序
	sort.Slice(allLogs, func(i, j int) bool {
		return allLogs[i].CreatedAt.After(allLogs[j].CreatedAt)
	})

	return allLogs, nil
}

// GetTicketLogsByModules 根据多个模块查询工单相关日志（分步查询）
//
//nolint:exhaustive
func (d *OperationLogDAO) GetTicketLogsByModules(ctx context.Context, ticketID uint64, modules []model.LogModule) ([]*model.OperationLog, error) {
	allLogs := make([]*model.OperationLog, 0)

	for _, module := range modules {
		switch module {
		case model.LogModuleTicket:
			// 查询工单本身的操作日志
			ticketIDStr := fmt.Sprintf("%d", ticketID)
			var logs []*model.OperationLog
			err := d.db.WithContext(ctx).
				Where("module = ? AND biz_id = ?", model.LogModuleTicket, ticketIDStr).
				Find(&logs).Error
			if err == nil {
				allLogs = append(allLogs, logs...)
			}

		case model.LogModuleTicketFeedback:
			// 查询一线反馈记录的操作日志
			var feedbackFirstLineIDs []uint64
			err := d.db.WithContext(ctx).Table("t_ticket_feedback_firstline").
				Select("id").
				Where("ticket_id = ?", ticketID).
				Pluck("id", &feedbackFirstLineIDs).Error
			if err == nil && len(feedbackFirstLineIDs) > 0 {
				logs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketFeedback, feedbackFirstLineIDs)
				if err == nil {
					allLogs = append(allLogs, logs...)
				}
			}

			// 查询文本反馈记录的操作日志
			var feedbackTextIDs []uint64
			err = d.db.WithContext(ctx).Table("t_ticket_feedback_text").
				Select("id").
				Where("ticket_id = ?", ticketID).
				Pluck("id", &feedbackTextIDs).Error
			if err == nil && len(feedbackTextIDs) > 0 {
				logs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketFeedback, feedbackTextIDs)
				if err == nil {
					allLogs = append(allLogs, logs...)
				}
			}

		case model.LogModuleTicketRecord:
			// 查询工单记录的操作日志
			var recordIDs []uint64
			err := d.db.WithContext(ctx).Table("t_ticket_record").
				Select("id").
				Where("ticket_id = ?", ticketID).
				Pluck("id", &recordIDs).Error
			if err == nil && len(recordIDs) > 0 {
				logs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketRecord, recordIDs)
				if err == nil {
					allLogs = append(allLogs, logs...)
				}
			}

		case model.LogModuleTicketPolicyholderLink:
			var linkIDs []uint64
			err := d.db.WithContext(ctx).Table("t_ticket_policyholder_link").
				Select("id").
				Where("ticket_id = ?", ticketID).
				Pluck("id", &linkIDs).Error
			if err == nil && len(linkIDs) > 0 {
				logs, err := d.getLogsByBizIDs(ctx, model.LogModuleTicketPolicyholderLink, linkIDs)
				if err == nil {
					allLogs = append(allLogs, logs...)
				}
			}

		case model.LogModuleUser, model.LogModuleRole, model.LogModuleDict,
			model.LogModuleDepartment, model.LogModulePermission, model.LogModuleAgentProfile,
			model.LogModuleInternalMsg, model.LogModuleSummaryTmpl, model.LogModuleSummaryField,
			model.LogModuleSlaRule:
			// 这些模块与工单无关，跳过
			continue
		}
	}

	// 按时间倒序排序
	sort.Slice(allLogs, func(i, j int) bool {
		return allLogs[i].CreatedAt.After(allLogs[j].CreatedAt)
	})

	return allLogs, nil
}

// ListByTicketLogs 查询工单相关的操作日志（含反馈间接查询，带分页）
// ticket_feedback/ticket_record 模块写入日志时：
//   - biz_id 存的是子记录（反馈/记录）自身的主键 ID
//   - biz_no 存的是工单 ID（GetBizNo 返回 TicketID）
//
// 所以反馈/记录日志直接用 biz_no = ticketID 查询即可。
func (d *OperationLogDAO) ListByTicketLogs(ctx context.Context, ticketID uint64, page, pageSize int) ([]*model.OperationLog, int64, error) {
	ticketIDStr := fmt.Sprintf("%d", ticketID)

	// 1. 查工单本身的操作日志：module = 'ticket' AND biz_id = ticketID
	var ticketLogs []*model.OperationLog
	err := d.db.WithContext(ctx).
		Where("module = ? AND biz_id = ?", model.LogModuleTicket, ticketIDStr).
		Find(&ticketLogs).Error
	if err != nil {
		return nil, 0, err
	}

	// 2. 查反馈日志：module = 'ticket_feedback' AND biz_no = ticketID
	var feedbackLogs []*model.OperationLog
	err = d.db.WithContext(ctx).
		Where("module = ? AND biz_no = ?", model.LogModuleTicketFeedback, ticketIDStr).
		Find(&feedbackLogs).Error
	if err != nil {
		return nil, 0, err
	}

	// 3. 查工单记录日志：module = 'ticket_record' AND biz_no = ticketID
	var recordLogs []*model.OperationLog
	err = d.db.WithContext(ctx).
		Where("module = ? AND biz_no = ?", model.LogModuleTicketRecord, ticketIDStr).
		Find(&recordLogs).Error
	if err != nil {
		return nil, 0, err
	}

	// 4. 合并后按时间倒序排序，再做分页
	allLogs := append(append(ticketLogs, feedbackLogs...), recordLogs...)
	sort.Slice(allLogs, func(i, j int) bool {
		return allLogs[i].CreatedAt.After(allLogs[j].CreatedAt)
	})

	total := int64(len(allLogs))
	start := (page - 1) * pageSize
	if start >= len(allLogs) {
		return []*model.OperationLog{}, total, nil
	}
	end := start + pageSize
	if end > len(allLogs) {
		end = len(allLogs)
	}

	return allLogs[start:end], total, nil
}

// getLogsByBizIDs 根据业务ID列表查询操作日志
func (d *OperationLogDAO) getLogsByBizIDs(ctx context.Context, module model.LogModule, ids []uint64) ([]*model.OperationLog, error) {
	if len(ids) == 0 {
		return []*model.OperationLog{}, nil
	}

	// 将ID列表转换为字符串列表
	idStrs := make([]string, len(ids))
	for i, id := range ids {
		idStrs[i] = fmt.Sprintf("%d", id)
	}

	var logs []*model.OperationLog
	err := d.db.WithContext(ctx).
		Where("module = ? AND biz_id IN ?", module, idStrs).
		Find(&logs).Error
	return logs, err
}
