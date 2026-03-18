package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
)

// TicketService 工单服务接口
type TicketService interface {
	Create(ctx context.Context, req dto.CreateTicketReq, operator string, operatorID uint64) (*dto.CreateTicketResp, error)
	CheckExist(ctx context.Context, req dto.CheckTicketExistReq) (*dto.CheckTicketExistResp, error)
	List(ctx context.Context, req dto.TicketListReq) (*dto.TicketListResp, error)
	Detail(ctx context.Context, req dto.TicketDetailReq) (*dto.TicketDetailResp, error)
	Update(ctx context.Context, req dto.UpdateTicketReq, operator string) error
	Close(ctx context.Context, req dto.CloseTicketReq, operator string, operatorID uint64) error
	Suspend(ctx context.Context, req dto.SuspendTicketReq, operator string, operatorID uint64) error
	Unsuspend(ctx context.Context, req dto.UnsuspendTicketReq, operator string, operatorID uint64) error
	Resume(ctx context.Context, req dto.ResumeTicketReq, operator string, operatorID uint64) error
	AppendFeedback(ctx context.Context, req dto.AppendFeedbackReq, operator string, operatorID uint64) error
	Assign(ctx context.Context, req dto.AssignTicketReq, operator string, operatorID uint64) error
	BatchAssign(ctx context.Context, req dto.BatchAssignTicketReq, operator string, operatorID uint64) (*dto.BatchAssignTicketResp, error)
	Transfer(ctx context.Context, req dto.TransferTicketReq, operator string, operatorID uint64) error
}

// ticketService 工单服务实现
type ticketService struct {
	ticketRepo              dao.TicketRepository
	feedbackFirstLineRepo   dao.TicketFeedbackFirstLineRepository
	feedbackTextRepo        dao.TicketFeedbackTextRepository
	flowRepo                dao.TicketFlowRepository
	dictRepo                dao.DictRepository
	once                    sync.Once
}

var (
	ticketServiceInstance TicketService
	ticketServiceOnce     sync.Once
)

// GetTicketService 获取工单服务实例
func GetTicketService() TicketService {
	ticketServiceOnce.Do(func() {
		ticketServiceInstance = &ticketService{}
	})
	return ticketServiceInstance
}

// initRepos 初始化仓库
func (s *ticketService) initRepos() {
	s.once.Do(func() {
		db := database.GetDB()
		s.ticketRepo = dao.NewTicketRepository(db)
		s.feedbackFirstLineRepo = dao.NewTicketFeedbackFirstLineRepository(db)
		s.feedbackTextRepo = dao.NewTicketFeedbackTextRepository(db)
		s.flowRepo = dao.NewTicketFlowRepository(db)
		s.dictRepo = dao.NewDictRepository(db)
	})
}

// generateTicketNo 生成工单编号
func (s *ticketService) generateTicketNo(ctx context.Context) (string, error) {
	// 获取当前日期
	now := time.Now()
	dateStr := now.Format("20060102")

	// 使用Redis原子计数
	redisClient := database.GetRedis()
	key := fmt.Sprintf("ticket:seq:%s", dateStr)

	seq, err := redisClient.Incr(ctx, key).Result()
	if err != nil {
		logger.Error(nil, "生成工单编号失败: %v", err)
		return "", err
	}

	// 设置过期时间
	redisClient.Expire(ctx, key, 24*time.Hour)

	// 格式：YYYYMMDD + 6位序列
	ticketNo := fmt.Sprintf("%s%06d", dateStr, seq)
	return ticketNo, nil
}

// Create 创建工单
func (s *ticketService) Create(ctx context.Context, req dto.CreateTicketReq, operator string, operatorID uint64) (*dto.CreateTicketResp, error) {
	s.initRepos()

	// 生成工单编号
	ticketNo, err := s.generateTicketNo(ctx)
	if err != nil {
		return nil, err
	}

	// 解析投诉时间
	var complaintTime *time.Time
	if req.ComplaintTime != "" {
		t, err := time.Parse("2006-01-02 15:04:05", req.ComplaintTime)
		if err != nil {
			return nil, errors.New("投诉时间格式错误")
		}
		complaintTime = &t
	}

	// 查询分类名称
	categoryName1, categoryName2, err := s.getCategoryNames(ctx, req.CategoryID1, req.CategoryID2)
	if err != nil {
		return nil, err
	}

	// 创建工单
	ticket := &model.Ticket{
		TicketNo:        ticketNo,
		BusinessType:    req.BusinessType,
		Source:          model.TicketSource(req.Source),
		CreateType:      model.TicketCreateType(req.CreateType),
		CreatedBy:       operator,
		CreatorID:       operatorID,
		ComplaintTime:   complaintTime,
		ComplaintPhone:  req.ComplaintPhone,
		CategoryID1:     req.CategoryID1,
		CategoryName1:   categoryName1,
		CategoryID2:     req.CategoryID2,
		CategoryName2:   categoryName2,
		RelatedPolicyNo: req.RelatedPolicyNo,
		Remark:          req.Remark,
		Status:          model.TicketStatusPendingAssign,
	}

	if err := s.ticketRepo.Create(ctx, ticket); err != nil {
		logger.Error(nil, "创建工单失败: %v", err)
		return nil, err
	}

	// 创建反馈内容
	if req.Source == 1 { // 一线升级
		callTime, _ := time.Parse("2006-01-02 15:04:05", req.CallTime)
		feedback := &model.TicketFeedbackFirstLine{
			TicketID:      ticket.ID,
			CallTime:      &callTime,
			CallPhone:     req.CallPhone,
			UpgradeReason: req.UpgradeReason,
			CategoryID1:   req.CategoryID1,
			CategoryName1: categoryName1,
			CategoryID2:   req.CategoryID2,
			CategoryName2: categoryName2,
			RelatedPolicy: req.RelatedPolicy,
			ServiceRecord: req.ServiceRecord,
			SeatName:      req.SeatName,
			SeatID:        req.SeatID,
			CreatedBy:     operator,
			CreatorID:     operatorID,
		}
		if err := s.feedbackFirstLineRepo.Create(ctx, feedback); err != nil {
			logger.Error(nil, "创建反馈内容失败: %v", err)
			return nil, err
		}
	} else { // 其他来源
		feedback := &model.TicketFeedbackText{
			TicketID:  ticket.ID,
			Content:   req.FeedbackContent,
			CreatedBy: operator,
			CreatorID: operatorID,
		}
		if err := s.feedbackTextRepo.Create(ctx, feedback); err != nil {
			logger.Error(nil, "创建反馈内容失败: %v", err)
			return nil, err
		}
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:     ticket.ID,
		TicketNo:     ticket.TicketNo,
		Action:       model.TicketFlowActionCreate,
		BeforeStatus: 0,
		AfterStatus:  ticket.Status,
		OperatorID:   operatorID,
		OperatorName: operator,
	}
	s.flowRepo.Create(ctx, flow)

	return &dto.CreateTicketResp{
		TicketID:   ticket.ID,
		TicketNo:   ticket.TicketNo,
		Status:     int(ticket.Status),
		StatusName: ticket.Status.GetStatusName(),
	}, nil
}

// CheckExist 检查工单是否存在
func (s *ticketService) CheckExist(ctx context.Context, req dto.CheckTicketExistReq) (*dto.CheckTicketExistResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByComplaintPhone(ctx, req.ComplaintPhone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.CheckTicketExistResp{Exist: false}, nil
		}
		return nil, err
	}

	return &dto.CheckTicketExistResp{
		Exist:      true,
		TicketID:   ticket.ID,
		TicketNo:   ticket.TicketNo,
		Status:     int(ticket.Status),
		StatusName: ticket.Status.GetStatusName(),
	}, nil
}

// getCategoryNames 获取分类名称
func (s *ticketService) getCategoryNames(ctx context.Context, categoryID1, categoryID2 int) (string, string, error) {
	// 查询一级分类名称
	items1, err := s.dictRepo.ListByDictKey(ctx, "serviceCategoryL1")
	if err != nil {
		return "", "", err
	}
	var categoryName1 string
	for _, item := range items1 {
		if item.Value == strconv.Itoa(categoryID1) {
			categoryName1 = item.Label
			break
		}
	}

	// 查询二级分类名称
	items2, err := s.dictRepo.ListByDictKeyAndGroup(ctx, "serviceCategoryL2", strconv.Itoa(categoryID1))
	if err != nil {
		return "", "", err
	}
	var categoryName2 string
	for _, item := range items2 {
		if item.Value == strconv.Itoa(categoryID2) {
			categoryName2 = item.Label
			break
		}
	}

	return categoryName1, categoryName2, nil
}

// List 工单列表
func (s *ticketService) List(ctx context.Context, req dto.TicketListReq) (*dto.TicketListResp, error) {
	s.initRepos()

	var startTime, endTime *time.Time
	if req.StartTime != "" {
		t, _ := time.Parse("2006-01-02", req.StartTime)
		startTime = &t
	}
	if req.EndTime != "" {
		t, _ := time.Parse("2006-01-02", req.EndTime)
		endTime = &t
	}

	query := dao.TicketListQuery{
		TicketNo:       req.TicketNo,
		ComplaintPhone: req.ComplaintPhone,
		Status:         req.Status,
		AssigneeID:     req.AssigneeID,
		CategoryID1:    req.CategoryID1,
		StartTime:      startTime,
		EndTime:        endTime,
		Page:           req.Page,
		PageSize:       req.PageSize,
	}

	tickets, total, err := s.ticketRepo.List(ctx, query)
	if err != nil {
		return nil, err
	}

	list := make([]dto.TicketListItem, 0, len(tickets))
	for _, ticket := range tickets {
		list = append(list, dto.TicketListItem{
			TicketID:       ticket.ID,
			TicketNo:       ticket.TicketNo,
			BusinessType:   ticket.BusinessType,
			Source:         int(ticket.Source),
			SourceName:     ticket.Source.GetSourceName(),
			Status:         int(ticket.Status),
			StatusName:     ticket.Status.GetStatusName(),
			ComplaintPhone: ticket.ComplaintPhone,
			CategoryID1:    ticket.CategoryID1,
			CategoryName1:  ticket.CategoryName1,
			CategoryID2:    ticket.CategoryID2,
			CategoryName2:  ticket.CategoryName2,
			AssigneeID:     ticket.AssigneeID,
			AssigneeName:   ticket.AssigneeName,
			CreatedBy:      ticket.CreatedBy,
			CreatedAt:      dto.FormatTime(&ticket.CreatedAt),
			UpdatedAt:      dto.FormatTime(&ticket.UpdatedAt),
		})
	}

	return &dto.TicketListResp{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// Detail 工单详情
func (s *ticketService) Detail(ctx context.Context, req dto.TicketDetailReq) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	// 查询反馈内容
	feedbackList := make([]dto.TicketFeedbackItem, 0)
	if ticket.Source == model.TicketSourceFirstLine {
		feedbacks, err := s.feedbackFirstLineRepo.ListByTicketID(ctx, ticket.ID)
		if err == nil {
			for _, f := range feedbacks {
				feedbackList = append(feedbackList, dto.TicketFeedbackItem{
					FeedbackID:    f.ID,
					CallTime:      dto.FormatTime(f.CallTime),
					CallPhone:     f.CallPhone,
					UpgradeReason: f.UpgradeReason,
					CategoryID1:   f.CategoryID1,
					CategoryName1: f.CategoryName1,
					CategoryID2:   f.CategoryID2,
					CategoryName2: f.CategoryName2,
					RelatedPolicy: f.RelatedPolicy,
					ServiceRecord: f.ServiceRecord,
					SeatName:      f.SeatName,
					CreatedBy:     f.CreatedBy,
					CreatedAt:     dto.FormatTime(&f.CreatedAt),
				})
			}
		}
	} else {
		feedbacks, err := s.feedbackTextRepo.ListByTicketID(ctx, ticket.ID)
		if err == nil {
			for _, f := range feedbacks {
				feedbackList = append(feedbackList, dto.TicketFeedbackItem{
					FeedbackID: f.ID,
					Content:    f.Content,
					CreatedBy:  f.CreatedBy,
					CreatedAt:  dto.FormatTime(&f.CreatedAt),
				})
			}
		}
	}

	return &dto.TicketDetailResp{
		TicketID:        ticket.ID,
		TicketNo:        ticket.TicketNo,
		BusinessType:    ticket.BusinessType,
		Source:          int(ticket.Source),
		SourceName:      ticket.Source.GetSourceName(),
		CreateType:      int(ticket.CreateType),
		CreateTypeName:  s.getCreateTypeName(ticket.CreateType),
		Status:          int(ticket.Status),
		StatusName:      ticket.Status.GetStatusName(),
		ComplaintTime:   dto.FormatTime(ticket.ComplaintTime),
		ComplaintPhone:  ticket.ComplaintPhone,
		CategoryID1:     ticket.CategoryID1,
		CategoryName1:   ticket.CategoryName1,
		CategoryID2:     ticket.CategoryID2,
		CategoryName2:   ticket.CategoryName2,
		RelatedPolicyNo: ticket.RelatedPolicyNo,
		AssigneeID:      ticket.AssigneeID,
		AssigneeName:    ticket.AssigneeName,
		SuspendType:     int(ticket.SuspendType),
		SuspendTypeName: ticket.SuspendType.GetSuspendTypeName(),
		SuspendReason:   ticket.SuspendReason,
		SuspendTime:     dto.FormatTime(ticket.SuspendTime),
		ResumeTime:      dto.FormatTime(ticket.ResumeTime),
		CloseReason:     ticket.CloseReason,
		CloseTime:       dto.FormatTime(ticket.CloseTime),
		Satisfaction:    ticket.Satisfaction,
		Remark:          ticket.Remark,
		CreatedBy:       ticket.CreatedBy,
		CreatorID:       ticket.CreatorID,
		CreatedAt:       dto.FormatTime(&ticket.CreatedAt),
		UpdatedAt:       dto.FormatTime(&ticket.UpdatedAt),
		FeedbackList:    feedbackList,
	}, nil
}

// getCreateTypeName 获取创建方式名称
func (s *ticketService) getCreateTypeName(createType model.TicketCreateType) string {
	switch createType {
	case model.TicketCreateTypeAuto:
		return "自动创建"
	case model.TicketCreateTypeManual:
		return "手动创建"
	default:
		return "未知"
	}
}

// Update 修改工单
func (s *ticketService) Update(ctx context.Context, req dto.UpdateTicketReq, operator string) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if ticket.IsClosed() {
		return errors.New("已关闭工单不能修改")
	}

	// 更新字段
	if req.BusinessType != "" {
		ticket.BusinessType = req.BusinessType
	}
	if req.CategoryID1 > 0 {
		ticket.CategoryID1 = req.CategoryID1
	}
	if req.CategoryID2 > 0 {
		ticket.CategoryID2 = req.CategoryID2
	}
	if req.RelatedPolicyNo != "" {
		ticket.RelatedPolicyNo = req.RelatedPolicyNo
	}
	if req.Remark != "" {
		ticket.Remark = req.Remark
	}

	if err := s.ticketRepo.Update(ctx, ticket); err != nil {
		return err
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:     ticket.ID,
		TicketNo:     ticket.TicketNo,
		Action:       model.TicketFlowActionUpdate,
		BeforeStatus: ticket.Status,
		AfterStatus:  ticket.Status,
		OperatorName: operator,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// Close 关闭工单
func (s *ticketService) Close(ctx context.Context, req dto.CloseTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if !ticket.CanClose() {
		return errors.New("当前状态不能关闭工单")
	}

	beforeStatus := ticket.Status
	if err := s.ticketRepo.Close(ctx, req.TicketID, req.CloseReason, req.Satisfaction); err != nil {
		return err
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:     ticket.ID,
		TicketNo:     ticket.TicketNo,
		Action:       model.TicketFlowActionClose,
		BeforeStatus: beforeStatus,
		AfterStatus:  model.TicketStatusClosed,
		OperatorID:   operatorID,
		OperatorName: operator,
		Content:      req.CloseReason,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// Suspend 挂起工单
func (s *ticketService) Suspend(ctx context.Context, req dto.SuspendTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if !ticket.CanSuspend() {
		return errors.New("当前状态不能挂起工单")
	}

	beforeStatus := ticket.Status
	if err := s.ticketRepo.Suspend(ctx, req.TicketID, model.SuspendType(req.SuspendType), req.SuspendReason); err != nil {
		return err
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:     ticket.ID,
		TicketNo:     ticket.TicketNo,
		Action:       model.TicketFlowActionSuspend,
		BeforeStatus: beforeStatus,
		AfterStatus:  model.TicketStatusSuspended,
		OperatorID:   operatorID,
		OperatorName: operator,
		Content:      req.SuspendReason,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// Unsuspend 解除挂起
func (s *ticketService) Unsuspend(ctx context.Context, req dto.UnsuspendTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if ticket.Status != model.TicketStatusSuspended {
		return errors.New("当前状态不是挂起状态")
	}

	beforeStatus := ticket.Status
	if err := s.ticketRepo.Unsuspend(ctx, req.TicketID); err != nil {
		return err
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:     ticket.ID,
		TicketNo:     ticket.TicketNo,
		Action:       model.TicketFlowActionUnsuspend,
		BeforeStatus: beforeStatus,
		AfterStatus:  model.TicketStatusPending,
		OperatorID:   operatorID,
		OperatorName: operator,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// Resume 恢复工单
func (s *ticketService) Resume(ctx context.Context, req dto.ResumeTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if !ticket.CanResume() {
		return errors.New("当前状态不能恢复工单")
	}

	beforeStatus := ticket.Status
	if err := s.ticketRepo.Resume(ctx, req.TicketID); err != nil {
		return err
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:     ticket.ID,
		TicketNo:     ticket.TicketNo,
		Action:       model.TicketFlowActionResume,
		BeforeStatus: beforeStatus,
		AfterStatus:  model.TicketStatusProcessing,
		OperatorID:   operatorID,
		OperatorName: operator,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// AppendFeedback 追加反馈
func (s *ticketService) AppendFeedback(ctx context.Context, req dto.AppendFeedbackReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if ticket.IsClosed() {
		return errors.New("已关闭工单不能追加反馈")
	}

	// 查询分类名称
	categoryName1, categoryName2, err := s.getCategoryNames(ctx, req.CategoryID1, req.CategoryID2)
	if err != nil {
		return err
	}

	// 创建反馈内容
	if ticket.Source == model.TicketSourceFirstLine {
		callTime, _ := time.Parse("2006-01-02 15:04:05", req.CallTime)
		feedback := &model.TicketFeedbackFirstLine{
			TicketID:      ticket.ID,
			CallTime:      &callTime,
			CallPhone:     req.CallPhone,
			UpgradeReason: req.UpgradeReason,
			CategoryID1:   req.CategoryID1,
			CategoryName1: categoryName1,
			CategoryID2:   req.CategoryID2,
			CategoryName2: categoryName2,
			RelatedPolicy: req.RelatedPolicy,
			ServiceRecord: req.ServiceRecord,
			SeatName:      req.SeatName,
			SeatID:        req.SeatID,
			CreatedBy:     operator,
			CreatorID:     operatorID,
		}
		if err := s.feedbackFirstLineRepo.Create(ctx, feedback); err != nil {
			return err
		}
	} else {
		feedback := &model.TicketFeedbackText{
			TicketID:  ticket.ID,
			Content:   req.FeedbackContent,
			CreatedBy: operator,
			CreatorID: operatorID,
		}
		if err := s.feedbackTextRepo.Create(ctx, feedback); err != nil {
			return err
		}
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:     ticket.ID,
		TicketNo:     ticket.TicketNo,
		Action:       model.TicketFlowActionAppend,
		BeforeStatus: ticket.Status,
		AfterStatus:  ticket.Status,
		OperatorID:   operatorID,
		OperatorName: operator,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// Assign 分配工单
func (s *ticketService) Assign(ctx context.Context, req dto.AssignTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if !ticket.CanAssign() {
		return errors.New("当前状态不能分配工单")
	}

	// 查询处理人姓名（这里简化处理，实际应该从用户服务查询）
	assigneeName := strconv.FormatUint(req.AssigneeID, 10)

	beforeStatus := ticket.Status
	oldAssigneeID := ticket.AssigneeID
	oldAssigneeName := ticket.AssigneeName

	if err := s.ticketRepo.Assign(ctx, req.TicketID, req.AssigneeID, assigneeName); err != nil {
		return err
	}

	// 更新状态为待处理
	if ticket.Status == model.TicketStatusPendingAssign {
		s.ticketRepo.UpdateStatus(ctx, req.TicketID, model.TicketStatusPending)
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:        ticket.ID,
		TicketNo:        ticket.TicketNo,
		Action:          model.TicketFlowActionAssign,
		BeforeStatus:    beforeStatus,
		AfterStatus:     model.TicketStatusPending,
		OperatorID:      operatorID,
		OperatorName:    operator,
		OldAssigneeID:   oldAssigneeID,
		OldAssigneeName: oldAssigneeName,
		NewAssigneeID:   req.AssigneeID,
		NewAssigneeName: assigneeName,
		Content:         req.Remark,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// BatchAssign 批量分配工单
func (s *ticketService) BatchAssign(ctx context.Context, req dto.BatchAssignTicketReq, operator string, operatorID uint64) (*dto.BatchAssignTicketResp, error) {
	s.initRepos()

	successCount := 0
	failCount := 0

	for _, ticketID := range req.TicketIDs {
		assignReq := dto.AssignTicketReq{
			TicketID:   ticketID,
			AssigneeID: req.AssigneeID,
			Remark:     req.Remark,
		}
		if err := s.Assign(ctx, assignReq, operator, operatorID); err != nil {
			failCount++
			logger.Error(nil, "批量分配工单失败, ticketId: %d, err: %v", ticketID, err)
		} else {
			successCount++
		}
	}

	return &dto.BatchAssignTicketResp{
		SuccessCount: successCount,
		FailCount:    failCount,
	}, nil
}

// Transfer 转分配工单
func (s *ticketService) Transfer(ctx context.Context, req dto.TransferTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if ticket.IsClosed() {
		return errors.New("已关闭工单不能转分配")
	}

	// 查询处理人姓名（这里简化处理）
	assigneeName := strconv.FormatUint(req.AssigneeID, 10)

	oldAssigneeID := ticket.AssigneeID
	oldAssigneeName := ticket.AssigneeName

	if err := s.ticketRepo.Assign(ctx, req.TicketID, req.AssigneeID, assigneeName); err != nil {
		return err
	}

	// 记录流转日志
	flow := &model.TicketFlow{
		TicketID:        ticket.ID,
		TicketNo:        ticket.TicketNo,
		Action:          model.TicketFlowActionTransfer,
		BeforeStatus:    ticket.Status,
		AfterStatus:     ticket.Status,
		OperatorID:      operatorID,
		OperatorName:    operator,
		OldAssigneeID:   oldAssigneeID,
		OldAssigneeName: oldAssigneeName,
		NewAssigneeID:   req.AssigneeID,
		NewAssigneeName: assigneeName,
		Content:         req.Remark,
	}
	s.flowRepo.Create(ctx, flow)

	return nil
}

// GenerateServiceRecordNo 生成服务记录编号
func GenerateServiceRecordNo() string {
	timestamp := time.Now().Format("20060102150405")
	random := rand.Intn(10000)
	return fmt.Sprintf("SR%s%04d", timestamp, random)
}
