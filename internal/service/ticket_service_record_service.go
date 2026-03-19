package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
)

// TicketServiceRecordService 工单服务记录服务接口
type TicketServiceRecordService interface {
	Create(ctx context.Context, req dto.CreateServiceRecordReq, operator string, operatorID uint64) (*dto.CreateServiceRecordResp, error)
	List(ctx context.Context, req dto.ServiceRecordListReq) (*dto.ServiceRecordListResp, error)
	Update(ctx context.Context, req dto.UpdateServiceRecordReq, operator string, operatorID uint64) error
	Delete(ctx context.Context, req dto.DeleteServiceRecordReq, operator string, operatorID uint64) error
}

// ticketServiceRecordService 工单服务记录服务实现
type ticketServiceRecordService struct {
	recordRepo   dao.TicketServiceRecordRepository
	ticketRepo   dao.TicketRepository
	taskCallRepo TaskCallRepository
	logDAO       *dao.OperationLogDAO
	once         sync.Once
}

var (
	ticketServiceRecordServiceInstance TicketServiceRecordService
	ticketServiceRecordServiceOnce     sync.Once
)

// GetTicketServiceRecordService 获取工单服务记录服务实例
func GetTicketServiceRecordService() TicketServiceRecordService {
	ticketServiceRecordServiceOnce.Do(func() {
		ticketServiceRecordServiceInstance = &ticketServiceRecordService{}
	})
	return ticketServiceRecordServiceInstance
}

// initRepos 初始化仓库
func (s *ticketServiceRecordService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.recordRepo = dao.NewTicketServiceRecordRepository(db)
		s.ticketRepo = dao.NewTicketRepository(db)
		s.taskCallRepo = NewTaskCallRepository(db)
		s.logDAO = dao.NewOperationLogDAO(db)
	})
}

// getLogContext 获取日志上下文
func (s *ticketServiceRecordService) getLogContext(operator string, operatorID uint64) *LogContext {
	return &LogContext{
		OperatorID:    operatorID,
		OperatorName:  operator,
		IPAddress:     "",
		UserAgent:     "",
		RequestURL:    "",
		RequestMethod: "POST",
	}
}

// Create 创建服务记录
func (s *ticketServiceRecordService) Create(ctx context.Context, req dto.CreateServiceRecordReq, operator string, operatorID uint64) (*dto.CreateServiceRecordResp, error) {
	s.initRepos()

	// 检查工单是否存在
	_, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, errors.New("工单不存在")
	}

	// 生成服务记录编号
	recordNo := GenerateServiceRecordNo()

	record := &model.TicketServiceRecord{
		RecordNo:      recordNo,
		TicketID:      req.TicketID,
		CallID:        req.CallID,
		RecordType:    model.ServiceRecordType(req.RecordType),
		IsAnswered:    req.IsAnswered,
		Duration:      req.Duration,
		RecordingURL:  req.RecordingURL,
		RecordingName: req.RecordingName,
		Remark:        req.Remark,
		OperatorName:  operator,
		OperatorID:    operatorID,
	}

	if err := s.recordRepo.Create(ctx, record); err != nil {
		logger.Error(nil, "创建服务记录失败: %v", err)
		return nil, err
	}

	// 记录操作日志（异步）
	go s.recordCreateLog(ctx, record, operator, operatorID)

	return &dto.CreateServiceRecordResp{
		RecordID:   record.ID,
		RecordNo:   record.RecordNo,
		RecordType: int(record.RecordType),
	}, nil
}

// List 服务记录列表
func (s *ticketServiceRecordService) List(ctx context.Context, req dto.ServiceRecordListReq) (*dto.ServiceRecordListResp, error) {
	s.initRepos()

	// 检查工单是否存在
	_, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, errors.New("工单不存在")
	}

	records, err := s.recordRepo.ListByTicketID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	list := make([]dto.ServiceRecordItem, 0, len(records))
	for _, record := range records {
		item := dto.ServiceRecordItem{
			RecordID:       record.ID,
			RecordNo:       record.RecordNo,
			RecordType:     int(record.RecordType),
			RecordTypeName: record.RecordType.GetRecordTypeName(),
			IsAnswered:     record.IsAnswered,
			Duration:       record.Duration,
			RecordingURL:   record.RecordingURL,
			RecordingName:  record.RecordingName,
			Remark:         record.Remark,
			OperatorName:   record.OperatorName,
			CreatedAt:      dto.FormatTime(&record.CreatedAt),
			UpdatedAt:      dto.FormatTime(&record.UpdatedAt),
		}

		// 外呼记录时查询通话详情
		if record.RecordType == model.ServiceRecordTypeOutbound && record.CallID != "" {
			callDetail, err := s.taskCallRepo.FindByCallID(ctx, record.CallID)
			if err == nil && callDetail != nil {
				item.CallDetail = &dto.CallDetailItem{
					CallID:        callDetail.CallID,
					CallStartTime: dto.FormatTime(callDetail.CallStartTime),
					CallEndTime:   dto.FormatTime(callDetail.CallEndTime),
					SeatName:      callDetail.SeatName,
					Duration:      callDetail.Duration,
				}
			}
		}

		list = append(list, item)
	}

	return &dto.ServiceRecordListResp{List: list}, nil
}

// Update 更新服务记录
func (s *ticketServiceRecordService) Update(ctx context.Context, req dto.UpdateServiceRecordReq, operator string, operatorID uint64) error {
	s.initRepos()

	record, err := s.recordRepo.FindByID(ctx, req.RecordID)
	if err != nil {
		return errors.New("服务记录不存在")
	}

	// 保存更新前的数据（用于日志）
	beforeData := *record

	// 更新字段
	if req.IsAnswered >= 0 {
		record.IsAnswered = req.IsAnswered
	}
	if req.Duration > 0 {
		record.Duration = req.Duration
	}
	if req.Remark != "" {
		record.Remark = req.Remark
	}
	record.OperatorName = operator
	record.OperatorID = operatorID

	if err := s.recordRepo.Update(ctx, record); err != nil {
		return err
	}

	// 记录更新日志（异步）
	go s.recordUpdateLog(ctx, record, &beforeData, operator, operatorID)

	return nil
}

// Delete 删除服务记录
func (s *ticketServiceRecordService) Delete(ctx context.Context, req dto.DeleteServiceRecordReq, operator string, operatorID uint64) error {
	s.initRepos()

	record, err := s.recordRepo.FindByID(ctx, req.RecordID)
	if err != nil {
		return errors.New("服务记录不存在")
	}

	// 保存删除前的数据（用于日志）
	beforeData := *record

	if err := s.recordRepo.Delete(ctx, req.RecordID); err != nil {
		return err
	}

	// 记录删除日志（异步）
	go s.recordDeleteLog(ctx, record, &beforeData, operator, operatorID)

	return nil
}

// ==================== 操作日志记录方法 ====================

// recordCreateLog 记录服务记录创建日志
func (s *ticketServiceRecordService) recordCreateLog(ctx context.Context, record *model.TicketServiceRecord, operator string, operatorID uint64) {
	logCtx := s.getLogContext(operator, operatorID)
	logService := NewOperationLogService(s.logDAO)

	logService.CreateLog(ctx, model.LogModuleServiceRecord, model.LogActionCreate,
		record.GetBizID(), record.GetBizNo(), record, logCtx)
}

// recordUpdateLog 记录服务记录更新日志
func (s *ticketServiceRecordService) recordUpdateLog(ctx context.Context, record *model.TicketServiceRecord, beforeData *model.TicketServiceRecord, operator string, operatorID uint64) {
	logCtx := s.getLogContext(operator, operatorID)
	logService := NewOperationLogService(s.logDAO)

	logService.UpdateLog(ctx, model.LogModuleServiceRecord,
		record.GetBizID(), record.GetBizNo(), beforeData, record, logCtx)
}

// recordDeleteLog 记录服务记录删除日志
func (s *ticketServiceRecordService) recordDeleteLog(ctx context.Context, record *model.TicketServiceRecord, beforeData *model.TicketServiceRecord, operator string, operatorID uint64) {
	logCtx := s.getLogContext(operator, operatorID)
	logService := NewOperationLogService(s.logDAO)

	logService.DeleteLog(ctx, model.LogModuleServiceRecord,
		record.GetBizID(), record.GetBizNo(), beforeData, logCtx)
}

// TaskCallRepository 通话记录仓库接口
type TaskCallRepository interface {
	FindByCallID(ctx context.Context, callID string) (*TaskCallDetail, error)
}

// TaskCallDetail 通话记录详情
type TaskCallDetail struct {
	CallID        string
	CallStartTime *time.Time
	CallEndTime   *time.Time
	SeatName      string
	Duration      int
}

// taskCallRepository 通话记录仓库实现
type taskCallRepository struct {
	db *gorm.DB
}

// NewTaskCallRepository 创建通话记录仓库
func NewTaskCallRepository(db *gorm.DB) TaskCallRepository {
	return &taskCallRepository{db: db}
}

// FindByCallID 根据通话ID查询通话记录
func (r *taskCallRepository) FindByCallID(ctx context.Context, callID string) (*TaskCallDetail, error) {
	// 这里应该查询 t_task_call 表
	// 简化实现，实际应该根据项目中的通话记录表结构查询
	var call TaskCallDetail
	err := r.db.WithContext(ctx).
		Table("t_task_call").
		Where("call_id = ?", callID).
		First(&call).Error
	if err != nil {
		return nil, err
	}
	return &call, nil
}
