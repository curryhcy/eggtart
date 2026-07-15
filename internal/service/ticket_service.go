package service

import (
	"bytes"
	"context"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/utils"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"math/rand"
	"regexp"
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

// ruleCondInNestedPathSlotsPerRow 嵌套路径型 in 条件：每条路径最多展开为「全路径 + 末段」两条
const ruleCondInNestedPathSlotsPerRow = 2

const (
	// priorityConfigCacheTTL 优先级动态配置缓存有效期
	priorityConfigCacheTTL = 5 * time.Minute

	// 工单优先级等级
	priorityLevelNormal   = 1 // 普通
	priorityLevelUrgent   = 2 // 紧急
	priorityLevelCritical = 3 // 特急

	// 工单优先级等级名称
	priorityLevelNameNormal   = "普通"
	priorityLevelNameUrgent   = "紧急"
	priorityLevelNameCritical = "特急"
)

const defaultPriorityLevel = priorityLevelNormal

// getPriorityLevelName 获取优先级中文名称
func getPriorityLevelName(level int) string {
	switch level {
	case priorityLevelCritical:
		return priorityLevelNameCritical
	case priorityLevelUrgent:
		return priorityLevelNameUrgent
	default:
		return priorityLevelNameNormal
	}
}

// getPriorityLevel 根据一级分类获取工单优先级（动态配置，Redis 缓存，DB 直查）
func (s *ticketService) getPriorityLevel(ctx context.Context, category1 string) int {
	config := s.getPriorityConfig(ctx)
	if level, ok := config[category1]; ok {
		return level
	}
	return defaultPriorityLevel
}

// getPriorityConfig 获取优先级配置（Redis 缓存，TTL = priorityConfigCacheTTL）
func (s *ticketService) getPriorityConfig(ctx context.Context) map[string]int {
	cfg, err := utils.RedisGetOrLoadJSON(ctx, "ticket:priority_config",
		priorityConfigCacheTTL,
		func(ctx context.Context) (map[string]int, error) {
			return s.loadPriorityConfigFromDB(ctx)
		})
	if err != nil || cfg == nil {
		logger.Errorf(nil, "获取优先级配置失败: %v", err)
		return make(map[string]int)
	}
	return cfg
}

// loadPriorityConfigFromDB 从 gigi 库 dynamic_config 表加载优先级映射
func (s *ticketService) loadPriorityConfigFromDB(ctx context.Context) (map[string]int, error) {
	val, err := s.gigiConfigRepo.GetConfigValueByKey(ctx, "app_config", "eggtart_priority_level")
	if err != nil {
		return nil, fmt.Errorf("query priority config failed: %w", err)
	}
	var result map[string]int
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		return nil, fmt.Errorf("parse priority config value failed: %w", err)
	}
	return result, nil
}

// dispatchWorkTypeCategoryCount 分单 work_type 条件最多匹配一级、二级两个分类字段
const dispatchWorkTypeCategoryCount = 2

const (
	roleCodeAdmin             = "admin"          // 系统管理员
	roleCodeSecondLineManager = "exkfgl"         // 二线客服管理
	roleCodeSecondLineSeat    = "secondLineSeat" // 二线客服

	ticketUpdateFieldCategory1       = "category1"
	ticketUpdateFieldCategory2       = "category2"
	ticketUpdateFieldComplaintSource = "complaintSource"
)

// TicketService 工单服务接口
type TicketService interface {
	Create(ctx context.Context, req dto.CreateTicketReq, operator string, operatorID uint64) (*dto.CreateTicketResp, error)
	CheckExist(ctx context.Context, req dto.CheckTicketExistReq) (*dto.CheckTicketExistResp, error)
	List(ctx context.Context, req dto.TicketListReq, userID uint, username string) (*dto.TicketListResp, error)
	ExportList(ctx context.Context, req dto.TicketListReq, userID uint, username string) (string, []byte, error)
	Detail(ctx context.Context, req dto.TicketDetailReq) (*dto.TicketDetailResp, error)
	DetailByMainID(ctx context.Context, req dto.TicketDetailByMainIDReq) (*dto.TicketDetailResp, error)
	Update(ctx context.Context, req dto.UpdateTicketReq, operator string, operatorID uint64) error
	Handover(ctx context.Context, req dto.HandoverTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Activate(ctx context.Context, req dto.ActivateTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Close(ctx context.Context, req dto.CloseTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Suspend(ctx context.Context, req dto.SuspendTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Unsuspend(ctx context.Context, req dto.UnsuspendTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error)
	Resume(ctx context.Context, req dto.ResumeTicketReq, operator string, operatorID uint64) error
	AppendFeedback(ctx context.Context, req dto.AppendFeedbackReq, operator string, operatorID uint64) error
	Urge(ctx context.Context, req dto.UrgeTicketReq, operator string, operatorID uint64) error
	Assign(ctx context.Context, req dto.AssignTicketReq, operator string, operatorID uint64) error
	BatchAssign(ctx context.Context, req dto.BatchAssignTicketReq, operator string, operatorID uint64) (*dto.BatchAssignTicketResp, error)
	BatchAssignV2(ctx context.Context, req dto.BatchAssignV2TicketReq, operator string, operatorID uint64) (*dto.BatchAssignTicketResp, error)
	Transfer(ctx context.Context, req dto.TransferTicketReq, operator string, operatorID uint64) error
	Link(ctx context.Context, req dto.LinkTicketReq, operatorID uint64) error
	Unlink(ctx context.Context, req dto.UnlinkTicketReq, operatorID uint64) error
	CollectOperate(ctx context.Context, req dto.CollectTicketReq, operatorID uint64) error
	EggtartTicketReply(ctx context.Context, req dto.EggtartTicketReplyReq) (*dto.EggtartTicketReplyResp, error)
}

// ErrInvalidTicketDictSelection 标识手工工单选择了不可用的分类或投诉来源。
var ErrInvalidTicketDictSelection = errors.New("invalid ticket dictionary selection")

type invalidTicketDictSelectionError struct {
	cause error
}

func (e *invalidTicketDictSelectionError) Error() string {
	return e.cause.Error()
}

func (e *invalidTicketDictSelectionError) Unwrap() error {
	return ErrInvalidTicketDictSelection
}

type manualTicketDictValidator interface {
	ValidateManualTicketCreate(ctx context.Context, req dto.CreateTicketReq, userID uint) error
	ValidateManualTicketUpdate(ctx context.Context, req dto.UpdateTicketReq, userID uint) error
}

// ticketService 工单服务实现
type ticketService struct {
	db                      *gorm.DB
	ticketRepo              dao.TicketRepository
	policyholderLinkRepo    dao.TicketPolicyholderLinkRepository
	ticketRecordRepo        dao.TicketRecordRepository
	attachmentRepo          dao.TicketAttachmentRepository
	feedbackFirstLineRepo   dao.TicketFeedbackFirstLineRepository
	feedbackTextRepo        dao.TicketFeedbackTextRepository
	dictRepo                dao.DictRepository
	customerServiceRuleRepo dao.CustomerServiceRuleRepository
	roleRepo                dao.RoleRepository
	userRepo                dao.UserRepository
	departmentRepo          dao.DepartmentRepository
	logDAO                  *dao.OperationLogDAO
	summaryRepo             dao.TaskCallServiceSummaryRepository
	readSummaryRepo         dao.TaskCallServiceSummaryRepository
	templateRepo            dao.ServiceSummaryTemplateRepository
	internalMessageService  InternalMessageService
	gigiConfigRepo          dao.DynamicConfigRepository
	bankSignRecordRepo      dao.BankSignRecordRepository
	ticketSlaService        TicketSlaService
	ticketDictValidator     manualTicketDictValidator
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
		s.db = db
		s.ticketRepo = dao.NewTicketRepository(db)
		s.policyholderLinkRepo = dao.NewTicketPolicyholderLinkRepository(db)
		s.ticketRecordRepo = dao.NewTicketRecordRepository(db)
		s.attachmentRepo = dao.NewTicketAttachmentRepository(db)
		s.feedbackFirstLineRepo = dao.NewTicketFeedbackFirstLineRepository(db)
		s.feedbackTextRepo = dao.NewTicketFeedbackTextRepository(db)
		s.dictRepo = dao.NewDictRepository(db)
		s.customerServiceRuleRepo = dao.NewCustomerServiceRuleRepository(db)
		s.roleRepo = dao.NewRoleRepository(db)
		s.userRepo = dao.NewUserRepository(db)
		s.departmentRepo = dao.NewDepartmentRepository(db)
		s.logDAO = dao.NewOperationLogDAO(db)
		s.summaryRepo = dao.NewTaskCallServiceSummaryRepository(db)
		s.readSummaryRepo = dao.NewTaskCallServiceSummaryRepository(database.GetReadDB())
		s.templateRepo = dao.NewServiceSummaryTemplateRepository(db)
		s.internalMessageService = GetInternalMessageService()
		s.gigiConfigRepo = dao.NewDynamicConfigRepository(database.GetGigiDB())
		s.bankSignRecordRepo = dao.NewBankSignRecordRepository(database.GetGigiDB())
		s.ticketSlaService = GetTicketSlaService()
	})
}

func (s *ticketService) manualTicketDictValidator() manualTicketDictValidator {
	if s.ticketDictValidator != nil {
		return s.ticketDictValidator
	}
	return GetTicketDictService()
}

func wrapInvalidTicketDictSelection(err error) error {
	if err == nil {
		return nil
	}
	return &invalidTicketDictSelectionError{cause: err}
}

func ticketUpdateChangesDictionarySelection(req dto.UpdateTicketReq) bool {
	return updateFieldChanged(req, ticketUpdateFieldCategory1) ||
		updateFieldChanged(req, ticketUpdateFieldCategory2) ||
		updateFieldChanged(req, ticketUpdateFieldComplaintSource)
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
	if model.TicketCreateType(req.CreateType) == model.TicketCreateTypeManual {
		if err := s.manualTicketDictValidator().ValidateManualTicketCreate(ctx, req, uint(operatorID)); err != nil {
			return nil, wrapInvalidTicketDictSelection(err)
		}
	}
	s.initRepos()

	// 投保人姓名为空时，从 gigi bank_sign_records 按手机号反查真实姓名
	if strings.TrimSpace(req.PolicyholderName) == "" {
		phone := strings.TrimSpace(req.PolicyholderPhone)
		if phone == "" {
			phone = strings.TrimSpace(req.ComplaintPhone)
		}
		if phone != "" {
			realName, lookupErr := s.bankSignRecordRepo.GetRealNameByPhoneNumber(ctx, phone)
			if lookupErr != nil {
				logger.ErrorCtx2f(ctx, lookupErr, "从 bank_sign_records 反查投保人姓名失败: phone=%s", phone)
			} else if realName != "" {
				req.PolicyholderName = realName
			}
		}
	}

	// 查重：用投保/投诉手机号交叉匹配历史未关闭工单，命中且 source 完全相同则追加反馈，否则新建
	// source 不同（含一线 1 vs 二线 7）反馈格式不一致，不能合并
	phones := dedupeStringsKeepOrder([]string{
		strings.TrimSpace(req.PolicyholderPhone),
		strings.TrimSpace(req.ComplaintPhone),
	})
	if len(phones) > 0 {
		existing, findErr := s.ticketRepo.FindLatestOpenByPhones(ctx, phones)
		if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
			return nil, findErr
		}
		if existing != nil && canAppendToExisting(model.TicketSource(req.Source), existing.Source) {
			return s.appendToExistingTicket(ctx, existing, req, operator, operatorID)
		}
	}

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
		ComplaintSource:   req.ComplaintSource,
		Initiator:         model.DetermineInitiator(model.TicketSource(req.Source), req.Category1),
		Category1:         req.Category1,
		Category2:         req.Category2,
		PriorityLevel:     s.getPriorityLevel(ctx, req.Category1),
		Remark:            req.Remark,
		PolicyholderPhone: req.PolicyholderPhone,
		PolicyholderName:  req.PolicyholderName,
	}

	if operatorID > 0 {
		creator, creatorErr := s.userRepo.FindByID(ctx, uint(operatorID))
		if creatorErr == nil && creator != nil {
			ticket.CreatorDepartCode = model.DepartCodeFromDepartmentID(creator.DepartmentID)
		}
	}

	// 如果指定了处理人，设置处理人信息并设置状态为待处理
	if req.AssigneeID != 0 {
		ticket.AssigneeID = req.AssigneeID
		// 查询处理人姓名
		assignee, err := s.userRepo.FindByID(ctx, uint(req.AssigneeID))
		if err == nil && assignee != nil {
			ticket.AssigneeName = assignee.Nickname
			if ticket.AssigneeName == "" {
				ticket.AssigneeName = assignee.Username
			}
			ticket.DepartCode = model.DepartCodeFromDepartmentID(assignee.DepartmentID)
		}
		ticket.Status = model.TicketStatusPending
		now := time.Now()
		ticket.FirstAssignTime = &now
	} else {
		// 未指定处理人，设置状态为待分配
		ticket.Status = model.TicketStatusPendingAssign
	}

	db := s.db
	if db == nil {
		db = database.GetDB()
	}
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txTicketRepo := dao.NewTicketRepository(tx)
		txFeedbackFirstLineRepo := dao.NewTicketFeedbackFirstLineRepository(tx)
		txFeedbackTextRepo := dao.NewTicketFeedbackTextRepository(tx)

		if err := txTicketRepo.Create(ctx, ticket); err != nil {
			return err
		}
		if err := s.appendFeedbackByReqSourceWithRepos(ctx, txFeedbackFirstLineRepo, txFeedbackTextRepo, uint64(ticket.ID), req, operatorID); err != nil {
			return err
		}
		if err := txTicketRepo.MarkSlaApplicable(ctx, uint64(ticket.ID), uint(operatorID)); err != nil {
			return err
		}
		ticket.SlaApplicable = true
		return nil
	}); err != nil {
		logger.Errorf(nil, "创建工单失败: %v", err)
		return nil, err
	}

	if s.ticketSlaService != nil {
		if err := s.ticketSlaService.EnqueueInitialMatch(ctx, ticket, "normal", operatorID); err != nil {
			logger.Errorf(nil, "创建SLA初次匹配任务失败: ticket_id=%d err=%v", ticket.ID, err)
		}
	}

	// 构建反馈列表
	var feedbackList []dto.TicketFeedbackItem
	if model.TicketSource(req.Source).IsLineUpgradeSource() {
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

	// 操作日志通过GORM钩子自动记录；分单规则匹配与派单由定时任务 ticket_job 处理

	return &dto.CreateTicketResp{
		TicketID:          uint64(ticket.ID),
		TicketNo:          ticket.TicketNo,
		BusinessType:      ticket.BusinessType,
		Source:            int(ticket.Source),
		SourceName:        ticket.Source.GetSourceName(),
		CreateType:        int(ticket.CreateType),
		CreateTypeName:    s.getCreateTypeName(ticket.CreateType),
		Status:            int(ticket.Status),
		StatusName:        ticket.Status.GetStatusName(),
		ComplaintTime:     complaintTimeStr,
		ComplaintPhone:    ticket.ComplaintPhone,
		ComplaintSource:   ticket.ComplaintSource,
		Initiator:         int(ticket.Initiator),
		InitiatorName:     ticket.Initiator.GetInitiatorName(),
		Category1:         ticket.Category1,
		Category2:         ticket.Category2,
		PriorityLevel:     ticket.PriorityLevel,
		PriorityLevelName: getPriorityLevelName(ticket.PriorityLevel),
		Remark:            ticket.Remark,
		CreatedBy:         operator,
		CreatorID:         operatorID,
		CreatedAt:         ticket.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         ticket.UpdatedAt.Format("2006-01-02 15:04:05"),
		FeedbackList:      feedbackList,
		FeedbackContent:   req.FeedbackContent,
	}, nil
}

// appendFeedbackByReqSource 按「本次请求 source」创建反馈到指定工单：
// 一线/二线升级写 TicketFeedbackFirstLine，其余写 TicketFeedbackText。
// 与 AppendFeedback（按目标工单 source）不同，此处以本次 req.Source 为准。
func (s *ticketService) appendFeedbackByReqSource(ctx context.Context, ticketID uint64, req dto.CreateTicketReq, operatorID uint64) error {
	return s.appendFeedbackByReqSourceWithRepos(ctx, s.feedbackFirstLineRepo, s.feedbackTextRepo, ticketID, req, operatorID)
}

func (s *ticketService) appendFeedbackByReqSourceWithRepos(
	ctx context.Context,
	firstLineRepo dao.TicketFeedbackFirstLineRepository,
	textRepo dao.TicketFeedbackTextRepository,
	ticketID uint64,
	req dto.CreateTicketReq,
	operatorID uint64,
) error {
	if model.TicketSource(req.Source).IsLineUpgradeSource() { // 一线/二线升级
		loc, _ := time.LoadLocation("Asia/Shanghai")
		callTime, _ := time.ParseInLocation("2006-01-02 15:04:05", req.CallTime, loc)
		feedback := &model.TicketFeedbackFirstLine{
			AuditModel: model.AuditModel{
				CreatedBy: uint(operatorID),
				UpdatedBy: uint(operatorID),
			},
			TicketID:      ticketID,
			MainID:        req.MainID,
			CallTime:      &callTime,
			CallPhone:     req.CallPhone,
			UpgradeReason: req.UpgradeReason,
			RelatedPolicy: req.RelatedPolicy,
			SeatName:      req.SeatName,
			SeatID:        req.SeatID,
			Remark:        req.Remark,
		}
		return firstLineRepo.Create(ctx, feedback)
	}

	feedback := &model.TicketFeedbackText{
		AuditModel: model.AuditModel{
			CreatedBy: uint(operatorID),
			UpdatedBy: uint(operatorID),
		},
		TicketID: ticketID,
		Content:  req.FeedbackContent,
	}
	return textRepo.Create(ctx, feedback)
}

// appendToExistingTicket 把本次反馈追加到已存在的未关闭工单，并组装创建响应（响应主体为老工单信息）。
func (s *ticketService) appendToExistingTicket(ctx context.Context, existing *model.Ticket, req dto.CreateTicketReq, operator string, operatorID uint64) (*dto.CreateTicketResp, error) {
	if err := s.appendFeedbackByReqSource(ctx, uint64(existing.ID), req, operatorID); err != nil {
		logger.Errorf(nil, "追加反馈内容失败: %v", err)
		return nil, err
	}

	// 每追加一次反馈，提升一级优先级，最高不超过特急(3)
	if existing.PriorityLevel < priorityLevelCritical {
		beforeData := *existing
		fromPriority := existing.PriorityLevel
		existing.PriorityLevel++
		ctx = gormplugin.WithBeforeData(ctx, &beforeData)
		if err := s.ticketRepo.Update(ctx, existing); err != nil {
			logger.Errorf(nil, "更新工单优先级失败: %v", err)
		} else {
			s.enqueueSlaPriorityUpgradeRematch(ctx, existing, fromPriority, existing.PriorityLevel, operatorID)
		}
	}

	// 构建本次反馈用于响应（沿用 Create 的组装规则：一线/二线升级填 feedbackList，其余填 feedbackContent）
	var feedbackList []dto.TicketFeedbackItem
	var feedbackContent string
	if model.TicketSource(req.Source).IsLineUpgradeSource() {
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
	} else {
		feedbackContent = req.FeedbackContent
	}

	return &dto.CreateTicketResp{
		TicketID:          uint64(existing.ID),
		TicketNo:          existing.TicketNo,
		BusinessType:      existing.BusinessType,
		Source:            int(existing.Source),
		SourceName:        existing.Source.GetSourceName(),
		CreateType:        int(existing.CreateType),
		CreateTypeName:    s.getCreateTypeName(existing.CreateType),
		Status:            int(existing.Status),
		StatusName:        existing.Status.GetStatusName(),
		ComplaintTime:     dto.FormatTime(existing.ComplaintTime),
		ComplaintPhone:    existing.ComplaintPhone,
		ComplaintSource:   existing.ComplaintSource,
		Initiator:         int(existing.Initiator),
		InitiatorName:     existing.Initiator.GetInitiatorName(),
		Category1:         existing.Category1,
		Category2:         existing.Category2,
		PriorityLevel:     existing.PriorityLevel,
		PriorityLevelName: getPriorityLevelName(existing.PriorityLevel),
		Remark:            existing.Remark,
		CreatedBy:         operator,
		CreatorID:         operatorID,
		CreatedAt:         existing.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         existing.UpdatedAt.Format("2006-01-02 15:04:05"),
		FeedbackList:      feedbackList,
		FeedbackContent:   feedbackContent,
	}, nil
}

type ticketDispatchRuleCondition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

func matchDispatchRule(rule model.CustomerServiceRule, input ticketDispatchMatchInput) (bool, error) {
	if len(rule.Conditions) == 0 {
		return true, nil
	}
	var conditions []ticketDispatchRuleCondition
	if err := json.Unmarshal(rule.Conditions, &conditions); err != nil {
		return false, err
	}
	if len(conditions) == 0 {
		return true, nil
	}

	matches := 0
	for _, cond := range conditions {
		if matchDispatchRuleCondition(cond, input) {
			matches++
		}
	}

	// 0-全部满足 1-任一满足
	if rule.ConditionRelation == 1 {
		return matches > 0, nil
	}
	return matches == len(conditions), nil
}

func matchDispatchRuleCondition(cond ticketDispatchRuleCondition, input ticketDispatchMatchInput) bool {
	field := normalizeDispatchConditionField(cond.Field)
	op := strings.ToLower(strings.TrimSpace(cond.Operator))
	if op == "" {
		return false
	}
	if field == "work_type" {
		return matchWorkTypeCondition(op, cond.Value, input)
	}

	left := dispatchFieldValue(field, input)
	if left == nil {
		return false
	}

	switch op {
	case "eq":
		return compareEqual(left, cond.Value)
	case "neq":
		return !compareEqual(left, cond.Value)
	case "gt":
		return compareNumber(left, cond.Value, func(a, b float64) bool { return a > b })
	case "gte":
		return compareNumber(left, cond.Value, func(a, b float64) bool { return a >= b })
	case "lt":
		return compareNumber(left, cond.Value, func(a, b float64) bool { return a < b })
	case "lte":
		return compareNumber(left, cond.Value, func(a, b float64) bool { return a <= b })
	case "in":
		return compareIn(left, cond.Value, false)
	case "not_in":
		return compareIn(left, cond.Value, true)
	default:
		return false
	}
}

func dispatchFieldValue(field string, input ticketDispatchMatchInput) any {
	switch normalizeDispatchConditionField(field) {
	case "biz_main", "business_type":
		return input.BusinessType
	case "work_source", "source":
		return input.Source
	case "priority":
		return 0
	case "priority_level":
		return input.PriorityLevel
	case "customer_level":
		return ""
	case ticketDictConditionFieldCategory2:
		return input.Category2
	case ticketDictConditionFieldCategory1:
		return input.Category1
	case "complaint_phone":
		return input.ComplaintPhone
	case "policyholder_phone":
		return input.PolicyholderPhone
	case "policyholder_name":
		return input.PolicyholderName
	case "create_type":
		return input.CreateType
	case ticketDictConditionFieldComplaintSource:
		return input.ComplaintSource
	default:
		return nil
	}
}

func matchWorkTypeCondition(op string, value any, input ticketDispatchMatchInput) bool {
	candidates := make([]string, 0, dispatchWorkTypeCategoryCount)
	for _, c := range []string{input.Category1, input.Category2} {
		if s := strings.TrimSpace(c); s != "" {
			candidates = append(candidates, s)
		}
	}
	if len(candidates) == 0 {
		return false
	}

	switch op {
	case "eq":
		return compareAnyEqual(candidates, value)
	case "neq":
		return compareAnyNotEqual(candidates, value)
	case "in":
		return compareAnyIn(candidates, value, false)
	case "not_in":
		return compareAnyIn(candidates, value, true)
	default:
		return false
	}
}

func compareAnyEqual(candidates []string, value any) bool {
	if isRuleCondListValue(value) {
		return compareAnyIn(candidates, value, false)
	}
	target := strings.TrimSpace(ruleCondToString(value))
	if target == "" {
		return false
	}
	for _, c := range candidates {
		if c == target {
			return true
		}
	}
	return false
}

func compareAnyNotEqual(candidates []string, value any) bool {
	if isRuleCondListValue(value) {
		return compareAnyIn(candidates, value, true)
	}
	target := strings.TrimSpace(ruleCondToString(value))
	if target == "" {
		return false
	}
	for _, c := range candidates {
		if c == target {
			return false
		}
	}
	return true
}

func compareAnyIn(candidates []string, value any, negate bool) bool {
	items := normalizeToList(value)
	if len(items) == 0 {
		return false
	}
	found := false
	for _, c := range candidates {
		for _, item := range items {
			if c == strings.TrimSpace(item) {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if negate {
		return !found
	}
	return found
}

func isRuleCondListValue(value any) bool {
	switch value.(type) {
	case []any, []string:
		return true
	default:
		return false
	}
}

func compareEqual(left any, right any) bool {
	if isRuleCondListValue(right) {
		return compareIn(left, right, false)
	}
	lf, lok := ruleCondToFloat(left)
	rf, rok := ruleCondToFloat(right)
	if lok && rok {
		return lf == rf
	}
	return strings.TrimSpace(ruleCondToString(left)) == strings.TrimSpace(ruleCondToString(right))
}

func compareNumber(left any, right any, f func(a, b float64) bool) bool {
	lf, lok := ruleCondToFloat(left)
	rf, rok := ruleCondToFloat(right)
	if !lok || !rok {
		return false
	}
	return f(lf, rf)
}

func compareIn(left any, right any, negate bool) bool {
	leftStr := strings.TrimSpace(ruleCondToString(left))
	if leftStr == "" {
		return false
	}
	items := normalizeToList(right)
	found := false
	for _, item := range items {
		if leftStr == strings.TrimSpace(item) {
			found = true
			break
		}
	}
	if negate {
		return !found
	}
	return found
}

func dedupeStringsKeepOrder(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func normalizeToList(v any) []string {
	switch val := v.(type) {
	case []any:
		if len(val) > 0 {
			if _, nested := val[0].([]any); nested {
				out := make([]string, 0, len(val)*ruleCondInNestedPathSlotsPerRow)
				for _, item := range val {
					inner, ok := item.([]any)
					if !ok {
						continue
					}
					segs := make([]string, 0, len(inner))
					for _, seg := range inner {
						s := strings.TrimSpace(ruleCondToString(seg))
						if s != "" {
							segs = append(segs, s)
						}
					}
					if len(segs) == 0 {
						continue
					}
					out = append(out, strings.Join(segs, "/"))
					if len(segs) > 1 {
						out = append(out, segs[len(segs)-1])
					}
				}
				return dedupeStringsKeepOrder(out)
			}
		}
		out := make([]string, 0, len(val))
		for _, item := range val {
			s := strings.TrimSpace(ruleCondToString(item))
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case []string:
		out := make([]string, 0, len(val))
		for _, item := range val {
			s := strings.TrimSpace(item)
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		raw := strings.TrimSpace(ruleCondToString(v))
		if raw == "" {
			return nil
		}
		if strings.Contains(raw, ",") {
			parts := strings.Split(raw, ",")
			out := make([]string, 0, len(parts))
			for _, item := range parts {
				s := strings.TrimSpace(item)
				if s != "" {
					out = append(out, s)
				}
			}
			return out
		}
		return []string{raw}
	}
}

func ruleCondToString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(val), 'f', -1, 32)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case bool:
		return strconv.FormatBool(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func ruleCondToFloat(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case int32:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint64:
		return float64(val), true
	case uint32:
		return float64(val), true
	case json.Number:
		f, err := val.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func parseTargetUserIDs(raw string) []uint64 {
	parts := strings.Split(raw, ",")
	result := make([]uint64, 0, len(parts))
	seen := map[uint64]struct{}{}
	for _, part := range parts {
		idStr := strings.TrimSpace(part)
		if idStr == "" {
			continue
		}
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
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
//
//nolint:maintidx
func (s *ticketService) List(ctx context.Context, req dto.TicketListReq, userID uint, username string) (*dto.TicketListResp, error) {
	s.initRepos()
	query := s.buildTicketListQuery(req)
	var err error
	// 用户工单页面进入 豁免鉴权 可以查询单用户维度所有工单
	if !strings.EqualFold(req.PageSource, "myticket") {
		query, err = s.applyTicketListAccessScope(ctx, query, userID)
		if err != nil {
			return nil, err
		}
	}
	tickets, total, err := s.ticketRepo.List(ctx, query)
	if err != nil {
		return nil, err
	}

	// 当 policyholderPhone 不为空时，同时查询关联表中匹配的工单并追加到结果中
	if req.PolicyholderPhone != "" {
		links, linkErr := s.policyholderLinkRepo.FindByPolicyholderPhone(ctx, req.PolicyholderPhone)
		if linkErr == nil && len(links) > 0 {
			existingIDSet := make(map[uint64]struct{}, len(tickets))
			for _, t := range tickets {
				existingIDSet[uint64(t.ID)] = struct{}{}
			}
			linkTicketIDs := make([]uint64, 0, len(links))
			for _, link := range links {
				if _, exists := existingIDSet[link.TicketID]; !exists {
					linkTicketIDs = append(linkTicketIDs, link.TicketID)
				}
			}
			if len(linkTicketIDs) > 0 {
				linkedTickets, linkErr := s.ticketRepo.FindByIDs(ctx, linkTicketIDs)
				if linkErr == nil {
					tickets = append(tickets, linkedTickets...)
					total += int64(len(linkedTickets))
				}
			}
		}
	}

	linkMap, err := s.getPolicyholderLinkMapByTickets(ctx, tickets)
	if err != nil {
		return nil, err
	}

	catIdx, _ := s.loadTicketCategoryLabelIndexByTickets(ctx, tickets)
	complaintSourceLabelMap := s.loadExportComplaintSourceLabels(ctx, tickets)
	lastRecordMap := s.loadListLastTicketRecords(ctx, tickets, pageSourceMyTicketPtr(req.PageSource))
	ticketIDs := collectTicketIDs(tickets)
	slaMatchMap, slaTaskMap, err := s.loadTicketSlaDisplayData(ctx, ticketIDs)
	if err != nil {
		return nil, err
	}
	slaNow := time.Now()

	// 批量查询创建人姓名
	creatorIDSet := make(map[uint]struct{})
	for _, ticket := range tickets {
		if ticket.CreatedBy > 0 {
			creatorIDSet[ticket.CreatedBy] = struct{}{}
		}
	}
	creatorNameMap := make(map[uint]string)
	if len(creatorIDSet) > 0 {
		creatorIDs := make([]uint, 0, len(creatorIDSet))
		for id := range creatorIDSet {
			creatorIDs = append(creatorIDs, id)
		}
		users, err := s.userRepo.FindByIDs(ctx, creatorIDs)
		if err == nil {
			for _, u := range users {
				creatorNameMap[u.ID] = u.Nickname
			}
		}
	}

	list := make([]dto.TicketListItem, 0, len(tickets))
	for _, ticket := range tickets {
		label1, label2 := s.categoryLabelsFromIndex(catIdx, ticket.Category1, ticket.Category2)
		link, linked := linkMap[uint64(ticket.ID)]
		linkedPolicyholderPhone := ""
		linkedPolicyholderName := ""
		if linked {
			linkedPolicyholderPhone = link.PolicyholderPhone
			linkedPolicyholderName = link.PolicyholderName
		}
		var lastRecord *dto.TicketListLastRecord
		if rec := lastRecordMap[uint64(ticket.ID)]; rec != nil {
			lastRecord = &dto.TicketListLastRecord{
				RecordID:   uint64(rec.ID),
				RecordNo:   rec.RecordNo,
				RecordType: int(rec.RecordType),
				RecordTime: dto.FormatTime(rec.RecordTime),
				Duration:   rec.Duration,
				IsAnswered: rec.IsAnswered,
				Remark:     rec.Remark,
			}
		}
		currentSlaStatus, overallSlaStatus := s.ticketSlaService.BuildDisplayStatuses(
			ticket,
			slaMatchMap[uint64(ticket.ID)],
			slaTaskMap[uint64(ticket.ID)],
			slaNow,
		)
		list = append(list, dto.TicketListItem{
			TicketID:                uint64(ticket.ID),
			TicketNo:                ticket.TicketNo,
			BusinessType:            ticket.BusinessType,
			Source:                  int(ticket.Source),
			SourceName:              ticket.Source.GetSourceName(),
			Status:                  int(ticket.Status),
			StatusName:              ticket.Status.GetStatusName(),
			ComplaintTime:           dto.FormatTime(ticket.ComplaintTime),
			ComplaintPhone:          ticket.ComplaintPhone,
			ComplaintSource:         ticket.ComplaintSource,
			ComplaintSourceLabel:    complaintSourceLabelMap[ticket.ComplaintSource],
			Initiator:               int(ticket.Initiator),
			InitiatorName:           ticket.Initiator.GetInitiatorName(),
			PolicyholderPhone:       ticket.PolicyholderPhone,
			PolicyholderName:        ticket.PolicyholderName,
			IsLinked:                linked,
			LinkedPolicyholderPhone: linkedPolicyholderPhone,
			LinkedPolicyholderName:  linkedPolicyholderName,
			Category1:               ticket.Category1,
			CategoryLabel1:          label1,
			Category2:               ticket.Category2,
			CategoryLabel2:          label2,
			PriorityLevel:           ticket.PriorityLevel,
			PriorityLevelName:       getPriorityLevelName(ticket.PriorityLevel),
			Collection:              ticket.Collection,
			AssigneeID:              ticket.AssigneeID,
			AssigneeName:            ticket.AssigneeName,
			CreatedBy:               strconv.Itoa(int(ticket.CreatedBy)),
			CreatorName:             creatorNameMap[ticket.CreatedBy],
			CreatedAt:               dto.FormatTime(&ticket.CreatedAt),
			UpdatedAt:               dto.FormatTime(&ticket.UpdatedAt),
			CloseTime:               dto.FormatTime(ticket.CloseTime),
			LastRecord:              lastRecord,
			CurrentSlaStatus:        currentSlaStatus,
			OverallSlaStatus:        overallSlaStatus,
		})
	}

	return &dto.TicketListResp{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (s *ticketService) ExportList(ctx context.Context, req dto.TicketListReq, userID uint, username string) (string, []byte, error) {
	s.initRepos()
	query := s.buildTicketListQuery(req)
	var err error
	query, err = s.applyTicketListAccessScope(ctx, query, userID)
	if err != nil {
		return "", nil, err
	}
	query.Page = 1
	query.PageSize = 10000
	tickets, _, err := s.ticketRepo.List(ctx, query)
	if err != nil {
		return "", nil, err
	}

	catIdx, _ := s.loadTicketCategoryLabelIndex(ctx, collectTicketCategoryKeys(tickets))
	complaintSourceLabelMap := s.loadExportComplaintSourceLabels(ctx, tickets)
	lastRecordByTicket, recordUpdaterNames := s.loadExportLastTicketRecords(ctx, tickets, pageSourceMyTicketPtr(req.PageSource))
	feedbackContentByTicket := s.loadExportTicketFeedbackContents(ctx, tickets)
	departmentNameByCode := s.loadExportDepartmentNames(ctx, tickets)

	creatorIDSet := make(map[uint]struct{})
	for _, ticket := range tickets {
		if ticket.CreatedBy > 0 {
			creatorIDSet[ticket.CreatedBy] = struct{}{}
		}
	}
	creatorNameMap := make(map[uint]string)
	if len(creatorIDSet) > 0 {
		creatorIDs := make([]uint, 0, len(creatorIDSet))
		for id := range creatorIDSet {
			creatorIDs = append(creatorIDs, id)
		}
		users, err := s.userRepo.FindByIDs(ctx, creatorIDs)
		if err == nil {
			for _, u := range users {
				creatorNameMap[u.ID] = u.Nickname
			}
		}
	}

	buf := &bytes.Buffer{}
	buf.WriteString("\xEF\xBB\xBF") // UTF-8 BOM，避免 Excel 打开大文件时中文乱码
	writer := csv.NewWriter(buf)
	if err := writer.Write([]string{
		"工单号", "业务主体", "来源", "状态", "投诉时间", "投诉电话", "投诉来源", "发起方", "一级分类", "二级分类", "处理人", "部门", "创建人",
		"创建时间", "更新时间", "关单原因", "记录时间", "人工记录", "记录更新人", "反馈内容",
	}); err != nil {
		return "", nil, fmt.Errorf("write csv header failed: %w", err)
	}
	for _, ticket := range tickets {
		label1, label2 := s.categoryLabelsFromIndex(catIdx, ticket.Category1, ticket.Category2)
		recordTime, manualRemark, recordUpdater := "", "", ""
		if rec := lastRecordByTicket[uint64(ticket.ID)]; rec != nil {
			recordTime = dto.FormatTime(rec.RecordTime)
			if recordTime == "" {
				recordTime = dto.FormatTime(&rec.CreatedAt)
			}
			manualRemark = rec.Remark
			if rec.UpdatedBy > 0 {
				recordUpdater = recordUpdaterNames[rec.UpdatedBy]
			}
		}
		if err := writer.Write([]string{
			ticket.TicketNo,
			ticket.BusinessType,
			ticket.Source.GetSourceName(),
			ticket.Status.GetStatusName(),
			dto.FormatTime(ticket.ComplaintTime),
			ticket.ComplaintPhone,
			complaintSourceLabelMap[ticket.ComplaintSource],
			ticket.Initiator.GetInitiatorName(),
			label1,
			label2,
			ticket.AssigneeName,
			departmentNameByCode[ticket.DepartCode],
			creatorNameMap[ticket.CreatedBy],
			dto.FormatTime(&ticket.CreatedAt),
			dto.FormatTime(&ticket.UpdatedAt),
			ticket.CloseReason,
			recordTime,
			manualRemark,
			recordUpdater,
			feedbackContentByTicket[uint64(ticket.ID)],
		}); err != nil {
			return "", nil, fmt.Errorf("write csv row failed: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", nil, fmt.Errorf("flush csv writer failed: %w", err)
	}
	fileName := fmt.Sprintf("ticket_list_%s.csv", time.Now().Format("20060102150405"))
	return fileName, buf.Bytes(), nil
}

// loadExportComplaintSourceLabels 加载本批工单投诉来源 value→label 映射（字典 complaint_source）。
func (s *ticketService) loadExportComplaintSourceLabels(ctx context.Context, tickets []*model.Ticket) map[string]string {
	values := make(map[string]struct{})
	for _, t := range tickets {
		if v := strings.TrimSpace(t.ComplaintSource); v != "" {
			values[v] = struct{}{}
		}
	}
	m := make(map[string]string)
	if len(values) == 0 {
		return m
	}
	for value := range values {
		m[value] = value
	}
	dictType, err := getComplaintSourceDictType(ctx, s.dictRepo)
	if err != nil {
		return m
	}
	items, err := listComplaintSourceItems(ctx, s.dictRepo, true)
	if err != nil {
		return m
	}
	for _, item := range items {
		if dictItemMatchesAnyTicketValue(item.Value, values, dictType.DataType, s.compareDictValue) {
			fillDictLabelEntry(m, item.Value, item.Label, dictType.DataType)
		}
	}
	return m
}

func pageSourceMyTicketPtr(pageSource string) *bool {
	if strings.EqualFold(pageSource, "myticket") {
		v := true
		return &v
	}
	return nil
}

func (s *ticketService) loadListLastTicketRecords(ctx context.Context, tickets []*model.Ticket, seatVisibleOnly *bool) map[uint64]*model.TicketRecord {
	if len(tickets) == 0 {
		return map[uint64]*model.TicketRecord{}
	}
	ticketIDs := make([]uint64, len(tickets))
	for i, t := range tickets {
		ticketIDs[i] = uint64(t.ID)
	}
	lastRecords, err := s.ticketRecordRepo.LastByTicketIDs(ctx, ticketIDs, seatVisibleOnly)
	if err != nil {
		logger.Errorf(nil, "列表查询工单最后一条记录失败: %v", err)
		return map[uint64]*model.TicketRecord{}
	}
	return lastRecords
}

func collectTicketIDs(tickets []*model.Ticket) []uint64 {
	ids := make([]uint64, 0, len(tickets))
	for _, ticket := range tickets {
		if ticket == nil {
			continue
		}
		ids = append(ids, uint64(ticket.ID))
	}
	return ids
}

func (s *ticketService) loadTicketSlaDisplayData(
	ctx context.Context,
	ticketIDs []uint64,
) (map[uint64]*model.TicketSlaMatch, map[uint64]*model.TicketSlaMatchTask, error) {
	matchMap := make(map[uint64]*model.TicketSlaMatch, len(ticketIDs))
	taskMap := make(map[uint64]*model.TicketSlaMatchTask, len(ticketIDs))
	if len(ticketIDs) == 0 {
		return matchMap, taskMap, nil
	}
	svc := s.getTicketSlaService()
	if svc == nil {
		return matchMap, taskMap, nil
	}
	var err error
	matchMap, err = svc.LoadCurrentMatchesByTicketIDs(ctx, ticketIDs)
	if err != nil {
		return nil, nil, err
	}
	taskMap, err = svc.LoadLatestTasksByTicketIDs(ctx, ticketIDs)
	if err != nil {
		return nil, nil, err
	}
	return matchMap, taskMap, nil
}

func (s *ticketService) loadExportLastTicketRecords(ctx context.Context, tickets []*model.Ticket, seatVisibleOnly *bool) (map[uint64]*model.TicketRecord, map[uint]string) {
	if len(tickets) == 0 {
		return map[uint64]*model.TicketRecord{}, map[uint]string{}
	}
	ticketIDs := make([]uint64, len(tickets))
	for i, t := range tickets {
		ticketIDs[i] = uint64(t.ID)
	}
	lastRecords, err := s.ticketRecordRepo.LastByTicketIDs(ctx, ticketIDs, seatVisibleOnly)
	if err != nil {
		logger.Errorf(nil, "导出查询工单最后一条记录失败: %v", err)
		return map[uint64]*model.TicketRecord{}, map[uint]string{}
	}
	updaterIDSet := make(map[uint]struct{})
	for _, rec := range lastRecords {
		if rec != nil && rec.UpdatedBy > 0 {
			updaterIDSet[rec.UpdatedBy] = struct{}{}
		}
	}
	names := make(map[uint]string)
	if len(updaterIDSet) == 0 {
		return lastRecords, names
	}
	ids := make([]uint, 0, len(updaterIDSet))
	for id := range updaterIDSet {
		ids = append(ids, id)
	}
	users, err := s.userRepo.FindByIDs(ctx, ids)
	if err != nil {
		logger.Errorf(nil, "导出查询记录更新人失败: %v", err)
		return lastRecords, names
	}
	for _, u := range users {
		names[u.ID] = u.Username
	}
	return lastRecords, names
}

func (s *ticketService) loadExportDepartmentNames(ctx context.Context, tickets []*model.Ticket) map[string]string {
	names := make(map[string]string)
	if len(tickets) == 0 {
		return names
	}
	idSet := make(map[uint]struct{})
	for _, ticket := range tickets {
		if ticket.DepartCode == "" {
			continue
		}
		id, err := strconv.ParseUint(ticket.DepartCode, 10, 64)
		if err != nil || id == 0 {
			continue
		}
		idSet[uint(id)] = struct{}{}
	}
	if len(idSet) == 0 {
		return names
	}
	ids := make([]uint, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	departments, err := s.departmentRepo.FindByIDs(ctx, ids)
	if err != nil {
		logger.Errorf(nil, "导出查询部门名称失败: %v", err)
		return names
	}
	for _, dept := range departments {
		names[strconv.FormatUint(uint64(dept.ID), 10)] = dept.Name
	}
	return names
}

var exportFeedbackHTMLTagRe = regexp.MustCompile(`<[^>]*>`)

func (s *ticketService) loadExportTicketFeedbackContents(ctx context.Context, tickets []*model.Ticket) map[uint64]string {
	out := make(map[uint64]string, len(tickets))
	if len(tickets) == 0 {
		return out
	}
	ticketIDs := make([]uint64, len(tickets))
	ticketByID := make(map[uint64]*model.Ticket, len(tickets))
	for i, t := range tickets {
		id := uint64(t.ID)
		ticketIDs[i] = id
		ticketByID[id] = t
	}

	firstLineByTicket, err := s.feedbackFirstLineRepo.ListByTicketIDs(ctx, ticketIDs)
	if err != nil {
		logger.Errorf(nil, "导出批量查询一线反馈失败: %v", err)
		firstLineByTicket = map[uint64][]*model.TicketFeedbackFirstLine{}
	}
	textByTicket, err := s.feedbackTextRepo.ListByTicketIDs(ctx, ticketIDs)
	if err != nil {
		logger.Errorf(nil, "导出批量查询文本反馈失败: %v", err)
		textByTicket = map[uint64][]*model.TicketFeedbackText{}
	}

	mainIDSet := make(map[string]struct{})
	for _, list := range firstLineByTicket {
		for _, f := range list {
			if f.MainID != "" {
				mainIDSet[f.MainID] = struct{}{}
			}
		}
	}
	mainIDs := make([]string, 0, len(mainIDSet))
	for id := range mainIDSet {
		mainIDs = append(mainIDs, id)
	}
	summaryByMainID := s.loadExportSummaryByMainIDs(ctx, mainIDs)

	for _, ticketID := range ticketIDs {
		ticket := ticketByID[ticketID]
		if ticket == nil {
			continue
		}
		if ticket.Source.IsLineUpgradeSource() {
			out[ticketID] = formatExportFirstLineFeedbacks(firstLineByTicket[ticketID], summaryByMainID)
			continue
		}
		out[ticketID] = formatExportTextFeedbacks(textByTicket[ticketID])
	}
	return out
}

func (s *ticketService) loadExportSummaryByMainIDs(ctx context.Context, mainIDs []string) map[string]dao.TaskCallHistorySummaryDisplay {
	out := make(map[string]dao.TaskCallHistorySummaryDisplay, len(mainIDs))
	if len(mainIDs) == 0 {
		return out
	}
	repo := s.readSummaryRepo
	if repo == nil {
		repo = s.summaryRepo
	}
	rows, err := repo.ListHistorySummaryDisplayByMainIDs(ctx, mainIDs)
	if err != nil {
		logger.Errorf(nil, "导出批量查询服务总结失败: %v", err)
		return out
	}
	for _, row := range rows {
		out[row.MainID] = row
	}
	return out
}

func formatExportFirstLineFeedbacks(feedbacks []*model.TicketFeedbackFirstLine, summaryByMainID map[string]dao.TaskCallHistorySummaryDisplay) string {
	if len(feedbacks) == 0 {
		return ""
	}
	blocks := make([]string, 0, len(feedbacks))
	for _, f := range feedbacks {
		serviceRecord := ""
		serviceCategory := ""
		if summary, ok := summaryByMainID[f.MainID]; ok {
			serviceRecord = summary.Remark
			serviceCategory = summary.TemplateName
		}
		block := formatExportFeedbackBlock(
			"反馈时间", dto.FormatTime(&f.CreatedAt),
			"进线号码", f.CallPhone,
			"升级原因", f.UpgradeReason,
			"服务分类", serviceCategory,
			"服务记录", serviceRecord,
			"接线坐席", f.SeatName,
		)
		if block != "" {
			blocks = append(blocks, block)
		}
	}
	return strings.Join(blocks, "\n\n")
}

func formatExportTextFeedbacks(feedbacks []*model.TicketFeedbackText) string {
	if len(feedbacks) == 0 {
		return ""
	}
	blocks := make([]string, 0, len(feedbacks))
	for _, f := range feedbacks {
		block := formatExportFeedbackBlock(
			"反馈时间", dto.FormatTime(&f.CreatedAt),
			"反馈内容", plainTextFromHTML(f.Content),
		)
		if block != "" {
			blocks = append(blocks, block)
		}
	}
	return strings.Join(blocks, "\n\n")
}

func formatExportFeedbackBlock(pairs ...string) string {
	if len(pairs)%2 != 0 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(pairs); i += 2 {
		label := pairs[i]
		value := strings.TrimSpace(pairs[i+1])
		if value == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(label)
		b.WriteString("：")
		b.WriteString(value)
	}
	return b.String()
}

func plainTextFromHTML(s string) string {
	s = exportFeedbackHTMLTagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

//nolint:maintidx // 列表筛选字段较多，保持单函数便于对照请求参数
func (s *ticketService) buildTicketListQuery(req dto.TicketListReq) dao.TicketListQuery {
	statusList := req.StatusList
	if len(statusList) == 0 {
		statusList = req.StatusMulti
	}
	sourceList := req.SourceList
	if len(sourceList) == 0 {
		sourceList = req.SourceMulti
	}
	departmentIDs := req.DepartmentIDs
	departCodeList := make([]string, 0, len(departmentIDs))
	for _, id := range departmentIDs {
		if id > 0 {
			departCodeList = append(departCodeList, strconv.FormatUint(uint64(id), 10))
		}
	}
	assigneeIDList := req.AssigneeIDList
	if len(assigneeIDList) == 0 {
		assigneeIDList = req.AssigneeMulti
	}
	category1List := req.Category1List
	if len(category1List) == 0 {
		category1List = req.Category1Multi
	}
	category2List := req.Category2List
	if len(category2List) == 0 {
		category2List = req.Category2Multi
	}
	complaintSourceList := req.ComplaintSourceList
	if len(complaintSourceList) == 0 {
		complaintSourceList = req.ComplaintSourceMulti
	}
	initiatorList := req.InitiatorList
	if len(initiatorList) == 0 {
		initiatorList = req.InitiatorMulti
	}
	priorityLevelList := req.PriorityLevelList
	if len(priorityLevelList) == 0 {
		priorityLevelList = req.PriorityLevelMulti
	}

	var startTime, endTime, updatedAtStartTime, updatedAtEndTime *time.Time
	loc, _ := time.LoadLocation("Asia/Shanghai")
	if req.StartTime != "" {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.StartTime, loc)
		if err != nil {
			t, _ = time.ParseInLocation("2006-01-02", req.StartTime, loc)
		}
		startTime = &t
	}
	if req.EndTime != "" {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.EndTime, loc)
		if err != nil {
			t, _ = time.ParseInLocation("2006-01-02", req.EndTime, loc)
		}
		endTime = &t
	}
	if req.UpdatedAtStartTime != "" {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.UpdatedAtStartTime, loc)
		if err != nil {
			t, _ = time.ParseInLocation("2006-01-02", req.UpdatedAtStartTime, loc)
		}
		updatedAtStartTime = &t
	}
	if req.UpdatedAtEndTime != "" {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.UpdatedAtEndTime, loc)
		if err != nil {
			t, _ = time.ParseInLocation("2006-01-02", req.UpdatedAtEndTime, loc)
		}
		updatedAtEndTime = &t
	}

	var resolveTimelinessCreatedBefore *time.Time
	switch model.TicketResolveTimeliness(req.ResolveTimeliness) {
	case model.TicketResolveTimelinessAbout48H:
		t := time.Now().In(loc).Add(-time.Duration(model.TicketResolveTimelinessAbout48Hours) * time.Hour)
		resolveTimelinessCreatedBefore = &t
	case model.TicketResolveTimelinessOver72H:
		t := time.Now().In(loc).Add(-time.Duration(model.TicketResolveTimelinessOver72Hours) * time.Hour)
		resolveTimelinessCreatedBefore = &t
	}

	return dao.TicketListQuery{
		TicketNo:                       req.TicketNo,
		ComplaintPhone:                 req.ComplaintPhone,
		ComplaintTime:                  req.ComplaintTime,
		Status:                         req.Status,
		StatusList:                     statusList,
		AssigneeID:                     req.AssigneeID,
		AssigneeIDList:                 assigneeIDList,
		CreatorIDList:                  req.CreatorIDList,
		BusinessType:                   req.BusinessType,
		Source:                         req.Source,
		SourceList:                     sourceList,
		ComplaintSource:                req.ComplaintSource,
		ComplaintSourceList:            complaintSourceList,
		Initiator:                      req.Initiator,
		InitiatorList:                  initiatorList,
		PriorityLevel:                  req.PriorityLevel,
		PriorityLevelList:              priorityLevelList,
		DepartCodeList:                 departCodeList,
		Category1:                      req.Category1,
		Category1List:                  category1List,
		Category2:                      req.Category2,
		Category2List:                  category2List,
		StartTime:                      startTime,
		EndTime:                        endTime,
		UpdatedAtStartTime:             updatedAtStartTime,
		UpdatedAtEndTime:               updatedAtEndTime,
		Page:                           req.Page,
		PageSize:                       req.PageSize,
		Keyword:                        req.Keyword,
		PolicyholderPhone:              req.PolicyholderPhone,
		PolicyholderName:               req.PolicyholderName,
		IsLinked:                       req.IsLinked,
		ResolveTimelinessCreatedBefore: resolveTimelinessCreatedBefore,
		IsCollection:                   req.IsCollection,
		IsWorkbench:                    req.IsWorkbench,
	}
}

func (s *ticketService) getPolicyholderLinkMapByTickets(ctx context.Context, tickets []*model.Ticket) (map[uint64]*model.TicketPolicyholderLink, error) {
	ticketIDs := make([]uint64, 0, len(tickets))
	for _, ticket := range tickets {
		ticketIDs = append(ticketIDs, uint64(ticket.ID))
	}

	links, err := s.policyholderLinkRepo.FindByTicketIDs(ctx, ticketIDs)
	if err != nil {
		return nil, err
	}

	linkMap := make(map[uint64]*model.TicketPolicyholderLink, len(links))
	for _, link := range links {
		linkMap[link.TicketID] = link
	}
	return linkMap, nil
}

const (
	ticketDictKeyCategoryL1      = "serviceCategoryL1"
	ticketDictKeyCategoryL2      = "serviceCategoryL2"
	ticketDictKeyComplaintSource = "complain_source"

	dictDataTypeInt     = "int"
	dictDataTypeInteger = "integer"
	dictDataTypeNumber  = "number"
	dictDataTypeBool    = "bool"
	dictDataTypeBoolean = "boolean"
)

// ticketCategoryLabelIndex 工单分类字典索引，仅针对本批工单出现的分类值构建 map
type ticketCategoryLabelIndex struct {
	l1         map[string]string
	l2ByGroup  map[string]map[string]string
	l1DataType string
	l2DataType string
}

// ticketCategoryKeys 本批工单涉及的一级、二级分类 value 集合
type ticketCategoryKeys struct {
	l1Values map[string]struct{}
	l2ByL1   map[string]map[string]struct{}
}

func collectTicketCategoryKeys(tickets []*model.Ticket) ticketCategoryKeys {
	keys := ticketCategoryKeys{
		l1Values: make(map[string]struct{}),
		l2ByL1:   make(map[string]map[string]struct{}),
	}
	for _, t := range tickets {
		if t == nil {
			continue
		}
		c1 := strings.TrimSpace(t.Category1)
		c2 := strings.TrimSpace(t.Category2)
		if c1 == "" {
			continue
		}
		keys.l1Values[c1] = struct{}{}
		if c2 == "" {
			continue
		}
		if keys.l2ByL1[c1] == nil {
			keys.l2ByL1[c1] = make(map[string]struct{})
		}
		keys.l2ByL1[c1][c2] = struct{}{}
	}
	return keys
}

func (s *ticketService) loadTicketCategoryLabelIndexByTickets(ctx context.Context, tickets []*model.Ticket) (*ticketCategoryLabelIndex, error) {
	return s.loadTicketCategoryLabelIndex(ctx, collectTicketCategoryKeys(tickets))
}

func (s *ticketService) loadTicketCategoryLabelIndex(ctx context.Context, keys ticketCategoryKeys) (*ticketCategoryLabelIndex, error) {
	idx := &ticketCategoryLabelIndex{
		l1:        make(map[string]string),
		l2ByGroup: make(map[string]map[string]string),
	}
	if len(keys.l1Values) == 0 {
		return idx, nil
	}

	l1Type, err := s.dictRepo.GetDictType(ctx, ticketDictKeyCategoryL1)
	if err != nil {
		return idx, err
	}
	idx.l1DataType = l1Type.DataType
	l1Items, err := s.dictRepo.ListAllByDictKey(ctx, ticketDictKeyCategoryL1)
	if err != nil {
		return idx, err
	}
	for _, item := range l1Items {
		if dictItemMatchesAnyTicketValue(item.Value, keys.l1Values, idx.l1DataType, s.compareDictValue) {
			fillDictLabelEntry(idx.l1, item.Value, item.Label, idx.l1DataType)
		}
	}

	if len(keys.l2ByL1) == 0 {
		return idx, nil
	}
	l2Type, err := s.dictRepo.GetDictType(ctx, ticketDictKeyCategoryL2)
	if err != nil {
		return idx, err
	}
	idx.l2DataType = l2Type.DataType
	for c1, c2Values := range keys.l2ByL1 {
		l2Items, err := s.dictRepo.ListAllByDictKeyAndGroup(ctx, ticketDictKeyCategoryL2, c1)
		if err != nil {
			return idx, err
		}
		groupMap := make(map[string]string)
		for _, item := range l2Items {
			if dictItemMatchesAnyTicketValue(item.Value, c2Values, idx.l2DataType, s.compareDictValue) {
				fillDictLabelEntry(groupMap, item.Value, item.Label, idx.l2DataType)
			}
		}
		if len(groupMap) > 0 {
			idx.l2ByGroup[c1] = groupMap
		}
	}
	return idx, nil
}

func dictItemMatchesAnyTicketValue(
	dictValue string,
	ticketValues map[string]struct{},
	dataType string,
	compare func(dictValue, compareValue, dataType string) bool,
) bool {
	for tv := range ticketValues {
		if compare(dictValue, tv, dataType) {
			return true
		}
	}
	return false
}

func fillDictLabelEntry(m map[string]string, value, label, dataType string) {
	m[value] = label
	if isIntDictDataType(dataType) {
		if n, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
			m[strconv.Itoa(n)] = label
		}
	}
}

func isIntDictDataType(dataType string) bool {
	switch dataType {
	case dictDataTypeInt, dictDataTypeInteger, dictDataTypeNumber:
		return true
	default:
		return false
	}
}

func (s *ticketService) categoryLabelsFromIndex(idx *ticketCategoryLabelIndex, category1, category2 string) (string, string) {
	if idx == nil {
		return "", ""
	}
	var label1, label2 string
	if category1 != "" {
		label1 = s.lookupDictLabel(idx.l1, category1, idx.l1DataType)
		if label1 == "" {
			label1 = category1
		}
	}
	if category2 != "" && category1 != "" {
		label2 = s.lookupDictLabelInGroup(idx.l2ByGroup, category1, category2, idx.l2DataType)
		if label2 == "" {
			label2 = category2
		}
	}
	return label1, label2
}

func (s *ticketService) lookupDictLabel(m map[string]string, value, dataType string) string {
	if value == "" || len(m) == 0 {
		return ""
	}
	if label, ok := m[value]; ok {
		return label
	}
	for dictValue, label := range m {
		if s.compareDictValue(dictValue, value, dataType) {
			return label
		}
	}
	return ""
}

func (s *ticketService) lookupDictLabelInGroup(groups map[string]map[string]string, group, value, dataType string) string {
	if value == "" || group == "" {
		return ""
	}
	gm, ok := groups[group]
	if !ok {
		return ""
	}
	return s.lookupDictLabel(gm, value, dataType)
}

// getCategoryLabels 获取单条工单的分类 label（详情等单条场景）
func (s *ticketService) getCategoryLabels(ctx context.Context, category1, category2 string) (string, string) {
	var label1, label2 string
	if category1 != "" {
		label1, _ = s.getDictLabelByValue(ctx, ticketDictKeyCategoryL1, category1, "")
	}
	if category2 != "" {
		label2, _ = s.getDictLabelByValue(ctx, ticketDictKeyCategoryL2, category2, category1)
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
		items, err = s.dictRepo.ListAllByDictKeyAndGroup(ctx, dictKey, group)
	} else {
		items, err = s.dictRepo.ListAllByDictKey(ctx, dictKey)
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

	return value, nil
}

// compareDictValue 根据data_type比较字典value
func (s *ticketService) compareDictValue(dictValue, compareValue, dataType string) bool {
	switch dataType {
	case dictDataTypeInt, dictDataTypeInteger, dictDataTypeNumber:
		// 数字类型：将字符串转换为数字后比较
		dv, err1 := strconv.Atoi(dictValue)
		cv, err2 := strconv.Atoi(compareValue)
		if err1 == nil && err2 == nil {
			return dv == cv
		}
		// 转换失败则按字符串比较
		return dictValue == compareValue
	case dictDataTypeBool, dictDataTypeBoolean:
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
//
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

// canViewAllTickets 检查用户是否可执行关联/解除关联投保人等管理操作（系统管理员或二线客服）
func (s *ticketService) canViewAllTickets(ctx context.Context, userID uint) bool {
	roles, err := s.roleRepo.FindRolesByUserID(ctx, userID)
	if err != nil {
		logger.Errorf(nil, "获取用户角色失败: %v", err)
		return false
	}

	for _, role := range roles {
		if role.Code == roleCodeAdmin || role.Code == roleCodeSecondLineSeat {
			return true
		}
	}
	return false
}

// canViewAllTicketList 检查用户是否可查看全量工单列表（系统管理员、二线客服管理或二线客服）
func (s *ticketService) canViewAllTicketList(ctx context.Context, userID uint) bool {
	roles, err := s.roleRepo.FindRolesByUserID(ctx, userID)
	if err != nil {
		logger.Errorf(nil, "获取用户角色失败: %v", err)
		return false
	}

	for _, role := range roles {
		if role.Code == roleCodeAdmin || role.Code == roleCodeSecondLineManager || role.Code == roleCodeSecondLineSeat {
			return true
		}
	}
	return false
}

// applyTicketListAccessScope 计算数据权限可见的部门集合，与前端 departmentIds 取交集后再参与列表筛选。
// 其他条件（状态、处理人、创建人等）在可见集合之上继续 AND 过滤。
func (s *ticketService) applyTicketListAccessScope(ctx context.Context, query dao.TicketListQuery, userID uint) (dao.TicketListQuery, error) {
	if s.canViewAllTicketList(ctx, userID) {
		return query, nil
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return query, err
	}
	visibleDeptCode := model.DepartCodeFromDepartmentID(user.DepartmentID)
	if visibleDeptCode == "" {
		query.ScopeDenyAll = true
		return query, nil
	}

	if len(query.DepartCodeList) > 0 {
		filtered := make([]string, 0, len(query.DepartCodeList))
		for _, code := range query.DepartCodeList {
			if code == visibleDeptCode {
				filtered = append(filtered, code)
			}
		}
		if len(filtered) == 0 {
			query.ScopeDenyAll = true
			return query, nil
		}
		query.DepartCodeList = filtered
	} else {
		query.DepartCodeList = []string{visibleDeptCode}
	}
	return query, nil
}

// Detail 工单详情
func (s *ticketService) Detail(ctx context.Context, req dto.TicketDetailReq) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}
	return s.buildTicketDetail(ctx, ticket)
}

// DetailByMainID 根据主通话ID查询工单详情
func (s *ticketService) DetailByMainID(ctx context.Context, req dto.TicketDetailByMainIDReq) (*dto.TicketDetailResp, error) {
	s.initRepos()

	feedback, err := s.feedbackFirstLineRepo.FindLatestByMainID(ctx, req.MainID)
	if err != nil {
		return nil, err
	}
	if feedback == nil {
		return nil, gorm.ErrRecordNotFound
	}

	ticket, err := s.ticketRepo.FindByID(ctx, feedback.TicketID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return s.buildTicketDetail(ctx, ticket)
}

// buildTicketDetail 组装工单详情响应
func (s *ticketService) buildTicketDetail(ctx context.Context, ticket *model.Ticket) (*dto.TicketDetailResp, error) {
	feedbackList, feedbackContent, feedbackContents := s.buildFeedback(ctx, ticket)
	label1, label2 := s.getCategoryLabels(ctx, ticket.Category1, ticket.Category2)

	var linkedPolicyholderPhone, linkedPolicyholderName string
	policyholderLink, err := s.policyholderLinkRepo.FindByTicketID(ctx, uint64(ticket.ID))
	if err != nil {
		return nil, err
	}
	if policyholderLink != nil {
		linkedPolicyholderPhone = policyholderLink.PolicyholderPhone
		linkedPolicyholderName = policyholderLink.PolicyholderName
	}

	slaMatchMap, slaTaskMap, err := s.loadTicketSlaDisplayData(ctx, []uint64{uint64(ticket.ID)})
	if err != nil {
		return nil, err
	}
	currentSlaStatus, overallSlaStatus := s.getTicketSlaService().BuildDisplayStatuses(
		ticket,
		slaMatchMap[uint64(ticket.ID)],
		slaTaskMap[uint64(ticket.ID)],
		time.Now(),
	)

	attachments := s.buildAttachmentList(ctx, uint64(ticket.ID))

	return &dto.TicketDetailResp{
		TicketID:                uint64(ticket.ID),
		TicketNo:                ticket.TicketNo,
		BusinessType:            ticket.BusinessType,
		Source:                  int(ticket.Source),
		SourceName:              ticket.Source.GetSourceName(),
		CreateType:              int(ticket.CreateType),
		CreateTypeName:          s.getCreateTypeName(ticket.CreateType),
		Status:                  int(ticket.Status),
		StatusName:              ticket.Status.GetStatusName(),
		ComplaintTime:           dto.FormatTime(ticket.ComplaintTime),
		ComplaintPhone:          ticket.ComplaintPhone,
		ComplaintSource:         ticket.ComplaintSource,
		Initiator:               int(ticket.Initiator),
		InitiatorName:           ticket.Initiator.GetInitiatorName(),
		PolicyholderPhone:       ticket.PolicyholderPhone,
		PolicyholderName:        ticket.PolicyholderName,
		LinkedPolicyholderPhone: linkedPolicyholderPhone,
		LinkedPolicyholderName:  linkedPolicyholderName,
		Category1:               ticket.Category1,
		CategoryLabel1:          label1,
		Category2:               ticket.Category2,
		CategoryLabel2:          label2,
		PriorityLevel:           ticket.PriorityLevel,
		PriorityLevelName:       getPriorityLevelName(ticket.PriorityLevel),
		Collection:              ticket.Collection,
		AssigneeID:              ticket.AssigneeID,
		AssigneeName:            ticket.AssigneeName,
		SuspendType:             int(ticket.SuspendType),
		SuspendTypeName:         ticket.SuspendType.GetSuspendTypeName(),
		SuspendReason:           ticket.SuspendReason,
		SuspendTime:             dto.FormatTime(ticket.SuspendTime),
		ResumeTime:              dto.FormatTime(ticket.ResumeTime),
		CloseReason:             ticket.CloseReason,
		CloseTime:               dto.FormatTime(ticket.CloseTime),
		Satisfaction:            ticket.Satisfaction,
		Remark:                  ticket.Remark,
		CreatedBy:               strconv.Itoa(int(ticket.CreatedBy)),
		CreatorID:               uint64(ticket.CreatedBy),
		CreatedAt:               dto.FormatTime(&ticket.CreatedAt),
		UpdatedAt:               dto.FormatTime(&ticket.UpdatedAt),
		FeedbackList:            feedbackList,
		FeedbackContent:         feedbackContent,
		FeedbackContents:        feedbackContents,
		CurrentSlaStatus:        currentSlaStatus,
		OverallSlaStatus:        overallSlaStatus,
		Attachments:             attachments,
	}, nil
}

// buildAttachmentList 组装工单有效附件列表
func (s *ticketService) buildAttachmentList(ctx context.Context, ticketID uint64) []dto.TicketAttachmentDetailItem {
	list, err := s.attachmentRepo.FindByTicketID(ctx, ticketID)
	if err != nil {
		logger.ErrorfCtxf(ctx, "查询工单附件列表失败: %v", err)
		return nil
	}

	result := make([]dto.TicketAttachmentDetailItem, 0, len(list))
	for _, attachment := range list {
		result = append(result, dto.TicketAttachmentDetailItem{
			AttachmentID: attachment.ID,
			FileName:     attachment.FileName,
			FileURL:      attachment.FileURL,
		})
	}
	return result
}

// buildFeedback 根据工单来源查询反馈内容。
// 一线/二线升级：返回 feedbackList，feedbackContent/feedbackContents 为空。
// 其他来源：返回 feedbackContent（单条）或 feedbackContents（多条）。
func (s *ticketService) buildFeedback(ctx context.Context, ticket *model.Ticket) ([]dto.TicketFeedbackItem, string, []dto.TicketFeedbackContentItem) {
	if ticket.Source.IsLineUpgradeSource() {
		return s.buildFirstLineFeedback(ctx, uint64(ticket.ID)), "", nil
	}
	fb, fcs := s.buildTextFeedback(ctx, uint64(ticket.ID))
	return nil, fb, fcs
}

// buildFirstLineFeedback 构建一线升级反馈列表。
func (s *ticketService) buildFirstLineFeedback(ctx context.Context, ticketID uint64) []dto.TicketFeedbackItem {
	feedbacks, err := s.feedbackFirstLineRepo.ListByTicketID(ctx, ticketID)
	if err != nil {
		return nil
	}

	// 批量查询坐席昵称，避免 N+1 查询
	seatNameMap := s.batchQuerySeatNicknames(ctx, feedbacks)

	result := make([]dto.TicketFeedbackItem, 0, len(feedbacks))
	for _, f := range feedbacks {
		result = append(result, s.buildFirstLineFeedbackItem(ctx, f, seatNameMap))
	}
	return result
}

// batchQuerySeatNicknames 批量查询坐席昵称。
func (s *ticketService) batchQuerySeatNicknames(ctx context.Context, feedbacks []*model.TicketFeedbackFirstLine) map[string]string {
	seatNameSet := make(map[string]struct{})
	for _, f := range feedbacks {
		if f.SeatName != "" {
			seatNameSet[f.SeatName] = struct{}{}
		}
	}
	if len(seatNameSet) == 0 {
		return nil
	}

	usernames := make([]string, 0, len(seatNameSet))
	for name := range seatNameSet {
		usernames = append(usernames, name)
	}

	users, err := s.userRepo.FindByUsernames(ctx, usernames)
	if err != nil {
		return nil
	}

	seatNameMap := make(map[string]string, len(users))
	for _, user := range users {
		if user.Nickname != "" {
			seatNameMap[user.Username] = user.Nickname
		}
	}
	return seatNameMap
}

// buildFirstLineFeedbackItem 构建单条一线升级反馈。
func (s *ticketService) buildFirstLineFeedbackItem(ctx context.Context, f *model.TicketFeedbackFirstLine, seatNameMap map[string]string) dto.TicketFeedbackItem {
	var relatedPolicys []string
	if f.RelatedPolicy != "" {
		relatedPolicys = strings.Split(f.RelatedPolicy, ",")
	}

	remark, serviceTemplateName := s.querySummaryInfo(ctx, f.MainID)

	seatName := f.SeatName
	if nickname, ok := seatNameMap[f.SeatName]; ok && nickname != "" {
		seatName = nickname
	}

	return dto.TicketFeedbackItem{
		FeedbackID:          uint64(f.ID),
		MainID:              f.MainID,
		CallTime:            dto.FormatTime(f.CallTime),
		CallPhone:           f.CallPhone,
		UpgradeReason:       f.UpgradeReason,
		RelatedPolicy:       relatedPolicys,
		Remark:              remark,
		ServiceTemplateName: serviceTemplateName,
		SeatName:            seatName,
		CreatedBy:           strconv.Itoa(int(f.CreatedBy)),
		CreatedAt:           dto.FormatTime(&f.CreatedAt),
	}
}

// querySummaryInfo 根据 MainID 查询服务总结备注和模板名称。
func (s *ticketService) querySummaryInfo(ctx context.Context, mainID string) (string, string) {
	if mainID == "" {
		return "", ""
	}

	summary, err := s.readSummaryRepo.FindLatestByMainID(ctx, mainID)
	if err != nil || summary == nil {
		return "", ""
	}

	remark := summary.Remark
	serviceTemplateName := ""
	if summary.TemplateID != "" {
		template, err := s.templateRepo.FindByTemplateID(ctx, summary.TemplateID)
		if err == nil && template != nil {
			serviceTemplateName = template.TemplateName
		}
	}
	return remark, serviceTemplateName
}

// buildTextFeedback 构建其他来源反馈内容。
// 一条时返回 feedbackContent，多条时返回 feedbackContents 数组。
func (s *ticketService) buildTextFeedback(ctx context.Context, ticketID uint64) (string, []dto.TicketFeedbackContentItem) {
	feedbacks, err := s.feedbackTextRepo.ListByTicketID(ctx, ticketID)
	if err != nil || len(feedbacks) == 0 {
		return "", nil
	}

	contents := make([]dto.TicketFeedbackContentItem, 0, len(feedbacks))
	for _, f := range feedbacks {
		contents = append(contents, dto.TicketFeedbackContentItem{
			Content:   f.Content,
			CreatedAt: dto.FormatTime(&f.CreatedAt),
		})
	}

	if len(contents) == 1 {
		return contents[0].Content, nil
	}
	return "", contents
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
	if ticketUpdateChangesDictionarySelection(req) {
		if err := s.manualTicketDictValidator().ValidateManualTicketUpdate(ctx, req, uint(operatorID)); err != nil {
			return wrapInvalidTicketDictSelection(err)
		}
	}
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
	oldStatus := ticket.Status
	fromPriority := ticket.PriorityLevel

	// 更新字段
	if req.BusinessType != "" {
		ticket.BusinessType = req.BusinessType
	}
	if updateFieldChanged(req, ticketUpdateFieldCategory1) {
		ticket.Category1 = req.Category1
		ticket.Category2 = req.Category2
		// 一级分类变更后按规则重算发起方（source 不可改，沿用工单现有来源）
		ticket.Initiator = model.DetermineInitiator(ticket.Source, ticket.Category1)
		// 一级分类变更后重算优先级（只升不降，避免覆盖反馈提权结果）
		newCatPriority := s.getPriorityLevel(ctx, ticket.Category1)
		if newCatPriority > ticket.PriorityLevel {
			ticket.PriorityLevel = newCatPriority
		}
	} else if updateFieldChanged(req, ticketUpdateFieldCategory2) {
		ticket.Category2 = req.Category2
	}
	if req.Remark != "" {
		ticket.Remark = req.Remark
	}
	if updateFieldChanged(req, ticketUpdateFieldComplaintSource) {
		ticket.ComplaintSource = req.ComplaintSource
	}
	// 设置更新人
	ticket.UpdatedBy = uint(operatorID)

	// 将更新前数据存入 context，供 GORM 钩子使用
	ctx = gormplugin.WithBeforeData(ctx, &beforeData)

	now := time.Now()
	writeFirstHandleTime := shouldWriteFirstHandleTime(oldStatus, model.TicketStatusProcessing, ticket.FirstHandleTime)
	db := s.db
	if db == nil {
		db = database.GetDB()
	}
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txTicketRepo := dao.NewTicketRepository(tx)
		if err := txTicketRepo.Update(ctx, ticket); err != nil {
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
		return err
	}

	ticket.Status = model.TicketStatusProcessing
	if ticket.PriorityLevel > fromPriority {
		s.enqueueSlaPriorityUpgradeRematch(ctx, ticket, fromPriority, ticket.PriorityLevel, operatorID)
	}
	if oldStatus == model.TicketStatusSuspended {
		if err := s.markSlaResumed(ctx, ticket, now, operatorID); err != nil {
			logger.Errorf(nil, "刷新SLA恢复状态失败: ticket_id=%d err=%v", ticket.ID, err)
		}
		return nil
	}
	s.refreshSlaTimelineAfterTicketChange(ctx, req.TicketID, operatorID)

	return nil
}

func updateFieldChanged(req dto.UpdateTicketReq, name string) bool {
	if req.HasChangedFields {
		if name == ticketUpdateFieldCategory2 && req.ChangedFieldSet[ticketUpdateFieldCategory1] {
			return true
		}
		return req.ChangedFieldSet[name]
	}
	if req.SubmittedFields != nil {
		switch name {
		case ticketUpdateFieldCategory1:
			return req.SubmittedFields[name] && strings.TrimSpace(req.Category1) != ""
		case ticketUpdateFieldCategory2:
			return req.SubmittedFields[name] && strings.TrimSpace(req.Category2) != ""
		case ticketUpdateFieldComplaintSource:
			return req.SubmittedFields[name]
		default:
			return false
		}
	}
	switch name {
	case ticketUpdateFieldCategory1:
		return strings.TrimSpace(req.Category1) != ""
	case ticketUpdateFieldCategory2:
		return strings.TrimSpace(req.Category2) != ""
	case ticketUpdateFieldComplaintSource:
		return true
	default:
		return false
	}
}

// Handover 交接工单
func (s *ticketService) Handover(ctx context.Context, req dto.HandoverTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	if ticket.IsClosed() {
		return nil, errors.New("已关闭工单不能交接")
	}
	if !ticket.CanHandover() {
		return nil, errors.New("当前状态不能交接工单")
	}

	handoverReason := strings.TrimSpace(req.HandoverReason)
	if handoverReason == "" {
		return nil, errors.New("交接原因不能为空")
	}

	beforeData := *ticket
	oldStatus := ticket.Status
	ticket.Status = model.TicketStatusHandover
	ticket.HandoverReason = handoverReason
	ticket.UpdatedBy = uint(operatorID)

	ctx = gormplugin.WithBeforeData(ctx, &beforeData)
	if err := s.ticketRepo.Update(ctx, ticket); err != nil {
		return nil, err
	}
	if oldStatus == model.TicketStatusSuspended {
		if err := s.markSlaResumed(ctx, ticket, time.Now(), operatorID); err != nil {
			logger.Errorf(nil, "刷新SLA交接恢复状态失败: ticket_id=%d err=%v", ticket.ID, err)
		}
	}

	return s.Detail(ctx, dto.TicketDetailReq{TicketID: req.TicketID})
}

// Activate 激活工单
func (s *ticketService) Activate(ctx context.Context, req dto.ActivateTicketReq, operator string, operatorID uint64) (*dto.TicketDetailResp, error) {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return nil, err
	}

	if !ticket.CanActivate() {
		if ticket.Status != model.TicketStatusClosed {
			return nil, errors.New("仅已关闭工单可激活")
		}
		return nil, errors.New("工单未分配处理人，不能激活")
	}

	beforeData := *ticket
	ticket.ActivateRemark = strings.TrimSpace(req.ActivateRemark)
	ticket.UpdatedBy = uint(operatorID)

	ctx = gormplugin.WithBeforeData(ctx, &beforeData)
	activatedAt := time.Now()
	var oldMatchID uint64
	db := s.db
	if db == nil {
		db = database.GetDB()
	}
	var activateErr error
	if db == nil {
		activateErr = s.ticketRepo.Activate(ctx, ticket, activatedAt, uint(operatorID))
		if activateErr == nil {
			oldMatchID, activateErr = s.enqueueSlaReactivationMatchInTx(ctx, nil, ticket, activatedAt, operatorID)
		}
	} else {
		activateErr = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			txTicketRepo := dao.NewTicketRepository(tx)
			if err := txTicketRepo.Activate(ctx, ticket, activatedAt, uint(operatorID)); err != nil {
				return err
			}
			var txErr error
			oldMatchID, txErr = s.enqueueSlaReactivationMatchInTx(ctx, tx, ticket, activatedAt, operatorID)
			return txErr
		})
	}
	if activateErr != nil {
		return nil, activateErr
	}
	if oldMatchID != 0 {
		if svc := s.getTicketSlaService(); svc != nil {
			svc.CancelSupersededMatchReminders(ctx, oldMatchID)
		}
	}

	return s.Detail(ctx, dto.TicketDetailReq{TicketID: req.TicketID})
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
	closeAt := time.Now()
	if ticket.CloseTime != nil {
		closeAt = *ticket.CloseTime
	}
	if err := s.markSlaClosed(ctx, ticket, closeAt, operatorID); err != nil {
		logger.Errorf(nil, "刷新SLA关闭状态失败: ticket_id=%d err=%v", ticket.ID, err)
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
	suspendAt := time.Now()
	if ticket.SuspendTime != nil {
		suspendAt = *ticket.SuspendTime
	}
	if err := s.markSlaSuspended(ctx, ticket, suspendAt, operatorID); err != nil {
		logger.Errorf(nil, "刷新SLA挂起状态失败: ticket_id=%d err=%v", ticket.ID, err)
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
	if err := s.markSlaResumed(ctx, ticket, time.Now(), operatorID); err != nil {
		logger.Errorf(nil, "刷新SLA解除挂起状态失败: ticket_id=%d err=%v", ticket.ID, err)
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
	resumeAt := time.Now()
	if ticket.ResumeTime != nil {
		resumeAt = *ticket.ResumeTime
	}
	if err := s.markSlaResumed(ctx, ticket, resumeAt, operatorID); err != nil {
		logger.Errorf(nil, "刷新SLA恢复状态失败: ticket_id=%d err=%v", ticket.ID, err)
	}

	// 操作日志通过 GORM 钩子自动记录

	return nil
}

func (s *ticketService) getTicketSlaService() TicketSlaService {
	if s.ticketSlaService == nil {
		s.ticketSlaService = GetTicketSlaService()
	}
	return s.ticketSlaService
}

func (s *ticketService) enqueueSlaPriorityUpgradeRematch(ctx context.Context, ticket *model.Ticket, fromPriority int, toPriority int, operatorID uint64) {
	if ticket == nil || toPriority <= fromPriority {
		return
	}
	svc := s.getTicketSlaService()
	if svc == nil {
		return
	}
	if err := svc.EnqueuePriorityUpgradeRematch(ctx, ticket, fromPriority, toPriority, "normal", operatorID); err != nil {
		logger.Errorf(nil, "创建SLA优先级升级重匹配任务失败: ticket_id=%d from=%d to=%d err=%v", ticket.ID, fromPriority, toPriority, err)
	}
}

func (s *ticketService) enqueueSlaReactivationMatchInTx(ctx context.Context, tx *gorm.DB, ticket *model.Ticket, activatedAt time.Time, operatorID uint64) (uint64, error) {
	svc := s.getTicketSlaService()
	if svc == nil {
		return 0, nil
	}
	return svc.EnqueueReactivationMatchInTx(ctx, tx, ticket, activatedAt, "normal", operatorID)
}

func (s *ticketService) refreshSlaTimelineAfterTicketChange(ctx context.Context, ticketID uint64, operatorID uint64) {
	svc := s.getTicketSlaService()
	if svc == nil {
		return
	}
	ticket, err := s.ticketRepo.FindByID(ctx, ticketID)
	if err != nil {
		logger.Errorf(nil, "查询工单刷新SLA失败: ticket_id=%d err=%v", ticketID, err)
		return
	}
	if err := svc.RefreshTimelineForTicket(ctx, ticket, operatorID); err != nil {
		logger.Errorf(nil, "刷新工单SLA时间线失败: ticket_id=%d err=%v", ticketID, err)
	}
}

func (s *ticketService) markSlaSuspended(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error {
	svc := s.getTicketSlaService()
	if svc == nil {
		return nil
	}
	return svc.MarkSuspended(ctx, ticket, at, operatorID)
}

func (s *ticketService) markSlaResumed(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error {
	svc := s.getTicketSlaService()
	if svc == nil {
		return nil
	}
	return svc.MarkResumed(ctx, ticket, at, operatorID)
}

func (s *ticketService) markSlaClosed(ctx context.Context, ticket *model.Ticket, at time.Time, operatorID uint64) error {
	svc := s.getTicketSlaService()
	if svc == nil {
		return nil
	}
	return svc.MarkClosed(ctx, ticket, at, operatorID)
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
	if ticket.Source.IsLineUpgradeSource() {
		if req.FeedbackContent != "" {
			loc, _ := time.LoadLocation("Asia/Shanghai")
			callTime, _ := time.ParseInLocation("2006-01-02 15:04:05", time.Now().Format("2006-01-02 15:04:05"), loc)
			feedback := &model.TicketFeedbackFirstLine{
				AuditModel: model.AuditModel{
					CreatedBy: uint(operatorID),
					UpdatedBy: uint(operatorID),
				},
				TicketID: uint64(ticket.ID),
				MainID:   req.MainID,
				CallTime: &callTime,
				Remark:   req.FeedbackContent,
			}
			if err := s.feedbackFirstLineRepo.Create(ctx, feedback); err != nil {
				return err
			}
		} else {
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
				Remark:        req.Remark,
			}
			if err := s.feedbackFirstLineRepo.Create(ctx, feedback); err != nil {
				return err
			}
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

	// 每追加一次反馈，提升一级优先级，最高不超过特急(3)
	if ticket.PriorityLevel < priorityLevelCritical {
		beforeData := *ticket
		fromPriority := ticket.PriorityLevel
		ticket.PriorityLevel++
		ctx = gormplugin.WithBeforeData(ctx, &beforeData)
		if err := s.ticketRepo.Update(ctx, ticket); err != nil {
			logger.Errorf(nil, "更新工单优先级失败: %v", err)
		} else {
			s.enqueueSlaPriorityUpgradeRematch(ctx, ticket, fromPriority, ticket.PriorityLevel, operatorID)
		}
	}

	// 操作日志通过GORM钩子自动记录

	return nil
}

// Urge 催单：在 TicketFeedbackText 中新增一条反馈内容
func (s *ticketService) Urge(ctx context.Context, req dto.UrgeTicketReq, operator string, operatorID uint64) error {
	s.initRepos()

	ticket, err := s.ticketRepo.FindByID(ctx, req.TicketID)
	if err != nil {
		return err
	}

	if ticket.IsClosed() {
		return errors.New("已关闭工单不能催单")
	}

	feedback := &model.TicketFeedbackText{
		AuditModel: model.AuditModel{
			CreatedBy: uint(operatorID),
			UpdatedBy: uint(operatorID),
		},
		TicketID: uint64(ticket.ID),
		Content:  req.Content,
	}
	if err := s.feedbackTextRepo.Create(ctx, feedback); err != nil {
		return err
	}

	// 每追加一次反馈，提升一级优先级，最高不超过特急(3)
	if ticket.PriorityLevel < priorityLevelCritical {
		beforeData := *ticket
		fromPriority := ticket.PriorityLevel
		ticket.PriorityLevel++
		ctx = gormplugin.WithBeforeData(ctx, &beforeData)
		if err := s.ticketRepo.Update(ctx, ticket); err != nil {
			logger.Errorf(nil, "更新工单优先级失败: %v", err)
		} else {
			s.enqueueSlaPriorityUpgradeRematch(ctx, ticket, fromPriority, ticket.PriorityLevel, operatorID)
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

	if err := s.ticketRepo.Assign(ctx, ticket, req.AssigneeID, assigneeName, model.DepartCodeFromDepartmentID(assignee.DepartmentID), uint(operatorID)); err != nil {
		return err
	}

	// 待分配、待交接分配后更新为待处理
	if ticket.Status == model.TicketStatusPendingAssign || ticket.Status == model.TicketStatusHandover {
		if err := s.ticketRepo.UpdateStatus(ctx, req.TicketID, model.TicketStatusPending, uint(operatorID)); err != nil {
			logger.Errorf(nil, "更新工单状态失败: %v", err)
		}
	}
	s.refreshSlaTimelineAfterTicketChange(ctx, req.TicketID, operatorID)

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

// BatchAssignV2 批量分配工单（v2，支持多坐席按指定方式分配）
func (s *ticketService) BatchAssignV2(ctx context.Context, req dto.BatchAssignV2TicketReq, operator string, operatorID uint64) (*dto.BatchAssignTicketResp, error) {
	s.initRepos()

	if len(req.AssigneeIDs) == 0 {
		return nil, errors.New("处理人不能为空")
	}
	if req.AssignMode != dto.BatchAssignModeEven {
		return nil, errors.New("不支持的分配方式")
	}

	successCount := 0
	failCount := 0
	assigneeCount := len(req.AssigneeIDs)

	for i, ticketID := range req.TicketIDs {
		assigneeID := req.AssigneeIDs[i%assigneeCount]
		assignReq := dto.AssignTicketReq{
			TicketID:   ticketID,
			AssigneeID: assigneeID,
			Remark:     req.Remark,
		}
		if err := s.Assign(ctx, assignReq, operator, operatorID); err != nil {
			failCount++
			logger.Errorf(nil, "批量分配工单失败(v2), ticketId: %d, assigneeId: %d, err: %v", ticketID, assigneeID, err)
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

	if err := s.ticketRepo.Assign(ctx, ticket, req.AssigneeID, assigneeName, model.DepartCodeFromDepartmentID(assignee.DepartmentID), uint(operatorID)); err != nil {
		return err
	}

	// 待交接转分配后更新为待处理
	if ticket.Status == model.TicketStatusHandover {
		if err := s.ticketRepo.UpdateStatus(ctx, req.TicketID, model.TicketStatusPending, uint(operatorID)); err != nil {
			logger.Errorf(nil, "更新工单状态失败: %v", err)
		}
	}
	s.refreshSlaTimelineAfterTicketChange(ctx, req.TicketID, operatorID)

	// 操作日志通过 GORM 钩子自动记录

	return nil
}

// Link 关联投保人
func (s *ticketService) Link(ctx context.Context, req dto.LinkTicketReq, operatorID uint64) error {
	s.initRepos()

	if !s.canViewAllTickets(ctx, uint(operatorID)) {
		return errors.New("无权限操作，仅二线客服或系统管理员可关联投保人")
	}

	req.PolicyholderPhone = strings.TrimSpace(req.PolicyholderPhone)
	req.PolicyholderName = strings.TrimSpace(req.PolicyholderName)
	if req.PolicyholderPhone == "" {
		return errors.New("投保人手机号不能为空")
	}
	if req.PolicyholderName == "" {
		return errors.New("投保人姓名不能为空")
	}

	if _, err := s.ticketRepo.FindByID(ctx, req.TicketID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("工单不存在")
		}
		return err
	}

	err := s.policyholderLinkRepo.Create(ctx, req, operatorID)
	if errors.Is(err, dao.ErrPolicyholderLinkAlreadyExists) {
		return errors.New("该工单已关联投保人，请先解除关联")
	}
	return err
}

// Unlink 解除关联投保人
func (s *ticketService) Unlink(ctx context.Context, req dto.UnlinkTicketReq, operatorID uint64) error {
	s.initRepos()

	if !s.canViewAllTickets(ctx, uint(operatorID)) {
		return errors.New("无权限操作，仅二线客服或系统管理员可解除关联投保人")
	}

	if _, err := s.ticketRepo.FindByID(ctx, req.TicketID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("工单不存在")
		}
		return err
	}

	err := s.policyholderLinkRepo.DeleteByTicketID(ctx, req.TicketID, operatorID)
	if errors.Is(err, dao.ErrPolicyholderLinkNotFound) {
		return errors.New("该工单未关联投保人")
	}
	return err
}

// CollectOperate 工单收藏/取消收藏
func (s *ticketService) CollectOperate(ctx context.Context, req dto.CollectTicketReq, operatorID uint64) error {
	s.initRepos()

	if req.IsCollect != 0 && req.IsCollect != 1 {
		return errors.New("isCollect 参数错误，只能是 0 或 1")
	}

	if _, err := s.ticketRepo.FindByID(ctx, req.TicketID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("工单不存在")
		}
		return err
	}

	return s.ticketRepo.UpdateCollection(ctx, req.TicketID, req.IsCollect, uint(operatorID))
}

// EggtartTicketReply 工单回复，调用 milktea 系统推送微信/飞书。
func (s *ticketService) EggtartTicketReply(ctx context.Context, req dto.EggtartTicketReplyReq) (*dto.EggtartTicketReplyResp, error) {
	client := milkteaapi.NewClient("", nil)
	_, err := client.EggtartTicketReply(ctx, milkteaapi.EggtartTicketReplyRequest{
		TicketID:  strconv.FormatInt(req.TicketID, 10),
		Content:   req.Content,
		AgentName: req.AgentName,
		ReplyTime: req.ReplyTime,
	})
	if err != nil {
		return nil, fmt.Errorf("eggtart ticket reply to milktea failed: %w", err)
	}

	return &dto.EggtartTicketReplyResp{
		TicketID: req.TicketID,
	}, nil
}

// GenerateTicketRecordNo 生成工单记录编号
//
//nolint:mnd
func GenerateTicketRecordNo() string {
	timestamp := time.Now().Format("20060102150405")
	random := rand.Intn(10000)
	return fmt.Sprintf("SR%s%04d", timestamp, random)
}

// canAppendToExisting 判断本次来源是否可以追加到已存在的工单。
// 反馈表与响应组装都强依赖工单 source，source 必须完全相同才能追加，
// 否则即使是同属一线升级类（一线 1 vs 二线 7）也会造成反馈格式不一致。
func canAppendToExisting(a, b model.TicketSource) bool {
	return a == b
}
