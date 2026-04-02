package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
)

// TicketService 工单服务接口
type TicketService interface {
	Create(ctx context.Context, req dto.CreateTicketReq, operator string, operatorID uint64) (*dto.CreateTicketResp, error)
	CheckExist(ctx context.Context, req dto.CheckTicketExistReq) (*dto.CheckTicketExistResp, error)
	List(ctx context.Context, req dto.TicketListReq, userID uint, username string) (*dto.TicketListResp, error)
	Detail(ctx context.Context, req dto.TicketDetailReq) (*dto.TicketDetailResp, error)
	Update(ctx context.Context, req dto.UpdateTicketReq, operator string, operatorID uint64) error
	Close(ctx context.Context, req dto.CloseTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Suspend(ctx context.Context, req dto.SuspendTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Unsuspend(ctx context.Context, req dto.UnsuspendTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Resume(ctx context.Context, req dto.ResumeTicketReq, operator string, operatorID uint64) error
	AppendFeedback(ctx context.Context, req dto.AppendFeedbackReq, operator string, operatorID uint64) error
	Assign(ctx context.Context, req dto.AssignTicketReq, operator string, operatorID uint64) error
	BatchAssign(ctx context.Context, req dto.BatchAssignTicketReq, operator string, operatorID uint64) (*dto.BatchAssignTicketResp, error)
	Transfer(ctx context.Context, req dto.TransferTicketReq, operator string, operatorID uint64) error
}

// ticketService 工单服务实现
type ticketService struct {
	ticketRepo            dao.TicketRepository
	feedbackFirstLineRepo dao.TicketFeedbackFirstLineRepository
	feedbackTextRepo      dao.TicketFeedbackTextRepository
	dictRepo              dao.DictRepository
	roleRepo              dao.RoleRepository
	userRepo              dao.UserRepository
	logDAO                *dao.OperationLogDAO
	summaryRepo           dao.TaskCallServiceSummaryRepository
	templateRepo          dao.ServiceSummaryTemplateRepository
	once                  sync.Once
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
		s.dictRepo = dao.NewDictRepository(db)
		s.roleRepo = dao.NewRoleRepository(db)
		s.userRepo = dao.NewUserRepository(db)
		s.logDAO = dao.NewOperationLogDAO(db)
		s.summaryRepo = dao.NewTaskCallServiceSummaryRepository(db)
		s.templateRepo = dao.NewServiceSummaryTemplateRepository(db)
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
		logger.Errorf(nil, "生成工单编号失败: %v", err)
		return "", err
	}

	// 设置过期时间
	const expireHours = 24
	redisClient.Expire(ctx, key, expireHours*time.Hour)

	// 格式：YYYYMMDD + 6位序列
	ticketNo := fmt.Sprintf("%s%06d", dateStr, seq)
	return ticketNo, nil
}

// Create 创建工单
//
//nolint:maintidx
func (s *ticketService) Create(ctx context.Context, req dto.CreateTicketReq, operator string, operatorID uint64) (*dto.CreateTicketResp, error) {
	s.initRepos()

	// 生成工单编号
	ticketNo, err := s.generateTicketNo(ctx)
	if err != nil {
		return nil, err
	}

	// 解析投诉时间（使用本地时区）
	var complaintTime *time.Time
	if req.ComplaintTime != "" {
		loc, _ := time.LoadLocation("Asia/Shanghai")
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.ComplaintTime, loc)
		if err != nil {
			return nil, errors.New("投诉时间格式错误")
		}
		complaintTime = &t
	}

	// 创建工单
	ticket := &model.Ticket{
		AuditModel: model.AuditModel{
			CreatedBy: uint(operatorID),
			UpdatedBy: uint(operatorID),
		},
		TicketNo:          ticketNo,
		BusinessType:      req.BusinessType,
		Source:            model.TicketSource(req.Source),
		CreateType:        model.TicketCreateType(req.CreateType),
		ComplaintTime:     complaintTime,
		ComplaintPhone:    req.ComplaintPhone,
		Category1:         req.Category1,
		Category2:         req.Category2,
		Remark:            req.Remark,
		PolicyholderPhone: req.PolicyholderPhone,
		PolicyholderName:  req.PolicyholderName,
	}

	// 如果指定了处理人，设置处理人信息并设置状态为待处理
	if req.AssigneeID != 0 {
		ticket.AssigneeID = req.AssigneeID
		ticket.AssigneeName = operator
		ticket.Status = model.TicketStatusPending
	} else {
		// 未指定处理人，设置状态为待分配
		ticket.Status = model.TicketStatusPendingAssign
	}

	// 检查 context 是否包含日志上下文
	if logCtx := gormplugin.GetLogContext(ctx); logCtx == nil {
		fmt.Printf("[DEBUG] ticketService.Create: logCtx is nil!\n")
	} else {
		fmt.Printf("[DEBUG] ticketService.Create: logCtx.OperatorName=%s\n", logCtx.OperatorName)
	}

	if err := s.ticketRepo.Create(ctx, ticket); err != nil {
		logger.Errorf(nil, "创建工单失败: %v", err)
		return nil, err
	}

	// 创建反馈内容
	if req.Source == 1 { // 一线升级
		loc, _ := time.LoadLocation("Asia/Shanghai")
		callTime, _ := time.ParseInLocation("2006-01-02 15:04:05", req.CallTime, loc)
		feedback := &model.TicketFeedbackFirstLine{
			AuditModel: model.AuditModel{
				CreatedBy: uint(operatorID),
				UpdatedBy: uint(operatorID),
			},
			TicketID:      uint64(ticket.ID),
			MainID:        req.MainID,
			CallTime:      &callTime,
			CallPhone:     req.CallPhone,
			UpgradeReason: req.UpgradeReason,
			RelatedPolicy: req.RelatedPolicy,
			SeatName:      req.SeatName,
			SeatID:        req.SeatID,
		}
		if err := s.feedbackFirstLineRepo.Create(ctx, feedback); err != nil {
			logger.Errorf(nil, "创建反馈内容失败: %v", err)
			return nil, err
		}
	} else { // 其他来源
		feedback := &model.TicketFeedbackText{
			AuditModel: model.AuditModel{
				CreatedBy: uint(operatorID),
				UpdatedBy: uint(operatorID),
			},
			TicketID: uint64(ticket.ID),
			Content:  req.FeedbackContent,
		}
		if err := s.feedbackTextRepo.Create(ctx, feedback); err != nil {
			logger.Errorf(nil, "创建反馈内容失败: %v", err)
			return nil, err
		}
	}

	// 构建反馈列表
	var feedbackList []dto.TicketFeedbackItem
	if req.Source == 1 {
		loc, _ := time.LoadLocation("Asia/Shanghai")
		callTime, _ := time.ParseInLocation("2006-01-02 15:04:05", req.CallTime, loc)
		var relatedPolicys []string
		if req.RelatedPolicy != "" {
			relatedPolicys = strings.Split(req.RelatedPolicy, ",")
		}
		feedbackList = append(feedbackList, dto.TicketFeedbackItem{
			MainID:        req.MainID,
			CallTime:      callTime.Format("2006-01-02 15:04:05"),
			CallPhone:     req.CallPhone,
			UpgradeReason: req.UpgradeReason,
			RelatedPolicy: relatedPolicys,
			SeatName:      req.SeatName,
			CreatedBy:     operator,
			CreatedAt:     time.Now().Format("2006-01-02 15:04:05"),
		})
	}

	// 格式化投诉时间
	var complaintTimeStr string
	if ticket.ComplaintTime != nil {
		complaintTimeStr = ticket.ComplaintTime.Format("2006-01-02 15:04:05")
	}

	// 操作日志通过GORM钩子自动记录

	return &dto.CreateTicketResp{
		TicketID:        uint64(ticket.ID),
		TicketNo:        ticket.TicketNo,
		BusinessType:    ticket.BusinessType,
		Source:          int(ticket.Source),
		SourceName:      ticket.Source.GetSourceName(),
		CreateType:      int(ticket.CreateType),
		CreateTypeName:  s.getCreateTypeName(ticket.CreateType),
		Status:          int(ticket.Status),
		StatusName:      ticket.Status.GetStatusName(),
		ComplaintTime:   complaintTimeStr,
		ComplaintPhone:  ticket.ComplaintPhone,
		Category1:       ticket.Category1,
		Category2:       ticket.Category2,
		Remark:          ticket.Remark,
		CreatedBy:       operator,
		CreatorID:       operatorID,
		CreatedAt:       ticket.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:       ticket.UpdatedAt.Format("2006-01-02 15:04:05"),
		FeedbackList:    feedbackList,
		FeedbackContent: req.FeedbackContent,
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
		TicketID:   uint64(ticket.ID),
		TicketNo:   ticket.TicketNo,
		Status:     int(ticket.Status),
		StatusName: ticket.Status.GetStatusName(),
	}, nil
}

// List 工单列表
func (s *ticketService) List(ctx context.Context, req dto.TicketListReq, userID uint, username string) (*dto.TicketListResp, error) {
	s.initRepos()

	var startTime, endTime *time.Time
	loc, _ := time.LoadLocation("Asia/Shanghai")
	if req.StartTime != "" {
		// 尝试解析完整时间格式，失败则尝试日期格式
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.StartTime, loc)
		if err != nil {
			t, _ = time.ParseInLocation("2006-01-02", req.StartTime, loc)
		}
		startTime = &t
	}
	if req.EndTime != "" {
		// 尝试解析完整时间格式，失败则尝试日期格式
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.EndTime, loc)
		if err != nil {
			t, _ = time.ParseInLocation("2006-01-02", req.EndTime, loc)
		}
		endTime = &t
	}

	// 检查用户是否有查看全量工单的权限（管理员或二线客服）
	// canViewAll := s.canViewAllTickets(ctx, userID)

	// // 如果没有全量查看权限，只能查看处理人是自己的工单
	// var assigneeID uint64
	// if !canViewAll {
	// 	assigneeID = uint64(userID)
	// } else {
	// 	// 有全量查看权限，但如果请求中指定了处理人，则使用请求中的值
	// 	assigneeID = req.AssigneeID
	// }

	query := dao.TicketListQuery{
		TicketNo:          req.TicketNo,
		ComplaintPhone:    req.ComplaintPhone,
		ComplaintTime:     req.ComplaintTime,
		Status:            req.Status,
		StatusList:        req.StatusList,
		AssigneeID:        req.AssigneeID,
		BusinessType:      req.BusinessType,
		Source:            req.Source,
		Category1:         req.Category1,
		Category2:         req.Category2,
		StartTime:         startTime,
		EndTime:           endTime,
		Page:              req.Page,
		PageSize:          req.PageSize,
		Keyword:           req.Keyword,
		PolicyholderPhone: req.PolicyholderPhone,
		PolicyholderName:  req.PolicyholderName,
	}

	tickets, total, err := s.ticketRepo.List(ctx, query)
	if err != nil {
		return nil, err
	}

	list := make([]dto.TicketListItem, 0, len(tickets))
	for _, ticket := range tickets {
		// 获取分类label
		label1, label2 := s.getCategoryLabels(ctx, ticket.Category1, ticket.Category2)
		list = append(list, dto.TicketListItem{
			TicketID:          uint64(ticket.ID),
			TicketNo:          ticket.TicketNo,
			BusinessType:      ticket.BusinessType,
			Source:            int(ticket.Source),
			SourceName:        ticket.Source.GetSourceName(),
			Status:            int(ticket.Status),
			StatusName:        ticket.Status.GetStatusName(),
			ComplaintTime:     dto.FormatTime(ticket.ComplaintTime),
			ComplaintPhone:    ticket.ComplaintPhone,
			PolicyholderPhone: ticket.PolicyholderPhone,
			PolicyholderName:  ticket.PolicyholderName,
			Category1:         ticket.Category1,
			CategoryLabel1:    label1,
			Category2:         ticket.Category2,
			CategoryLabel2:    label2,
			AssigneeID:        ticket.AssigneeID,
			AssigneeName:      ticket.AssigneeName,
			CreatedBy:         strconv.Itoa(int(ticket.CreatedBy)),
			CreatedAt:         dto.FormatTime(&ticket.CreatedAt),
			UpdatedAt:         dto.FormatTime(&ticket.UpdatedAt),
		})
	}

	return &dto.TicketListResp{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// getCategoryLabels 获取分类的label值
func (s *ticketService) getCategoryLabels(ctx context.Context, category1, category2 string) (string, string) {
	var label1, label2 string

	// 查询一级分类label
	if category1 != "" {
		label1, _ = s.getDictLabelByValue(ctx, "serviceCategoryL1", category1, "")
	}

	// 查询二级分类label
	if category2 != "" {
		label2, _ = s.getDictLabelByValue(ctx, "serviceCategoryL2", category2, category1)
	}

	return label1, label2
}

// getDictLabelByValue 根据字典value获取label（支持根据data_type进行类型转换）
func (s *ticketService) getDictLabelByValue(ctx context.Context, dictKey, value, group string) (string, error) {
	// 获取字典类型信息
	dictType, err := s.dictRepo.GetDictType(ctx, dictKey)
	if err != nil {
		return "", err
	}

	// 根据是否有group选择查询方法
	var items []*dao.SysDictItem
	if group != "" {
		items, err = s.dictRepo.ListByDictKeyAndGroup(ctx, dictKey, group)
	} else {
		items, err = s.dictRepo.ListByDictKey(ctx, dictKey)
	}
	if err != nil {
		return "", err
	}

	// 根据data_type进行value比较
	for _, item := range items {
		if s.compareDictValue(item.Value, value, dictType.DataType) {
			return item.Label, nil
		}
	}

	return "", nil
}

// compareDictValue 根据data_type比较字典value
func (s *ticketService) compareDictValue(dictValue, compareValue, dataType string) bool {
	switch dataType {
	case "int", "integer", "number":
		// 数字类型：将字符串转换为数字后比较
		dv, err1 := strconv.Atoi(dictValue)
		cv, err2 := strconv.Atoi(compareValue)
		if err1 == nil && err2 == nil {
			return dv == cv
		}
		// 转换失败则按字符串比较
		return dictValue == compareValue
	case "bool", "boolean":
		// 布尔类型
		dv, err1 := strconv.ParseBool(dictValue)
		cv, err2 := strconv.ParseBool(compareValue)
		if err1 == nil && err2 == nil {
			return dv == cv
		}
		return dictValue == compareValue
	default:
		// 默认按字符串比较
		return dictValue == compareValue
	}
}

// isAdmin 检查用户是否为管理员
// 管理员角色code为 "admin"
//nolint:unused
func (s *ticketService) isAdmin(ctx context.Context, userID uint) bool {
	roles, err := s.roleRepo.FindRolesByUserID(ctx, userID)
	if err != nil {
		logger.Errorf(nil, "获取用户角色失败: %v", err)
		return false
	}

	for _, role := range roles {
		if role.Code == "admin" {
			return true
		}
	}
	return false
}

// canViewAllTickets 检查用户是否有查看全量工单的权限（管理员或二线客服）
//nolint:unused
func (s *ticketService) canViewAllTickets(ctx context.Context, userID uint) bool {
	roles, err := s.roleRepo.FindRolesByUserID(ctx, userID)
	if err != nil {
		logger.Errorf(nil, "获取用户角色失败: %v", err)
		return false
	}

	for _, role := range roles {
		// 管理员或二线客服都可以查看全量工单
		if role.Code == "admin" || role.Code == "secondLineSeat" {
			return true
		}
	}
	return false
}

// Detail 工单详情
//nolint:maintidx
func (s *ticketService) Detail(ctx context.Context, req dto.TicketDetailReq) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	// 查询反馈内容
	var feedbackList []dto.TicketFeedbackItem
	var feedbackContent string
	if ticket.Source == model.TicketSourceFirstLine {
		feedbacks, err := s.feedbackFirstLineRepo.ListByTicketID(ctx, uint64(ticket.ID))
		if err == nil {
			for _, f := range feedbacks {
				relatedPolicys := []string{}
				if f.RelatedPolicy != "" {
					relatedPolicys = strings.Split(f.RelatedPolicy, ",")
				}

				// 根据 MainID 查询服务总结信息
				remark := ""
				serviceTemplateName := ""
				if f.MainID != "" {
					summary, err := s.summaryRepo.FindLatestByMainID(ctx, f.MainID)
					if err == nil && summary != nil {
						// 使用服务总结表中的备注
						if summary.Remark != "" {
							remark = summary.Remark
						}
						// 查询模板名称
						if summary.TemplateID != "" {
							template, err := s.templateRepo.FindByTemplateID(ctx, summary.TemplateID)
							if err == nil && template != nil {
								serviceTemplateName = template.TemplateName
							}
						}
					}
				}

				feedbackList = append(feedbackList, dto.TicketFeedbackItem{
					FeedbackID:          uint64(f.ID),
					MainID:              f.MainID,
					CallTime:            dto.FormatTime(f.CallTime),
					CallPhone:           f.CallPhone,
					UpgradeReason:       f.UpgradeReason,
					RelatedPolicy:       relatedPolicys,
					Remark:              remark,
					ServiceTemplateName: serviceTemplateName,
					SeatName:            f.SeatName,
					CreatedBy:           strconv.Itoa(int(f.CreatedBy)),
					CreatedAt:           dto.FormatTime(&f.CreatedAt),
				})
			}
		}
	} else {
		feedbacks, err := s.feedbackTextRepo.ListByTicketID(ctx, uint64(ticket.ID))
		if err == nil && len(feedbacks) > 0 {
			for _, f := range feedbacks {
				feedbackContent += f.Content + "\n"
			}
		}
	}

	// 获取分类label
	label1, label2 := s.getCategoryLabels(ctx, ticket.Category1, ticket.Category2)

	return &dto.TicketDetailResp{
		TicketID:          uint64(ticket.ID),
		TicketNo:          ticket.TicketNo,
		BusinessType:      ticket.BusinessType,
		Source:            int(ticket.Source),
		SourceName:        ticket.Source.GetSourceName(),
		CreateType:        int(ticket.CreateType),
		CreateTypeName:    s.getCreateTypeName(ticket.CreateType),
		Status:            int(ticket.Status),
		StatusName:        ticket.Status.GetStatusName(),
		ComplaintTime:     dto.FormatTime(ticket.ComplaintTime),
		ComplaintPhone:    ticket.ComplaintPhone,
		PolicyholderPhone: ticket.PolicyholderPhone,
		PolicyholderName:  ticket.PolicyholderName,
		Category1:         ticket.Category1,
		CategoryLabel1:    label1,
		Category2:         ticket.Category2,
		CategoryLabel2:    label2,
		AssigneeID:        ticket.AssigneeID,
		AssigneeName:      ticket.AssigneeName,
		SuspendType:       int(ticket.SuspendType),
		SuspendTypeName:   ticket.SuspendType.GetSuspendTypeName(),
		SuspendReason:     ticket.SuspendReason,
		SuspendTime:       dto.FormatTime(ticket.SuspendTime),
		ResumeTime:        dto.FormatTime(ticket.ResumeTime),
		CloseReason:       ticket.CloseReason,
		CloseTime:         dto.FormatTime(ticket.CloseTime),
		Satisfaction:      ticket.Satisfaction,
		Remark:            ticket.Remark,
		CreatedBy:         strconv.Itoa(int(ticket.CreatedBy)),
		CreatedAt:         dto.FormatTime(&ticket.CreatedAt),
		UpdatedAt:         dto.FormatTime(&ticket.UpdatedAt),
		FeedbackList:      feedbackList,
		FeedbackContent:   feedbackContent,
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
func (s *ticketService) Update(ctx context.Context, req dto.UpdateTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if ticket.IsClosed() {
		return errors.New("已关闭工单不能修改")
	}

	// 保存更新前的数据（用于日志）
	beforeData := *ticket

	// 更新字段
	if req.BusinessType != "" {
		ticket.BusinessType = req.BusinessType
	}
	if req.Category1 != "" {
		ticket.Category1 = req.Category1
	}
	if req.Category2 != "" {
		ticket.Category2 = req.Category2
	}
	if req.Remark != "" {
		ticket.Remark = req.Remark
	}
	// 设置更新人
	ticket.UpdatedBy = uint(operatorID)

	// 将更新前数据存入 context，供 GORM 钩子使用
	ctx = gormplugin.WithBeforeData(ctx, &beforeData)

	if err := s.ticketRepo.Update(ctx, ticket); err != nil {
		return err
	}

	if err := s.ticketRepo.UpdateStatus(ctx, req.TicketID, model.TicketStatusProcessing, uint(operatorID)); err != nil {
		return err
	}

	return nil
}

// Close 关闭工单
func (s *ticketService) Close(ctx context.Context, req dto.CloseTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	if !ticket.CanClose() {
		return nil, errors.New("当前状态不能关闭工单")
	}

	// 保存更新前数据（用于 GORM 钩子记录日志）
	ctx = gormplugin.WithBeforeData(ctx, *ticket)

	if err := s.ticketRepo.Close(ctx, ticket, req.CloseReason, req.Satisfaction, uint(operatorID)); err != nil {
		return nil, err
	}

	// 操作日志通过 GORM 钩子自动记录

	// 返回最新工单详情
	return s.Detail(ctx, dto.TicketDetailReq{TicketID: req.TicketID})
}

// Suspend 挂起工单
func (s *ticketService) Suspend(ctx context.Context, req dto.SuspendTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	if !ticket.CanSuspend() {
		return nil, errors.New("当前状态不能挂起工单")
	}

	// 保存挂起前的数据（用于 GORM 钩子记录日志）
	ctx = gormplugin.WithBeforeData(ctx, *ticket)

	if err := s.ticketRepo.Suspend(ctx, ticket, model.SuspendType(req.SuspendType), req.SuspendReason, uint(operatorID)); err != nil {
		return nil, err
	}

	// 返回最新工单详情
	return s.Detail(ctx, dto.TicketDetailReq{TicketID: req.TicketID})
}

// Unsuspend 解除挂起
func (s *ticketService) Unsuspend(ctx context.Context, req dto.UnsuspendTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	if ticket.Status != model.TicketStatusSuspended {
		return nil, errors.New("当前状态不是挂起状态")
	}

	// 保存解除挂起前的数据（用于 GORM 钩子记录日志）
	ctx = gormplugin.WithBeforeData(ctx, ticket)

	if err := s.ticketRepo.Unsuspend(ctx, ticket, uint(operatorID)); err != nil {
		return nil, err
	}

	// 操作日志通过 GORM 钩子自动记录

	// 返回最新工单详情
	return s.Detail(ctx, dto.TicketDetailReq(req))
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

	// 保存恢复前的数据（用于 GORM 钩子记录日志）
	ctx = gormplugin.WithBeforeData(ctx, *ticket)

	if err := s.ticketRepo.Resume(ctx, ticket, uint(operatorID)); err != nil {
		return err
	}

	// 操作日志通过 GORM 钩子自动记录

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

	// 创建反馈内容
	if ticket.Source == model.TicketSourceFirstLine {
		loc, _ := time.LoadLocation("Asia/Shanghai")
		callTime, _ := time.ParseInLocation("2006-01-02 15:04:05", req.CallTime, loc)
		feedback := &model.TicketFeedbackFirstLine{
			AuditModel: model.AuditModel{
				CreatedBy: uint(operatorID),
				UpdatedBy: uint(operatorID),
			},
			TicketID:      uint64(ticket.ID),
			CallTime:      &callTime,
			CallPhone:     req.CallPhone,
			UpgradeReason: req.UpgradeReason,
			RelatedPolicy: req.RelatedPolicy,
			SeatName:      req.SeatName,
			SeatID:        req.SeatID,
		}
		if err := s.feedbackFirstLineRepo.Create(ctx, feedback); err != nil {
			return err
		}
	} else {
		feedback := &model.TicketFeedbackText{
			AuditModel: model.AuditModel{
				CreatedBy: uint(operatorID),
				UpdatedBy: uint(operatorID),
			},
			TicketID: uint64(ticket.ID),
			Content:  req.FeedbackContent,
		}
		if err := s.feedbackTextRepo.Create(ctx, feedback); err != nil {
			return err
		}
	}

	// 操作日志通过GORM钩子自动记录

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

	// 查询处理人姓名
	assignee, err := s.userRepo.FindByID(ctx, uint(req.AssigneeID))
	if err != nil {
		return fmt.Errorf("查询处理人信息失败: %w", err)
	}
	assigneeName := assignee.Nickname
	if assigneeName == "" {
		assigneeName = assignee.Username
	}

	// 保存分配前的数据（用于 GORM 钩子记录日志）
	ctx = gormplugin.WithBeforeData(ctx, *ticket)

	if err := s.ticketRepo.Assign(ctx, ticket, req.AssigneeID, assigneeName, uint(operatorID)); err != nil {
		return err
	}

	// 更新状态为待处理
	if ticket.Status == model.TicketStatusPendingAssign {
		if err := s.ticketRepo.UpdateStatus(ctx, req.TicketID, model.TicketStatusPending, uint(operatorID)); err != nil {
			logger.Errorf(nil, "更新工单状态失败: %v", err)
		}
	}

	// 操作日志通过GORM钩子自动记录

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
			logger.Errorf(nil, "批量分配工单失败, ticketId: %d, err: %v", ticketID, err)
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

	// 查询处理人姓名
	assignee, err := s.userRepo.FindByID(ctx, uint(req.AssigneeID))
	if err != nil {
		return fmt.Errorf("查询处理人信息失败: %w", err)
	}
	assigneeName := assignee.Nickname
	if assigneeName == "" {
		assigneeName = assignee.Username
	}

	// 保存转分配前的数据（用于 GORM 钩子记录日志）
	ctx = gormplugin.WithBeforeData(ctx, *ticket)

	if err := s.ticketRepo.Assign(ctx, ticket, req.AssigneeID, assigneeName, uint(operatorID)); err != nil {
		return err
	}

	// 操作日志通过 GORM 钩子自动记录

	return nil
}

// GenerateTicketRecordNo 生成工单记录编号
//
//nolint:mnd
func GenerateTicketRecordNo() string {
	timestamp := time.Now().Format("20060102150405")
	random := rand.Intn(10000)
	return fmt.Sprintf("SR%s%04d", timestamp, random)
}
