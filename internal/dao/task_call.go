package dao

import (
	"context"
	"eggtart-backend/internal/model"
	"time"

	"gorm.io/gorm"
)

type TaskCallRepository interface {
	AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error
	FindTaskCallByMainUniqueId(ctx context.Context, callId string) (*model.TaskCall, bool, error)
	CreateTaskCall(ctx context.Context, data model.TaskCall) error
	FindTaskCallByCallId(ctx context.Context, callId string) (*model.TaskCall, bool, error)
	UpdateTaskCall(ctx context.Context, mainId string, data map[string]interface{}) (int64, error)
	CreateIncomingCallBackRaw(ctx context.Context, data model.IncomingCallCallbackRaw) error
	CreateTiChildCallBackRaw(ctx context.Context, data model.TiChildCallBackRaw) error
	UpdateTaskCallTrunkNumberByMainID(ctx context.Context, mainID, numberTrunk string) (int64, error)
	FindCallsByFilters(ctx context.Context, customerPhone string, userId uint, callStatus int, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error)
	FindCallsByPhone(ctx context.Context, phone string, page, pageSize int) ([]model.TaskCall, int64, error)
	FindCallsByPhones(ctx context.Context, phones []string, page, pageSize int) ([]model.TaskCall, int64, error)
	FindLatestByCustomerPhone(ctx context.Context, customerPhone string) (*model.TaskCall, bool, error)
}

type taskCallRepository struct {
	db *gorm.DB
}

func NewTaskCallRepository(db *gorm.DB) TaskCallRepository {
	return &taskCallRepository{db: db}
}

func (t *taskCallRepository) AddTaskRecordCall(ctx context.Context, data model.TiCallRecord) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

// UpdateTaskCall 根据 main_id 更新任务通话记录，返回影响的行数和错误
func (t *taskCallRepository) UpdateTaskCall(ctx context.Context, mainId string, data map[string]interface{}) (int64, error) {
	if mainId == "" {
		return 0, nil
	}

	// 如果更新数据为空，直接返回
	if len(data) == 0 {
		return 0, nil
	}

	// 执行更新操作
	result := t.db.WithContext(ctx).
		Model(&model.TaskCall{}).
		Where("main_id = ?", mainId).
		Updates(data)

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}

func (t *taskCallRepository) FindTaskCallByCallId(ctx context.Context, callId string) (*model.TaskCall, bool, error) {
	var data model.TaskCall
	err := t.db.WithContext(ctx).Where("call_id = ?", callId).First(&data).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

func (t *taskCallRepository) FindTaskCallByMainUniqueId(ctx context.Context, mainId string) (*model.TaskCall, bool, error) {
	var data model.TaskCall
	err := t.db.WithContext(ctx).Where("main_id = ?", mainId).First(&data).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}

func (t *taskCallRepository) CreateIncomingCallBackRaw(ctx context.Context, data model.IncomingCallCallbackRaw) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) CreateTiChildCallBackRaw(ctx context.Context, data model.TiChildCallBackRaw) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

func (t *taskCallRepository) UpdateTaskCallTrunkNumberByMainID(ctx context.Context, mainID, numberTrunk string) (int64, error) {
	if mainID == "" || numberTrunk == "" {
		return 0, nil
	}
	result := t.db.WithContext(ctx).
		Model(&model.TaskCall{}).
		Where("main_id = ?", mainID).
		Updates(map[string]any{"trunk_number": numberTrunk})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (t *taskCallRepository) CreateTaskCall(ctx context.Context, data model.TaskCall) error {
	return t.db.WithContext(ctx).Create(&data).Error
}

// FindCallsByFilters 实现按条件分页查询
func (t *taskCallRepository) FindCallsByFilters(ctx context.Context, customerPhone string, userId uint, callStatus int, startTime, endTime *time.Time, page, pageSize int) ([]model.TaskCall, int64, error) {
	var list []model.TaskCall
	db := t.db.WithContext(ctx).
		Table("t_task_call tc").
		Select("tc.*, COALESCE(NULLIF(u.nickname, ''), tc.seat_name) AS seat_name").
		Joins("LEFT JOIN users u ON u.id = CAST(tc.seat_id AS UNSIGNED) AND u.is_deleted = 0")

	if userId != 0 {
		db = db.Where("tc.seat_id = ?", userId)
	}
	if customerPhone != "" {
		db = db.Where("tc.customer_phone = ?", customerPhone)
	}
	if callStatus != 0 {
		db = db.Where("tc.call_status = ?", callStatus)
	}
	if startTime != nil {
		db = db.Where("tc.call_start_time >= ?", *startTime)
	}
	if endTime != nil {
		db = db.Where("tc.call_start_time <= ?", *endTime)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := db.Order("tc.call_start_time desc").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (t *taskCallRepository) FindCallsByPhone(ctx context.Context, phone string, page, pageSize int) ([]model.TaskCall, int64, error) {
	var list []model.TaskCall

	db := t.db.WithContext(ctx).
		Table("t_task_call tc").
		Select("tc.*, COALESCE(NULLIF(u.nickname, ''), tc.seat_name) AS seat_name").
		Joins("LEFT JOIN users u ON u.id = CAST(tc.seat_id AS UNSIGNED) AND u.is_deleted = 0").
		Where("tc.customer_phone = ?", phone)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := db.Order("tc.call_start_time desc").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (t *taskCallRepository) FindCallsByPhones(ctx context.Context, phones []string, page, pageSize int) ([]model.TaskCall, int64, error) {
	if len(phones) == 0 {
		return []model.TaskCall{}, 0, nil
	}

	var list []model.TaskCall
	db := t.db.WithContext(ctx).
		Table("t_task_call tc").
		Select("tc.*, COALESCE(NULLIF(u.nickname, ''), tc.seat_name) AS seat_name").
		Joins("LEFT JOIN users u ON u.id = CAST(tc.seat_id AS UNSIGNED) AND u.is_deleted = 0").
		Where("tc.customer_phone IN ?", phones)

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := db.Order("tc.call_start_time desc").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (t *taskCallRepository) FindLatestByCustomerPhone(ctx context.Context, customerPhone string) (*model.TaskCall, bool, error) {
	if customerPhone == "" {
		return nil, false, nil
	}

	var data model.TaskCall
	err := t.db.WithContext(ctx).
		Where("customer_phone = ?", customerPhone).
		Order("call_start_time DESC, id DESC").
		First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &data, true, nil
}
