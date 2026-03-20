package dao

import (
	"context"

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
