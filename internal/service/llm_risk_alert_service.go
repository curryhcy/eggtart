package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"

	"gorm.io/gorm"
)

var (
	llmRiskCategories = []string{"PROFESSIONAL_USER", "ASK_UNDERWRITER", "PROXY_CALLER"}
	llmRiskSubTypes   = []string{"PROFESSIONAL_COMPLAINT", "LAW_ENFORCEMENT", "MEDIA_EXPOSURE", "LEGAL_ACTION", "INSURER_CHANNEL", "REGULATORY"}
)

const (
	llmRiskManagerRole               = "yxgl"
	llmRiskTimeLayout                = "2006-01-02 15:04:05"
	llmRiskDateLayout                = "2006-01-02"
	llmRiskDefaultPageSize           = 20
	llmRiskMaxPageSize               = 100
	llmRiskSameTagThreshold          = 2
	llmRiskDistinctTagThreshold      = 5
	temporaryLLMRiskAlertRecipientID = uint64(310)
)

type llmRiskAlertContext struct {
	call       *model.TaskCall
	user       *model.User
	department *model.Department
}

type optionalLLMRiskTime struct {
	value *time.Time
}

type LLMRiskAlertService interface {
	Evaluate(ctx context.Context, mainID string) error
	List(ctx context.Context, currentUserID uint, req dto.LLMRiskAlertListReq) (*dto.PageResp[dto.LLMRiskAlertItem], error)
}

type llmRiskAlertService struct {
	repo         dao.LLMRiskAlertRepository
	readRepo     dao.LLMRiskAlertRepository
	userRepo     dao.UserRepository
	readUserRepo dao.UserRepository
	readRoleRepo dao.RoleRepository
	deptRepo     dao.DepartmentRepository
	once         sync.Once
}

var llmRiskAlertServiceInstance = &llmRiskAlertService{}

func GetLLMRiskAlertService() LLMRiskAlertService { return llmRiskAlertServiceInstance }

func (s *llmRiskAlertService) init() {
	s.once.Do(func() {
		db := database.GetDB()
		readDB := database.GetReadDB()
		s.repo = dao.NewLLMRiskAlertRepository(db)
		s.readRepo = dao.NewLLMRiskAlertRepository(readDB)
		s.userRepo = dao.NewUserRepository(db)
		s.readUserRepo = dao.NewUserRepository(readDB)
		s.readRoleRepo = dao.NewRoleRepository(readDB)
		s.deptRepo = dao.NewDepartmentRepository(db)
	})
}

func (s *llmRiskAlertService) Evaluate(ctx context.Context, mainID string) error {
	s.init()
	mainID = strings.TrimSpace(mainID)
	if mainID == "" {
		return nil
	}

	counts, err := s.repo.CountRiskTags(ctx, mainID, llmRiskCategories, llmRiskSubTypes)
	if err != nil {
		return fmt.Errorf("统计外溢风险标签失败: %w", err)
	}
	triggerRule := determineLLMRiskTrigger(counts)
	if triggerRule == "" {
		return nil
	}
	alertCtx, ok, err := s.loadAlertContext(ctx, mainID)
	if err != nil || !ok {
		return err
	}
	alert, hits, err := buildLLMRiskAlert(mainID, triggerRule, counts, alertCtx)
	if err != nil {
		return err
	}
	return s.createAndPublishAlert(ctx, alert, hits)
}

func (s *llmRiskAlertService) loadAlertContext(ctx context.Context, mainID string) (llmRiskAlertContext, bool, error) {
	result := llmRiskAlertContext{}
	call, exists, err := s.repo.FindTaskCall(ctx, mainID)
	if err != nil {
		return result, false, fmt.Errorf("查询预警通话失败: %w", err)
	}
	if !exists || call == nil {
		logger.ErrorfCtxf(ctx, "外溢风险已命中但通话不存在: main_unique_id=%s", mainID)
		return result, false, nil
	}
	tiCallRecord, found, err := s.repo.FindLatestTiCallRecord(ctx, mainID)
	if err != nil {
		return result, false, fmt.Errorf("查询预警坐席通话记录失败: %w", err)
	}
	if !found || tiCallRecord == nil {
		logger.ErrorfCtxf(ctx, "外溢风险已命中但未找到带cno的天润通话记录: main_unique_id=%s", mainID)
		return result, false, nil
	}
	users, err := s.userRepo.FindByCnos(ctx, []string{tiCallRecord.Cno})
	if err != nil {
		return result, false, fmt.Errorf("查询预警坐席失败: %w", err)
	}
	if len(users) == 0 {
		logger.ErrorfCtxf(ctx, "外溢风险cno未匹配到用户: main_unique_id=%s cno=%s", mainID, tiCallRecord.Cno)
		return result, false, nil
	}
	user := &users[0]
	if user.DepartmentID == 0 {
		logger.ErrorfCtxf(ctx, "外溢风险坐席未配置部门: main_unique_id=%s cno=%s user_id=%d", mainID, tiCallRecord.Cno, user.ID)
		return result, false, nil
	}
	department, err := s.deptRepo.FindByID(ctx, user.DepartmentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.ErrorfCtxf(ctx, "外溢风险部门不存在: main_unique_id=%s department_id=%d", mainID, user.DepartmentID)
			return result, false, nil
		}
		return result, false, fmt.Errorf("查询预警部门失败: %w", err)
	}
	return llmRiskAlertContext{call: call, user: user, department: department}, true, nil
}

func buildLLMRiskAlert(mainID, triggerRule string, counts []dao.LLMRiskTagCount, alertCtx llmRiskAlertContext) (*model.LLMRiskAlert, []dto.LLMRiskHit, error) {
	hits := make([]dto.LLMRiskHit, 0, len(counts))
	for _, item := range counts {
		hits = append(hits, dto.LLMRiskHit{Tag: item.Tag, Count: item.Count})
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].Tag < hits[j].Tag })
	riskJSON, err := json.Marshal(hits)
	if err != nil {
		return nil, nil, fmt.Errorf("序列化风险标签失败: %w", err)
	}
	seatName := strings.TrimSpace(alertCtx.user.Nickname)
	if seatName == "" {
		seatName = strings.TrimSpace(alertCtx.user.Username)
	}
	content := fmt.Sprintf("坐席%s的当通电话触发预警风险，客户可能存在外溢，请介入查看", seatName)
	alert := &model.LLMRiskAlert{MainUniqueID: mainID, IncomingTime: alertCtx.call.CallStartTime, SeatID: uint64(alertCtx.user.ID), SeatName: seatName,
		DepartmentID: alertCtx.user.DepartmentID, DepartmentName: alertCtx.department.Name, RiskHits: string(riskJSON), TriggerRule: triggerRule,
		CustomerPhone: strings.TrimSpace(alertCtx.call.CustomerPhone), AlertContent: content}
	return alert, hits, nil
}

func (s *llmRiskAlertService) createAndPublishAlert(ctx context.Context, alert *model.LLMRiskAlert, hits []dto.LLMRiskHit) error {
	created, managerIDs, err := s.repo.CreateAlertWithManagerDeliveries(ctx, alert, llmRiskManagerRole)
	if err != nil {
		return fmt.Errorf("创建外溢风险预警失败: %w", err)
	}
	if created && len(managerIDs) == 0 {
		logger.ErrorfCtxf(ctx, "外溢风险预警已记录但部门无主管: main_unique_id=%s department_id=%d", alert.MainUniqueID, alert.DepartmentID)
	}
	if created {
		logger.InfofCtxf(ctx,
			"外溢风险预警临时灰度投递: main_unique_id=%s intended_manager_ids=%v actual_recipient_id=%d",
			alert.MainUniqueID, managerIDs, temporaryLLMRiskAlertRecipientID,
		)
		payload := map[string]any{"mainUniqueId": alert.MainUniqueID, "content": alert.AlertContent, "triggerRule": alert.TriggerRule, "riskHits": hits}
		GetNotificationStreamHub().PublishToUserContext(ctx, temporaryLLMRiskAlertRecipientID, "llm_risk_alert", payload)
	}
	return nil
}

func (s *llmRiskAlertService) List(ctx context.Context, currentUserID uint, req dto.LLMRiskAlertListReq) (*dto.PageResp[dto.LLMRiskAlertItem], error) {
	s.init()
	user, err := s.readUserRepo.FindByID(ctx, currentUserID)
	if err != nil {
		return nil, fmt.Errorf("查询当前用户失败: %w", err)
	}
	roles, err := s.readRoleRepo.FindRolesByUserID(ctx, currentUserID)
	if err != nil {
		return nil, fmt.Errorf("查询当前用户角色失败: %w", err)
	}
	departmentID := user.DepartmentID
	if hasEnabledRole(roles, "admin") {
		departmentID = 0
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = llmRiskDefaultPageSize
	}
	if req.PageSize > llmRiskMaxPageSize {
		req.PageSize = llmRiskMaxPageSize
	}
	start, err := parseLLMRiskTime(req.StartTime, false)
	if err != nil {
		return nil, fmt.Errorf("startTime格式错误，应为 %s", llmRiskTimeLayout)
	}
	end, err := parseLLMRiskTime(req.EndTime, true)
	if err != nil {
		return nil, fmt.Errorf("endTime格式错误，应为 %s", llmRiskTimeLayout)
	}
	rows, total, err := s.readRepo.List(ctx, dao.LLMRiskAlertFilter{DepartmentID: departmentID, StartTime: start.value, EndTime: end.value,
		SeatName: req.SeatName, RiskTag: req.RiskTag, Offset: (req.Page - 1) * req.PageSize, Limit: req.PageSize})
	if err != nil {
		return nil, err
	}
	items := make([]dto.LLMRiskAlertItem, 0, len(rows))
	for _, row := range rows {
		hits := make([]dto.LLMRiskHit, 0)
		if err := json.Unmarshal([]byte(row.RiskHits), &hits); err != nil {
			return nil, fmt.Errorf("解析预警风险标签失败: id=%d: %w", row.ID, err)
		}
		incoming := ""
		if row.IncomingTime != nil {
			incoming = row.IncomingTime.Format(llmRiskTimeLayout)
		}
		items = append(items, dto.LLMRiskAlertItem{ID: row.ID, MainUniqueID: row.MainUniqueID, IncomingTime: incoming, SeatID: row.SeatID,
			SeatName: row.SeatName, DepartmentID: row.DepartmentID, DepartmentName: row.DepartmentName, RiskHits: hits,
			TriggerRule: row.TriggerRule, CustomerPhone: row.CustomerPhone, AlertContent: row.AlertContent, CreatedAt: row.CreatedAt.Format(llmRiskTimeLayout)})
	}
	return &dto.PageResp[dto.LLMRiskAlertItem]{List: items, Total: total, Page: req.Page, PageSize: req.PageSize}, nil
}

func hasEnabledRole(roles []model.Role, code string) bool {
	for _, role := range roles {
		if role.Status == 1 && strings.EqualFold(strings.TrimSpace(role.Code), code) {
			return true
		}
	}
	return false
}

func determineLLMRiskTrigger(counts []dao.LLMRiskTagCount) string {
	for _, item := range counts {
		if item.Count >= llmRiskSameTagThreshold {
			return model.LLMRiskTriggerSameTag
		}
	}
	if len(counts) >= llmRiskDistinctTagThreshold {
		return model.LLMRiskTriggerDistinctTags
	}
	return ""
}

func parseLLMRiskTime(value string, endOfDay bool) (optionalLLMRiskTime, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return optionalLLMRiskTime{}, nil
	}
	layouts := []string{llmRiskTimeLayout, llmRiskDateLayout}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			if layout == llmRiskDateLayout && endOfDay {
				parsed = parsed.Add(24*time.Hour - time.Second)
			}
			return optionalLLMRiskTime{value: &parsed}, nil
		}
	}
	return optionalLLMRiskTime{}, errors.New("invalid time")
}
