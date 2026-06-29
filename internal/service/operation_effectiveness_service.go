//nolint:all
package service

import (
	"bytes"
	"context"
	"eggtart-backend/internal/model"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/mail"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"
)

type OperationEffectivenessService interface {
	GetToday(*gin.Context, *utils.Claims) (*dto.OperationEffectivenessTodayResponse, error)
	GetTodayV2(*gin.Context, *utils.Claims) (*dto.OperationEffectivenessTodayResponse, error)
	GetDepartmentReport(*gin.Context, *utils.Claims, dto.OperationEffectivenessDepartmentReportRequest) (*dto.OperationEffectivenessDepartmentReportResponse, error)
	ExportDepartmentReport(*gin.Context, *utils.Claims, dto.OperationEffectivenessDepartmentReportRequest) (string, []byte, error)
	GetSeatReport(*gin.Context, *utils.Claims, dto.OperationEffectivenessDepartmentReportRequest) (*dto.OperationEffectivenessSeatReportResponse, error)
	ExportSeatReport(*gin.Context, *utils.Claims, dto.OperationEffectivenessDepartmentReportRequest) (string, []byte, error)
	GetRanking(*gin.Context, *utils.Claims, dto.OperationEffectivenessRankingRequest) (*dto.OperationEffectivenessRankingResponse, error)
	GetRankingV2(*gin.Context, *utils.Claims, dto.OperationEffectivenessRankingRequest) (*dto.OperationEffectivenessRankingResponse, error)
	GetUserCaliberMetrics(*gin.Context, *utils.Claims, dto.OperationEffectivenessUserCaliberRequest) (*dto.OperationEffectivenessUserCaliberResponse, error)
	GetUserCaliberMetricsV2(*gin.Context, *utils.Claims, dto.OperationEffectivenessUserCaliberRequest) (*dto.OperationEffectivenessUserCaliberResponse, error)
	GetCallConnectRate(*gin.Context, *utils.Claims, dto.OperationEffectivenessCallConnectRateRequest) (*dto.OperationEffectivenessCallConnectRateResponse, error)
	GetComplaintInfoList(*gin.Context, *utils.Claims, dto.OperationEffectivenessComplaintInfoRequest) (*dto.OperationEffectivenessComplaintInfoResponse, error)
	GetComplaintInfoPage(*gin.Context, *utils.Claims, dto.OperationEffectivenessComplaintInfoPageRequest) (*dto.OperationEffectivenessComplaintInfoPageResponse, error)
}

type complaintInfoPayloadItem struct {
	Phone                 string `json:"phone"`
	RelatedID             string `json:"related_id"`
	PrimaryClassification string `json:"primary_classification"`
}

type operationEffectivenessService struct {
	dorisRepo dao.OperationEffectivenessDorisRepository
	statRepo  dao.StatClientRepository
	once      sync.Once
	statOnce  sync.Once
}

var (
	operationEffectivenessServiceInstance OperationEffectivenessService
	operationEffectivenessServiceOnce     sync.Once
)

func GetOperationEffectivenessService() OperationEffectivenessService {
	operationEffectivenessServiceOnce.Do(func() {
		operationEffectivenessServiceInstance = &operationEffectivenessService{}
	})
	return operationEffectivenessServiceInstance
}

func (s *operationEffectivenessService) getDorisRepo() dao.OperationEffectivenessDorisRepository {
	if s.dorisRepo != nil {
		return s.dorisRepo
	}
	s.once.Do(func() {
		s.dorisRepo = dao.NewOperationEffectivenessDorisRepository()
	})
	return s.dorisRepo
}

func (s *operationEffectivenessService) getStatRepo() dao.StatClientRepository {
	if s.statRepo != nil {
		return s.statRepo
	}
	s.statOnce.Do(func() {
		s.statRepo = dao.NewStatClientRepository(database.GetDB())
	})
	return s.statRepo
}

func (s *operationEffectivenessService) resolveTargetEmail(requestCtx context.Context, claims *utils.Claims, override string) (string, error) {
	override = strings.TrimSpace(override)
	if override != "" {
		if _, err := mail.ParseAddress(override); err != nil {
			return "", errors.New("email格式错误")
		}
		return override, nil
	}

	if claims == nil {
		return "", errors.New("claims is nil")
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		return "", err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return "", errors.New("current user email is empty")
	}
	return email, nil
}

func (s *operationEffectivenessService) GetToday(ctx *gin.Context, claims *utils.Claims) (*dto.OperationEffectivenessTodayResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetToday 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	end := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, loc)

	rows, err := s.getDorisRepo().FindByAgentEmailAndStartRange(requestCtx, email, start, end)
	if err != nil {
		logger.Errorf(ctx, "GetToday 查询Doris失败: email=%s err=%v", email, err)
		return nil, err
	}

	list := make([]dto.OperationEffectivenessTodayItem, 0, len(rows))
	for _, r := range rows {
		list = append(list, dto.OperationEffectivenessTodayItem{
			StartDT:                             r.StartDT.Format("2006-01-02 15:04:05"),
			Name:                                r.Name,
			AgentEmail:                          r.AgentEmail,
			AgentName:                           r.AgentName,
			TotalOpedPolicyCnt:                  r.TotalOpedPolicyCnt,
			TotalOpedAmount:                     r.TotalOpedAmount,
			UsersCnt:                            r.UsersCnt,
			ShutDeductionPolicyCnt:              r.ShutDeductionPolicyCnt,
			ShutDeductionAmount:                 r.ShutDeductionAmount,
			ShutDeductionAmountMinusRefund:      r.ShutDeductionAmountMinusRefund,
			KeepPolicyPolicyCnt:                 r.KeepPolicyPolicyCnt,
			KeepPolicyAmount:                    r.KeepPolicyAmount,
			KeepPolicyAmountMinusRefund:         r.KeepPolicyAmountMinusRefund,
			KeepPolicySequenceAmountMinusRefund: r.KeepPolicySequenceAmountMinusRefund,
			PrivilegeSavePolicyCount:            r.PrivilegeSavePolicyCount,
			PrivilegeSaveAmount:                 r.PrivilegeSaveAmount,
			TotalRefundPolicyCnt:                r.TotalRefundPolicyCnt,
			TotalRefundAmount:                   r.TotalRefundAmount,
			PartialRefundPolicyCnt:              r.PartialRefundPolicyCnt,
			PartialRefundRefundAmount:           r.PartialRefundRefundAmount,
			PartialRefundDeductAmount:           r.PartialRefundDeductAmount,
			ShutDeductSequenceAmount:            r.ShutDeductSequenceAmount,
			KeepPolicySequenceAmount:            r.KeepPolicySequenceAmount,
			RegretAmount:                        r.RegretAmount,
			TotalLoginDuration:                  r.TotalLoginDuration,
			InboundCnt:                          r.InboundCnt,
			BasicWage:                           r.BasicWage,
			TotalSavedAmount:                    roundTo2(r.TotalSavedAmount),
			FinalSavedSequenceAmount:            r.FinalSavedSequenceAmount,
			Percentage:                          r.Percentage,
			ComplainCnt:                         r.ComplainCnt,
			DeductUserCnt:                       r.DeductUserCnt,
			DeductInboundSameDayUserCnt:         r.DeductInboundSameDayUserCnt,
			ShutDeductSequenceAmountMinusRefund: r.ShutDeductSequenceAmountMinusRefund,
			WeeklyTotalOpedPolicyCnt:            r.WeeklyTotalOpedPolicyCnt,
			DailyTotalSavedAmount:               r.DailyTotalSavedAmount,
			DailyTotalOpedAmount:                r.DailyTotalOpedAmount,
			WeeklyTotalSavedAmount:              r.WeeklyTotalSavedAmount,
			WeeklyTotalOpedAmount:               r.WeeklyTotalOpedAmount,
			DailyRankingOperators:               r.DailyRankingOperators,
			WeeklyRankingOperators:              r.WeeklyRankingOperators,
			DailyRank:                           r.DailyRank,
			WeeklyRank:                          r.WeeklyRank,
			BPORank:                             r.BPORank,
			YesterdayRank:                       r.YesterdayRank,
		})
	}

	return &dto.OperationEffectivenessTodayResponse{
		List:  list,
		Total: len(list),
	}, nil
}

// GetTodayV2 使用新表 ads_customer_operation_incall_complaint_user 查询当天数据。
// 其中金额口径取 remain_amount，并映射到 totalSavedAmount / dailyTotalSavedAmount。
func (s *operationEffectivenessService) GetTodayV2(ctx *gin.Context, claims *utils.Claims) (*dto.OperationEffectivenessTodayResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, "")
	if err != nil {
		logger.Errorf(ctx, "GetTodayV2 解析目标邮箱失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	end := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, loc)

	rows, err := s.getDorisRepo().FindComplaintUserByEmailAndOperateRange(requestCtx, email, start, end)
	if err != nil {
		logger.Errorf(ctx, "GetTodayV2 查询Doris失败: email=%s err=%v", email, err)
		return nil, err
	}

	list := make([]dto.OperationEffectivenessTodayItem, 0, len(rows))
	for _, r := range rows {
		savedAmount := roundTo2(r.RemainAmount)
		list = append(list, dto.OperationEffectivenessTodayItem{
			StartDT:               r.OperateDT.Format("2006-01-02 15:04:05"),
			Name:                  r.UserName,
			AgentEmail:            r.UserEmail,
			AgentName:             r.UserName,
			TotalOpedAmount:       roundTo2(r.OperateAmount),
			TotalSavedAmount:      savedAmount,
			DailyTotalSavedAmount: savedAmount,
			InboundCnt:            r.CallNum,
		})
	}

	return &dto.OperationEffectivenessTodayResponse{
		List:  list,
		Total: len(list),
	}, nil
}

func normalizeDepartmentIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func normalizeSeatLevels(levels []string) []string {
	if len(levels) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(levels))
	out := make([]string, 0, len(levels))
	for _, level := range levels {
		cleaned := strings.TrimSpace(level)
		if cleaned == "" {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		out = append(out, cleaned)
	}
	return out
}

func parseReportOperateDateRangeInShanghai(startDateText, endDateText string, now time.Time) (string, string, error) {
	loc := now.Location()
	startCleaned := strings.TrimSpace(startDateText)
	endCleaned := strings.TrimSpace(endDateText)

	if startCleaned == "" && endCleaned == "" {
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		return today.Format("2006-01-02"), today.AddDate(0, 0, 1).Format("2006-01-02"), nil
	}
	if startCleaned == "" {
		startCleaned = endCleaned
	}
	if endCleaned == "" {
		endCleaned = startCleaned
	}

	start, err := time.ParseInLocation("2006-01-02", startCleaned, loc)
	if err != nil {
		return "", "", errors.New("startDate格式错误，需为 yyyy-MM-dd")
	}
	end, err := time.ParseInLocation("2006-01-02", endCleaned, loc)
	if err != nil {
		return "", "", errors.New("endDate格式错误，需为 yyyy-MM-dd")
	}
	startDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
	endDay := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, loc)
	if startDay.After(endDay) {
		return "", "", errors.New("startDate不能大于endDate")
	}

	return startDay.Format("2006-01-02"), endDay.AddDate(0, 0, 1).Format("2006-01-02"), nil
}

func buildDepartmentNameMap(nodes []dto.DepartmentResponse, out map[int64]string) {
	for _, node := range nodes {
		out[int64(node.ID)] = node.Name
		if len(node.Children) > 0 {
			buildDepartmentNameMap(node.Children, out)
		}
	}
}

func formatDurationDHMS(seconds int64) string {
	if seconds < 0 {
		seconds = 0
	}
	days := seconds / 86400
	seconds %= 86400
	hours := seconds / 3600
	seconds %= 3600
	minutes := seconds / 60
	secs := seconds % 60
	return fmt.Sprintf("%d天%d时%d分%d秒", days, hours, minutes, secs)
}

func normalizeDateKey(v string) string {
	trimmed := strings.TrimSpace(v)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) >= 10 {
		// Keep date-only precision for cross-source key join.
		return trimmed[:10]
	}
	if len(trimmed) == 8 {
		// Support yyyymmdd.
		return fmt.Sprintf("%s-%s-%s", trimmed[:4], trimmed[4:6], trimmed[6:8])
	}
	return trimmed
}

func (s *operationEffectivenessService) resolveReportDepartmentScope(ctx *gin.Context, requestCtx context.Context, claims *utils.Claims, requestedDepartmentIDs []int64, scene string) (*model.User, []int64, error) {
	currentUser, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "%s 获取当前用户失败: user_id=%d err=%v", scene, claims.UserID, err)
		return nil, nil, err
	}
	if currentUser == nil {
		return nil, nil, errors.New("current user not found")
	}

	departmentIDs := requestedDepartmentIDs
	if currentUser.DepartmentID != 1 {
		// Data permission: non-super departments can only view their own department.
		departmentIDs = []int64{int64(currentUser.DepartmentID)}
	}
	return currentUser, departmentIDs, nil
}

type complaintInfoPageScope struct {
	mode          string
	targetEmail   string
	userEmails    []string
	departmentIDs []int64
}

const (
	complaintInfoScopeModeSelf  = "self"
	complaintInfoScopeModeAdmin = "admin"
	complaintInfoScopeModeYxgl  = "yxgl"

	operationEffectivenessRoleCodeAdmin = "admin"
	operationEffectivenessRoleCodeYxgl  = "yxgl"
)

func hasRoleCode(roles []model.Role, code string) bool {
	for _, role := range roles {
		if strings.EqualFold(strings.TrimSpace(role.Code), code) {
			return true
		}
	}
	return false
}

func collectUserEmails(users []model.User) []string {
	if len(users) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(users))
	out := make([]string, 0, len(users))
	for _, user := range users {
		email := strings.TrimSpace(user.Email)
		if email == "" {
			continue
		}
		if _, ok := seen[email]; ok {
			continue
		}
		seen[email] = struct{}{}
		out = append(out, email)
	}
	return out
}

func collectComplaintRecordEmails(records []dao.OperationEffectivenessComplaintInfoRecord) []string {
	if len(records) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(records))
	out := make([]string, 0, len(records))
	for _, record := range records {
		email := strings.TrimSpace(record.UserEmail)
		if email == "" {
			continue
		}
		if _, ok := seen[email]; ok {
			continue
		}
		seen[email] = struct{}{}
		out = append(out, email)
	}
	return out
}

func collectComplaintRecordDepartmentIDs(records []dao.OperationEffectivenessComplaintInfoRecord) []uint {
	if len(records) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(records))
	out := make([]uint, 0, len(records))
	for _, record := range records {
		if record.EggtartDepartmentID <= 0 {
			continue
		}
		if _, ok := seen[record.EggtartDepartmentID]; ok {
			continue
		}
		seen[record.EggtartDepartmentID] = struct{}{}
		out = append(out, uint(record.EggtartDepartmentID))
	}
	return out
}

func (s *operationEffectivenessService) resolveComplaintInfoPageScope(ctx *gin.Context, requestCtx context.Context, claims *utils.Claims, req dto.OperationEffectivenessComplaintInfoPageRequest) (*complaintInfoPageScope, error) {
	roles, err := GetUserRoleService().GetUserRoles(requestCtx, claims.UserID)
	logger.InfoJSON(ctx, "resolveComplaintInfoPageScope 用户角色列表", roles)
	if err != nil {
		logger.Errorf(ctx, "resolveComplaintInfoPageScope 查询用户角色失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	if hasRoleCode(roles, operationEffectivenessRoleCodeAdmin) {
		return &complaintInfoPageScope{
			mode:          complaintInfoScopeModeAdmin,
			departmentIDs: normalizeDepartmentIDs(req.DepartmentIDs),
		}, nil
	}

	if hasRoleCode(roles, operationEffectivenessRoleCodeYxgl) {
		currentUser, userErr := GetUserService().GetByID(requestCtx, claims.UserID)
		logger.InfoJSON(ctx, "resolveComplaintInfoPageScope 当前用户信息", currentUser)
		if userErr != nil {
			logger.Errorf(ctx, "resolveComplaintInfoPageScope 获取当前用户失败: user_id=%d err=%v", claims.UserID, userErr)
			return nil, userErr
		}
		if currentUser == nil || currentUser.DepartmentID == 0 {
			return &complaintInfoPageScope{mode: complaintInfoScopeModeYxgl, userEmails: nil}, nil
		}

		users, findErr := dao.NewUserRepository(database.GetReadDB()).FindByDepartmentIDs(requestCtx, []uint{currentUser.DepartmentID})
		if findErr != nil {
			logger.Errorf(ctx, "resolveComplaintInfoPageScope 查询部门用户失败: user_id=%d department_id=%d err=%v", claims.UserID, currentUser.DepartmentID, findErr)
			return nil, findErr
		}

		return &complaintInfoPageScope{
			mode:       complaintInfoScopeModeYxgl,
			userEmails: collectUserEmails(users),
		}, nil
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, req.Email)
	if err != nil {
		logger.Errorf(ctx, "resolveComplaintInfoPageScope 解析目标邮箱失败: user_id=%d override_email=%s err=%v", claims.UserID, req.Email, err)
		return nil, err
	}

	return &complaintInfoPageScope{
		mode:        complaintInfoScopeModeSelf,
		targetEmail: email,
	}, nil
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

// GetDepartmentReport 查询部门维度运营报表（新表口径）。
func (s *operationEffectivenessService) GetDepartmentReport(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessDepartmentReportRequest) (*dto.OperationEffectivenessDepartmentReportResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	startDate, endDateExclusive, err := parseReportOperateDateRangeInShanghai(req.StartDate, req.EndDate, now)
	if err != nil {
		return nil, err
	}

	departmentIDs := normalizeDepartmentIDs(req.DepartmentIDs)
	seatLevels := normalizeSeatLevels(req.SeatLevels)

	currentUser, scopedDepartmentIDs, err := s.resolveReportDepartmentScope(ctx, requestCtx, claims, departmentIDs, "GetDepartmentReport")
	if err != nil {
		return nil, err
	}
	departmentIDs = scopedDepartmentIDs
	isAdmin := currentUser.DepartmentID == 1

	var (
		departmentNameByID map[int64]string
		rows               []dao.OperationEffectivenessComplaintDepartmentReportRow
		durationRows       []dao.AgentDailyStatsDepartmentDurationRow
	)

	var g errgroup.Group
	if isAdmin {
		g.Go(func() error {
			departmentTree, deptErr := GetDepartmentService().FindAll(requestCtx)
			if deptErr != nil {
				logger.Errorf(ctx, "GetDepartmentReport 查询部门列表失败: err=%v", deptErr)
				departmentNameByID = make(map[int64]string)
				return nil
			}
			nameMap := make(map[int64]string)
			buildDepartmentNameMap(departmentTree, nameMap)
			departmentNameByID = nameMap
			return nil
		})
	} else {
		departmentNameByID = map[int64]string{int64(currentUser.DepartmentID): ""}
		dept, deptErr := GetDepartmentService().FindByID(requestCtx, currentUser.DepartmentID)
		if deptErr != nil {
			logger.Errorf(ctx, "GetDepartmentReport 查询当前用户部门失败: department_id=%d err=%v", currentUser.DepartmentID, deptErr)
		} else if dept != nil {
			departmentNameByID[int64(currentUser.DepartmentID)] = strings.TrimSpace(dept.Name)
		}
	}
	g.Go(func() error {
		queryRows, _, queryErr := s.getDorisRepo().FindComplaintDepartmentReportByOperateDate(requestCtx, startDate, endDateExclusive, departmentIDs, seatLevels)
		if queryErr != nil {
			return queryErr
		}
		rows = queryRows
		return nil
	})
	g.Go(func() error {
		aggRows, aggErr := s.getStatRepo().SumDurationsByDepartmentAndCreatedRange(requestCtx, startDate, endDateExclusive, departmentIDs)
		if aggErr != nil {
			return aggErr
		}
		durationRows = aggRows
		return nil
	})

	if err = g.Wait(); err != nil {
		logger.Errorf(ctx, "GetDepartmentReport 查询Doris失败: startDate=%s endDateExclusive=%s err=%v", startDate, endDateExclusive, err)
		return nil, err
	}

	type departmentDateKey struct {
		OperateDate  string
		DepartmentID int64
	}
	durationByDepartmentID := make(map[departmentDateKey]dao.AgentDailyStatsDepartmentDurationRow, len(durationRows))
	for _, item := range durationRows {
		key := departmentDateKey{OperateDate: normalizeDateKey(item.OperateDate), DepartmentID: item.DepartmentID}
		durationByDepartmentID[key] = item
	}

	list := make([]dto.OperationEffectivenessDepartmentReportItem, 0)
	groupIndexByDepartmentID := make(map[int64]int)
	var (
		sumRemainAmount            float64
		sumStayPolicyRemainAmount  float64
		sumCloseRemainAmount       float64
		sumRefundPartRemainAmount  float64
		sumOperateAmount           float64
		sumComplaintPolicyPhoneNum int64
		sumTotalInboundCount       int64
	)
	for _, r := range rows {
		operateDate := normalizeDateKey(r.OperateDate)
		duration := durationByDepartmentID[departmentDateKey{OperateDate: operateDate, DepartmentID: r.EggtartDepartmentID}]
		daily := dto.OperationEffectivenessDepartmentReportDayItem{
			OperateDate:             operateDate,
			RemainAmount:            roundTo2(r.RemainAmount),
			StayPolicyRemainAmount:  roundTo2(r.StayPolicyRemainAmount),
			CloseRemainAmount:       roundTo2(r.CloseRemainAmount),
			RefundPartRemainAmount:  roundTo2(r.RefundPartRemainAmount),
			TotalInboundCount:       r.TotalInboundCount,
			SaveEfficiency:          formatPercentString(r.SaveEfficiency),
			StayPolicyRate:          formatPercentString(r.StayPolicyRate),
			CloseRemainRate:         formatPercentString(r.CloseRemainRate),
			RefundPartRemainRate:    formatPercentString(r.RefundPartRemainRate),
			ComplaintPolicyPhoneNum: r.ComplaintPolicyPhoneNum,
			ComplaintRate:           formatPercentString(r.ComplaintRate),
			TotalLoginDuration:      formatDurationDHMS(duration.TotalLoginDuration),
			TotalCallDuration:       formatDurationDHMS(duration.TotalCallDuration),
			TotalIdleDuration:       formatDurationDHMS(duration.TotalIdleDuration),
			TotalBusyDuration:       formatDurationDHMS(duration.TotalBusyDuration),
		}

		idx, exists := groupIndexByDepartmentID[r.EggtartDepartmentID]
		if !exists {
			idx = len(list)
			groupIndexByDepartmentID[r.EggtartDepartmentID] = idx
			list = append(list, dto.OperationEffectivenessDepartmentReportItem{
				DepartmentID:      r.EggtartDepartmentID,
				DepartmentIDNames: departmentNameByID[r.EggtartDepartmentID],
				Days:              make([]dto.OperationEffectivenessDepartmentReportDayItem, 0, 32),
			})
		}
		if list[idx].DepartmentIDNames == "" {
			list[idx].DepartmentIDNames = departmentNameByID[r.EggtartDepartmentID]
		}
		list[idx].Days = append(list[idx].Days, daily)

		sumRemainAmount += r.RemainAmount
		sumStayPolicyRemainAmount += r.StayPolicyRemainAmount
		sumCloseRemainAmount += r.CloseRemainAmount
		sumRefundPartRemainAmount += r.RefundPartRemainAmount
		sumOperateAmount += r.OperateAmount
		sumComplaintPolicyPhoneNum += r.ComplaintPolicyPhoneNum
		sumTotalInboundCount += r.TotalInboundCount
	}

	summary := dto.OperationEffectivenessDepartmentReportSummary{
		RemainAmount:            roundTo2(sumRemainAmount),
		StayPolicyRemainAmount:  roundTo2(sumStayPolicyRemainAmount),
		CloseRemainAmount:       roundTo2(sumCloseRemainAmount),
		RefundPartRemainAmount:  roundTo2(sumRefundPartRemainAmount),
		SaveEfficiency:          formatPercentString(safeDivide(sumRemainAmount, sumOperateAmount)),
		StayPolicyRate:          formatPercentString(safeDivide(sumStayPolicyRemainAmount, sumOperateAmount)),
		CloseRemainRate:         formatPercentString(safeDivide(sumCloseRemainAmount, sumOperateAmount)),
		RefundPartRemainRate:    formatPercentString(safeDivide(sumRefundPartRemainAmount, sumOperateAmount)),
		ComplaintPolicyPhoneNum: sumComplaintPolicyPhoneNum,
		ComplaintRate:           formatPercentString(safeDivide(float64(sumComplaintPolicyPhoneNum), float64(sumTotalInboundCount))),
		TotalInboundCount:       sumTotalInboundCount,
	}

	return &dto.OperationEffectivenessDepartmentReportResponse{
		List:    list,
		Total:   len(list),
		Summary: summary,
	}, nil
}

func (s *operationEffectivenessService) ExportDepartmentReport(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessDepartmentReportRequest) (string, []byte, error) {
	resp, err := s.GetDepartmentReport(ctx, claims, req)
	if err != nil {
		return "", nil, err
	}
	content, err := buildOperationDepartmentReportCSV(resp)
	if err != nil {
		return "", nil, err
	}
	return fmt.Sprintf("department_report_%s.csv", time.Now().Format("20060102_150405")), content, nil
}

func collectUniqueSeatUserIDs(rows []dao.OperationEffectivenessComplaintSeatReportRow) []int64 {
	if len(rows) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.EggtartUserID <= 0 {
			continue
		}
		if _, ok := seen[row.EggtartUserID]; ok {
			continue
		}
		seen[row.EggtartUserID] = struct{}{}
		ids = append(ids, row.EggtartUserID)
	}
	return ids
}

func (s *operationEffectivenessService) getSeatReport(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessDepartmentReportRequest, disablePagination bool) (*dto.OperationEffectivenessSeatReportResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	startDate, endDateExclusive, err := parseReportOperateDateRangeInShanghai(req.StartDate, req.EndDate, now)
	if err != nil {
		return nil, err
	}

	departmentIDs := normalizeDepartmentIDs(req.DepartmentIDs)
	seatLevels := normalizeSeatLevels(req.SeatLevels)
	page, pageSize := normalizePage(req.Page, req.PageSize)
	if disablePagination {
		page = 1
	}

	currentUser, scopedDepartmentIDs, err := s.resolveReportDepartmentScope(ctx, requestCtx, claims, departmentIDs, "GetSeatReport")
	if err != nil {
		return nil, err
	}
	departmentIDs = scopedDepartmentIDs

	departmentNameByID := make(map[int64]string)
	if currentUser != nil && currentUser.DepartmentID == 1 {
		departmentTree, deptErr := GetDepartmentService().FindAll(requestCtx)
		if deptErr != nil {
			logger.Errorf(ctx, "GetSeatReport 查询部门列表失败: err=%v", deptErr)
		} else {
			buildDepartmentNameMap(departmentTree, departmentNameByID)
		}
	} else if currentUser != nil {
		deptID := int64(currentUser.DepartmentID)
		if deptID > 0 {
			departmentNameByID[deptID] = ""
			dept, deptErr := GetDepartmentService().FindByID(requestCtx, currentUser.DepartmentID)
			if deptErr != nil {
				logger.Errorf(ctx, "GetSeatReport 查询当前用户部门失败: department_id=%d err=%v", currentUser.DepartmentID, deptErr)
			} else if dept != nil {
				departmentNameByID[deptID] = strings.TrimSpace(dept.Name)
			}
		}
	}

	var (
		rows       []dao.OperationEffectivenessComplaintSeatReportRow
		summaryRow *dao.OperationEffectivenessComplaintSeatReportSummaryRow
	)

	var g errgroup.Group
	g.Go(func() error {
		queryRows, _, queryErr := s.getDorisRepo().FindComplaintSeatReportByOperateDate(requestCtx, startDate, endDateExclusive, departmentIDs, seatLevels)
		if queryErr != nil {
			return queryErr
		}
		rows = queryRows
		return nil
	})
	g.Go(func() error {
		row, queryErr := s.getDorisRepo().FindComplaintSeatReportSummaryByOperateDate(requestCtx, startDate, endDateExclusive, departmentIDs, seatLevels)
		if queryErr != nil {
			return queryErr
		}
		summaryRow = row
		return nil
	})

	if err = g.Wait(); err != nil {
		logger.Errorf(ctx, "GetSeatReport 查询失败: startDate=%s endDateExclusive=%s err=%v", startDate, endDateExclusive, err)
		return nil, err
	}
	if summaryRow == nil {
		summaryRow = &dao.OperationEffectivenessComplaintSeatReportSummaryRow{}
	}

	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].RemainAmount == rows[j].RemainAmount {
			return rows[i].EggtartUserID < rows[j].EggtartUserID
		}
		return rows[i].RemainAmount > rows[j].RemainAmount
	})

	total := len(rows)
	pagedRows := rows
	if !disablePagination {
		startIdx := (page - 1) * pageSize
		if startIdx > len(rows) {
			startIdx = len(rows)
		}
		endIdx := startIdx + pageSize
		if endIdx > len(rows) {
			endIdx = len(rows)
		}
		pagedRows = rows[startIdx:endIdx]
	} else {
		pageSize = total
	}

	userIDs := collectUniqueSeatUserIDs(pagedRows)
	durationRows, err := s.getStatRepo().SumDurationsByUserAndCreatedRange(requestCtx, startDate, endDateExclusive, departmentIDs, userIDs)
	if err != nil {
		logger.Errorf(ctx, "GetSeatReport 查询时长失败: startDate=%s endDateExclusive=%s err=%v", startDate, endDateExclusive, err)
		return nil, err
	}

	type seatDateKey struct {
		OperateDate string
		UserID      int64
	}
	durationBySeat := make(map[seatDateKey]dao.AgentDailyStatsUserDurationRow, len(durationRows))
	for _, item := range durationRows {
		key := seatDateKey{OperateDate: normalizeDateKey(item.OperateDate), UserID: item.UserID}
		durationBySeat[key] = item
	}

	list := make([]dto.OperationEffectivenessSeatReportItem, 0, len(pagedRows))
	for _, r := range pagedRows {
		operateDate := normalizeDateKey(r.OperateDate)
		duration := durationBySeat[seatDateKey{OperateDate: operateDate, UserID: r.EggtartUserID}]
		list = append(list, dto.OperationEffectivenessSeatReportItem{
			OperateDate:             operateDate,
			EggtartUserID:           r.EggtartUserID,
			EggtartDepartmentID:     r.EggtartDepartmentID,
			EggtartDepartmentName:   departmentNameByID[r.EggtartDepartmentID],
			EggtartSeatLevel:        strings.TrimSpace(r.EggtartSeatLevel),
			UserName:                strings.TrimSpace(r.UserName),
			UserEmail:               strings.TrimSpace(r.UserEmail),
			RemainAmount:            roundTo2(r.RemainAmount),
			StayPolicyRemainAmount:  roundTo2(r.StayPolicyRemainAmount),
			CloseRemainAmount:       roundTo2(r.CloseRemainAmount),
			RefundPartRemainAmount:  roundTo2(r.RefundPartRemainAmount),
			TotalInboundCount:       r.TotalInboundCount,
			SaveEfficiency:          formatPercentString(r.SaveEfficiency),
			StayPolicyRate:          formatPercentString(r.StayPolicyRate),
			CloseRemainRate:         formatPercentString(r.CloseRemainRate),
			RefundPartRemainRate:    formatPercentString(r.RefundPartRemainRate),
			ComplaintPolicyPhoneNum: r.ComplaintPolicyPhoneNum,
			ComplaintRate:           formatPercentString(r.ComplaintRate),
			TotalLoginDuration:      formatDurationDHMS(duration.TotalLoginDuration),
			TotalCallDuration:       formatDurationDHMS(duration.TotalCallDuration),
			TotalIdleDuration:       formatDurationDHMS(duration.TotalIdleDuration),
			TotalBusyDuration:       formatDurationDHMS(duration.TotalBusyDuration),
		})
	}

	summary := dto.OperationEffectivenessSeatReportSummary{
		RemainAmount:            roundTo2(summaryRow.RemainAmount),
		StayPolicyRemainAmount:  roundTo2(summaryRow.StayPolicyRemainAmount),
		CloseRemainAmount:       roundTo2(summaryRow.CloseRemainAmount),
		RefundPartRemainAmount:  roundTo2(summaryRow.RefundPartRemainAmount),
		SaveEfficiency:          formatPercentString(summaryRow.SaveEfficiency),
		StayPolicyRate:          formatPercentString(summaryRow.StayPolicyRate),
		CloseRemainRate:         formatPercentString(summaryRow.CloseRemainRate),
		RefundPartRemainRate:    formatPercentString(summaryRow.RefundPartRemainRate),
		ComplaintPolicyPhoneNum: summaryRow.ComplaintPolicyPhoneNum,
		ComplaintRate:           formatPercentString(summaryRow.ComplaintRate),
		TotalInboundCount:       summaryRow.TotalInboundCount,
	}

	return &dto.OperationEffectivenessSeatReportResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Summary:  summary,
	}, nil
}

// GetSeatReport 查询坐席维度报表（新表口径）。
func (s *operationEffectivenessService) GetSeatReport(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessDepartmentReportRequest) (*dto.OperationEffectivenessSeatReportResponse, error) {
	return s.getSeatReport(ctx, claims, req, false)
}

func (s *operationEffectivenessService) ExportSeatReport(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessDepartmentReportRequest) (string, []byte, error) {
	resp, err := s.getSeatReport(ctx, claims, req, true)
	if err != nil {
		return "", nil, err
	}
	content, err := buildOperationSeatReportCSV(resp)
	if err != nil {
		return "", nil, err
	}
	return fmt.Sprintf("seat_report_%s.csv", time.Now().Format("20060102_150405")), content, nil
}

func buildOperationDepartmentReportCSV(resp *dto.OperationEffectivenessDepartmentReportResponse) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"部门ID", "部门名称", "日期", "挽单金额", "保费保留金额", "关闭代扣金额", "部分未退金额", "总进线次数", "挽单效率", "保费保留率", "关闭代扣率", "部分未退率", "投诉次数", "投诉率", "总登录时长", "总通话时长", "总空闲时长", "总置忙时长"}); err != nil {
		return nil, err
	}
	for _, dept := range resp.List {
		for _, day := range dept.Days {
			if err := w.Write([]string{
				strconv.FormatInt(dept.DepartmentID, 10),
				dept.DepartmentIDNames,
				day.OperateDate,
				fmt.Sprintf("%.2f", day.RemainAmount),
				fmt.Sprintf("%.2f", day.StayPolicyRemainAmount),
				fmt.Sprintf("%.2f", day.CloseRemainAmount),
				fmt.Sprintf("%.2f", day.RefundPartRemainAmount),
				strconv.FormatInt(day.TotalInboundCount, 10),
				day.SaveEfficiency,
				day.StayPolicyRate,
				day.CloseRemainRate,
				day.RefundPartRemainRate,
				strconv.FormatInt(day.ComplaintPolicyPhoneNum, 10),
				day.ComplaintRate,
				day.TotalLoginDuration,
				day.TotalCallDuration,
				day.TotalIdleDuration,
				day.TotalBusyDuration,
			}); err != nil {
				return nil, err
			}
		}
	}
	if err := w.Write([]string{
		"汇总",
		"-",
		"-",
		fmt.Sprintf("%.2f", resp.Summary.RemainAmount),
		fmt.Sprintf("%.2f", resp.Summary.StayPolicyRemainAmount),
		fmt.Sprintf("%.2f", resp.Summary.CloseRemainAmount),
		fmt.Sprintf("%.2f", resp.Summary.RefundPartRemainAmount),
		strconv.FormatInt(resp.Summary.TotalInboundCount, 10),
		resp.Summary.SaveEfficiency,
		resp.Summary.StayPolicyRate,
		resp.Summary.CloseRemainRate,
		resp.Summary.RefundPartRemainRate,
		strconv.FormatInt(resp.Summary.ComplaintPolicyPhoneNum, 10),
		resp.Summary.ComplaintRate,
		"-",
		"-",
		"-",
		"-",
	}); err != nil {
		return nil, err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildOperationSeatReportCSV(resp *dto.OperationEffectivenessSeatReportResponse) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"日期", "坐席ID", "部门ID", "部门名称", "坐席等级", "坐席名称", "坐席邮箱", "挽单金额", "保费保留金额", "关闭代扣金额", "部分未退金额", "总进线次数", "挽单效率", "保费保留率", "关闭代扣率", "部分未退率", "投诉次数", "投诉率", "总登录时长", "总通话时长", "总空闲时长", "总置忙时长"}); err != nil {
		return nil, err
	}
	for _, row := range resp.List {
		if err := w.Write([]string{
			row.OperateDate,
			strconv.FormatInt(row.EggtartUserID, 10),
			strconv.FormatInt(row.EggtartDepartmentID, 10),
			row.EggtartDepartmentName,
			row.EggtartSeatLevel,
			row.UserName,
			row.UserEmail,
			fmt.Sprintf("%.2f", row.RemainAmount),
			fmt.Sprintf("%.2f", row.StayPolicyRemainAmount),
			fmt.Sprintf("%.2f", row.CloseRemainAmount),
			fmt.Sprintf("%.2f", row.RefundPartRemainAmount),
			strconv.FormatInt(row.TotalInboundCount, 10),
			row.SaveEfficiency,
			row.StayPolicyRate,
			row.CloseRemainRate,
			row.RefundPartRemainRate,
			strconv.FormatInt(row.ComplaintPolicyPhoneNum, 10),
			row.ComplaintRate,
			row.TotalLoginDuration,
			row.TotalCallDuration,
			row.TotalIdleDuration,
			row.TotalBusyDuration,
		}); err != nil {
			return nil, err
		}
	}
	if err := w.Write([]string{
		"汇总",
		"-",
		"-",
		"-",
		"-",
		"-",
		"-",
		fmt.Sprintf("%.2f", resp.Summary.RemainAmount),
		fmt.Sprintf("%.2f", resp.Summary.StayPolicyRemainAmount),
		fmt.Sprintf("%.2f", resp.Summary.CloseRemainAmount),
		fmt.Sprintf("%.2f", resp.Summary.RefundPartRemainAmount),
		strconv.FormatInt(resp.Summary.TotalInboundCount, 10),
		resp.Summary.SaveEfficiency,
		resp.Summary.StayPolicyRate,
		resp.Summary.CloseRemainRate,
		resp.Summary.RefundPartRemainRate,
		strconv.FormatInt(resp.Summary.ComplaintPolicyPhoneNum, 10),
		resp.Summary.ComplaintRate,
		"-",
		"-",
		"-",
		"-",
	}); err != nil {
		return nil, err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

//nolint:all
func (s *operationEffectivenessService) GetRanking(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessRankingRequest) (*dto.OperationEffectivenessRankingResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	rankType := strings.ToLower(strings.TrimSpace(req.RankType))
	if rankType == "" {
		rankType = "today"
	}
	if rankType != "today" && rankType != "week" && rankType != "month" {
		return nil, errors.New("rankType 仅支持 today/week/month")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, req.Email)
	if err != nil {
		logger.Errorf(ctx, "GetRanking 解析目标邮箱失败: user_id=%d override_email=%s err=%v", claims.UserID, req.Email, err)
		return nil, err
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)

	var start time.Time
	var end time.Time

	if rankType == "today" {
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		end = time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, loc)
	} else if rankType == "week" {
		daysFromMonday := (int(now.Weekday()) + 6) % 7
		monday := now.AddDate(0, 0, -daysFromMonday)
		sunday := monday.AddDate(0, 0, 6)
		start = time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, loc)
		end = time.Date(sunday.Year(), sunday.Month(), sunday.Day(), 23, 59, 59, 0, loc)
	} else {
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
		monthEnd := start.AddDate(0, 1, 0).Add(-time.Second)
		end = time.Date(monthEnd.Year(), monthEnd.Month(), monthEnd.Day(), 23, 59, 59, 0, loc)
	}

	var (
		rows  []model.PayCustomServiceOperationEffectivenessInfoDWS
		myRow *dao.OperationEffectivenessMyRankRow
	)

	var g errgroup.Group
	g.Go(func() error {
		res, e := s.getDorisRepo().FindTopRankByStartRange(requestCtx, start, end, rankType, 10)
		if e != nil {
			return e
		}
		rows = res
		return nil
	})
	g.Go(func() error {
		res, e := s.getDorisRepo().FindMyRankByStartRange(requestCtx, start, end, rankType, email)
		if e != nil {
			return e
		}
		myRow = res
		return nil
	})

	if err = g.Wait(); err != nil {
		logger.Errorf(ctx, "GetRanking 并发查询失败: rankType=%s email=%s err=%v", rankType, email, err)
		return nil, err
	}

	myRank := dto.OperationEffectivenessMyRank{}
	if myRow != nil {
		isBottom20 := false
		if myRow.Total > 0 && myRow.Rank > 0 {
			threshold := myRow.Total - 20 + 1
			if threshold < 1 {
				threshold = 1
			}
			isBottom20 = myRow.Rank >= threshold
		}
		myRank = dto.OperationEffectivenessMyRank{
			Rank:        myRow.Rank,
			Total:       myRow.Total,
			SavedAmount: roundTo2(myRow.SavedAmount),
			InboundCnt:  myRow.InboundCnt,
			IsBottom20:  isBottom20,
		}
	}

	list := make([]dto.OperationEffectivenessRankingItem, 0, 20)
	for i, r := range rows {
		if r.TotalSavedAmount <= 0 {
			continue
		}
		list = append(list, dto.OperationEffectivenessRankingItem{
			Rank:             int64(i + 1),
			Name:             r.Name,
			AgentName:        r.AgentName,
			AgentEmail:       r.AgentEmail,
			TotalSavedAmount: roundTo2(r.TotalSavedAmount),
			InboundCnt:       r.InboundCnt,
		})
	}

	return &dto.OperationEffectivenessRankingResponse{
		RankType: rankType,
		List:     list,
		Total:    len(list),
		MyRank:   myRank,
	}, nil
}

// GetRankingV2 使用新表 ads_customer_operation_incall_complaint_user 的 remain_amount/call_num 排行。
// 前端入参不变，支持 today/week/month。
func (s *operationEffectivenessService) GetRankingV2(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessRankingRequest) (*dto.OperationEffectivenessRankingResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	rankType := strings.ToLower(strings.TrimSpace(req.RankType))
	if rankType == "" {
		rankType = "today"
	}
	if rankType != "today" && rankType != "week" && rankType != "month" {
		return nil, errors.New("rankType 仅支持 today/week/month")
	}
	logger.Infof(ctx, "GetRankingV2 start: user_id=%d rankType=%s", claims.UserID, rankType)

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, "")
	if err != nil {
		logger.Errorf(ctx, "GetRankingV2 解析目标邮箱失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}
	logger.Infof(ctx, "GetRankingV2 resolved email: user_id=%d email=%s", claims.UserID, email)

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	startDate, endDateExclusive := complaintRankingDateWindow(now, rankType)
	logger.Infof(ctx, "GetRankingV2 query window: rankType=%s startDate=%s endDateExclusive=%s", rankType, startDate, endDateExclusive)
	var (
		rows  []dao.OperationEffectivenessComplaintRankRow
		myRow *dao.OperationEffectivenessMyRankRow
	)

	var g errgroup.Group
	g.Go(func() error {
		res, e := s.getDorisRepo().FindComplaintUserTopRankByOperateDate(requestCtx, startDate, endDateExclusive, 10)
		if e != nil {
			return e
		}
		rows = res
		return nil
	})
	g.Go(func() error {
		res, e := s.getDorisRepo().FindComplaintUserMyRankByOperateDate(requestCtx, startDate, endDateExclusive, email)
		if e != nil {
			return e
		}
		myRow = res
		return nil
	})

	if err = g.Wait(); err != nil {
		logger.Errorf(ctx, "GetRankingV2 并发查询失败: rankType=%s email=%s err=%v", rankType, email, err)
		return nil, err
	}
	logger.Infof(ctx, "GetRankingV2 query done: rankType=%s email=%s top_rows=%d has_my_rank=%t", rankType, email, len(rows), myRow != nil)

	myRank := dto.OperationEffectivenessMyRank{}
	if myRow != nil {
		isBottom20 := false
		if myRow.Total > 0 && myRow.Rank > 0 {
			threshold := myRow.Total - 20 + 1
			if threshold < 1 {
				threshold = 1
			}
			isBottom20 = myRow.Rank >= threshold
		}
		myRank = dto.OperationEffectivenessMyRank{
			Rank:        myRow.Rank,
			Total:       myRow.Total,
			SavedAmount: myRow.SavedAmount,
			InboundCnt:  myRow.InboundCnt,
			IsBottom20:  isBottom20,
		}
	}

	// 批量查询用户信息用于填充展示名：Name=nickname, AgentName=username。
	emailSet := make(map[string]struct{}, len(rows))
	emails := make([]string, 0, len(rows))
	for _, r := range rows {
		e := strings.TrimSpace(r.UserEmail)
		if e == "" {
			continue
		}
		if _, ok := emailSet[e]; ok {
			continue
		}
		emailSet[e] = struct{}{}
		emails = append(emails, e)
	}

	type rankingDisplayName struct {
		nickname string
		username string
	}
	nameByEmail := make(map[string]rankingDisplayName, len(emails))
	if len(emails) > 0 {
		users, userErr := GetUserService().FindByEmails(requestCtx, emails)
		if userErr != nil {
			logger.Errorf(ctx, "GetRankingV2 批量查询用户失败: emails=%d err=%v", len(emails), userErr)
		} else {
			for _, u := range users {
				e := strings.TrimSpace(u.Email)
				if e == "" {
					continue
				}
				nameByEmail[e] = rankingDisplayName{
					nickname: strings.TrimSpace(u.Nickname),
					username: strings.TrimSpace(u.Username),
				}
			}
		}
	}

	list := make([]dto.OperationEffectivenessRankingItem, 0, 20)
	for i, r := range rows {
		if r.RemainAmount <= 0 {
			continue
		}

		displayEmail := strings.TrimSpace(r.UserEmail)
		displayName := displayEmail
		agentName := displayEmail
		if profile, ok := nameByEmail[displayEmail]; ok {
			if profile.nickname != "" {
				displayName = profile.nickname
			}
			if profile.username != "" {
				agentName = profile.username
			}
		}
		maskedName := maskDisplayName(displayName)

		list = append(list, dto.OperationEffectivenessRankingItem{
			Rank:             int64(i + 1),
			Name:             maskedName,
			AgentName:        agentName,
			AgentEmail:       r.UserEmail,
			TotalSavedAmount: r.RemainAmount,
			InboundCnt:       r.CallNum,
		})
	}

	return &dto.OperationEffectivenessRankingResponse{
		RankType: rankType,
		List:     list,
		Total:    len(list),
		MyRank:   myRank,
	}, nil
}

func complaintRankingDateWindow(now time.Time, rankType string) (string, string) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	tomorrow := today.AddDate(0, 0, 1)

	var start time.Time
	var endExclusive time.Time
	switch rankType {
	case "today":
		start = today
		endExclusive = tomorrow
	case "week":
		// Current week (Monday to today).
		daysFromMonday := (int(today.Weekday()) + 6) % 7
		start = today.AddDate(0, 0, -daysFromMonday)
		endExclusive = tomorrow
	default:
		// Current month (month start to today).
		start = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		endExclusive = tomorrow
	}

	return start.Format("2006-01-02"), endExclusive.Format("2006-01-02")
}

func buildComplaintInfoItems(ctx *gin.Context, email string, complaintInfos []string) []dto.OperationEffectivenessComplaintInfoItem {
	list := make([]dto.OperationEffectivenessComplaintInfoItem, 0)
	for _, raw := range complaintInfos {
		payload := make([]complaintInfoPayloadItem, 0)
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			logger.Errorf(ctx, "buildComplaintInfoItems complaint_info 解析失败: email=%s raw=%s err=%v", email, raw, err)
			continue
		}
		for _, item := range payload {
			relatedID := strings.TrimSpace(item.RelatedID)
			source := "zhichi"
			if strings.HasPrefix(relatedID, "medias") {
				source = "eggtart"
			}
			list = append(list, dto.OperationEffectivenessComplaintInfoItem{
				Phone:                 strings.TrimSpace(item.Phone),
				RelatedID:             relatedID,
				PrimaryClassification: strings.TrimSpace(item.PrimaryClassification),
				Source:                source,
			})
		}
	}
	return list
}

func buildComplaintInfoItemsWithOwner(ctx *gin.Context, scopeLabel string, records []dao.OperationEffectivenessComplaintInfoRecord, seatByEmail map[string]string, departmentNameByID map[int64]string) []dto.OperationEffectivenessComplaintInfoItem {
	list := make([]dto.OperationEffectivenessComplaintInfoItem, 0)
	for _, record := range records {
		payload := make([]complaintInfoPayloadItem, 0)
		if err := json.Unmarshal([]byte(record.ComplaintInfo), &payload); err != nil {
			logger.Errorf(ctx, "buildComplaintInfoItemsWithOwner complaint_info 解析失败: scope=%s raw=%s err=%v", scopeLabel, record.ComplaintInfo, err)
			continue
		}

		email := strings.TrimSpace(record.UserEmail)
		seat := strings.TrimSpace(seatByEmail[email])
		department := strings.TrimSpace(departmentNameByID[record.EggtartDepartmentID])

		for _, item := range payload {
			relatedID := strings.TrimSpace(item.RelatedID)
			source := "zhichi"
			if strings.HasPrefix(relatedID, "medias") {
				source = "eggtart"
			}
			list = append(list, dto.OperationEffectivenessComplaintInfoItem{
				Phone:                 strings.TrimSpace(item.Phone),
				RelatedID:             relatedID,
				PrimaryClassification: strings.TrimSpace(item.PrimaryClassification),
				Source:                source,
				Department:            department,
				Seat:                  seat,
			})
		}
	}
	return list
}

func (s *operationEffectivenessService) GetCallConnectRate(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessCallConnectRateRequest) (*dto.OperationEffectivenessCallConnectRateResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, req.Email)
	if err != nil {
		logger.Errorf(ctx, "GetCallConnectRate 解析目标邮箱失败: user_id=%d override_email=%s err=%v", claims.UserID, req.Email, err)
		return nil, err
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	startDate, endDateExclusive := complaintRankingDateWindow(now, "today")

	row, err := s.getDorisRepo().FindComplaintUserCallConnectStatByOperateDateAndEmail(requestCtx, startDate, endDateExclusive, email)
	if err != nil {
		logger.Errorf(ctx, "GetCallConnectRate 查询Doris失败: email=%s startDate=%s endDateExclusive=%s err=%v", email, startDate, endDateExclusive, err)
		return nil, err
	}

	resp := &dto.OperationEffectivenessCallConnectRateResponse{}
	if row != nil {
		resp.CallNum = row.CallNum
		resp.AllCallNum = row.AllCallNum
		resp.CallConnectRate = roundTo2(safeDivide(float64(row.CallNum), float64(row.AllCallNum)))
	}

	return resp, nil
}

func (s *operationEffectivenessService) GetComplaintInfoList(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessComplaintInfoRequest) (*dto.OperationEffectivenessComplaintInfoResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, req.Email)
	if err != nil {
		logger.Errorf(ctx, "GetComplaintInfoList 解析目标邮箱失败: user_id=%d override_email=%s err=%v", claims.UserID, req.Email, err)
		return nil, err
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	startDate, endDateExclusive := complaintRankingDateWindow(now, "today")

	complaintInfos, err := s.getDorisRepo().FindComplaintInfoByOperateDateAndUserEmail(requestCtx, startDate, endDateExclusive, email)
	if err != nil {
		logger.Errorf(ctx, "GetComplaintInfoList 查询Doris失败: email=%s err=%v", email, err)
		return nil, err
	}

	list := buildComplaintInfoItems(ctx, email, complaintInfos)

	return &dto.OperationEffectivenessComplaintInfoResponse{
		List:  list,
		Total: len(list),
	}, nil
}

func (s *operationEffectivenessService) GetComplaintInfoPage(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessComplaintInfoPageRequest) (*dto.OperationEffectivenessComplaintInfoPageResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	scope, err := s.resolveComplaintInfoPageScope(ctx, requestCtx, claims, req)
	logger.InfoJSON(ctx, "scope", scope)
	if err != nil {
		return nil, err
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	startDate, endDateExclusive, err := parseReportOperateDateRangeInShanghai(req.StartDate, req.EndDate, now)
	if err != nil {
		return nil, err
	}

	var complaintRecords []dao.OperationEffectivenessComplaintInfoRecord
	if scope.mode == complaintInfoScopeModeSelf {
		complaintRecords, err = s.getDorisRepo().FindComplaintInfoRecordsByOperateDateWithScope(requestCtx, startDate, endDateExclusive, []string{scope.targetEmail}, nil)
		if err != nil {
			logger.Errorf(ctx, "GetComplaintInfoPage 查询Doris失败: mode=%s email=%s startDate=%s endDateExclusive=%s err=%v", scope.mode, scope.targetEmail, startDate, endDateExclusive, err)
			return nil, err
		}
	} else {
		if scope.mode == complaintInfoScopeModeYxgl && len(scope.userEmails) == 0 {
			complaintRecords = []dao.OperationEffectivenessComplaintInfoRecord{}
		} else {
			complaintRecords, err = s.getDorisRepo().FindComplaintInfoRecordsByOperateDateWithScope(requestCtx, startDate, endDateExclusive, scope.userEmails, scope.departmentIDs)
			if err != nil {
				logger.Errorf(ctx, "GetComplaintInfoPage 查询Doris失败: mode=%s user_email_count=%d department_count=%d startDate=%s endDateExclusive=%s err=%v", scope.mode, len(scope.userEmails), len(scope.departmentIDs), startDate, endDateExclusive, err)
				return nil, err
			}
		}
	}

	seatByEmail := make(map[string]string)
	emails := collectComplaintRecordEmails(complaintRecords)
	if len(emails) > 0 {
		users, userErr := dao.NewUserRepository(database.GetReadDB()).FindByEmails(requestCtx, emails)
		if userErr != nil {
			logger.Errorf(ctx, "GetComplaintInfoPage 批量查询坐席昵称失败: email_count=%d err=%v", len(emails), userErr)
		} else {
			for _, user := range users {
				email := strings.TrimSpace(user.Email)
				if email == "" {
					continue
				}
				seatByEmail[email] = strings.TrimSpace(user.Nickname)
			}
		}
	}

	departmentNameByID := make(map[int64]string)
	departmentIDs := collectComplaintRecordDepartmentIDs(complaintRecords)
	if len(departmentIDs) > 0 {
		departments, deptErr := dao.NewDepartmentRepository(database.GetReadDB()).FindByIDs(requestCtx, departmentIDs)
		if deptErr != nil {
			logger.Errorf(ctx, "GetComplaintInfoPage 批量查询部门名称失败: department_count=%d err=%v", len(departmentIDs), deptErr)
		} else {
			for _, department := range departments {
				departmentNameByID[int64(department.ID)] = strings.TrimSpace(department.Name)
			}
		}
	}

	scopeLabel := scope.targetEmail
	if scope.mode != complaintInfoScopeModeSelf {
		scopeLabel = scope.mode
	}
	list := buildComplaintInfoItemsWithOwner(ctx, scopeLabel, complaintRecords, seatByEmail, departmentNameByID)
	total := len(list)
	page, pageSize := normalizePage(req.Page, req.PageSize)

	startIdx := (page - 1) * pageSize
	if startIdx > total {
		startIdx = total
	}
	endIdx := startIdx + pageSize
	if endIdx > total {
		endIdx = total
	}

	return &dto.OperationEffectivenessComplaintInfoPageResponse{
		List:     list[startIdx:endIdx],
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func roundTo2(v float64) float64 {
	return math.Round(v*100) / 100
}

func safeDivide(numerator, denominator float64) float64 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

func roundTo1(v float64) float64 {
	return math.Round(v*10) / 10
}

func maskDisplayName(name string) string {
	trimmed := strings.TrimSpace(name)
	runes := []rune(trimmed)
	if len(runes) <= 2 {
		return trimmed
	}
	maskedCount := len(runes) - 2
	return strings.Repeat("*", maskedCount) + string(runes[len(runes)-2:])
}

type userCaliberRowsBundle struct {
	Today     []model.PayCustomServiceOperationEffectivenessInfoDWS
	Yesterday []model.PayCustomServiceOperationEffectivenessInfoDWS
	Week      []model.PayCustomServiceOperationEffectivenessInfoDWS
	LastWeek  []model.PayCustomServiceOperationEffectivenessInfoDWS
	Month     []model.PayCustomServiceOperationEffectivenessInfoDWS
	LastMonth []model.PayCustomServiceOperationEffectivenessInfoDWS
	AgentName string
}

func firstAgentName(groups ...[]model.PayCustomServiceOperationEffectivenessInfoDWS) string {
	for _, rows := range groups {
		for _, r := range rows {
			if strings.TrimSpace(r.AgentName) != "" {
				return strings.TrimSpace(r.AgentName)
			}
		}
	}
	return ""
}

func (s *operationEffectivenessService) loadUserCaliberRows(
	requestCtx context.Context,
	email string,
	todayStart, todayEnd,
	yesterdayStart, yesterdayEnd,
	weekStart, weekEnd,
	lastWeekStart, lastWeekEnd,
	monthStart, monthEnd,
	lastMonthStart, lastMonthEnd time.Time,
) (*userCaliberRowsBundle, error) {
	bundle := &userCaliberRowsBundle{}

	var g errgroup.Group
	g.Go(func() error {
		rows, err := s.getDorisRepo().FindByAgentEmailAndStartRange(requestCtx, email, todayStart, todayEnd)
		if err != nil {
			return err
		}
		bundle.Today = rows
		return nil
	})
	g.Go(func() error {
		rows, err := s.getDorisRepo().FindByAgentEmailAndStartRange(requestCtx, email, yesterdayStart, yesterdayEnd)
		if err != nil {
			return err
		}
		bundle.Yesterday = rows
		return nil
	})
	g.Go(func() error {
		rows, err := s.getDorisRepo().FindByAgentEmailAndStartRange(requestCtx, email, weekStart, weekEnd)
		if err != nil {
			return err
		}
		bundle.Week = rows
		return nil
	})
	g.Go(func() error {
		rows, err := s.getDorisRepo().FindByAgentEmailAndStartRange(requestCtx, email, lastWeekStart, lastWeekEnd)
		if err != nil {
			return err
		}
		bundle.LastWeek = rows
		return nil
	})
	g.Go(func() error {
		rows, err := s.getDorisRepo().FindByAgentEmailAndStartRange(requestCtx, email, monthStart, monthEnd)
		if err != nil {
			return err
		}
		bundle.Month = rows
		return nil
	})
	g.Go(func() error {
		rows, err := s.getDorisRepo().FindByAgentEmailAndStartRange(requestCtx, email, lastMonthStart, lastMonthEnd)
		if err != nil {
			return err
		}
		bundle.LastMonth = rows
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	bundle.AgentName = firstAgentName(bundle.Today, bundle.Yesterday, bundle.Week, bundle.LastWeek, bundle.Month, bundle.LastMonth)
	return bundle, nil
}

func sumDailySaved(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	var v float64
	for _, r := range rows {
		v += r.DailyTotalSavedAmount
	}
	return v
}

func sumDailyOped(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	var v float64
	for _, r := range rows {
		v += r.DailyTotalOpedAmount
	}
	return v
}

func calcSaveEfficiency(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	opedAmount := sumDailyOped(rows)
	if opedAmount <= 0 {
		return 0
	}
	return sumDailySaved(rows) / opedAmount
}

func sumRegretAmount(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	var v float64
	for _, r := range rows {
		v += r.RegretAmount
	}
	return v
}

func calcRegretRate(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	savedAmount := sumDailySaved(rows)
	if savedAmount <= 0 {
		return 0
	}
	return sumRegretAmount(rows) / savedAmount
}

func maxWeeklySaved(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	maxValue := 0.0
	for _, r := range rows {
		if r.WeeklyTotalSavedAmount > maxValue {
			maxValue = r.WeeklyTotalSavedAmount
		}
	}
	return maxValue
}

func sumPickedUpCalls(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	var v float64
	for _, r := range rows {
		v += float64(r.PickedUpCalls)
	}
	return v
}

func calcHourlyPickedUp(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	var pickedUp float64
	var totalDuration float64
	for _, r := range rows {
		pickedUp += float64(r.PickedUpCalls)
		totalDuration += r.TotalDuration
	}
	if totalDuration <= 0 {
		return 0
	}
	return pickedUp / (totalDuration / 3600.0)
}

func sumComplaintCnt(rows []model.PayCustomServiceOperationEffectivenessInfoDWS) float64 {
	var v float64
	for _, r := range rows {
		v += float64(r.ComplainCnt)
	}
	return v
}

func buildMetricCard(current, compare float64, rank, total int64, upIsGood bool, valueRound int) dto.OperationEffectivenessCaliberMetric {
	mom := 0.0
	if compare != 0 {
		mom = (current - compare) / compare
	}

	trend := "flat"
	if current > compare {
		trend = "up"
	}
	if current < compare {
		trend = "down"
	}

	_ = upIsGood

	if valueRound == 1 {
		current = roundTo1(current)
		compare = roundTo1(compare)
	} else {
		current = roundTo2(current)
		compare = roundTo2(compare)
	}

	return dto.OperationEffectivenessCaliberMetric{
		Value:          current,
		CompareValue:   compare,
		MoM:            formatPercentDeltaString(mom),
		Trend:          trend,
		DepartmentRank: 0,
		TotalRank:      rank,
		TotalCount:     total,
	}
}

func formatPercentString(v float64) string {
	return fmt.Sprintf("%.2f%%", roundTo2(v*100))
}

func formatPercentDeltaString(v float64) string {
	return fmt.Sprintf("%.2f%%", roundTo2(math.Abs(v)*100))
}

func buildPercentMetricCard(current, compare float64, rank, total, departmentRank, departmentTotal int64) dto.OperationEffectivenessPercentMetric {
	mom := 0.0
	if compare != 0 {
		mom = (current - compare) / compare
	}

	trend := "flat"
	if current > compare {
		trend = "up"
	}
	if current < compare {
		trend = "down"
	}

	return dto.OperationEffectivenessPercentMetric{
		Value:                formatPercentString(current),
		CompareValue:         formatPercentString(compare),
		MoM:                  formatPercentDeltaString(mom),
		Trend:                trend,
		DepartmentRank:       departmentRank,
		DepartmentTotalCount: departmentTotal,
		TotalRank:            rank,
		TotalCount:           total,
	}
}

func metricRanks(row *dao.OperationEffectivenessMetricRankRow) (int64, int64) {
	if row == nil {
		return 0, 0
	}
	return row.Rank, row.Total
}

func rankTotals(row *dao.OperationEffectivenessMyRankRow) (int64, int64) {
	if row == nil {
		return 0, 0
	}
	return row.Rank, row.Total
}

func (s *operationEffectivenessService) buildMetricCardWithRanks(
	requestCtx context.Context,
	email, agentName string,
	start, end time.Time,
	todayRows, compareRows []model.PayCustomServiceOperationEffectivenessInfoDWS,
	metricType string,
	calc func([]model.PayCustomServiceOperationEffectivenessInfoDWS) float64,
	upIsGood bool,
	valueRound int,
) (dto.OperationEffectivenessCaliberMetric, error) {
	current := calc(todayRows)
	compare := calc(compareRows)

	var (
		totalRow *dao.OperationEffectivenessMetricRankRow
		deptRow  *dao.OperationEffectivenessMetricRankRow
	)

	var g errgroup.Group
	g.Go(func() error {
		row, err := s.getDorisRepo().FindMyMetricRankByStartRange(requestCtx, start, end, metricType, email)
		if err != nil {
			return err
		}
		totalRow = row
		return nil
	})
	if agentName != "" {
		g.Go(func() error {
			row, err := s.getDorisRepo().FindMyMetricRankByStartRangeInDepartment(requestCtx, start, end, metricType, email, agentName)
			if err != nil {
				return err
			}
			deptRow = row
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return dto.OperationEffectivenessCaliberMetric{}, err
	}

	rank, total := metricRanks(totalRow)
	deptRank, deptTotal := metricRanks(deptRow)
	card := buildMetricCard(current, compare, rank, total, upIsGood, valueRound)
	card.DepartmentRank = deptRank
	card.DepartmentTotalCount = deptTotal
	return card, nil
}

func (s *operationEffectivenessService) buildPercentMetricCardWithRanks(
	requestCtx context.Context,
	email, agentName string,
	start, end time.Time,
	todayRows, compareRows []model.PayCustomServiceOperationEffectivenessInfoDWS,
	metricType string,
	calc func([]model.PayCustomServiceOperationEffectivenessInfoDWS) float64,
) (dto.OperationEffectivenessPercentMetric, error) {
	current := calc(todayRows)
	compare := calc(compareRows)

	var (
		totalRow *dao.OperationEffectivenessMetricRankRow
		deptRow  *dao.OperationEffectivenessMetricRankRow
	)

	var g errgroup.Group
	g.Go(func() error {
		row, err := s.getDorisRepo().FindMyMetricRankByStartRange(requestCtx, start, end, metricType, email)
		if err != nil {
			return err
		}
		totalRow = row
		return nil
	})
	if agentName != "" {
		g.Go(func() error {
			row, err := s.getDorisRepo().FindMyMetricRankByStartRangeInDepartment(requestCtx, start, end, metricType, email, agentName)
			if err != nil {
				return err
			}
			deptRow = row
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return dto.OperationEffectivenessPercentMetric{}, err
	}

	rank, total := metricRanks(totalRow)
	deptRank, deptTotal := metricRanks(deptRow)
	return buildPercentMetricCard(current, compare, rank, total, deptRank, deptTotal), nil
}

func (s *operationEffectivenessService) GetUserCaliberMetrics(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessUserCaliberRequest) (*dto.OperationEffectivenessUserCaliberResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, req.Email)
	if err != nil {
		logger.Errorf(ctx, "GetUserCaliberMetrics 解析目标邮箱失败: user_id=%d override_email=%s err=%v", claims.UserID, req.Email, err)
		return nil, err
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	todayEnd := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, loc)
	yesterdayStart := todayStart.AddDate(0, 0, -1)
	yesterdayEnd := time.Date(yesterdayStart.Year(), yesterdayStart.Month(), yesterdayStart.Day(), 23, 59, 59, 0, loc)

	daysFromMonday := (int(now.Weekday()) + 6) % 7
	thisMonday := now.AddDate(0, 0, -daysFromMonday)
	weekStart := time.Date(thisMonday.Year(), thisMonday.Month(), thisMonday.Day(), 0, 0, 0, 0, loc)
	weekEnd := time.Date(thisMonday.AddDate(0, 0, 6).Year(), thisMonday.AddDate(0, 0, 6).Month(), thisMonday.AddDate(0, 0, 6).Day(), 23, 59, 59, 0, loc)
	lastWeekMonday := thisMonday.AddDate(0, 0, -7)
	lastWeekStart := time.Date(lastWeekMonday.Year(), lastWeekMonday.Month(), lastWeekMonday.Day(), 0, 0, 0, 0, loc)
	lastWeekEnd := time.Date(lastWeekMonday.AddDate(0, 0, 6).Year(), lastWeekMonday.AddDate(0, 0, 6).Month(), lastWeekMonday.AddDate(0, 0, 6).Day(), 23, 59, 59, 0, loc)

	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	monthEnd := time.Date(monthStart.AddDate(0, 1, 0).Add(-time.Second).Year(), monthStart.AddDate(0, 1, 0).Add(-time.Second).Month(), monthStart.AddDate(0, 1, 0).Add(-time.Second).Day(), 23, 59, 59, 0, loc)
	lastMonthStart := monthStart.AddDate(0, -1, 0)
	lastMonthEnd := time.Date(monthStart.Add(-time.Second).Year(), monthStart.Add(-time.Second).Month(), monthStart.Add(-time.Second).Day(), 23, 59, 59, 0, loc)

	rowsBundle, err := s.loadUserCaliberRows(
		requestCtx,
		email,
		todayStart,
		todayEnd,
		yesterdayStart,
		yesterdayEnd,
		weekStart,
		weekEnd,
		lastWeekStart,
		lastWeekEnd,
		monthStart,
		monthEnd,
		lastMonthStart,
		lastMonthEnd,
	)
	if err != nil {
		return nil, err
	}

	resp := &dto.OperationEffectivenessUserCaliberResponse{}
	var g errgroup.Group

	g.Go(func() error {
		metrics, err := s.buildSavedAmountMetricsFromRows(
			requestCtx,
			email,
			rowsBundle.AgentName,
			rowsBundle,
			todayStart,
			todayEnd,
			weekStart,
			weekEnd,
			monthStart,
			monthEnd,
		)
		if err != nil {
			return err
		}
		resp.SavedAmount = metrics
		return nil
	})

	g.Go(func() error {
		card, err := s.buildPercentMetricCardWithRanks(
			requestCtx,
			email,
			rowsBundle.AgentName,
			todayStart,
			todayEnd,
			rowsBundle.Today,
			rowsBundle.Yesterday,
			"save_efficiency",
			calcSaveEfficiency,
		)
		if err != nil {
			return err
		}
		resp.SaveEfficiency = card
		return nil
	})

	g.Go(func() error {
		card, err := s.buildPercentMetricCardWithRanks(
			requestCtx,
			email,
			rowsBundle.AgentName,
			todayStart,
			todayEnd,
			rowsBundle.Today,
			rowsBundle.Yesterday,
			"regret_rate",
			calcRegretRate,
		)
		if err != nil {
			return err
		}
		resp.RegretRate = card
		return nil
	})

	g.Go(func() error {
		card, err := s.buildMetricCardWithRanks(
			requestCtx,
			email,
			rowsBundle.AgentName,
			todayStart,
			todayEnd,
			rowsBundle.Today,
			rowsBundle.Yesterday,
			"inbound",
			sumPickedUpCalls,
			true,
			2,
		)
		if err != nil {
			return err
		}
		resp.InboundCount = card
		return nil
	})

	g.Go(func() error {
		card, err := s.buildMetricCardWithRanks(
			requestCtx,
			email,
			rowsBundle.AgentName,
			todayStart,
			todayEnd,
			rowsBundle.Today,
			rowsBundle.Yesterday,
			"hourly",
			calcHourlyPickedUp,
			true,
			1,
		)
		if err != nil {
			return err
		}
		resp.HourlyAnswer = card
		return nil
	})

	g.Go(func() error {
		resp.ComplaintCnt = buildMetricCard(
			sumComplaintCnt(rowsBundle.Today),
			sumComplaintCnt(rowsBundle.Yesterday),
			0,
			0,
			false,
			2,
		)
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *operationEffectivenessService) buildComplaintPercentMetricCard(
	requestCtx context.Context,
	userEmail, todayStartDate, todayEndDateExclusive, compareStartDate, compareEndDateExclusive, metricType string,
) (dto.OperationEffectivenessPercentMetric, error) {
	var (
		currentValue float64
		compareValue float64
		totalRank    *dao.OperationEffectivenessMetricRankRow
		deptRank     *dao.OperationEffectivenessMetricRankRow
	)

	var g errgroup.Group
	g.Go(func() error {
		value, err := s.getDorisRepo().FindComplaintUserMetricByOperateDate(requestCtx, todayStartDate, todayEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		currentValue = value
		return nil
	})
	g.Go(func() error {
		value, err := s.getDorisRepo().FindComplaintUserMetricByOperateDate(requestCtx, compareStartDate, compareEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		compareValue = value
		return nil
	})
	g.Go(func() error {
		row, err := s.getDorisRepo().FindComplaintUserMetricRankByOperateDate(requestCtx, todayStartDate, todayEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		totalRank = row
		return nil
	})
	g.Go(func() error {
		row, err := s.getDorisRepo().FindComplaintUserMetricRankByOperateDateInDepartment(requestCtx, todayStartDate, todayEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		deptRank = row
		return nil
	})

	if err := g.Wait(); err != nil {
		return dto.OperationEffectivenessPercentMetric{}, err
	}

	totalRankNo, totalCount := metricRanks(totalRank)
	deptRankNo, deptTotalCount := metricRanks(deptRank)
	return buildPercentMetricCard(currentValue, compareValue, totalRankNo, totalCount, deptRankNo, deptTotalCount), nil
}

func (s *operationEffectivenessService) buildComplaintMetricCard(
	requestCtx context.Context,
	userEmail, todayStartDate, todayEndDateExclusive, compareStartDate, compareEndDateExclusive, metricType string,
	valueRound int,
) (dto.OperationEffectivenessCaliberMetric, error) {
	var (
		currentValue float64
		compareValue float64
		totalRank    *dao.OperationEffectivenessMetricRankRow
		deptRank     *dao.OperationEffectivenessMetricRankRow
	)

	var g errgroup.Group
	g.Go(func() error {
		value, err := s.getDorisRepo().FindComplaintUserMetricByOperateDate(requestCtx, todayStartDate, todayEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		currentValue = value
		return nil
	})
	g.Go(func() error {
		value, err := s.getDorisRepo().FindComplaintUserMetricByOperateDate(requestCtx, compareStartDate, compareEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		compareValue = value
		return nil
	})
	g.Go(func() error {
		row, err := s.getDorisRepo().FindComplaintUserMetricRankByOperateDate(requestCtx, todayStartDate, todayEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		totalRank = row
		return nil
	})
	g.Go(func() error {
		row, err := s.getDorisRepo().FindComplaintUserMetricRankByOperateDateInDepartment(requestCtx, todayStartDate, todayEndDateExclusive, metricType, userEmail)
		if err != nil {
			return err
		}
		deptRank = row
		return nil
	})

	if err := g.Wait(); err != nil {
		return dto.OperationEffectivenessCaliberMetric{}, err
	}

	totalRankNo, totalCount := metricRanks(totalRank)
	deptRankNo, deptTotalCount := metricRanks(deptRank)
	card := buildMetricCard(currentValue, compareValue, totalRankNo, totalCount, true, valueRound)
	card.DepartmentRank = deptRankNo
	card.DepartmentTotalCount = deptTotalCount
	return card, nil
}

func complaintSavedAmountWindows(now time.Time) (
	todayStartDate, todayEndDateExclusive,
	yesterdayStartDate, yesterdayEndDateExclusive,
	weekStartDate, weekEndDateExclusive,
	lastWeekStartDate, lastWeekEndDateExclusive,
	monthStartDate, monthEndDateExclusive,
	lastMonthStartDate, lastMonthEndDateExclusive string,
) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	tomorrow := today.AddDate(0, 0, 1)

	todayStartDate = today.Format("2006-01-02")
	todayEndDateExclusive = tomorrow.Format("2006-01-02")
	yesterdayStartDate = today.AddDate(0, 0, -1).Format("2006-01-02")
	yesterdayEndDateExclusive = todayStartDate

	daysFromMonday := (int(today.Weekday()) + 6) % 7
	thisMonday := today.AddDate(0, 0, -daysFromMonday)
	weekStartDate = thisMonday.Format("2006-01-02")
	weekEndDateExclusive = todayEndDateExclusive
	lastWeekStartDate = thisMonday.AddDate(0, 0, -7).Format("2006-01-02")
	lastWeekEndDateExclusive = weekStartDate

	thisMonthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
	monthStartDate = thisMonthStart.Format("2006-01-02")
	monthEndDateExclusive = todayEndDateExclusive
	lastMonthStartDate = thisMonthStart.AddDate(0, -1, 0).Format("2006-01-02")
	lastMonthEndDateExclusive = monthStartDate

	return
}

func (s *operationEffectivenessService) buildComplaintSavedAmountMetrics(
	requestCtx context.Context,
	userEmail string,
	todayStartDate, todayEndDateExclusive,
	yesterdayStartDate, yesterdayEndDateExclusive,
	weekStartDate, weekEndDateExclusive,
	lastWeekStartDate, lastWeekEndDateExclusive,
	monthStartDate, monthEndDateExclusive,
	lastMonthStartDate, lastMonthEndDateExclusive string,
) (dto.OperationEffectivenessSavedAmountMetrics, error) {
	metrics := dto.OperationEffectivenessSavedAmountMetrics{}

	var g errgroup.Group
	g.Go(func() error {
		card, err := s.buildComplaintMetricCard(
			requestCtx,
			userEmail,
			todayStartDate,
			todayEndDateExclusive,
			yesterdayStartDate,
			yesterdayEndDateExclusive,
			"saved_amount",
			2,
		)
		if err != nil {
			return err
		}
		metrics.Today = card
		return nil
	})

	g.Go(func() error {
		card, err := s.buildComplaintMetricCard(
			requestCtx,
			userEmail,
			weekStartDate,
			weekEndDateExclusive,
			lastWeekStartDate,
			lastWeekEndDateExclusive,
			"saved_amount",
			2,
		)
		if err != nil {
			return err
		}
		metrics.Week = card
		return nil
	})

	g.Go(func() error {
		card, err := s.buildComplaintMetricCard(
			requestCtx,
			userEmail,
			monthStartDate,
			monthEndDateExclusive,
			lastMonthStartDate,
			lastMonthEndDateExclusive,
			"saved_amount",
			2,
		)
		if err != nil {
			return err
		}
		metrics.Month = card
		return nil
	})

	if err := g.Wait(); err != nil {
		return dto.OperationEffectivenessSavedAmountMetrics{}, err
	}

	return metrics, nil
}

// GetUserCaliberMetricsV2 基于 ads_customer_operation_incall_complaint_user 计算用户口径卡片。
// 当前包含挽单效率与反水率两张卡片：今日对比昨日（环比），并返回部门排名与总排名。
func (s *operationEffectivenessService) GetUserCaliberMetricsV2(ctx *gin.Context, claims *utils.Claims, req dto.OperationEffectivenessUserCaliberRequest) (*dto.OperationEffectivenessUserCaliberResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	email, err := s.resolveTargetEmail(requestCtx, claims, req.Email)
	if err != nil {
		logger.Errorf(ctx, "GetUserCaliberMetricsV2 解析目标邮箱失败: user_id=%d override_email=%s err=%v", claims.UserID, req.Email, err)
		return nil, err
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(loc)
	todayStartDate, todayEndDateExclusive,
		yesterdayStartDate, yesterdayEndDateExclusive,
		weekStartDate, weekEndDateExclusive,
		lastWeekStartDate, lastWeekEndDateExclusive,
		monthStartDate, monthEndDateExclusive,
		lastMonthStartDate, lastMonthEndDateExclusive := complaintSavedAmountWindows(now)

	resp := &dto.OperationEffectivenessUserCaliberResponse{}
	var g errgroup.Group

	g.Go(func() error {
		metrics, metricsErr := s.buildComplaintSavedAmountMetrics(
			requestCtx,
			email,
			todayStartDate,
			todayEndDateExclusive,
			yesterdayStartDate,
			yesterdayEndDateExclusive,
			weekStartDate,
			weekEndDateExclusive,
			lastWeekStartDate,
			lastWeekEndDateExclusive,
			monthStartDate,
			monthEndDateExclusive,
			lastMonthStartDate,
			lastMonthEndDateExclusive,
		)
		if metricsErr != nil {
			return metricsErr
		}
		resp.SavedAmount = metrics
		return nil
	})

	g.Go(func() error {
		card, cardErr := s.buildComplaintPercentMetricCard(
			requestCtx,
			email,
			todayStartDate,
			todayEndDateExclusive,
			yesterdayStartDate,
			yesterdayEndDateExclusive,
			"save_efficiency",
		)
		if cardErr != nil {
			return cardErr
		}
		resp.SaveEfficiency = card
		return nil
	})

	g.Go(func() error {
		card, cardErr := s.buildComplaintPercentMetricCard(
			requestCtx,
			email,
			todayStartDate,
			todayEndDateExclusive,
			yesterdayStartDate,
			yesterdayEndDateExclusive,
			"regret_rate",
		)
		if cardErr != nil {
			return cardErr
		}
		resp.RegretRate = card
		return nil
	})

	g.Go(func() error {
		card, cardErr := s.buildComplaintMetricCard(
			requestCtx,
			email,
			todayStartDate,
			todayEndDateExclusive,
			yesterdayStartDate,
			yesterdayEndDateExclusive,
			"inbound",
			2,
		)
		if cardErr != nil {
			return cardErr
		}
		resp.InboundCount = card
		return nil
	})

	g.Go(func() error {
		card, cardErr := s.buildComplaintMetricCard(
			requestCtx,
			email,
			todayStartDate,
			todayEndDateExclusive,
			yesterdayStartDate,
			yesterdayEndDateExclusive,
			"hourly",
			1,
		)
		if cardErr != nil {
			return cardErr
		}
		resp.HourlyAnswer = card
		return nil
	})

	g.Go(func() error {
		card, cardErr := s.buildComplaintMetricCard(
			requestCtx,
			email,
			todayStartDate,
			todayEndDateExclusive,
			yesterdayStartDate,
			yesterdayEndDateExclusive,
			"complaint",
			2,
		)
		if cardErr != nil {
			return cardErr
		}
		resp.ComplaintCnt = card
		return nil
	})

	if err = g.Wait(); err != nil {
		logger.Errorf(ctx, "GetUserCaliberMetricsV2 查询失败: email=%s err=%v", email, err)
		return nil, err
	}

	return resp, nil
}

func (s *operationEffectivenessService) buildSavedAmountMetricsFromRows(
	requestCtx context.Context,
	email string,
	agentName string,
	rowsBundle *userCaliberRowsBundle,
	todayStart, todayEnd,
	weekStart, weekEnd,
	monthStart, monthEnd time.Time,
) (dto.OperationEffectivenessSavedAmountMetrics, error) {
	if rowsBundle == nil {
		return dto.OperationEffectivenessSavedAmountMetrics{}, errors.New("rows bundle is nil")
	}

	savedToday := sumDailySaved(rowsBundle.Today)
	savedYesterday := sumDailySaved(rowsBundle.Yesterday)
	savedWeek := maxWeeklySaved(rowsBundle.Week)
	savedLastWeek := maxWeeklySaved(rowsBundle.LastWeek)
	savedMonth := sumDailySaved(rowsBundle.Month)
	savedLastMonth := sumDailySaved(rowsBundle.LastMonth)

	var (
		myRankToday     *dao.OperationEffectivenessMyRankRow
		myRankWeek      *dao.OperationEffectivenessMyRankRow
		myRankMonth     *dao.OperationEffectivenessMyRankRow
		myDeptRankToday *dao.OperationEffectivenessMyRankRow
		myDeptRankWeek  *dao.OperationEffectivenessMyRankRow
		myDeptRankMonth *dao.OperationEffectivenessMyRankRow
	)

	var g errgroup.Group
	g.Go(func() error {
		row, err := s.getDorisRepo().FindMyRankByStartRange(requestCtx, todayStart, todayEnd, "today", email)
		if err != nil {
			return err
		}
		myRankToday = row
		return nil
	})
	g.Go(func() error {
		row, err := s.getDorisRepo().FindMyRankByStartRange(requestCtx, weekStart, weekEnd, "week", email)
		if err != nil {
			return err
		}
		myRankWeek = row
		return nil
	})
	g.Go(func() error {
		row, err := s.getDorisRepo().FindMyRankByStartRange(requestCtx, monthStart, monthEnd, "month", email)
		if err != nil {
			return err
		}
		myRankMonth = row
		return nil
	})
	if agentName != "" {
		g.Go(func() error {
			row, err := s.getDorisRepo().FindMyRankByStartRangeInDepartment(requestCtx, todayStart, todayEnd, "today", email, agentName)
			if err != nil {
				return err
			}
			myDeptRankToday = row
			return nil
		})
		g.Go(func() error {
			row, err := s.getDorisRepo().FindMyRankByStartRangeInDepartment(requestCtx, weekStart, weekEnd, "week", email, agentName)
			if err != nil {
				return err
			}
			myDeptRankWeek = row
			return nil
		})
		g.Go(func() error {
			row, err := s.getDorisRepo().FindMyRankByStartRangeInDepartment(requestCtx, monthStart, monthEnd, "month", email, agentName)
			if err != nil {
				return err
			}
			myDeptRankMonth = row
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return dto.OperationEffectivenessSavedAmountMetrics{}, err
	}

	todayRank, todayTotal := rankTotals(myRankToday)
	weekRank, weekTotal := rankTotals(myRankWeek)
	monthRank, monthTotal := rankTotals(myRankMonth)
	todayDeptRank, todayDeptTotal := rankTotals(myDeptRankToday)
	weekDeptRank, weekDeptTotal := rankTotals(myDeptRankWeek)
	monthDeptRank, monthDeptTotal := rankTotals(myDeptRankMonth)

	savedTodayCard := buildMetricCard(savedToday, savedYesterday, todayRank, todayTotal, true, 2)
	savedTodayCard.DepartmentRank = todayDeptRank
	savedTodayCard.DepartmentTotalCount = todayDeptTotal
	savedWeekCard := buildMetricCard(savedWeek, savedLastWeek, weekRank, weekTotal, true, 2)
	savedWeekCard.DepartmentRank = weekDeptRank
	savedWeekCard.DepartmentTotalCount = weekDeptTotal
	savedMonthCard := buildMetricCard(savedMonth, savedLastMonth, monthRank, monthTotal, true, 2)
	savedMonthCard.DepartmentRank = monthDeptRank
	savedMonthCard.DepartmentTotalCount = monthDeptTotal

	return dto.OperationEffectivenessSavedAmountMetrics{
		Today: savedTodayCard,
		Week:  savedWeekCard,
		Month: savedMonthCard,
	}, nil
}
