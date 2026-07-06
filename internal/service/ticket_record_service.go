package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"

	"gorm.io/gorm"
)

// TicketRecordService 工单记录服务接口
type TicketRecordService interface {
	Create(ctx context.Context, req dto.CreateTicketRecordReq, operator string, operatorID uint64) (*dto.CreateTicketRecordResp, error)
	List(ctx context.Context, req dto.TicketRecordListReq) (*dto.TicketRecordListResp, error)
	Update(ctx context.Context, req dto.UpdateTicketRecordReq, operator string, operatorID uint64) error
	Delete(ctx context.Context, req dto.DeleteTicketRecordReq, operator string, operatorID uint64) error
}

// ticketRecordService 工单记录服务实现
type ticketRecordService struct {
	db               *gorm.DB
	recordRepo       dao.TicketRecordRepository
	ticketRepo       dao.TicketRepository
	taskCallRepo     TaskCallRepository
	userRepo         dao.UserRepository
	ticketSlaService TicketSlaService
	once             sync.Once
}

var (
	ticketRecordServiceInstance TicketRecordService
	ticketRecordServiceOnce     sync.Once
)

// GetTicketRecordService 获取工单记录服务实例
func GetTicketRecordService() TicketRecordService {
	ticketRecordServiceOnce.Do(func() {
		ticketRecordServiceInstance = &ticketRecordService{}
	})
	return ticketRecordServiceInstance
}

// initRepos 初始化仓库
func (s *ticketRecordService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.db = db
		s.recordRepo = dao.NewTicketRecordRepository(db)
		s.ticketRepo = dao.NewTicketRepository(db)
		s.taskCallRepo = NewTaskCallRepository(db)
		s.userRepo = dao.NewUserRepository(db)
		s.ticketSlaService = GetTicketSlaService()
	})
}

// Create 创建工单记录
func (s *ticketRecordService) Create(ctx context.Context, req dto.CreateTicketRecordReq, operator string, operatorID uint64) (*dto.CreateTicketRecordResp, error) {
	s.initRepos()

	// 检查工单是否存在
	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, errors.New("工单不存在")
	}
	oldStatus := ticket.Status

	// 生成工单记录编号
	recordNo := GenerateTicketRecordNo()

	// 解析记录时间（使用本地时区）
	var recordTime *time.Time
	if req.RecordTime != "" {
		loc, _ := time.LoadLocation("Asia/Shanghai")
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.RecordTime, loc)
		if err != nil {
			return nil, errors.New("记录时间格式错误，正确格式：2006-01-02 15:04:05")
		}
		recordTime = &t
	}

	record := &model.TicketRecord{
		AuditModel: model.AuditModel{
			CreatedBy: uint(operatorID),
			UpdatedBy: uint(operatorID),
		},
		RecordNo:      recordNo,
		TicketID:      req.TicketID,
		CallID:        req.CallID,
		RecordType:    model.TicketRecordType(req.RecordType),
		RecordTime:    recordTime,
		IsAnswered:    -1, // 默认未确定，有通话记录时才更新为0或1
		Duration:      req.Duration,
		RecordingURL:  req.RecordingURL,
		RecordingName: req.RecordingName,
		Remark:        req.Remark,
		SeatVisible:   1, // 默认对坐席可见
	}

	if req.SeatVisible != nil {
		record.SeatVisible = *req.SeatVisible
	}

	now := time.Now()
	writeFirstHandleTime := shouldWriteFirstHandleTime(oldStatus, model.TicketStatusProcessing, ticket.FirstHandleTime)
	db := s.db
	if db == nil {
		db = database.GetDB()
	}
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRecordRepo := dao.NewTicketRecordRepository(tx)
		txTicketRepo := dao.NewTicketRepository(tx)
		if err := txRecordRepo.Create(ctx, record); err != nil {
			return err
		}
		if err := txTicketRepo.UpdateStatus(ctx, req.TicketID, model.TicketStatusProcessing, uint(operatorID)); err != nil {
			return err
		}
		if writeFirstHandleTime {
			written, err := txTicketRepo.UpdateFirstHandleTimeIfEmpty(ctx, req.TicketID, now, uint(operatorID))
			if err != nil {
				return err
			}
			if written {
				ticket.FirstHandleTime = &now
			}
		}
		return nil
	}); err != nil {
		logger.Errorf(nil, "创建工单记录失败: %v", err)
		return nil, err
	}
	ticket.Status = model.TicketStatusProcessing
	if oldStatus == model.TicketStatusSuspended {
		if err := s.markSlaResumed(ctx, ticket, now, operatorID); err != nil {
			logger.Errorf(nil, "刷新SLA恢复状态失败: ticket_id=%d err=%v", ticket.ID, err)
		}
	} else if svc := s.getTicketSlaService(); svc != nil {
		if err := svc.RefreshTimelineForTicket(ctx, ticket, operatorID); err != nil {
			logger.Errorf(nil, "刷新工单记录SLA时间线失败: ticket_id=%d err=%v", ticket.ID, err)
		}
	}

	return &dto.CreateTicketRecordResp{
		RecordID:   uint64(record.ID),
		RecordNo:   record.RecordNo,
		RecordType: int(record.RecordType),
	}, nil
}

func (s *ticketRecordService) getTicketSlaService() TicketSlaService {
	if s.ticketSlaService == nil {
		s.ticketSlaService = GetTicketSlaService()
	}
	return s.ticketSlaService
}

func (s *ticketRecordService) markSlaResumed(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error {
	svc := s.getTicketSlaService()
	if svc == nil {
		return nil
	}
	return svc.MarkResumed(ctx, ticket, at, operatorID)
}

// List 工单记录列表
//
//nolint:mnd
func (s *ticketRecordService) List(ctx context.Context, req dto.TicketRecordListReq) (*dto.TicketRecordListResp, error) {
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

	list := make([]dto.TicketRecordItem, 0, len(records))
	for _, record := range records {
		item := dto.TicketRecordItem{
			RecordID:       uint64(record.ID),
			RecordNo:       record.RecordNo,
			RecordType:     int(record.RecordType),
			RecordTypeName: record.RecordType.GetRecordTypeName(),
			IsAnswered:     record.IsAnswered,
			SeatVisible:    record.SeatVisible,
			Duration:       record.Duration,
			RecordingURL:   record.RecordingURL,
			RecordingName:  record.RecordingName,
			Remark:         record.Remark,
			CreatedAt:      dto.FormatTime(&record.CreatedAt),
			UpdatedAt:      dto.FormatTime(&record.UpdatedAt),
		}

		// 查询操作人姓名
		if record.UpdatedBy > 0 {
			user, err := s.userRepo.FindByID(ctx, record.UpdatedBy)
			if err == nil && user != nil {
				item.OperatorName = user.Username
			}
		}

		// 格式化记录时间
		if record.RecordTime != nil {
			item.RecordTime = dto.FormatTime(record.RecordTime)
		}

		// 外呼记录时查询通话详情
		if record.RecordType == model.TicketRecordTypeOutbound && record.CallID != "" {
			callDetail, err := s.taskCallRepo.FindByCallID(ctx, record.CallID)
			if err == nil && callDetail != nil {
				// 根据通话状态判断是否接听：2-已接通
				isAnswered := 0
				if callDetail.CallStatus == 2 {
					isAnswered = 1
				}
				// 录音URL优先使用通话表已有值；无值时再查clink；最后兜底工单记录原值。
				finalRecordingURL := strings.TrimSpace(callDetail.RecordingURL)
				if finalRecordingURL == "" && strings.TrimSpace(callDetail.MainID) != "" {
					url, recErr := utils.GetRecordFileURLByMainID(ctx, callDetail.MainID)
					if recErr == nil {
						finalRecordingURL = strings.TrimSpace(url)
					}
				}
				if finalRecordingURL == "" {
					finalRecordingURL = record.RecordingURL
				}
				callDetail.RecordingURL = finalRecordingURL

				item.CallDetail = &dto.CallDetailItem{
					CallID:        callDetail.CallID,
					CallStartTime: dto.FormatTime(callDetail.CallStartTime),
					CallEndTime:   dto.FormatTime(callDetail.CallEndTime),
					SeatName:      callDetail.SeatName,
					Duration:      callDetail.DurationSeconds,
					IsAnswered:    isAnswered,
					RecordingURL:  finalRecordingURL,
					CallerPhone:   callDetail.CallerPhone,
					CalleePhone:   callDetail.CalleePhone,
				}
				item.IsAnswered = isAnswered
				item.Duration = callDetail.DurationSeconds
				item.RecordingName = callDetail.RecordingName
				item.RecordingURL = finalRecordingURL
			}
		}

		list = append(list, item)
	}

	return &dto.TicketRecordListResp{List: list}, nil
}

// Update 更新工单记录
func (s *ticketRecordService) Update(ctx context.Context, req dto.UpdateTicketRecordReq, operator string, operatorID uint64) error {
	s.initRepos()

	record, err := s.recordRepo.FindByID(ctx, req.RecordID)
	if err != nil {
		return errors.New("工单记录不存在")
	}

	// 保存更新前的数据（用于日志）
	beforeData := *record

	// 更新字段
	if req.IsAnswered >= 0 {
		record.IsAnswered = req.IsAnswered
	}
	if req.SeatVisible != nil {
		record.SeatVisible = *req.SeatVisible
	}
	if req.Duration > 0 {
		record.Duration = req.Duration
	}
	if req.Remark != "" {
		record.Remark = req.Remark
	}
	record.UpdatedBy = uint(operatorID)

	// 将更新前数据存入 context，供 GORM 钩子使用
	ctx = gormplugin.WithBeforeData(ctx, &beforeData)

	if err := s.recordRepo.Update(ctx, record); err != nil {
		return err
	}

	return nil
}

// Delete 删除工单记录
func (s *ticketRecordService) Delete(ctx context.Context, req dto.DeleteTicketRecordReq, operator string, operatorID uint64) error {
	s.initRepos()

	record, err := s.recordRepo.FindByID(ctx, req.RecordID)
	if err != nil {
		return errors.New("工单记录不存在")
	}

	// 将删除前数据存入 context，供 GORM 钩子使用
	ctx = gormplugin.WithBeforeData(ctx, record)

	if err := s.recordRepo.Delete(ctx, req.RecordID); err != nil {
		return err
	}

	return nil
}

// TaskCallRepository 通话记录仓库接口
type TaskCallRepository interface {
	FindByCallID(ctx context.Context, callID string) (*model.TaskCall, error)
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
func (r *taskCallRepository) FindByCallID(ctx context.Context, callID string) (*model.TaskCall, error) {
	var call model.TaskCall
	err := r.db.WithContext(ctx).
		Where("call_id = ?", callID).
		First(&call).Error
	if err != nil {
		return nil, err
	}
	return &call, nil
}
