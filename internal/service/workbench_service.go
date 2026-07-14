//nolint:all
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/enum"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/pkg/gormplugin"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/client/httptrace"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/feishu"
	"eggtart-backend/pkg/logger"
	oss "eggtart-backend/pkg/oss"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

// WorkbenchService 提供座席与通话查询功能
type WorkbenchService interface {
	GetCustomerInfo(*gin.Context, dto.WorkbenchCustomerInfoQuery, *utils.Claims) (*dto.CustomerInfo, error)
	GetCallPhoneByRealPhone(*gin.Context, dto.WorkbenchCallPhoneByRealPhoneRequest, *utils.Claims) (*dto.WorkbenchCallPhoneByRealPhoneResponse, error)
	GetCustomerInfoList(*gin.Context, dto.WorkbenchCustomerInfoQuery, *utils.Claims) ([]milkteaapi.CustomerInfo, error)
	GetAllCallSummaries(*gin.Context, dto.WorkbenchCallQuery, *utils.Claims) ([]dto.WorkbenchCallSummary, int64, error)
	GetAllCallSummariesV2(*gin.Context, dto.WorkbenchCallQuery, *utils.Claims) ([]dto.WorkbenchCallSummary, int64, error)
	AddCallFavorite(*gin.Context, dto.WorkbenchCallFavoriteAddRequest, *utils.Claims) error
	RemoveCallFavorite(*gin.Context, dto.WorkbenchCallFavoriteRemoveRequest, *utils.Claims) error
	GetCallFavoriteList(*gin.Context, dto.WorkbenchCallFavoriteListQuery, *utils.Claims) ([]dto.WorkbenchCallSummary, int64, error)
	GetCallDataPage(*gin.Context, dto.WorkbenchCallDataPageRequest, *utils.Claims) ([]dto.WorkbenchCallDataItem, int64, error)
	ExportCallDataPage(*gin.Context, dto.WorkbenchCallDataPageRequest, *utils.Claims) (string, []byte, error)
	GetPaymentOrders(*gin.Context, dto.WorkbenchFindPaymentsRequest, *utils.Claims) (*dto.WorkbenchFindPaymentsResponse, error)
	GetInsurancePolicies(*gin.Context, dto.WorkbenchInsuranceIndexRequest, *utils.Claims) (*dto.WorkbenchInsuranceIndexResponse, error)
	GetIndustryByPhone(*gin.Context, dto.WorkbenchIndustryQueryRequest, *utils.Claims) (*dto.WorkbenchIndustryQueryResponse, error)
	GetCustomerRiskV2(*gin.Context, dto.WorkbenchIndustryQueryRequest, *utils.Claims) (*dto.WorkbenchCustomerRiskV2Response, error)
	AddRisk(*gin.Context, dto.WorkbenchAddRiskRequest, *utils.Claims) (*dto.WorkbenchAddRiskResponse, error)
	GetCustomerSMSRecords(*gin.Context, dto.WorkbenchCustomerSMSRecordRequest, *utils.Claims) (*dto.WorkbenchCustomerSMSRecordResponse, error)
	SaveInsuranceBlockUser(*gin.Context, dto.WorkbenchInsuranceBlockUserSaveRequest, *utils.Claims) (*dto.WorkbenchInsuranceBlockUserSaveResponse, error)
	GetSMSQuerySign(*gin.Context, dto.WorkbenchSMSQuerySignRequest, *utils.Claims) (*dto.WorkbenchSMSQuerySignResponse, error)
	GetSMSSignOptions(*gin.Context, dto.WorkbenchSMSSignOptionsRequest, *utils.Claims) (*dto.WorkbenchSMSSignOptionsResponse, error)
	GetSMSTemplateSelfIndex(*gin.Context, dto.WorkbenchSMSTemplateSelfIndexRequest, *utils.Claims) (*dto.WorkbenchSMSTemplateSelfIndexResponse, error)
	GetSMSInsurancePlaceholderQuery(*gin.Context, dto.WorkbenchSMSPlaceholderQueryRequest, *utils.Claims) (*dto.WorkbenchSMSPlaceholderQueryResponse, error)
	GetSMSInsuranceSend(*gin.Context, dto.WorkbenchSMSInsuranceSendRequest, *utils.Claims) (*dto.WorkbenchSMSInsuranceSendResponse, error)
	GetSMSSendExist(*gin.Context, dto.WorkbenchSMSSendExistRequest, *utils.Claims) (*dto.WorkbenchSMSSendExistResponse, error)
	SaveSmsSendBatch(*gin.Context, dto.WorkbenchSmsSendBatchSaveRequest, *utils.Claims) (*dto.WorkbenchSmsSendBatchSaveResponse, error)
	SaveCallPhoneAssociation(*gin.Context, dto.WorkbenchCallPhoneAssociationSaveRequest, *utils.Claims) (*dto.WorkbenchCallPhoneAssociationSaveResponse, error)
	UpsertCallPhoneAssociation(*gin.Context, dto.WorkbenchCallPhoneAssociationUpsertRequest, *utils.Claims) (*dto.WorkbenchCallPhoneAssociationUpsertResponse, error)
	QueryCallPhoneAssociation(*gin.Context, dto.WorkbenchCallPhoneAssociationQueryRequest, *utils.Claims) (*dto.WorkbenchCallPhoneAssociationQueryResponse, error)
	QueryCallPhoneAssociationAll(*gin.Context, dto.WorkbenchCallPhoneAssociationQueryRequest, *utils.Claims) (*dto.WorkbenchCallPhoneAssociationQueryAllResponse, error)
	GetCallHistoryByParam(*gin.Context, dto.WorkbenchCallHistoryRequest) ([]dto.WorkbenchCallHistoryItem, int64, error)
	GetRecordURLByMainID(*gin.Context, dto.WorkbenchRecordURLRequest) (*dto.WorkbenchRecordURLResponse, error)
	GetCallDetailByMainID(*gin.Context, dto.WorkbenchRecordURLRequest) (*clinkcc.DetailCdrIbResponse, error)
	CreateUpgradeTicket(*gin.Context, dto.WorkbenchUpgradeTicketRequest, *utils.Claims) (*dto.CreateTicketResp, error)
	InboundCount(*gin.Context, string) (int, error) // 新增方法：统计手机号48小时内呼入已接通次数
	CountInboundCalls(*gin.Context, dto.WorkbenchInboundCountRequest) (*dto.WorkbenchInboundCountResponse, error)
	GetLatestPendingMainID(*gin.Context, *utils.Claims) (string, bool, error)
	GetInsuranceSignature(*gin.Context, map[string]any, *utils.Claims) (map[string]any, error)
	GetLatestInsuranceSignature(*gin.Context, dto.WorkbenchGetLatestInsuranceSignatureRequest, *utils.Claims) (*dto.WorkbenchGetLatestInsuranceSignatureResponse, error)
	GetIncomingCallTrunkList(*gin.Context, *utils.Claims) ([]string, error)
	GetAutoCallPhoneList(*gin.Context, *utils.Claims) ([]string, error)
	GetEggtartAIStream(*gin.Context, *utils.Claims) (any, error)
	GetGigiDynamicConfigGetPage(*gin.Context, dto.WorkbenchGigiDynamicConfigGetPageRequest, *utils.Claims) (*dto.WorkbenchGigiDynamicConfigGetPageResponse, error)
	InitSessionWithPaymentOrders(*gin.Context, dto.WorkbenchSessionInitRequest, *utils.Claims) (map[string]any, error)
}

const (
	UNKNOW                          = "unknow"
	FILENAME                        = "DanTaskCall"
	matchByNone                     = "none"
	phoneSourceIncoming             = "incoming_phone"
	phoneSourceProvided             = "provided_phone"
	sessionInitURL                  = "https://eggtart-ai.tianjinzhaofa.cn/api/v1/session/init"
	sessionInitPageSize             = 50
	sessionInitTimeout              = 30 * time.Second
	workbenchRiskTypeRing           = "ring"
	workbenchRiskTagCodeCallRing    = "CallRing"
	workbenchRiskTagNameCallRing    = "长进线通话"
	workbenchRiskPayAmountDictKey   = "pay_amount_limit"
	incomingPhoneHasPolicyError     = "当前进线号码已有保单,禁止关联"
	callPhoneSelfRoundsBeforeLookup = 1
	callPhoneLookupRoundsPerCycle   = 1
)

type workbenchService struct {
	repo                      dao.TaskCallRepository
	readRepo                  dao.TaskCallRepository
	associationRepo           dao.CallPhoneAssociationRepository
	callFavoriteRepo          dao.WorkbenchCallFavoriteRepository
	ticketRepo                dao.TicketRepository
	zhichiRepo                dao.ZhiChiMainCallRecordRepository
	callPhoneTempRepo         dao.CallPhoneTempRepository
	callPhoneTempReadRepo     dao.CallPhoneTempRepository
	callPhoneRealTempRepo     dao.CallPhoneRealTempRepository
	callPhoneRealTempReadRepo dao.CallPhoneRealTempRepository
	once                      sync.Once
}

var (
	workbenchServiceInstance *workbenchService
	workbenchServiceOnce     sync.Once
)

func GetWorkbenchService() WorkbenchService {
	workbenchServiceOnce.Do(func() {
		workbenchServiceInstance = &workbenchService{}
	})
	return workbenchServiceInstance
}

func (s *workbenchService) getRepo() dao.TaskCallRepository {
	if s.repo != nil {
		return s.repo
	}
	s.once.Do(func() {
		db := database.GetDB()
		readDB := database.GetReadDB()
		s.repo = dao.NewTaskCallRepository(db)
		s.readRepo = dao.NewTaskCallRepository(readDB)
		s.associationRepo = dao.NewCallPhoneAssociationRepository(db)
		s.callFavoriteRepo = dao.NewWorkbenchCallFavoriteRepository(db)
		s.ticketRepo = dao.NewTicketRepository(db)
		s.callPhoneTempRepo = dao.NewCallPhoneTempRepository(db)
		s.callPhoneTempReadRepo = dao.NewCallPhoneTempRepository(readDB)
		s.callPhoneRealTempRepo = dao.NewCallPhoneRealTempRepository(db)
		s.callPhoneRealTempReadRepo = dao.NewCallPhoneRealTempRepository(readDB)
		confDB := database.GetConfDB()
		if confDB != nil {
			s.zhichiRepo = dao.NewZhiChiMainCallRecordRepository(confDB)
		}
	})
	return s.repo
}

func (s *workbenchService) getReadRepo() dao.TaskCallRepository {
	if s.readRepo != nil {
		return s.readRepo
	}
	s.getRepo()
	return s.readRepo
}

func (s *workbenchService) getAssociationRepo() dao.CallPhoneAssociationRepository {
	if s.associationRepo != nil {
		return s.associationRepo
	}
	s.getRepo()
	return s.associationRepo
}

func (s *workbenchService) getCallFavoriteRepo() dao.WorkbenchCallFavoriteRepository {
	if s.callFavoriteRepo != nil {
		return s.callFavoriteRepo
	}
	s.getRepo()
	return s.callFavoriteRepo
}

func (s *workbenchService) getZhichiRepo() dao.ZhiChiMainCallRecordRepository {
	if s.zhichiRepo != nil {
		return s.zhichiRepo
	}
	s.getRepo()
	return s.zhichiRepo
}

func (s *workbenchService) getCallPhoneTempRepo() dao.CallPhoneTempRepository {
	if s.callPhoneTempRepo != nil {
		return s.callPhoneTempRepo
	}
	s.getRepo()
	return s.callPhoneTempRepo
}

func (s *workbenchService) getCallPhoneTempReadRepo() dao.CallPhoneTempRepository {
	if s.callPhoneTempReadRepo != nil {
		return s.callPhoneTempReadRepo
	}
	s.getRepo()
	return s.callPhoneTempReadRepo
}

func (s *workbenchService) getCallPhoneRealTempRepo() dao.CallPhoneRealTempRepository {
	if s.callPhoneRealTempRepo != nil {
		return s.callPhoneRealTempRepo
	}
	s.getRepo()
	return s.callPhoneRealTempRepo
}

func (s *workbenchService) getCallPhoneRealTempReadRepo() dao.CallPhoneRealTempRepository {
	if s.callPhoneRealTempReadRepo != nil {
		return s.callPhoneRealTempReadRepo
	}
	s.getRepo()
	return s.callPhoneRealTempReadRepo
}

func parseTimePtr(layout, val string) *time.Time {
	if val == "" {
		return nil
	}
	if t, err := time.ParseInLocation(layout, val, time.Local); err == nil {
		return &t
	}
	return nil
}

func buildWorkbenchCallSummary(c model.TaskCall, customerName string, isFavorite bool) dto.WorkbenchCallSummary {
	trunk := c.TrunkNumber + "（中继号码）"
	queueNo := strings.TrimSpace(c.QueueNumber)
	skill := "-技能组"
	if queueNo != "" {
		skill = queueNo + "技能组"
	}
	agent := strings.TrimSpace(c.SeatName)
	if agent == "" {
		agent = "-"
	}
	queueWait := "-秒"
	if c.WaitQueueDuration != 0 {
		queueWait = strconv.Itoa(c.WaitQueueDuration) + "秒"
	}
	location := c.CustomerProvince + c.CustomerCity
	statusName := enum.CallStatus(c.CallStatus).String()
	callTypeName := enum.CallType(c.CallType).String()

	return dto.WorkbenchCallSummary{
		MainID:         c.MainID,
		CallID:         c.CallID,
		TrunkNumber:    trunk,
		SkillGroup:     skill,
		AgentName:      agent,
		QueueWait:      queueWait,
		CallStatus:     c.CallStatus,
		CallType:       c.CallType,
		CallTypeName:   callTypeName,
		CallStatusName: statusName,
		CustomerName:   customerName,
		CustomerPhone:  c.CustomerPhone,
		CallTime:       humanizeCallTime(c.CallStartTime),
		RealCallTime:   dto.FormatTime(c.CallStartTime),
		CustomerArea:   location,
		IsFavorite:     isFavorite,
	}
}

//nolint:maintidx
func (s *workbenchService) GetAllCallSummaries(ctx *gin.Context, q dto.WorkbenchCallQuery, claims *utils.Claims) ([]dto.WorkbenchCallSummary, int64, error) {
	overallStart := time.Now()
	defer func() {
		logger.Infof(ctx, "GetAllCallSummaries finished total_cost_ms=%d", time.Since(overallStart).Milliseconds())
	}()

	//repo := s.getRepo()
	start := parseTimePtr("2006-01-02 15:04:05", q.StartTime)
	end := parseTimePtr("2006-01-02 15:04:05", q.EndTime)

	if claims == nil {
		logger.Errorf(ctx, "GetAllCallSummaries claims is nil")
		return []dto.WorkbenchCallSummary{}, 0, nil
	}

	userID := claims.UserID
	username := claims.Username

	// 通过 user_roles -> roles 判断是否为管理员角色（code=admin）
	roleStart := time.Now()
	isAdmin := false
	roles, roleErr := GetUserRoleService().GetUserRoles(ctx, userID)
	if roleErr != nil {
		logger.Errorf(ctx, "GetAllCallSummaries query user roles failed: user_id=%d err=%v", userID, roleErr)
	} else {
		for _, r := range roles {
			if strings.EqualFold(r.Code, "admin") {
				isAdmin = true
				break
			}
		}
	}
	logger.Infof(ctx, "GetAllCallSummaries step=query_roles cost_ms=%d user_id=%d role_count=%d is_admin=%t", time.Since(roleStart).Milliseconds(), userID, len(roles), isAdmin)

	filterUserID := userID
	if isAdmin {
		filterUserID = 0 // admin 不按 seat_id 过滤，查询全部
	}

	logger.Infof(ctx, "GetAllCallSummaries user_id=%d username=%s is_admin=%t filter_user_id=%d", userID, username, isAdmin, filterUserID)

	findCallsStart := time.Now()
	calls, total, err := s.getReadRepo().FindCallsByFilters(ctx, q.CustomerPhone, filterUserID, start, end, q.Page, q.PageSize)
	if err != nil {
		logger.Errorf(ctx, "GetAllCallSummaries step=find_calls failed cost_ms=%d user_id=%d filter_user_id=%d err=%v", time.Since(findCallsStart).Milliseconds(), userID, filterUserID, err)
		return nil, 0, err
	}
	logger.Infof(ctx, "GetAllCallSummaries step=find_calls cost_ms=%d user_id=%d filter_user_id=%d total=%d rows=%d page=%d page_size=%d", time.Since(findCallsStart).Milliseconds(), userID, filterUserID, total, len(calls), q.Page, q.PageSize)
	logger.Infof(ctx, "GetAllCallSummaries step=find_calls calls=%+v", calls)

	if total == 0 || len(calls) == 0 {
		return []dto.WorkbenchCallSummary{}, 0, nil
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	summaries := make([]dto.WorkbenchCallSummary, len(calls))

	favoriteStart := time.Now()
	favoriteSet := map[string]struct{}{}
	mainIDs := make([]string, 0, len(calls))
	for _, c := range calls {
		if strings.TrimSpace(c.MainID) != "" {
			mainIDs = append(mainIDs, c.MainID)
		}
	}
	if len(mainIDs) > 0 {
		readFavoriteRepo := dao.NewWorkbenchCallFavoriteRepository(database.GetReadDB())
		set, favoriteErr := readFavoriteRepo.FindActiveMainIDSet(requestCtx, userID, mainIDs)
		if favoriteErr != nil {
			logger.Errorf(ctx, "GetAllCallSummaries query call favorites failed: user_id=%d err=%v", userID, favoriteErr)
		} else {
			favoriteSet = set
		}
	}
	logger.Infof(ctx, "GetAllCallSummaries step=query_favorites cost_ms=%d user_id=%d main_id_count=%d favorite_count=%d", time.Since(favoriteStart).Milliseconds(), userID, len(mainIDs), len(favoriteSet))

	userBatchStart := time.Now()
	nicknameBySeatID := make(map[string]string, len(calls))
	userIDSet := make(map[uint]struct{}, len(calls))
	for _, c := range calls {
		seatID := strings.TrimSpace(c.SeatId)
		if seatID == "" {
			continue
		}
		parsed, parseErr := strconv.ParseUint(seatID, 10, 64)
		if parseErr != nil || parsed == 0 {
			continue
		}
		userIDSet[uint(parsed)] = struct{}{}
	}
	if len(userIDSet) > 0 {
		userIDs := make([]uint, 0, len(userIDSet))
		for id := range userIDSet {
			userIDs = append(userIDs, id)
		}
		nicknameByUserID, findErr := dao.NewUserRepository(database.GetReadDB()).FindNicknamesByIDs(requestCtx, userIDs)
		if findErr != nil {
			logger.Errorf(ctx, "GetAllCallSummaries batch query users failed: err=%v", findErr)
		} else {
			for id, nickname := range nicknameByUserID {
				nickname = strings.TrimSpace(nickname)
				if nickname == "" {
					continue
				}
				nicknameBySeatID[strconv.FormatUint(uint64(id), 10)] = nickname
			}
		}
	}
	logger.Infof(ctx, "GetAllCallSummaries step=batch_query_users cost_ms=%d user_id=%d seat_user_count=%d nickname_count=%d", time.Since(userBatchStart).Milliseconds(), userID, len(userIDSet), len(nicknameBySeatID))

	buildSummaryStart := time.Now()
	for i, c := range calls {
		if nickname := nicknameBySeatID[strings.TrimSpace(c.SeatId)]; nickname != "" {
			c.SeatName = nickname
		}
		customerNames := enum.StringUnknown
		if name := strings.TrimSpace(c.CustomerName); name != "" {
			customerNames = name
		}
		_, isFavorite := favoriteSet[c.MainID]
		summaries[i] = buildWorkbenchCallSummary(c, customerNames, isFavorite)
	}
	logger.Infof(ctx, "GetAllCallSummaries step=build_summaries cost_ms=%d user_id=%d rows=%d", time.Since(buildSummaryStart).Milliseconds(), userID, len(summaries))

	return summaries, total, nil
}

//nolint:maintidx
func (s *workbenchService) GetAllCallSummariesV2(ctx *gin.Context, q dto.WorkbenchCallQuery, claims *utils.Claims) ([]dto.WorkbenchCallSummary, int64, error) {
	overallStart := time.Now()
	defer func() {
		logger.Infof(ctx, "GetAllCallSummariesV2 finished total_cost_ms=%d", time.Since(overallStart).Milliseconds())
	}()

	start := parseTimePtr("2006-01-02 15:04:05", q.StartTime)
	end := parseTimePtr("2006-01-02 15:04:05", q.EndTime)

	if claims == nil {
		logger.Errorf(ctx, "GetAllCallSummariesV2 claims is nil")
		return []dto.WorkbenchCallSummary{}, 0, nil
	}

	userID := claims.UserID
	username := claims.Username

	roleStart := time.Now()
	isAdmin := false
	roles, roleErr := GetUserRoleService().GetUserRoles(ctx, userID)
	if roleErr != nil {
		logger.Errorf(ctx, "GetAllCallSummariesV2 query user roles failed: user_id=%d err=%v", userID, roleErr)
	} else {
		for _, r := range roles {
			if strings.EqualFold(r.Code, "admin") {
				isAdmin = true
				break
			}
		}
	}
	logger.Infof(ctx, "GetAllCallSummariesV2 step=query_roles cost_ms=%d user_id=%d role_count=%d is_admin=%t", time.Since(roleStart).Milliseconds(), userID, len(roles), isAdmin)
	//todo 临时，后续查配置
	if isAdmin && userID != 31 && userID != 310 {
		logger.Infof(ctx, "GetAllCallSummariesV2 admin blocked: user_id=%d username=%s", userID, username)
		return []dto.WorkbenchCallSummary{}, 0, nil
	}
	filterUserID := userID
	if isAdmin {
		filterUserID = 0
	}

	logger.Infof(ctx, "GetAllCallSummariesV2 user_id=%d username=%s is_admin=%t filter_user_id=%d", userID, username, isAdmin, filterUserID)

	findCallsStart := time.Now()

	calls, total, err := s.getReadRepo().FindCallsByFiltersV2(ctx, q.CustomerPhone, filterUserID, start, end, q.Page, q.PageSize)
	if err != nil {
		logger.Errorf(ctx, "GetAllCallSummariesV2 step=find_calls failed cost_ms=%d user_id=%d filter_user_id=%d err=%v", time.Since(findCallsStart).Milliseconds(), userID, filterUserID, err)
		return nil, 0, err
	}
	logger.Infof(ctx, "GetAllCallSummariesV2 step=find_calls cost_ms=%d user_id=%d filter_user_id=%d total=%d rows=%d page=%d page_size=%d", time.Since(findCallsStart).Milliseconds(), userID, filterUserID, total, len(calls), q.Page, q.PageSize)
	logger.Infof(ctx, "GetAllCallSummariesV2 step=find_calls calls=%+v", calls)

	if total == 0 || len(calls) == 0 {
		return []dto.WorkbenchCallSummary{}, 0, nil
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	//todo 勿动 20260710 仅特殊场景使用 有问题咨询大华
	//phoneMapStart := time.Now()
	//callPhoneSet := make(map[string]struct{}, len(calls))
	//for i := range calls {
	//	phone := strings.TrimSpace(calls[i].CustomerPhone)
	//	if phone == "" {
	//		continue
	//	}
	//	callPhoneSet[phone] = struct{}{}
	//}
	//if len(callPhoneSet) > 0 {
	//	callPhones := make([]string, 0, len(callPhoneSet))
	//	for phone := range callPhoneSet {
	//		callPhones = append(callPhones, phone)
	//	}
	//	logger.Infof(ctx, "GetAllCallSummariesV2 step=map_customer_phone callPhoneSet=%v", callPhones)
	//	phoneMap, mapErr := s.getCallPhoneRealTempReadRepo().MapCallPhoneToRealPhone(requestCtx, callPhones)
	//	if mapErr != nil {
	//		logger.Errorf(ctx, "GetAllCallSummariesV2 phone mapping failed: err=%v", mapErr)
	//	} else {
	//		logger.Infof(ctx, "GetAllCallSummariesV2 step=map_customer_phone phoneMap=%v", phoneMap)
	//		replacedCount := 0
	//		for i := range calls {
	//			callPhone := strings.TrimSpace(calls[i].CustomerPhone)
	//			realPhone, ok := phoneMap[callPhone]
	//			if !ok || strings.TrimSpace(realPhone) == "" {
	//				continue
	//			}
	//			calls[i].CustomerPhone = strings.TrimSpace(realPhone)
	//			replacedCount++
	//		}
	//		logger.Infof(ctx, "GetAllCallSummariesV2 step=map_customer_phone cost_ms=%d call_phone_count=%d mapped_count=%d replaced_count=%d", time.Since(phoneMapStart).Milliseconds(), len(callPhones), len(phoneMap), replacedCount)
	//	}
	//}
	//logger.Infof(ctx, "GetAllCallSummariesV2 step=map_customer_phone calls_after_map=%+v", calls)

	summaries := make([]dto.WorkbenchCallSummary, len(calls))

	favoriteStart := time.Now()
	favoriteSet := map[string]struct{}{}
	mainIDs := make([]string, 0, len(calls))
	for _, c := range calls {
		if strings.TrimSpace(c.MainID) != "" {
			mainIDs = append(mainIDs, c.MainID)
		}
	}
	if len(mainIDs) > 0 {
		readFavoriteRepo := dao.NewWorkbenchCallFavoriteRepository(database.GetReadDB())
		set, favoriteErr := readFavoriteRepo.FindActiveMainIDSet(requestCtx, userID, mainIDs)
		if favoriteErr != nil {
			logger.Errorf(ctx, "GetAllCallSummariesV2 query call favorites failed: user_id=%d err=%v", userID, favoriteErr)
		} else {
			favoriteSet = set
		}
	}
	logger.Infof(ctx, "GetAllCallSummariesV2 step=query_favorites cost_ms=%d user_id=%d main_id_count=%d favorite_count=%d", time.Since(favoriteStart).Milliseconds(), userID, len(mainIDs), len(favoriteSet))

	userBatchStart := time.Now()
	nicknameBySeatID := make(map[string]string, len(calls))
	userIDSet := make(map[uint]struct{}, len(calls))
	for _, c := range calls {
		seatID := strings.TrimSpace(c.SeatId)
		if seatID == "" {
			continue
		}
		parsed, parseErr := strconv.ParseUint(seatID, 10, 64)
		if parseErr != nil || parsed == 0 {
			continue
		}
		userIDSet[uint(parsed)] = struct{}{}
	}
	if len(userIDSet) > 0 {
		userIDs := make([]uint, 0, len(userIDSet))
		for id := range userIDSet {
			userIDs = append(userIDs, id)
		}
		nicknameByUserID, findErr := dao.NewUserRepository(database.GetReadDB()).FindNicknamesByIDs(requestCtx, userIDs)
		if findErr != nil {
			logger.Errorf(ctx, "GetAllCallSummariesV2 batch query users failed: err=%v", findErr)
		} else {
			for id, nickname := range nicknameByUserID {
				nickname = strings.TrimSpace(nickname)
				if nickname == "" {
					continue
				}
				nicknameBySeatID[strconv.FormatUint(uint64(id), 10)] = nickname
			}
		}
	}
	logger.Infof(ctx, "GetAllCallSummariesV2 step=batch_query_users cost_ms=%d user_id=%d seat_user_count=%d nickname_count=%d", time.Since(userBatchStart).Milliseconds(), userID, len(userIDSet), len(nicknameBySeatID))

	buildSummaryStart := time.Now()
	for i, c := range calls {
		if nickname := nicknameBySeatID[strings.TrimSpace(c.SeatId)]; nickname != "" {
			c.SeatName = nickname
		}
		customerNames := enum.StringUnknown
		if name := strings.TrimSpace(c.CustomerName); name != "" {
			customerNames = name
		}
		_, isFavorite := favoriteSet[c.MainID]
		summaries[i] = buildWorkbenchCallSummary(c, customerNames, isFavorite)
	}
	logger.Infof(ctx, "GetAllCallSummariesV2 step=build_summaries cost_ms=%d user_id=%d rows=%d", time.Since(buildSummaryStart).Milliseconds(), userID, len(summaries))

	return summaries, total, nil
}

func (s *workbenchService) AddCallFavorite(ctx *gin.Context, req dto.WorkbenchCallFavoriteAddRequest, claims *utils.Claims) error {
	if claims == nil {
		return errors.New("claims is nil")
	}
	mainID := strings.TrimSpace(req.MainID)
	if mainID == "" {
		return errors.New("mainId 不能为空")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	// 收藏前校验 mainId 存在，避免脏收藏数据。
	_, found, err := s.getReadRepo().FindTaskCallByMainUniqueId(requestCtx, mainID)
	if err != nil {
		return err
	}
	if !found {
		return errors.New("通话记录不存在")
	}

	return s.getCallFavoriteRepo().CreateOrRestore(requestCtx, &model.WorkbenchCallFavorite{
		UserID: claims.UserID,
		MainID: mainID,
	})
}

func (s *workbenchService) RemoveCallFavorite(ctx *gin.Context, req dto.WorkbenchCallFavoriteRemoveRequest, claims *utils.Claims) error {
	if claims == nil {
		return errors.New("claims is nil")
	}
	mainID := strings.TrimSpace(req.MainID)
	if mainID == "" {
		return errors.New("mainId 不能为空")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	_, err := s.getCallFavoriteRepo().SoftDelete(requestCtx, claims.UserID, mainID)
	return err
}

func (s *workbenchService) GetCallFavoriteList(ctx *gin.Context, q dto.WorkbenchCallFavoriteListQuery, claims *utils.Claims) ([]dto.WorkbenchCallSummary, int64, error) {
	if claims == nil {
		return nil, 0, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	mainIDs, total, err := s.getCallFavoriteRepo().FindActiveMainIDsByUser(requestCtx, claims.UserID, q.Page, q.PageSize)
	if err != nil {
		return nil, 0, err
	}
	if len(mainIDs) == 0 || total == 0 {
		return []dto.WorkbenchCallSummary{}, 0, nil
	}

	calls, err := s.getReadRepo().FindCallsByMainIDs(requestCtx, mainIDs)
	if err != nil {
		return nil, 0, err
	}
	if len(calls) == 0 {
		return []dto.WorkbenchCallSummary{}, total, nil
	}

	// FindCallsByMainIDs 只查 t_task_call；昵称改为在 service 层批量查 users 后回填。
	nicknameBySeatID := make(map[string]string, len(calls))
	userIDSet := make(map[uint]struct{}, len(calls))
	for _, c := range calls {
		seatID := strings.TrimSpace(c.SeatId)
		if seatID == "" {
			continue
		}
		parsed, parseErr := strconv.ParseUint(seatID, 10, 64)
		if parseErr != nil || parsed == 0 {
			continue
		}
		userIDSet[uint(parsed)] = struct{}{}
	}
	if len(userIDSet) > 0 {
		userIDs := make([]uint, 0, len(userIDSet))
		for id := range userIDSet {
			userIDs = append(userIDs, id)
		}
		nicknameByUserID, findErr := dao.NewUserRepository(database.GetReadDB()).FindNicknamesByIDs(requestCtx, userIDs)
		if findErr != nil {
			logger.Errorf(ctx, "GetCallFavoriteList batch query users failed: err=%v", findErr)
		} else {
			for id, nickname := range nicknameByUserID {
				nickname = strings.TrimSpace(nickname)
				if nickname == "" {
					continue
				}
				nicknameBySeatID[strconv.FormatUint(uint64(id), 10)] = nickname
			}
		}
	}

	callMap := make(map[string]model.TaskCall, len(calls))
	for _, c := range calls {
		if nickname := nicknameBySeatID[strings.TrimSpace(c.SeatId)]; nickname != "" {
			c.SeatName = nickname
		}
		callMap[c.MainID] = c
	}

	summaries := make([]dto.WorkbenchCallSummary, 0, len(mainIDs))
	for _, mainID := range mainIDs {
		c, ok := callMap[mainID]
		if !ok {
			continue
		}
		name := c.CustomerName
		if strings.TrimSpace(name) == "" {
			name = enum.StringUnknown
		}
		summaries = append(summaries, buildWorkbenchCallSummary(c, name, true))
	}

	return summaries, total, nil
}

//nolint:maintidx
func (s *workbenchService) GetCustomerInfo(ctx *gin.Context, q dto.WorkbenchCustomerInfoQuery, claims *utils.Claims) (*dto.CustomerInfo, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	tradeNo := strings.TrimSpace(q.TradeNo)

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfo 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}
	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfo third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	// 主数据改为直接走 get_customer_info，避免字段丢失。
	customerBody, err := client.GetCustomerInfo(requestCtx, loginBody.Token, milkteaapi.GetCustomerInfoRequest{
		TradeNo:            tradeNo,
		PolicyholderName:   q.PolicyholderName,
		PolicyholderIDCard: q.PolicyholderIDCard,
		Status:             q.Status,
	})

	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfo get_customer_info query failed: trade_no=%s err=%v", tradeNo, err)
		return nil, err
	}
	logger.Infof(ctx, "GetCustomerInfo third-party customerBody: %+v", customerBody)
	if customerBody == nil || len(customerBody.CustomerInfos) == 0 {
		return nil, nil //nolint:nilnil
	}

	first := customerBody.CustomerInfos[0]
	customerPhone := strings.TrimSpace(first.CustomerPhone)
	if customerPhone == "" {
		customerPhone = tradeNo
	}

	customerLevel := ""
	tagCode := ""
	tagName := ""
	var industryInfo *dto.IndustryInfo
	if customerPhone != "" {
		riskBody, riskErr := client.GetCustomerRiskV2(requestCtx, loginBody.Token, customerPhone)
		if riskErr != nil {
			logger.Errorf(ctx, "GetCustomerInfo get_customer_risk_v2 query failed: phone=%s err=%v", customerPhone, riskErr)
		} else {
			tagCode = strings.TrimSpace(riskBody.TagCode)
			tagName = strings.TrimSpace(riskBody.TagName)
			customerLevel = tagCode
		}

		industryBody, industryErr := client.IndustryQuery(requestCtx, loginBody.Token, customerPhone)
		if industryErr != nil {
			logger.Errorf(ctx, "GetCustomerInfo industry query failed: phone=%s err=%v", customerPhone, industryErr)
		} else if industryBody != nil {
			industryInfo = &dto.IndustryInfo{
				IndustryRiskGrade:     industryBody.IndustryRiskGrade,
				IndCate1:              industryBody.IndCate1,
				IndCate1Name:          industryBody.IndCate1Name,
				IndCate2:              industryBody.IndCate2,
				IndCate2Name:          industryBody.IndCate2Name,
				BusType:               industryBody.BusType,
				BusTypeName:           industryBody.BusTypeName,
				OccupationalRiskGrade: industryBody.OccupationalRiskGrade,
			}
		}
	}
	// 投诉接口保持原逻辑
	complaintBody, complaintErr := client.GetComplaintIndex(requestCtx, loginBody.Token, customerPhone)
	if complaintErr != nil {
		logger.Errorf(ctx, "GetCustomerInfo complaint query failed: phone=%s err=%v", customerPhone, complaintErr)
		return nil, complaintErr
	}

	var complaintInfo *dto.ComplaintInfo
	if complaintBody != nil && complaintBody.ID != 0 && complaintBody.Phone != "" && complaintBody.PrimaryClassification != "" {
		complaintInfo = &dto.ComplaintInfo{
			ID:                      complaintBody.ID,
			Phone:                   complaintBody.Phone,
			Channel:                 complaintBody.Channel,
			CreatedAt:               complaintBody.CreatedAt,
			Type:                    complaintBody.Type,
			PrimaryClassification:   complaintBody.PrimaryClassification,
			SecondaryClassification: complaintBody.SecondaryClassification,
			RelatedID:               complaintBody.RelatedID,
			CallInPhone:             complaintBody.CallInPhone,
		}
	}

	resp := &dto.CustomerInfo{
		InsuredName:         first.InsuredName,
		CustomerName:        firstNonEmpty(first.CustomerName, first.InsuredName),
		CustomerPhone:       customerPhone,
		TotalPayAmount:      first.TotalPayAmount,
		TotalRefundAmount:   first.TotalRefundAmount,
		LastPaySequenceTime: strings.TrimSpace(first.LastPaySequenceTime),
		CustomerAge:         first.CustomerAge,
		CustomerLevel:       customerLevel,
		TagCode:             tagCode,
		TagName:             tagName,
		CustomerIsBlack:     first.CustomerIsBlack,
		CustomerSex:         first.CustomerSex,
		HasKnowledgeOrder:   first.HasKnowledgeOrder,
		PhoneLocation:       first.PhoneLocation,
		IDCardLocation:      first.IDCardLocation,
		IndustryInfo:        industryInfo,
		ComplaintInfo:       complaintInfo,
	}
	return resp, nil
}

// GetCustomerInfoList 查询客户信息列表，直接返回奶茶 customer_infos 原始数据
func (s *workbenchService) GetCustomerInfoList(ctx *gin.Context, q dto.WorkbenchCustomerInfoQuery, claims *utils.Claims) ([]milkteaapi.CustomerInfo, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	tradeNo := strings.TrimSpace(q.TradeNo)

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfoList 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}
	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfoList third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	customerBody, err := client.GetCustomerInfo(requestCtx, loginBody.Token, milkteaapi.GetCustomerInfoRequest{
		TradeNo:            tradeNo,
		PolicyholderName:   q.PolicyholderName,
		PolicyholderIDCard: q.PolicyholderIDCard,
		Status:             q.Status,
	})
	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfoList get_customer_info query failed: trade_no=%s err=%v", tradeNo, err)
		return nil, err
	}
	logger.Infof(ctx, "GetCustomerInfoList third-party customerBody: %+v", customerBody)
	if customerBody == nil || len(customerBody.CustomerInfos) == 0 {
		return []milkteaapi.CustomerInfo{}, nil
	}

	return customerBody.CustomerInfos, nil
}

func (s *workbenchService) GetCallPhoneByRealPhone(ctx *gin.Context, req dto.WorkbenchCallPhoneByRealPhoneRequest, claims *utils.Claims) (*dto.WorkbenchCallPhoneByRealPhoneResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	realPhone := strings.TrimSpace(req.RealPhone)
	if realPhone == "" {
		return nil, errors.New("realPhone 不能为空")
	}
	logger.Infof(ctx, "GetCallPhoneByRealPhone start: real_phone=%s user_id=%d", realPhone, claims.UserID)

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	realTempRepo := s.getCallPhoneRealTempRepo()

	existed, err := realTempRepo.FindFirstActiveByRealPhone(requestCtx, realPhone)
	if err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone query first record failed: real_phone=%s err=%v", realPhone, err)
		return nil, err
	}
	if existed != nil {
		logger.Infof(ctx, "GetCallPhoneByRealPhone hit stable record: real_phone=%s stable_id=%d stable_call_phone=%s stable_sex=%d", realPhone, existed.ID, strings.TrimSpace(existed.CallPhone), existed.Sex)
		mappedCallPhone := strings.TrimSpace(existed.CallPhone)
		if mappedCallPhone == "" {
			logger.Infof(ctx, "GetCallPhoneByRealPhone hit stable empty mapping: real_phone=%s user_id=%d", realPhone, claims.UserID)
			if err = realTempRepo.Create(requestCtx, &model.CallPhoneRealTemp{
				CallPhone: "",
				RealPhone: realPhone,
				Sex:       existed.Sex,
				UserID:    uint64(claims.UserID),
			}); err != nil {
				logger.Errorf(ctx, "GetCallPhoneByRealPhone create empty mapping failed: real_phone=%s user_id=%d err=%v", realPhone, claims.UserID, err)
				return nil, err
			}
			if err = feishu.SendCallPhoneMessageToBotChats(requestCtx, uint(claims.UserID), realPhone, realPhone); err != nil {
				logger.Errorf(ctx, "GetCallPhoneByRealPhone send Feishu message failed: real_phone=%s call_phone=%s user_id=%d err=%v", realPhone, realPhone, claims.UserID, err)
			}
			return &dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: realPhone}, nil
		}

		logger.Infof(ctx, "GetCallPhoneByRealPhone hit stable valued mapping: real_phone=%s call_phone=%s user_id=%d", realPhone, mappedCallPhone, claims.UserID)
		if err = realTempRepo.Create(requestCtx, &model.CallPhoneRealTemp{
			CallPhone: mappedCallPhone,
			RealPhone: realPhone,
			Sex:       existed.Sex,
			UserID:    uint64(claims.UserID),
		}); err != nil {
			logger.Errorf(ctx, "GetCallPhoneByRealPhone create valued mapping failed: real_phone=%s call_phone=%s user_id=%d err=%v", realPhone, mappedCallPhone, claims.UserID, err)
			return nil, err
		}
		if err = feishu.SendCallPhoneMessageToBotChats(requestCtx, uint(claims.UserID), mappedCallPhone, realPhone); err != nil {
			logger.Errorf(ctx, "GetCallPhoneByRealPhone send Feishu message failed: real_phone=%s call_phone=%s user_id=%d err=%v", realPhone, mappedCallPhone, claims.UserID, err)
		}
		return &dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: mappedCallPhone}, nil
	}
	logger.Infof(ctx, "GetCallPhoneByRealPhone no stable record: real_phone=%s user_id=%d", realPhone, claims.UserID)

	userRecordCount, err := realTempRepo.CountActiveByUserID(requestCtx, uint64(claims.UserID))
	if err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone count by user failed: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}
	logger.Infof(ctx, "GetCallPhoneByRealPhone user count decision: user_id=%d count=%d", claims.UserID, userRecordCount)

	if shouldReturnSelfRealPhoneByCount(userRecordCount) {
		sexCode := int8(0)
		latestAny, findErr := realTempRepo.FindLatestActiveByRealPhone(requestCtx, realPhone)
		if findErr != nil {
			logger.Errorf(ctx, "GetCallPhoneByRealPhone find latest for even branch failed: real_phone=%s user_id=%d err=%v", realPhone, claims.UserID, findErr)
			return nil, findErr
		}
		if latestAny != nil && (latestAny.Sex == 1 || latestAny.Sex == 2) {
			sexCode = latestAny.Sex
		} else {
			sexCode, err = s.fetchSexCodeByRealPhone(ctx, requestCtx, realPhone, claims)
			if err != nil {
				return nil, err
			}
		}

		if err = realTempRepo.Create(requestCtx, &model.CallPhoneRealTemp{
			CallPhone: "",
			RealPhone: realPhone,
			Sex:       sexCode,
			UserID:    uint64(claims.UserID),
		}); err != nil {
			logger.Errorf(ctx, "GetCallPhoneByRealPhone create even empty mapping failed: real_phone=%s user_id=%d err=%v", realPhone, claims.UserID, err)
			return nil, err
		}
		logger.Infof(ctx, "GetCallPhoneByRealPhone self branch fallback: real_phone=%s user_id=%d count=%d strategy=%d_self_%d_query", realPhone, claims.UserID, userRecordCount, callPhoneSelfRoundsBeforeLookup, callPhoneLookupRoundsPerCycle)
		if err = feishu.SendCallPhoneMessageToBotChats(requestCtx, uint(claims.UserID), realPhone, realPhone); err != nil {
			logger.Errorf(ctx, "GetCallPhoneByRealPhone send Feishu message failed: real_phone=%s call_phone=%s user_id=%d err=%v", realPhone, realPhone, claims.UserID, err)
		}
		return &dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: realPhone}, nil
	}

	callPhone, sexCode, err := s.resolveCallPhoneForRealPhone(ctx, requestCtx, realPhone, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone resolve call phone failed: real_phone=%s user_id=%d err=%v", realPhone, claims.UserID, err)
		return nil, err
	}

	if err = realTempRepo.Create(requestCtx, &model.CallPhoneRealTemp{
		CallPhone: callPhone,
		RealPhone: realPhone,
		Sex:       sexCode,
		UserID:    uint64(claims.UserID),
	}); err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone create odd mapping failed: real_phone=%s call_phone=%s user_id=%d err=%v", realPhone, callPhone, claims.UserID, err)
		return nil, err
	}
	if err = feishu.SendCallPhoneMessageToBotChats(requestCtx, uint(claims.UserID), callPhone, realPhone); err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone send Feishu message failed: real_phone=%s call_phone=%s user_id=%d err=%v", realPhone, callPhone, claims.UserID, err)
	}
	logger.Infof(ctx, "GetCallPhoneByRealPhone odd branch resolved: real_phone=%s call_phone=%s user_id=%d", realPhone, callPhone, claims.UserID)

	return &dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: callPhone}, nil
}

func shouldReturnSelfRealPhoneByCount(userRecordCount int64) bool {
	if userRecordCount < 0 {
		userRecordCount = 0
	}
	cycle := int64(callPhoneSelfRoundsBeforeLookup + callPhoneLookupRoundsPerCycle)
	if cycle <= 0 {
		return true
	}
	phase := userRecordCount % cycle
	return phase < int64(callPhoneSelfRoundsBeforeLookup)
}

func parseSexCode(sexCN string) (int8, error) {
	switch strings.TrimSpace(sexCN) {
	case "男":
		return 1, nil
	case "女":
		return 2, nil
	default:
		return 0, fmt.Errorf("无法识别客户性别: %s", sexCN)
	}
}

func (s *workbenchService) resolveCallPhoneForRealPhone(ctx *gin.Context, requestCtx context.Context, realPhone string, claims *utils.Claims) (string, int8, error) {
	latest, err := s.getCallPhoneRealTempRepo().FindLatestActiveByRealPhoneWithCallPhone(requestCtx, realPhone)
	if err != nil {
		return "", 0, err
	}
	if latest != nil {
		callPhone := strings.TrimSpace(latest.CallPhone)
		if callPhone != "" {
			logger.Infof(ctx, "resolveCallPhoneForRealPhone use latest non-empty mapping: real_phone=%s call_phone=%s sex=%d", realPhone, callPhone, latest.Sex)
			return callPhone, latest.Sex, nil
		}
	}

	sexCode, err := s.fetchSexCodeByRealPhone(ctx, requestCtx, realPhone, claims)
	if err != nil {
		return "", 0, err
	}

	poolRow, err := s.getCallPhoneTempReadRepo().FindRandomActiveBySex(requestCtx, sexCode)
	if err != nil {
		return "", 0, err
	}
	if poolRow == nil || strings.TrimSpace(poolRow.CallPhone) == "" {
		return "", 0, errors.New("号码池暂无可用号码")
	}
	logger.Infof(ctx, "resolveCallPhoneForRealPhone allocate from pool: real_phone=%s sex=%d call_phone=%s", realPhone, sexCode, strings.TrimSpace(poolRow.CallPhone))

	return strings.TrimSpace(poolRow.CallPhone), sexCode, nil
}

func (s *workbenchService) fetchSexCodeByRealPhone(ctx *gin.Context, requestCtx context.Context, realPhone string, claims *utils.Claims) (int8, error) {
	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return 0, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return 0, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone third-party login failed: email=%s err=%v", email, err)
		return 0, err
	}

	client := milkteaapi.NewClient("", nil)
	customerBody, err := client.GetCustomerInfo(requestCtx, loginBody.Token, milkteaapi.GetCustomerInfoRequest{TradeNo: realPhone})
	if err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone get_customer_info query failed: real_phone=%s err=%v", realPhone, err)
		return 0, err
	}
	if customerBody == nil || len(customerBody.CustomerInfos) == 0 {
		return 0, errors.New("未查询到客户信息")
	}

	sexCN := strings.TrimSpace(customerBody.CustomerInfos[0].CustomerSex)
	return parseSexCode(sexCN)
}

func (s *workbenchService) GetPaymentOrders(ctx *gin.Context, req dto.WorkbenchFindPaymentsRequest, claims *utils.Claims) (*dto.WorkbenchFindPaymentsResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	tradeNo := strings.TrimSpace(req.TradeNo)
	if req.Current <= 0 && req.Page > 0 {
		req.Current = req.Page
	}
	if req.Current <= 0 {
		req.Current = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetPaymentOrders 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetPaymentOrders third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	paymentsBody, err := client.FindPayments(requestCtx, loginBody.Token, milkteaapi.FindPaymentsRequest{
		TradeNo:            tradeNo,
		PolicyholderIDCard: req.PolicyholderIDCard,
		CyclePaymentID:     req.CyclePaymentID,
		Current:            req.Current,
		PageSize:           req.PageSize,
		Total:              req.Total,
	})
	if err != nil {
		logger.Errorf(ctx, "GetPaymentOrders find payments failed: trade_no=%s policyholder_id_card=%v err=%v", tradeNo, req.PolicyholderIDCard, err)
		return nil, err
	}
	if paymentsBody == nil {
		return nil, nil //nolint:nilnil
	}

	page := req.Current
	pageSize := req.PageSize
	total := int64(0)
	if paymentsBody.Pagination != nil {
		if v, ok := paymentsBody.Pagination["current"]; ok {
			page = toInt(v, page)
		}
		if v, ok := paymentsBody.Pagination["pageSize"]; ok {
			pageSize = toInt(v, pageSize)
		}
		if v, ok := paymentsBody.Pagination["total"]; ok {
			total = int64(toInt(v, 0))
		}
	}

	resp := &dto.WorkbenchFindPaymentsResponse{
		List:     paymentsBody.List,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	return resp, nil
}

func (s *workbenchService) InitSessionWithPaymentOrders(ctx *gin.Context, req dto.WorkbenchSessionInitRequest, claims *utils.Claims) (map[string]any, error) {
	mainUniqueID := strings.TrimSpace(req.MainUniqueID)
	customerNumber := strings.TrimSpace(req.CustomerNumber)
	if mainUniqueID == "" {
		return nil, errors.New("mainUniqueId is required")
	}
	if customerNumber == "" {
		return nil, errors.New("customerNumber is required")
	}

	paymentsResp, err := s.GetPaymentOrders(ctx, dto.WorkbenchFindPaymentsRequest{
		TradeNo:  customerNumber,
		Current:  1,
		PageSize: sessionInitPageSize,
	}, claims)
	if err != nil {
		return nil, err
	}

	list := []map[string]any{}
	if paymentsResp != nil && paymentsResp.List != nil {
		list = paymentsResp.List
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	payload, err := json.Marshal(map[string]any{
		"mainUniqueId": mainUniqueID,
		"list":         list,
	})
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(requestCtx, http.MethodPost, sessionInitURL, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	httpClient := httptrace.NewClient("session_init", sessionInitTimeout)
	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("session init http request failed: %w", err)
	}
	defer func() {
		if closeErr := httpResp.Body.Close(); closeErr != nil {
			logger.Errorf(ctx, "InitSessionWithPaymentOrders close response body failed: %v", closeErr)
		}
	}()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}
	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("session init failed: status=%d body=%s", httpResp.StatusCode, string(respBody))
	}

	var resp map[string]any
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &resp); err != nil {
			return nil, err
		}
	}
	if resp == nil {
		resp = map[string]any{}
	}
	return resp, nil
}

func (s *workbenchService) GetInsurancePolicies(ctx *gin.Context, req dto.WorkbenchInsuranceIndexRequest, claims *utils.Claims) (*dto.WorkbenchInsuranceIndexResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	tradeNo := strings.TrimSpace(req.TradeNo)

	if req.Current <= 0 {
		req.Current = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 50
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetInsurancePolicies 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetInsurancePolicies third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	insuranceBody, err := client.InsuranceIndex(requestCtx, loginBody.Token, milkteaapi.InsuranceIndexRequest{
		TradeNo:            tradeNo,
		PolicyholderName:   req.PolicyholderName,
		PolicyholderIDCard: req.PolicyholderIDCard,
		Status:             req.Status,
		Current:            req.Current,
		PageSize:           req.PageSize,
		Total:              req.Total,
	})
	if err != nil {
		logger.Errorf(ctx, "GetInsurancePolicies insurance index failed: trade_no=%s err=%v", tradeNo, err)
		return nil, err
	}
	if insuranceBody == nil {
		return nil, nil //nolint:nilnil
	}

	page := req.Current
	pageSize := req.PageSize
	total := int64(0)
	if insuranceBody.Pagination != nil {
		if v, ok := insuranceBody.Pagination["current"]; ok {
			page = toInt(v, page)
		}
		if v, ok := insuranceBody.Pagination["pageSize"]; ok {
			pageSize = toInt(v, pageSize)
		}
		if v, ok := insuranceBody.Pagination["total"]; ok {
			total = int64(toInt(v, 0))
		}
	}

	resp := &dto.WorkbenchInsuranceIndexResponse{
		List:     insuranceBody.List,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
	return resp, nil
}

func (s *workbenchService) GetIndustryByPhone(ctx *gin.Context, req dto.WorkbenchIndustryQueryRequest, claims *utils.Claims) (*dto.WorkbenchIndustryQueryResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, errors.New("phone is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetIndustryByPhone 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetIndustryByPhone third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	body, err := client.IndustryQuery(requestCtx, loginBody.Token, phone)
	if err != nil {
		logger.Errorf(ctx, "GetIndustryByPhone third-party query failed: phone=%s err=%v", phone, err)
		return nil, err
	}
	if body == nil {
		return nil, nil //nolint:nilnil
	}

	return &dto.WorkbenchIndustryQueryResponse{
		IndustryRiskGrade:     body.IndustryRiskGrade,
		IndCate1:              body.IndCate1,
		IndCate1Name:          body.IndCate1Name,
		IndCate2:              body.IndCate2,
		IndCate2Name:          body.IndCate2Name,
		BusType:               body.BusType,
		BusTypeName:           body.BusTypeName,
		OccupationalRiskGrade: body.OccupationalRiskGrade,
	}, nil
}

func (s *workbenchService) GetCustomerRiskV2(ctx *gin.Context, req dto.WorkbenchIndustryQueryRequest, claims *utils.Claims) (*dto.WorkbenchCustomerRiskV2Response, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, errors.New("phone is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerRiskV2 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerRiskV2 third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	riskBody, err := client.GetCustomerRiskV2(requestCtx, loginBody.Token, phone)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerRiskV2 third-party query failed: phone=%s err=%v", phone, err)
		return nil, err
	}
	if riskBody == nil {
		return nil, nil //nolint:nilnil
	}

	tagCode := strings.TrimSpace(riskBody.TagCode)
	tagName := strings.TrimSpace(riskBody.TagName)
	return &dto.WorkbenchCustomerRiskV2Response{
		CustomerLevel: tagCode,
		TagCode:       tagCode,
		TagName:       tagName,
	}, nil
}

func (s *workbenchService) AddRisk(ctx *gin.Context, req dto.WorkbenchAddRiskRequest, claims *utils.Claims) (*dto.WorkbenchAddRiskResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	mainID := strings.TrimSpace(req.MainID)
	riskType := strings.TrimSpace(req.RiskType)
	if mainID == "" {
		return nil, errors.New("mainId is required")
	}
	if riskType != workbenchRiskTypeRing {
		return nil, fmt.Errorf("unsupported riskType: %s", riskType)
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	phones := make([]string, 0, 4)
	seen := make(map[string]struct{}, 4)
	appendPhone := func(phone string) {
		phone = strings.TrimSpace(phone)
		if !isValidPhone(phone) {
			return
		}
		if _, ok := seen[phone]; ok {
			return
		}
		seen[phone] = struct{}{}
		phones = append(phones, phone)
	}

	readRepo := s.getReadRepo()
	if readRepo != nil {
		taskCall, found, err := readRepo.FindTaskCallByMainUniqueId(requestCtx, mainID)
		if err != nil {
			logger.Errorf(ctx, "AddRisk 查询通话记录失败: main_id=%s err=%v", mainID, err)
			return nil, err
		}
		if found && taskCall != nil {
			appendPhone(taskCall.CustomerPhone)
		} else {
			logger.Infof(ctx, "AddRisk 未找到通话记录: main_id=%s", mainID)
		}
	}

	readAssociationRepo := dao.NewCallPhoneAssociationRepository(database.GetReadDB())
	if readAssociationRepo != nil {
		associations, err := readAssociationRepo.FindActiveByMainID(requestCtx, mainID)
		if err != nil {
			logger.Errorf(ctx, "AddRisk 查询关联手机号失败: main_id=%s err=%v", mainID, err)
			return nil, err
		}
		for _, association := range associations {
			appendPhone(association.ProvidedPhone)
		}
	}

	resp := &dto.WorkbenchAddRiskResponse{
		Phones: phones,
		Count:  len(phones),
	}
	if len(phones) == 0 {
		logger.Infof(ctx, "AddRisk 跳过三方打标: main_id=%s 无有效手机号", mainID)
		return resp, nil
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "AddRisk 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}
	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "AddRisk third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}
	if loginBody == nil || strings.TrimSpace(loginBody.Token) == "" {
		return nil, errors.New("third-party login token is empty")
	}

	payAmountLimit, err := s.getRiskPayAmountLimit(requestCtx)
	logger.Infof(ctx, "AddRisk pay amount limit: dict_key=%s pay_amount_limit=%d", workbenchRiskPayAmountDictKey, payAmountLimit)
	if err != nil {
		logger.Errorf(ctx, "AddRisk query pay amount limit failed: dict_key=%s err=%v", workbenchRiskPayAmountDictKey, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	for _, phone := range phones {
		customerBody, customerErr := client.GetCustomerInfo(requestCtx, strings.TrimSpace(loginBody.Token), milkteaapi.GetCustomerInfoRequest{TradeNo: phone})
		if customerErr != nil {
			logger.Errorf(ctx, "AddRisk third-party get customer info failed: main_id=%s phone=%s err=%v", mainID, phone, customerErr)
			return nil, customerErr
		}
		if customerBody == nil || len(customerBody.CustomerInfos) == 0 {
			logger.Infof(ctx, "AddRisk customer info not found, continue tag flow: main_id=%s phone=%s", mainID, phone)
			continue
		}

		totalPayAmount := customerBody.CustomerInfos[0].TotalPayAmount
		//高价值 执行挽单
		if totalPayAmount >= payAmountLimit {
			logger.Infof(ctx, "AddRisk skip S tag by total_pay_amount: main_id=%s phone=%s total_pay_amount=%d pay_amount_limit=%d", mainID, phone, totalPayAmount, payAmountLimit)
			return resp, nil
		}
	}
	for _, phone := range phones {
		_, err = client.CreateUserRiskTag(requestCtx, strings.TrimSpace(loginBody.Token), milkteaapi.CreateUserRiskTagRequest{
			Phone:     phone,
			TagLevel:  riskTagLevelS,
			TagCode:   workbenchRiskTagCodeCallRing,
			TagName:   workbenchRiskTagNameCallRing,
			TagSource: riskTagSourceSystemEggtart,
			Remark:    mainID,
		})
		if err != nil {
			logger.Errorf(ctx, "AddRisk third-party create risk tag failed: main_id=%s phone=%s err=%v", mainID, phone, err)
			return nil, err
		}
	}

	logger.Infof(ctx, "AddRisk success: main_id=%s phones=%v", mainID, phones)
	return resp, nil
}

func (s *workbenchService) getRiskPayAmountLimit(ctx context.Context) (int64, error) {
	dictData, err := GetDictService().GetDictData(ctx, workbenchRiskPayAmountDictKey, "")
	if err != nil {
		return 0, err
	}
	if dictData == nil || len(dictData.List) == 0 {
		return 0, fmt.Errorf("dict %s is empty", workbenchRiskPayAmountDictKey)
	}

	limit, ok := dictData.List[0].Value.(int)
	if !ok {
		return 0, fmt.Errorf("dict %s value must be int, got %T", workbenchRiskPayAmountDictKey, dictData.List[0].Value)
	}
	if limit < 0 {
		return 0, fmt.Errorf("dict %s value must be >= 0", workbenchRiskPayAmountDictKey)
	}

	return int64(limit), nil
}

//nolint:maintidx
func (s *workbenchService) GetCustomerSMSRecords(ctx *gin.Context, req dto.WorkbenchCustomerSMSRecordRequest, claims *utils.Claims) (*dto.WorkbenchCustomerSMSRecordResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	phone := strings.TrimSpace(req.PhoneNumber)
	if phone == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerSMSRecords 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerSMSRecords third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	smsBody, err := client.CustomerSMSRecord(requestCtx, loginBody.Token, milkteaapi.CustomerSMSRecordRequest{
		PhoneNumber:      phone,
		Page:             req.Page,
		PageSize:         req.PageSize,
		SmsType:          req.SmsType,
		SendStatus:       req.SendStatus,
		BrokerageCompany: req.BrokerageCompany,
	})
	if err != nil {
		logger.Errorf(ctx, "GetCustomerSMSRecords customer sms record failed: phone=%s err=%v", phone, err)
		return nil, err
	}
	if smsBody == nil {
		return nil, nil //nolint:nilnil
	}

	records := make([]dto.WorkbenchCustomerSMSRecordItem, 0, len(smsBody.Records))
	for _, r := range smsBody.Records {
		records = append(records, dto.WorkbenchCustomerSMSRecordItem{
			ID:                r.ID,
			PhoneNumber:       r.PhoneNumber,
			CustomerName:      r.CustomerName,
			RecordType:        r.RecordType,
			SendFormattedTime: r.SendFormattedTime,
			SMSContent:        r.SMSContent,
			TemplateName:      r.TemplateName,
			Sender:            r.Sender,
			SMSSignature:      r.SMSSignature,
			SMSType:           r.SMSType,
			SMSTypeName:       r.SMSTypeName,
			SendStatus:        r.SendStatus,
			SendStatusName:    r.SendStatusName,
			SendPlatform:      r.SendPlatform,
			SendPlatformName:  r.SendPlatformName,
			SendTime:          r.SendTime,
			BusinessScene:     r.BusinessScene,
			BusinessSceneName: r.BusinessSceneName,
			Carrier:           r.Carrier,
			IsRetry:           r.IsRetry,
			ReceiveTime:       r.ReceiveTime,
			SenderTypeCN:      r.SenderTypeCN,
			ReplyTime:         r.ReplyTime,
		})
	}

	resp := &dto.WorkbenchCustomerSMSRecordResponse{
		PhoneNumber: smsBody.PhoneNumber,
		Total:       smsBody.Total,
		SendCount:   smsBody.SendCount,
		ReplyCount:  smsBody.ReplyCount,
		Page:        smsBody.Page,
		PageSize:    smsBody.PageSize,
		TotalPages:  smsBody.TotalPages,
		HasNext:     smsBody.HasNext,
		Records:     records,
	}
	if resp.Page <= 0 {
		resp.Page = req.Page
	}
	if resp.PageSize <= 0 {
		resp.PageSize = req.PageSize
	}
	return resp, nil
}

func (s *workbenchService) SaveInsuranceBlockUser(ctx *gin.Context, req dto.WorkbenchInsuranceBlockUserSaveRequest, claims *utils.Claims) (*dto.WorkbenchInsuranceBlockUserSaveResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	shieldType := strings.TrimSpace(req.ShieldType)
	if shieldType == "" {
		return nil, errors.New("shieldType is required")
	}
	switch shieldType {
	case "phone_number":
		if len(req.PhoneNumber) == 0 {
			return nil, errors.New("phone_number is required")
		}
	case "id_card":
		if len(req.IDCard) == 0 {
			return nil, errors.New("id_card is required")
		}
	default:
		return nil, errors.New("shieldType 仅支持 phone_number/id_card")
	}
	if len(req.BlockTypes) == 0 {
		return nil, errors.New("block_types is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "SaveInsuranceBlockUser 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	username := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
		username = strings.TrimSpace(user.Username)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "SaveInsuranceBlockUser third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	thirdResp, err := client.InsuranceBlockUserSave(requestCtx, loginBody.Token, milkteaapi.InsuranceBlockUserSaveRequest{
		ID:          req.ID,
		ShieldType:  shieldType,
		UserName:    username,
		PhoneNumber: req.PhoneNumber,
		IDCard:      req.IDCard,
		BlockTypes:  req.BlockTypes,
		Remark:      strings.TrimSpace(req.Remark),
		Source:      "eggtart_agent",
		InputMode:   "manual",
	})
	if err != nil {
		logger.Errorf(ctx, "SaveInsuranceBlockUser third-party save failed: shieldType=%s err=%v", shieldType, err)
		return nil, err
	}

	return &dto.WorkbenchInsuranceBlockUserSaveResponse{
		Code:    thirdResp.Code,
		Message: thirdResp.Message,
	}, nil
}

func (s *workbenchService) SaveCallPhoneAssociation(ctx *gin.Context, req dto.WorkbenchCallPhoneAssociationSaveRequest, claims *utils.Claims) (*dto.WorkbenchCallPhoneAssociationSaveResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	incomingPhone := strings.TrimSpace(req.IncomingPhone)
	providedPhone := strings.TrimSpace(req.ProvidedPhone)
	mainID := strings.TrimSpace(req.MainID)
	if incomingPhone == "" {
		return nil, errors.New("incomingPhone is required")
	}
	if providedPhone == "" {
		return nil, errors.New("providedPhone is required")
	}
	if mainID == "" {
		taskCall, exists, err := s.getReadRepo().FindLatestByCustomerPhone(ctx.Request.Context(), incomingPhone)
		if err != nil {
			return nil, err
		}
		if !exists || taskCall == nil || strings.TrimSpace(taskCall.MainID) == "" {
			return nil, errors.New("未找到该进线手机号对应的通话主记录")
		}
		mainID = strings.TrimSpace(taskCall.MainID)
	}

	readRepo := dao.NewCallPhoneAssociationRepository(database.GetReadDB())
	existed, err := readRepo.FindActiveByUniqueKey(ctx.Request.Context(), mainID, incomingPhone, providedPhone)
	if err != nil {
		return nil, err
	}
	if existed != nil {
		return nil, errors.New("该关联记录已存在，不可重复添加")
	}

	repo := s.getAssociationRepo()
	operator := strconv.FormatUint(uint64(claims.UserID), 10)
	row := &model.CallPhoneAssociation{
		MainID:        mainID,
		IncomingPhone: incomingPhone,
		ProvidedPhone: providedPhone,
		CreatedBy:     operator,
		UpdatedBy:     operator,
		IsDeleted:     0,
	}
	if err := repo.Create(ctx.Request.Context(), row); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, errors.New("该关联记录已存在，不可重复添加")
		}
		return nil, err
	}

	return &dto.WorkbenchCallPhoneAssociationSaveResponse{
		ID:            row.ID,
		MainID:        row.MainID,
		IncomingPhone: row.IncomingPhone,
		ProvidedPhone: row.ProvidedPhone,
	}, nil
}

//nolint:maintidx
func (s *workbenchService) UpsertCallPhoneAssociation(ctx *gin.Context, req dto.WorkbenchCallPhoneAssociationUpsertRequest, claims *utils.Claims) (*dto.WorkbenchCallPhoneAssociationUpsertResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	req.MainID = strings.TrimSpace(req.MainID)
	req.IncomingPhone = strings.TrimSpace(req.IncomingPhone)
	if err := s.rejectIncomingPhonesWithPolicy(ctx, req, claims); err != nil {
		return nil, err
	}
	repo := s.getAssociationRepo()
	readRepo := dao.NewCallPhoneAssociationRepository(database.GetReadDB())
	operator := strconv.FormatUint(uint64(claims.UserID), 10)
	nonMobileScopedUpsert := req.MainID != "" && req.IncomingPhone != "" && !isMobilePhone(req.IncomingPhone)
	if len(req.List) == 0 {
		if req.MainID == "" && req.IncomingPhone == "" {
			return nil, errors.New("list is empty, mainId or incomingPhone is required")
		}

		if req.MainID != "" && req.IncomingPhone != "" && !isMobilePhone(req.IncomingPhone) {
			rowsByMainID, err := readRepo.FindActiveByMainID(ctx.Request.Context(), req.MainID)
			if err != nil {
				return nil, err
			}
			if len(rowsByMainID) == 0 {
				return &dto.WorkbenchCallPhoneAssociationUpsertResponse{List: []dto.WorkbenchCallPhoneAssociationUpsertResult{}, DeletedCount: 0}, nil
			}
			ids := make([]uint64, 0, len(rowsByMainID))
			for _, row := range rowsByMainID {
				ids = append(ids, row.ID)
			}
			if err = repo.SoftDeleteByIDs(ctx.Request.Context(), ids, operator); err != nil {
				return nil, err
			}
			return &dto.WorkbenchCallPhoneAssociationUpsertResponse{List: []dto.WorkbenchCallPhoneAssociationUpsertResult{}, DeletedCount: len(ids)}, nil
		}

		rows, err := readRepo.FindActiveByMainID(ctx.Request.Context(), req.MainID)
		if err != nil {
			return nil, err
		}
		if req.MainID == "" {
			rows, err = readRepo.FindActiveByIncomingPhone(ctx.Request.Context(), req.IncomingPhone)
			if err != nil {
				return nil, err
			}
		} else if req.IncomingPhone != "" {
			filtered := make([]model.CallPhoneAssociation, 0, len(rows))
			for _, row := range rows {
				if strings.TrimSpace(row.IncomingPhone) == req.IncomingPhone {
					filtered = append(filtered, row)
				}
			}
			rows = filtered
		}

		ids := make([]uint64, 0, len(rows))
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		if err = repo.SoftDeleteByIDs(ctx.Request.Context(), ids, operator); err != nil {
			return nil, err
		}
		return &dto.WorkbenchCallPhoneAssociationUpsertResponse{List: []dto.WorkbenchCallPhoneAssociationUpsertResult{}, DeletedCount: len(ids)}, nil
	}

	results := make([]dto.WorkbenchCallPhoneAssociationUpsertResult, 0, len(req.List))
	deletedCount := 0
	incomingScopedReplace := isMobilePhone(req.IncomingPhone)
	const (
		sharedIncomingInitCap = 2
		providedInitCap       = 4
	)
	type mainGroup struct {
		incoming *dto.WorkbenchCallPhoneAssociationUpsertItem
		provided []dto.WorkbenchCallPhoneAssociationUpsertItem
	}
	mainGroups := make(map[string]*mainGroup, len(req.List))
	sharedIncoming := make(map[string]dto.WorkbenchCallPhoneAssociationUpsertItem, sharedIncomingInitCap)
	if req.IncomingPhone != "" {
		// Support first-time insert where request only carries provided_phone items.
		sharedIncoming[req.IncomingPhone] = dto.WorkbenchCallPhoneAssociationUpsertItem{
			MainID:           req.MainID,
			Phone:            req.IncomingPhone,
			PhoneSource:      phoneSourceIncoming,
			IsPrimaryContact: 0,
			ContactDesc:      "",
		}
	}

	for i := range req.List {
		raw := req.List[i]
		mainID := strings.TrimSpace(raw.MainID)
		if mainID == "" {
			mainID = req.MainID
		}
		phone := strings.TrimSpace(raw.Phone)
		source := normalizePhoneSource(raw.PhoneSource)
		isPrimary := raw.IsPrimaryContact
		desc := strings.TrimSpace(raw.ContactDesc)

		if nonMobileScopedUpsert {
			mainID = req.MainID
		}

		if mainID == "" {
			return nil, errors.New("mainId is required")
		}
		if phone == "" {
			return nil, errors.New("phone is required")
		}
		if source == "" {
			return nil, errors.New("phoneSource must be incoming_phone or provided_phone")
		}
		if isPrimary != 0 && isPrimary != 1 {
			return nil, errors.New("isPrimaryContact must be 0 or 1")
		}

		if mainGroups[mainID] == nil {
			mainGroups[mainID] = &mainGroup{provided: make([]dto.WorkbenchCallPhoneAssociationUpsertItem, 0, providedInitCap)}
		}
		item := dto.WorkbenchCallPhoneAssociationUpsertItem{
			MainID:           mainID,
			Phone:            phone,
			PhoneSource:      source,
			IsPrimaryContact: isPrimary,
			ContactDesc:      desc,
		}
		if source == phoneSourceIncoming {
			if nonMobileScopedUpsert {
				phone = req.IncomingPhone
			}
			item.Phone = phone
			mainGroups[mainID].incoming = &item
			sharedIncoming[item.Phone] = item
			continue
		}
		mainGroups[mainID].provided = append(mainGroups[mainID].provided, item)
	}

	for mainID, group := range mainGroups {
		existingRows, err := readRepo.FindActiveByMainID(ctx.Request.Context(), mainID)
		if err != nil {
			return nil, err
		}

		if group.incoming == nil {
			if nonMobileScopedUpsert && mainID == req.MainID {
				group.incoming = &dto.WorkbenchCallPhoneAssociationUpsertItem{
					MainID:           req.MainID,
					Phone:            req.IncomingPhone,
					PhoneSource:      phoneSourceIncoming,
					IsPrimaryContact: 0,
					ContactDesc:      "",
				}
			}
		}

		if group.incoming == nil {
			if len(existingRows) > 0 {
				row := existingRows[0]
				group.incoming = &dto.WorkbenchCallPhoneAssociationUpsertItem{
					MainID:           mainID,
					Phone:            strings.TrimSpace(row.IncomingPhone),
					PhoneSource:      phoneSourceIncoming,
					IsPrimaryContact: row.IncomingIsPrimaryContact,
					ContactDesc:      strings.TrimSpace(row.IncomingContactDesc),
				}
				// If incoming was deduplicated in request, inherit updated metadata from the shared incoming item.
				if inherited, ok := sharedIncoming[group.incoming.Phone]; ok {
					group.incoming.IsPrimaryContact = inherited.IsPrimaryContact
					group.incoming.ContactDesc = strings.TrimSpace(inherited.ContactDesc)
				}
			}
		}
		if group.incoming == nil && len(sharedIncoming) == 1 {
			for _, item := range sharedIncoming {
				copyItem := item
				copyItem.MainID = mainID
				group.incoming = &copyItem
			}
		}
		if group.incoming == nil || strings.TrimSpace(group.incoming.Phone) == "" {
			return nil, errors.New("incoming_phone is required for each mainId, unless it can be inherited from existing data or a single shared incoming_phone in request")
		}
		if nonMobileScopedUpsert && mainID == req.MainID {
			group.incoming.Phone = req.IncomingPhone
		}

		incoming := group.incoming
		keptProvidedPhones := make(map[string]struct{}, len(group.provided))
		for _, provided := range group.provided {
			keptProvidedPhones[provided.Phone] = struct{}{}
			updates := map[string]any{
				"incoming_phone":              incoming.Phone,
				"incoming_is_primary_contact": incoming.IsPrimaryContact,
				"incoming_contact_desc":       incoming.ContactDesc,
				"provided_is_primary_contact": provided.IsPrimaryContact,
				"provided_contact_desc":       provided.ContactDesc,
				"updated_by":                  operator,
			}
			affected, updateErr := repo.UpdateProvidedByMainIDAndPhone(ctx.Request.Context(), mainID, provided.Phone, updates)
			if updateErr != nil {
				return nil, updateErr
			}
			operation := "updated"
			if affected == 0 {
				row := &model.CallPhoneAssociation{
					MainID:                   mainID,
					IncomingPhone:            incoming.Phone,
					IncomingIsPrimaryContact: incoming.IsPrimaryContact,
					IncomingContactDesc:      incoming.ContactDesc,
					ProvidedPhone:            provided.Phone,
					ProvidedIsPrimaryContact: provided.IsPrimaryContact,
					ProvidedContactDesc:      provided.ContactDesc,
					CreatedBy:                operator,
					UpdatedBy:                operator,
					IsDeleted:                0,
				}
				if createErr := repo.Create(ctx.Request.Context(), row); createErr != nil {
					return nil, createErr
				}
				operation = "created"
			}

			results = append(results, dto.WorkbenchCallPhoneAssociationUpsertResult{
				MainID:           mainID,
				Phone:            provided.Phone,
				PhoneSource:      phoneSourceProvided,
				IsPrimaryContact: provided.IsPrimaryContact,
				ContactDesc:      provided.ContactDesc,
				Operation:        operation,
			})
		}

		incomingUpdates := map[string]any{
			"incoming_phone":              incoming.Phone,
			"incoming_is_primary_contact": incoming.IsPrimaryContact,
			"incoming_contact_desc":       incoming.ContactDesc,
			"updated_by":                  operator,
		}
		if _, err = repo.UpdateIncomingByMainIDAndPhone(ctx.Request.Context(), mainID, incoming.Phone, incomingUpdates); err != nil {
			return nil, err
		}

		deleteIDs := make([]uint64, 0)
		for _, row := range existingRows {
			p := strings.TrimSpace(row.ProvidedPhone)
			if p == "" {
				continue
			}
			if _, keep := keptProvidedPhones[p]; keep {
				continue
			}
			deleteIDs = append(deleteIDs, row.ID)
		}
		if err = repo.SoftDeleteByIDs(ctx.Request.Context(), deleteIDs, operator); err != nil {
			return nil, err
		}
		deletedCount += len(deleteIDs)

		results = append(results, dto.WorkbenchCallPhoneAssociationUpsertResult{
			MainID:           mainID,
			Phone:            incoming.Phone,
			PhoneSource:      phoneSourceIncoming,
			IsPrimaryContact: incoming.IsPrimaryContact,
			ContactDesc:      incoming.ContactDesc,
			Operation:        "updated",
		})
	}

	if incomingScopedReplace && req.IncomingPhone != "" {
		keepProvidedByMain := make(map[string]map[string]struct{}, len(mainGroups))
		for mainID, group := range mainGroups {
			set := make(map[string]struct{}, len(group.provided))
			for _, item := range group.provided {
				phone := strings.TrimSpace(item.Phone)
				if phone == "" {
					continue
				}
				set[phone] = struct{}{}
			}
			keepProvidedByMain[mainID] = set
		}

		rowsByIncoming, err := readRepo.FindActiveByIncomingPhone(ctx.Request.Context(), req.IncomingPhone)
		if err != nil {
			return nil, err
		}
		incomingDeleteIDs := collectIncomingScopeDeleteIDs(rowsByIncoming, keepProvidedByMain)
		if err = repo.SoftDeleteByIDs(ctx.Request.Context(), incomingDeleteIDs, operator); err != nil {
			return nil, err
		}
		deletedCount += len(incomingDeleteIDs)
	}

	return &dto.WorkbenchCallPhoneAssociationUpsertResponse{List: results, DeletedCount: deletedCount}, nil
}

func (s *workbenchService) rejectIncomingPhonesWithPolicy(ctx *gin.Context, req dto.WorkbenchCallPhoneAssociationUpsertRequest, claims *utils.Claims) error {
	phone := strings.TrimSpace(req.IncomingPhone)
	if phone == "" {
		return nil
	}

	resp, err := s.GetInsurancePolicies(ctx, dto.WorkbenchInsuranceIndexRequest{
		TradeNo:  phone,
		Current:  1,
		PageSize: 1,
	}, claims)
	if err != nil {
		return err
	}
	if resp != nil && (resp.Total > 0 || len(resp.List) > 0) {
		return errors.New(incomingPhoneHasPolicyError)
	}

	return nil
}

func collectIncomingScopeDeleteIDs(rows []model.CallPhoneAssociation, keepProvidedByMain map[string]map[string]struct{}) []uint64 {
	deleteIDs := make([]uint64, 0)
	for _, row := range rows {
		mainID := strings.TrimSpace(row.MainID)
		providedPhone := strings.TrimSpace(row.ProvidedPhone)
		keptByMain, ok := keepProvidedByMain[mainID]
		if !ok {
			deleteIDs = append(deleteIDs, row.ID)
			continue
		}
		if _, keep := keptByMain[providedPhone]; !keep {
			deleteIDs = append(deleteIDs, row.ID)
		}
	}
	return deleteIDs
}

func normalizePhoneSource(source string) string {
	source = strings.TrimSpace(source)
	if source == phoneSourceIncoming || source == phoneSourceProvided {
		return source
	}
	return ""
}

// isMobilePhone 校验中国大陆常见手机号（11位，1开头，第二位3-9）。
//
//nolint:mnd
func isMobilePhone(s string) bool {
	if len(s) != 11 {
		return false
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return s[0] == '1' && s[1] >= '3' && s[1] <= '9'
}

func (s *workbenchService) QueryCallPhoneAssociation(ctx *gin.Context, req dto.WorkbenchCallPhoneAssociationQueryRequest, claims *utils.Claims) (*dto.WorkbenchCallPhoneAssociationQueryResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	mainID := strings.TrimSpace(req.MainID)
	incomingPhone := strings.TrimSpace(req.IncomingPhone)
	//repo := s.getAssociationRepo()
	readAssociationRepo := dao.NewCallPhoneAssociationRepository(database.GetReadDB())

	result := &dto.WorkbenchCallPhoneAssociationQueryResponse{
		ProvidedPhones: []string{},
		MatchBy:        matchByNone,
	}

	if isMobilePhone(incomingPhone) {
		rows, err := readAssociationRepo.FindActiveByIncomingPhone(ctx.Request.Context(), incomingPhone)
		if err != nil {
			return nil, err
		}
		result.ProvidedPhones = dedupPhonesFromAssociationRows(incomingPhone, rows)
		//result.ProvidedPhones = filterProvidedPhones(result.ProvidedPhones)
		if len(result.ProvidedPhones) > 0 {
			result.MatchBy = "incomingPhone"
		} else {
			result.MatchBy = matchByNone
		}
		return result, nil
	}

	rows, err := readAssociationRepo.FindActiveByMainID(ctx.Request.Context(), mainID)
	if err != nil {
		return nil, err
	}
	result.ProvidedPhones = dedupIncomingPhonesFromAssociationRows(rows)
	//result.ProvidedPhones = filterProvidedPhones(result.ProvidedPhones)
	if len(result.ProvidedPhones) > 0 {
		result.MatchBy = "mainId"
	} else {
		result.MatchBy = matchByNone
	}
	return result, nil
}

//nolint:maintidx
func (s *workbenchService) QueryCallPhoneAssociationAll(ctx *gin.Context, req dto.WorkbenchCallPhoneAssociationQueryRequest, claims *utils.Claims) (*dto.WorkbenchCallPhoneAssociationQueryAllResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	mainID := strings.TrimSpace(req.MainID)
	incomingPhone := strings.TrimSpace(req.IncomingPhone)
	//repo := s.getAssociationRepo()
	readAssociationRepo := dao.NewCallPhoneAssociationRepository(database.GetReadDB())

	result := &dto.WorkbenchCallPhoneAssociationQueryAllResponse{
		List:    []dto.WorkbenchCallPhoneAssociationQueryAllItem{},
		Records: []dto.WorkbenchCallPhoneAssociationQueryAllRecord{},
		MatchBy: matchByNone,
	}

	var (
		rows []model.CallPhoneAssociation
		err  error
	)
	if isMobilePhone(incomingPhone) {
		rows, err = readAssociationRepo.FindActiveByIncomingPhone(ctx.Request.Context(), incomingPhone)
		if err != nil {
			return nil, err
		}
		if len(rows) > 0 {
			result.MatchBy = "incomingPhone"
		}
	} else {
		rows, err = readAssociationRepo.FindActiveByMainID(ctx.Request.Context(), mainID)
		if err != nil {
			return nil, err
		}
		if len(rows) > 0 {
			result.MatchBy = "mainId"
		}
	}

	for _, row := range rows {
		result.Records = append(result.Records, dto.WorkbenchCallPhoneAssociationQueryAllRecord{
			ID:                       row.ID,
			MainID:                   row.MainID,
			IncomingPhone:            row.IncomingPhone,
			IncomingIsPrimaryContact: row.IncomingIsPrimaryContact,
			IncomingContactDesc:      row.IncomingContactDesc,
			ProvidedPhone:            row.ProvidedPhone,
			ProvidedIsPrimaryContact: row.ProvidedIsPrimaryContact,
			ProvidedContactDesc:      row.ProvidedContactDesc,
		})
	}

	type phoneEditable struct {
		mainID      string
		latestID    uint64
		phoneSource string
		isPrimary   int8
		contactDesc string
	}
	const phonesPerAssociationRow = 2
	phoneMap := make(map[string]phoneEditable, len(rows)*phonesPerAssociationRow)
	order := make([]string, 0, len(rows)*phonesPerAssociationRow)
	mergePhone := func(phone, rowMainID string, rowID uint64, isPrimary int8, desc, source string) {
		phone = strings.TrimSpace(phone)
		if phone == "" {
			return
		}
		if !isMobilePhone(phone) {
			return
		}
		rowMainID = strings.TrimSpace(rowMainID)
		desc = strings.TrimSpace(desc)
		source = strings.TrimSpace(source)
		current, exists := phoneMap[phone]
		if !exists {
			phoneMap[phone] = phoneEditable{mainID: rowMainID, latestID: rowID, phoneSource: source, isPrimary: isPrimary, contactDesc: desc}
			order = append(order, phone)
			return
		}
		if rowID > current.latestID {
			current.latestID = rowID
			if source != "" {
				current.phoneSource = source
			}
			if rowMainID != "" {
				current.mainID = rowMainID
			}
		}
		if isPrimary == 1 {
			current.isPrimary = 1
		}
		if current.contactDesc == "" && desc != "" {
			current.contactDesc = desc
		}
		phoneMap[phone] = current
	}

	for _, row := range rows {
		mergePhone(row.IncomingPhone, row.MainID, row.ID, row.IncomingIsPrimaryContact, row.IncomingContactDesc, "incoming_phone")
		mergePhone(row.ProvidedPhone, row.MainID, row.ID, row.ProvidedIsPrimaryContact, row.ProvidedContactDesc, "provided_phone")
	}
	primaryFirst := make([]dto.WorkbenchCallPhoneAssociationQueryAllItem, 0, len(order))
	nonPrimary := make([]dto.WorkbenchCallPhoneAssociationQueryAllItem, 0, len(order))
	for _, phone := range order {
		v := phoneMap[phone]
		item := dto.WorkbenchCallPhoneAssociationQueryAllItem{
			MainID:           v.mainID,
			Phone:            phone,
			PhoneSource:      v.phoneSource,
			IsPrimaryContact: v.isPrimary,
			ContactDesc:      v.contactDesc,
		}
		if v.isPrimary == 1 {
			primaryFirst = append(primaryFirst, item)
			continue
		}
		nonPrimary = append(nonPrimary, item)
	}
	result.List = append(result.List, primaryFirst...)
	result.List = append(result.List, nonPrimary...)
	if len(result.List) == 0 {
		result.MatchBy = matchByNone
	}

	return result, nil
}

//nolint:mnd
func dedupIncomingPhonesFromAssociationRows(rows []model.CallPhoneAssociation) []string {
	seen := make(map[string]struct{}, len(rows)*2)
	out := make([]string, 0, len(rows)*2)
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	for _, r := range rows {
		add(r.IncomingPhone)
		add(r.ProvidedPhone)
	}
	return out
}

//nolint:maintidx
func (s *workbenchService) GetCallHistoryByParam(ctx *gin.Context, req dto.WorkbenchCallHistoryRequest) ([]dto.WorkbenchCallHistoryItem, int64, error) {
	//associationRepo := s.getAssociationRepo()
	readAssociationRepo := dao.NewCallPhoneAssociationRepository(database.GetReadDB())

	paramNum := strings.TrimSpace(req.ParamNum)
	mainID := strings.TrimSpace(req.MainID)
	logger.Infof(ctx, "GetCallHistoryByParam start: paramNum=%s mainId=%s page=%d pageSize=%d", paramNum, mainID, req.Page, req.PageSize)
	if paramNum == "" && mainID == "" {
		return []dto.WorkbenchCallHistoryItem{}, 0, errors.New("paramNum or mainId is required")
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}
	readCallRepo := s.getReadRepo()

	var phones []string
	useMainID := false
	if isLikelyPhone(paramNum) {
		logger.Infof(ctx, "GetCallHistoryByParam branch=phone paramNum=%s", paramNum)
		// paramNum 为手机号：按 incoming_phone 查所有关联，并将 incoming/provided 一并去重后查询
		rows, err := readAssociationRepo.FindActiveByIncomingPhone(requestCtx, paramNum)
		if err != nil {
			return nil, 0, err
		}
		// 注意：这里不能直接用 rows 了，因为还要加上 provided_phone 查到的关联，最终要对两者的 incoming_phone 和 provided_phone 一起去重后查询通话记录
		providedRows, err := readAssociationRepo.FindActiveByProvidedPhone(requestCtx, paramNum)
		if err != nil {
			return nil, 0, err
		}
		rows = append(rows, providedRows...)
		phones = dedupPhonesFromAssociationRows(paramNum, rows)
		if mainID != "" {
			useMainID = true
		}
	} else {
		logger.Infof(ctx, "GetCallHistoryByParam branch=mainId mainId=%s", mainID)
		if mainID == "" {
			return []dto.WorkbenchCallHistoryItem{}, 0, errors.New("mainId is required when paramNum is not a phone number")
		}
		rows, err := readAssociationRepo.FindActiveByMainID(requestCtx, mainID)
		if err != nil {
			return nil, 0, err
		}
		phones = dedupPhonesFromAssociationRows("", rows)
		useMainID = true
	}

	if len(phones) == 0 {
		if mainID == "" {
			logger.Infof(ctx, "GetCallHistoryByParam empty phones: paramNum=%s mainId=%s", paramNum, mainID)
			return []dto.WorkbenchCallHistoryItem{}, 0, nil
		}
		logger.Infof(ctx, "GetCallHistoryByParam empty phones, fallback mainId: paramNum=%s mainId=%s", paramNum, mainID)
		useMainID = true
	}
	// 仅保留正常手机号（11位，1开头，第二位3-9）。
	phones = filterValidMobilePhones(phones)
	if len(phones) == 0 {
		if mainID == "" {
			logger.Infof(ctx, "GetCallHistoryByParam no valid phones after filter: paramNum=%s mainId=%s", paramNum, mainID)
			return []dto.WorkbenchCallHistoryItem{}, 0, nil
		}
		logger.Infof(ctx, "GetCallHistoryByParam no valid phones after filter, fallback mainId: paramNum=%s mainId=%s", paramNum, mainID)
		useMainID = true
	}

	var calls []model.TaskCall
	var total int64
	var err error
	if useMainID {
		calls, total, err = readCallRepo.FindCallsByPhonesWithMainID(requestCtx, phones, mainID, req.Page, req.PageSize)
	} else {
		calls, total, err = readCallRepo.FindCallsByPhones(requestCtx, phones, req.Page, req.PageSize)
	}
	if err != nil {
		return nil, 0, err
	}
	if total == 0 || len(calls) == 0 {
		return []dto.WorkbenchCallHistoryItem{}, 0, nil
	}

	// FindCallsByPhones* 仅查 t_task_call；坐席昵称改为在 service 层批量查询 users 后回填。
	nicknameBySeatID := make(map[string]string, len(calls))
	userIDSet := make(map[uint]struct{}, len(calls))
	for _, c := range calls {
		seatID := strings.TrimSpace(c.SeatId)
		if seatID == "" {
			continue
		}
		parsed, parseErr := strconv.ParseUint(seatID, 10, 64)
		if parseErr != nil || parsed == 0 {
			continue
		}
		userIDSet[uint(parsed)] = struct{}{}
	}
	if len(userIDSet) > 0 {
		userIDs := make([]uint, 0, len(userIDSet))
		for id := range userIDSet {
			userIDs = append(userIDs, id)
		}
		nicknameByUserID, findErr := dao.NewUserRepository(database.GetReadDB()).FindNicknamesByIDs(requestCtx, userIDs)
		if findErr != nil {
			logger.Errorf(ctx, "GetCallHistoryByParam batch query users failed: err=%v", findErr)
		} else {
			for id, nickname := range nicknameByUserID {
				nickname = strings.TrimSpace(nickname)
				if nickname == "" {
					continue
				}
				nicknameBySeatID[strconv.FormatUint(uint64(id), 10)] = nickname
			}
		}
	}

	summaryRepo := dao.NewTaskCallServiceSummaryRepository(database.GetReadDB())
	type summaryDisplay struct {
		TemplateName string
		Remark       string
	}
	mainIDs := make([]string, 0, len(calls))
	mainIDSeen := make(map[string]struct{}, len(calls))
	for _, c := range calls {
		mid := strings.TrimSpace(c.MainID)
		if mid == "" {
			continue
		}
		if _, ok := mainIDSeen[mid]; ok {
			continue
		}
		mainIDSeen[mid] = struct{}{}
		mainIDs = append(mainIDs, mid)
	}

	summaryDisplayByMainID := make(map[string]summaryDisplay, len(mainIDs))
	if len(mainIDs) > 0 {
		summaryRows, qErr := summaryRepo.ListHistorySummaryDisplayByMainIDs(requestCtx, mainIDs)
		if qErr != nil {
			logger.Errorf(ctx, "GetCallHistoryByParam query summary/template failed: err=%v", qErr)
		} else {
			for _, row := range summaryRows {
				mid := strings.TrimSpace(row.MainID)
				if mid == "" {
					continue
				}
				if _, exists := summaryDisplayByMainID[mid]; exists {
					continue
				}
				templateName := strings.TrimSpace(row.TemplateName)
				if templateName == "" {
					templateName = "-"
				}
				remark := strings.TrimSpace(row.Remark)
				if remark == "" {
					remark = "-"
				}
				summaryDisplayByMainID[mid] = summaryDisplay{
					TemplateName: templateName,
					Remark:       remark,
				}
			}
		}
	}

	items := make([]dto.WorkbenchCallHistoryItem, 0, len(calls))
	recordURLCache := make(map[string]string)
	for _, c := range calls {
		callTime := "-"
		if c.CallStartTime != nil {
			callTime = c.CallStartTime.In(time.Local).Format("2006-01-02 15:04:05")
		}

		incomingPhone := "-"
		if strings.TrimSpace(c.CallerPhone) != "" {
			incomingPhone = c.CallerPhone
		}

		answerSeat := "-"
		if nickname := nicknameBySeatID[strings.TrimSpace(c.SeatId)]; nickname != "" {
			answerSeat = nickname
		} else if strings.TrimSpace(c.SeatName) != "" {
			answerSeat = strings.TrimSpace(c.SeatName)
		}

		map3URL := strings.TrimSpace(c.RecordingURL)
		mainID := strings.TrimSpace(c.MainID)
		fetchedFromClink := false
		if mainID != "" && c.CallStatus == 2 {
			if map3URL == "" {
				if cached, ok := recordURLCache[mainID]; ok {
					map3URL = cached
				} else {
					url, recErr := utils.GetRecordFileURLByMainID(requestCtx, mainID)
					fetchedFromClink = true
					if recErr != nil {
						logger.Errorf(ctx, "GetCallHistoryByParam get record url failed: mainID=%s err=%v", mainID, recErr)
						recordURLCache[mainID] = ""
					} else {
						map3URL = strings.TrimSpace(url)
						recordURLCache[mainID] = map3URL
					}
				}

				// 仅当库内无录音URL且本次实际调用了clink并取到非空URL时，才异步上传OSS并回写。
				if fetchedFromClink && map3URL != "" {
					fileName := buildRecordingFileNameFromCall(c)
					go s.uploadRecordToOSSAndBackfill(mainID, map3URL, fileName)
				}
			}
		}

		trunkNumber := "-"
		if strings.TrimSpace(c.TrunkNumber) != "" {
			trunkNumber = c.TrunkNumber
		}

		summaryTemplateName := "-"
		summaryRemark := "-"
		if d, ok := summaryDisplayByMainID[strings.TrimSpace(c.MainID)]; ok {
			summaryTemplateName = d.TemplateName
			summaryRemark = d.Remark
		}

		items = append(items, dto.WorkbenchCallHistoryItem{
			CallTypeName:         enum.CallType(c.CallType).String(),
			CallType:             c.CallType,
			CallTime:             callTime,
			CallDuration:         c.ConnectDuration,
			AnswerStatus:         answerStatusName(c.CallStatus),
			IncomingPhone:        incomingPhone,
			AnswerSeat:           answerSeat,
			TransferSeat:         "-",
			CustomerPhone:        c.CustomerPhone,
			CallID:               c.CallID,
			MainID:               c.MainID,
			Map3Url:              map3URL,
			SummaryClassifyNames: "-",
			SummaryTemplateName:  summaryTemplateName,
			Remark:               summaryRemark,
			TrunkNumber:          trunkNumber,
		})
	}

	return items, total, nil
}

func (s *workbenchService) uploadRecordToOSSAndBackfill(mainID, recordURL, fileName string) {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf(nil, "GetCallHistoryByParam async upload to OSS panic: mainID=%s err=%v", mainID, r)
		}
	}()

	resp, err := http.Get(recordURL)
	if err != nil {
		logger.Errorf(nil, "GetCallHistoryByParam download record failed: mainID=%s err=%v", mainID, err)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		logger.Errorf(nil, "GetCallHistoryByParam download record failed: mainID=%s status=%d", mainID, resp.StatusCode)
		return
	}

	dataBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Errorf(nil, "GetCallHistoryByParam read record body failed: mainID=%s err=%v", mainID, err)
		return
	}

	ossClient := oss.GetClient()
	if ossClient == nil {
		logger.Errorf(nil, "GetCallHistoryByParam OSS client is nil: mainID=%s", mainID)
		return
	}

	var mainIDUint uint64
	if id, parseErr := strconv.ParseUint(mainID, 10, 64); parseErr == nil {
		mainIDUint = id
	}

	if strings.TrimSpace(fileName) == "" {
		fileName = mainID + ".mp3"
	}
	ossURL, _, err := ossClient.UploadRecordingFromBytes(dataBytes, FILENAME, fileName, mainIDUint)
	if err != nil {
		logger.Errorf(nil, "GetCallHistoryByParam upload record to OSS failed: mainID=%s err=%v", mainID, err)
		return
	}

	_, _ = s.getRepo().UpdateTaskCall(context.Background(), mainID, map[string]interface{}{
		"recording_url":   ossURL,
		"has_oss_storage": 1,
	})
}

func buildRecordingFileNameFromCall(c model.TaskCall) string {
	phone := strings.TrimSpace(c.CustomerPhone)
	if phone == "" {
		phone = strings.TrimSpace(c.CallerPhone)
	}
	if phone == "" {
		phone = UNKNOW
	}

	callTime := time.Now().Format("200601021504")
	if c.CallStartTime != nil {
		callTime = c.CallStartTime.Format("200601021504")
	}

	seatName := strings.TrimSpace(c.SeatCode)
	if seatName == "" {
		seatName = UNKNOW
	}
	logger.Infof(nil, "GetCallHistoryByParam build recording file name: mainID=%s phone=%s callTime=%s seatName=%s", c.MainID, phone, callTime, seatName)

	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_", " ", "_")
	phone = replacer.Replace(phone)
	seatName = replacer.Replace(seatName)

	return fmt.Sprintf("%s-%s-%s", phone, callTime, seatName)
}

func dedupPhonesFromAssociationRows(seedIncoming string, rows []model.CallPhoneAssociation) []string {
	seen := make(map[string]struct{}, len(rows)*2+1)
	out := make([]string, 0, len(rows)*2+1)

	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}

	add(seedIncoming)
	for _, r := range rows {
		add(r.IncomingPhone)
		add(r.ProvidedPhone)
	}
	return out
}

func filterValidMobilePhones(phones []string) []string {
	seen := make(map[string]struct{}, len(phones))
	out := make([]string, 0, len(phones))
	for _, p := range phones {
		p = strings.TrimSpace(p)
		if p == "" || !isMobilePhone(p) {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

// humanizeCallTime 格式化通话时间：
// - 当天：返回 "HH:MM"
// - 同月：返回 "N天前 HH:MM"
// - 不同月（或不同年）：返回 "M月 HH:MM"
//
//nolint:mnd
func humanizeCallTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	call := t.In(time.Local)
	now := time.Now()
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	callDate := time.Date(call.Year(), call.Month(), call.Day(), 0, 0, 0, 0, time.Local)
	days := int(nowDate.Sub(callDate).Hours() / 24)
	timePart := call.Format("15:04")
	if days == 0 {
		return timePart
	}
	if now.Month() != call.Month() || now.Year() != call.Year() {
		return fmt.Sprintf("%d月 %s", int(call.Month()), timePart)
	}
	if days > 0 {
		return fmt.Sprintf("%d天前 %s", days, timePart)
	}
	return timePart
}

func toInt(v any, def int) int {
	switch n := v.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float32:
		return int(n)
	case float64:
		return int(n)
	default:
		return def
	}
}

func isLikelyPhone(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	return isMobilePhone(s)
}

//nolint:mnd // 包含通话状态常量
func answerStatusName(status int) string {
	switch status {
	case 2:
		return "双方已接听"
	case 1:
		return "未接通"
	case 3:
		return "通话中"
	default:
		return "未知"
	}
}

//nolint:unused,mnd
func formatSecondsToHHMMSS(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

//nolint:unused
func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, bool:
		return fmt.Sprintf("%v", t)
	default:
		return ""
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (s *workbenchService) GetSMSQuerySign(ctx *gin.Context, req dto.WorkbenchSMSQuerySignRequest, claims *utils.Claims) (*dto.WorkbenchSMSQuerySignResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	if strings.TrimSpace(req.ProductNo) == "" {
		return nil, errors.New("product_no is required")
	}
	if req.PayScene <= 0 {
		return nil, errors.New("pay_scene is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetSMSQuerySign 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetSMSQuerySign third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	body, err := client.QuerySign(requestCtx, loginBody.Token, milkteaapi.QuerySignRequest{
		ProductNo: strings.TrimSpace(req.ProductNo),
		PayScene:  req.PayScene,
	})
	if err != nil {
		logger.Errorf(ctx, "GetSMSQuerySign third-party query sign failed: product_no=%s pay_scene=%d err=%v", req.ProductNo, req.PayScene, err)
		return nil, err
	}
	if body == nil {
		return &dto.WorkbenchSMSQuerySignResponse{Signature: ""}, nil
	}

	return &dto.WorkbenchSMSQuerySignResponse{Signature: body.Signature}, nil
}

func (s *workbenchService) GetSMSSignOptions(ctx *gin.Context, req dto.WorkbenchSMSSignOptionsRequest, claims *utils.Claims) (*dto.WorkbenchSMSSignOptionsResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	req.Platform = strings.TrimSpace(req.Platform)
	if req.Platform == "" {
		return nil, errors.New("platform is required")
	}
	if req.ProductTag <= 0 {
		return nil, errors.New("product_tag is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetSMSSignOptions 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetSMSSignOptions third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	items, err := client.SMSignOptions(requestCtx, loginBody.Token, milkteaapi.SMSignOptionsRequest{
		Platform:   req.Platform,
		ProductTag: req.ProductTag,
	})
	if err != nil {
		logger.Errorf(ctx, "GetSMSSignOptions third-party options failed: platform=%s product_tag=%d err=%v", req.Platform, req.ProductTag, err)
		return nil, err
	}

	resp := &dto.WorkbenchSMSSignOptionsResponse{Options: make([]dto.WorkbenchSMSSignOptionItem, 0, len(items))}
	for _, it := range items {
		resp.Options = append(resp.Options, dto.WorkbenchSMSSignOptionItem{
			Enable: it.Enable,
			ID:     it.ID,
			Key:    it.Key,
			Name:   it.Name,
		})
	}
	return resp, nil
}

func (s *workbenchService) GetSMSTemplateSelfIndex(ctx *gin.Context, req dto.WorkbenchSMSTemplateSelfIndexRequest, claims *utils.Claims) (*dto.WorkbenchSMSTemplateSelfIndexResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	if req.ProductTag <= 0 {
		return nil, errors.New("productTag is required")
	}
	if req.PageSize <= 0 {
		req.PageSize = 1000
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetSMSTemplateSelfIndex 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetSMSTemplateSelfIndex third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	body, err := client.SMSTemplateSelfIndex(requestCtx, loginBody.Token, milkteaapi.SMSTemplateSelfIndexRequest{
		ApplicationScopes: req.ApplicationScopes,
		ProductTag:        req.ProductTag,
		PageSize:          req.PageSize,
	})
	if err != nil {
		logger.Errorf(ctx, "GetSMSTemplateSelfIndex third-party index failed: productTag=%d err=%v", req.ProductTag, err)
		return nil, err
	}

	resp := &dto.WorkbenchSMSTemplateSelfIndexResponse{
		List:       []dto.WorkbenchSMSTemplateSelfTemplateItem{},
		Pagination: map[string]any{},
	}
	if body == nil {
		return resp, nil
	}
	if body.Pagination != nil {
		resp.Pagination = body.Pagination
	}
	for _, it := range body.List {
		resp.List = append(resp.List, dto.WorkbenchSMSTemplateSelfTemplateItem{
			ID:                it.ID,
			Name:              it.Name,
			Type:              it.Type,
			Content:           it.Content,
			Enable:            it.Enable,
			Mark:              it.Mark,
			CreatorID:         it.CreatorID,
			CreatedAt:         it.CreatedAt,
			UpdaterID:         it.UpdaterID,
			UpdatedAt:         it.UpdatedAt,
			OriginURL:         it.OriginURL,
			ShortURLDomain:    it.ShortURLDomain,
			IsReported:        it.IsReported,
			ProductTag:        it.ProductTag,
			ApplicationScopes: it.ApplicationScopes,
			TypeCN:            it.TypeCN,
			CreatorCN:         it.CreatorCN,
			UpdaterCN:         it.UpdaterCN,
		})
	}
	return resp, nil
}

func (s *workbenchService) GetSMSInsurancePlaceholderQuery(ctx *gin.Context, req dto.WorkbenchSMSPlaceholderQueryRequest, claims *utils.Claims) (*dto.WorkbenchSMSPlaceholderQueryResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	if strings.TrimSpace(req.SMSSign) == "" {
		return nil, errors.New("sms_sign is required")
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.TemplateID <= 0 {
		return nil, errors.New("template_id is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsurancePlaceholderQuery 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsurancePlaceholderQuery third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	logger.InfoJSON(ctx, "GetSMSInsurancePlaceholderQuery third-party loginBody: %+v", loginBody)

	body, err := client.SMSInsurancePlaceholderQuery(requestCtx, loginBody.Token, milkteaapi.SMSInsurancePlaceholderQueryRequest{
		SMSSign:       strings.TrimSpace(req.SMSSign),
		PolicyNo:      strings.TrimSpace(req.PolicyNo),
		OutTradeNo:    strings.TrimSpace(req.OutTradeNo),
		PhoneNumber:   strings.TrimSpace(req.PhoneNumber),
		TemplateID:    req.TemplateID,
		PolicyNos:     req.PolicyNos,
		CycleOrderNos: req.CycleOrderNos,
	})
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsurancePlaceholderQuery third-party query failed: template_id=%d phone=%s err=%v", req.TemplateID, req.PhoneNumber, err)
		return nil, err
	}

	resp := &dto.WorkbenchSMSPlaceholderQueryResponse{Items: []dto.WorkbenchSMSPlaceholderItem{}}
	if body == nil {
		return resp, nil
	}
	resp.Source = body.Source
	for _, it := range body.Items {
		resp.Items = append(resp.Items, dto.WorkbenchSMSPlaceholderItem{Key: it.Key, Value: it.Value})
	}
	return resp, nil
}

func (s *workbenchService) GetSMSInsuranceSend(ctx *gin.Context, req dto.WorkbenchSMSInsuranceSendRequest, claims *utils.Claims) (*dto.WorkbenchSMSInsuranceSendResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	if strings.TrimSpace(req.SMSSign) == "" {
		return nil, errors.New("sms_sign is required")
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.TemplateID <= 0 {
		return nil, errors.New("template_id is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsuranceSend 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsuranceSend third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	params := make([]milkteaapi.SMSPlaceholderItem, 0, len(req.Params))
	for _, p := range req.Params {
		params = append(params, milkteaapi.SMSPlaceholderItem{Key: p.Key, Value: p.Value})
	}

	sendResp, err := client.SMSInsuranceSend(requestCtx, loginBody.Token, milkteaapi.SMSInsuranceSendRequest{
		SMSSign:     strings.TrimSpace(req.SMSSign),
		PolicyNo:    strings.TrimSpace(req.PolicyNo),
		OutTradeNo:  strings.TrimSpace(req.OutTradeNo),
		PhoneNumber: strings.TrimSpace(req.PhoneNumber),
		TemplateID:  req.TemplateID,
		Params:      params,
		Source:      strings.TrimSpace(req.Source),
	})
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsuranceSend third-party send failed: template_id=%d phone=%s err=%v", req.TemplateID, req.PhoneNumber, err)
		return nil, err
	}
	if sendResp == nil {
		return &dto.WorkbenchSMSInsuranceSendResponse{Code: 0, Message: "操作成功"}, nil
	}
	return &dto.WorkbenchSMSInsuranceSendResponse{Code: sendResp.Code, Message: sendResp.Message}, nil
}

func (s *workbenchService) GetSMSSendExist(ctx *gin.Context, req dto.WorkbenchSMSSendExistRequest, claims *utils.Claims) (*dto.WorkbenchSMSSendExistResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return nil, errors.New("phone_number is required")
	}
	if req.TemplateID <= 0 {
		return nil, errors.New("template_id is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetSMSSendExist 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetSMSSendExist third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	body, err := client.SMSSendExist(requestCtx, loginBody.Token, milkteaapi.SMSSendExistRequest{
		PhoneNumber: strings.TrimSpace(req.PhoneNumber),
		TemplateID:  req.TemplateID,
	})
	if err != nil {
		logger.Errorf(ctx, "GetSMSSendExist third-party query failed: template_id=%d phone=%s err=%v", req.TemplateID, req.PhoneNumber, err)
		return nil, err
	}

	resp := &dto.WorkbenchSMSSendExistResponse{}
	if body == nil {
		return resp, nil
	}
	resp.SentIn10Min = body.SentIn10Min
	resp.SentIn1Day = body.SentIn1Day
	return resp, nil
}

func (s *workbenchService) SaveSmsSendBatch(ctx *gin.Context, req dto.WorkbenchSmsSendBatchSaveRequest, claims *utils.Claims) (*dto.WorkbenchSmsSendBatchSaveResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	if len(req.PhoneNumbers) == 0 {
		return nil, errors.New("phone_numbers is required")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "SaveSmsSendBatch 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "SaveSmsSendBatch third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	sendResp, err := client.SmsSendBatchSave(requestCtx, loginBody.Token, milkteaapi.SmsSendBatchSaveRequest{
		ID:               req.ID,
		Name:             req.Name,
		SendPlatform:     strings.TrimSpace(req.SendPlatform),
		IsCustomize:      req.IsCustomize,
		SmsSignID:        req.SmsSignID,
		TemplateID:       req.TemplateID,
		SmsType:          strings.TrimSpace(req.SmsType),
		Content:          req.Content,
		SendTime:         req.SendTime,
		PhoneNumbers:     req.PhoneNumbers,
		OriginURL:        strings.TrimSpace(req.OriginURL),
		ShortURLDomain:   strings.TrimSpace(req.ShortURLDomain),
		ProductTag:       req.ProductTag,
		MediaServiceID:   strings.TrimSpace(req.MediaServiceID),
		MediaTemplateID:  strings.TrimSpace(req.MediaTemplateID),
		Params:           req.Params,
		DeliveryPlatform: strings.TrimSpace(req.DeliveryPlatform),
		SmsSendGroup:     req.SmsSendGroup,
		CompanyPaidID:    req.CompanyPaidID,
		Title:            strings.TrimSpace(req.Title),
		Extra: milkteaapi.SmsSendBatchSaveReqExtra{
			ExpandContent:    req.Extra.ExpandContent,
			ExpandTemplateID: req.Extra.ExpandTemplateID,
			ExpandSmsType:    req.Extra.ExpandSmsType,
		},
	})
	if err != nil {
		logger.Errorf(ctx, "SaveSmsSendBatch third-party save failed: name=%s err=%v", req.Name, err)
		return nil, err
	}
	if sendResp == nil {
		return &dto.WorkbenchSmsSendBatchSaveResponse{Code: 0, Message: "操作成功"}, nil
	}
	return &dto.WorkbenchSmsSendBatchSaveResponse{Code: sendResp.Code, Message: sendResp.Message}, nil
}

func (s *workbenchService) CreateUpgradeTicket(ctx *gin.Context, req dto.WorkbenchUpgradeTicketRequest, claims *utils.Claims) (*dto.CreateTicketResp, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	callTime := strings.TrimSpace(req.CallTime)
	if _, err := time.ParseInLocation("2006-01-02 15:04:05", callTime, loc); err != nil {
		return nil, errors.New("callTime 时间格式错误")
	}

	// 注入日志上下文
	requestCtx := gormplugin.WithLogContext(ctx.Request.Context(), &gormplugin.LogContext{
		OperatorID:    uint64(claims.UserID),
		OperatorName:  claims.Username,
		IPAddress:     ctx.ClientIP(),
		UserAgent:     ctx.Request.UserAgent(),
		RequestURL:    ctx.Request.URL.Path,
		RequestMethod: ctx.Request.Method,
	})

	policyholderPhone := strings.TrimSpace(req.PolicyholderPhone)

	// 先确定本次升级的最终来源：有 ticketSource_secondLine 权限为二线升级，否则为一线升级
	upgradeSource := model.TicketSourceFirstLine
	if s.hasPermission(requestCtx, claims.UserID, "ticketSource_secondLine") {
		upgradeSource = model.TicketSourceSecondLine
	}

	if policyholderPhone != "" {
		s.getRepo()
		existingTicket, err := s.ticketRepo.FindByPolicyholderPhone(requestCtx, policyholderPhone)
		if err == nil && existingTicket != nil && !existingTicket.IsClosed() {
			// 命中未完结工单：仅当与本次升级同属一线/非一线升级类时才追加，否则走新建
			// 反馈表不同（一线写 FirstLine，非一线写 Text），跨类型追加会导致数据混乱
			if sameLineUpgradeCategory(upgradeSource, existingTicket.Source) {
				appendReq := dto.AppendFeedbackReq{
					TicketID:      uint64(existingTicket.ID),
					MainID:        req.MainId,
					CallTime:      callTime,
					CallPhone:     strings.TrimSpace(req.CallPhone),
					UpgradeReason: strings.TrimSpace(req.UpgradeReason),
					SeatName:      claims.Username,
					SeatID:        strconv.Itoa(int(claims.UserID)),
					Remark:        strings.TrimSpace(req.Remark),
				}
				if err := GetTicketService().AppendFeedback(requestCtx, appendReq, claims.Username, uint64(claims.UserID)); err != nil {
					return nil, err
				}
				return &dto.CreateTicketResp{
					TicketID: uint64(existingTicket.ID),
					TicketNo: existingTicket.TicketNo,
				}, nil
			}
			// 跨类型则继续走新建流程
		}
	}

	currentTime := time.Now().In(loc)
	currentTimeStr := currentTime.Format("2006-01-02 15:04:05")

	createType := int(model.TicketCreateTypeManual)
	mappedReq := dto.CreateTicketReq{
		BusinessType:      "环平经纪",
		Source:            int(upgradeSource),
		CreateType:        createType,
		ComplaintTime:     currentTimeStr,
		ComplaintPhone:    strings.TrimSpace(req.CallPhone),
		PolicyholderPhone: policyholderPhone,
		PolicyholderName:  strings.TrimSpace(req.PolicyholderName),
		Remark:            strings.TrimSpace(req.Remark),
		CallTime:          callTime,
		CallPhone:         strings.TrimSpace(req.CallPhone),
		UpgradeReason:     strings.TrimSpace(req.UpgradeReason),
		SeatName:          claims.Username,
		SeatID:            strconv.Itoa(int(claims.UserID)),
		MainID:            req.MainId,
	}
	// 根据升级原因映射工单一、二级分类（字典 value）；未命中则留空
	mappedReq.Category1, mappedReq.Category2 = mapUpgradeReasonToCategory(req.UpgradeReason)
	if upgradeSource == model.TicketSourceSecondLine {
		mappedReq.AssigneeID = uint64(claims.UserID)
	}

	return GetTicketService().Create(requestCtx, mappedReq, claims.Username, uint64(claims.UserID))
}

// hasPermission 检查用户是否拥有指定权限（通配符 * 视为拥有全部权限）。
func (s *workbenchService) hasPermission(ctx context.Context, userID uint, code string) bool {
	roles, err := GetUserRoleService().GetUserRoles(ctx, userID)
	if err != nil {
		return false
	}

	rolePermissionService := GetRolePermissionService()
	for _, role := range roles {
		permissions, err := rolePermissionService.GetRolePermissions(ctx, role.ID)
		if err != nil {
			continue
		}
		for _, perm := range permissions {
			if perm.Code == code {
				return true
			}
		}
	}
	return false
}

func (s *workbenchService) GetCallDetailByMainID(ctx *gin.Context, req dto.WorkbenchRecordURLRequest) (*clinkcc.DetailCdrIbResponse, error) {
	mainID := strings.TrimSpace(req.MainID)
	if mainID == "" {
		return nil, errors.New("mainId 不能为空")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	return GetTaskCallService().GetCallDetailFromClinkByMainID(requestCtx, mainID)
}

func (s *workbenchService) GetRecordURLByMainID(ctx *gin.Context, req dto.WorkbenchRecordURLRequest) (*dto.WorkbenchRecordURLResponse, error) {
	mainID := strings.TrimSpace(req.MainID)
	if mainID == "" {
		return nil, errors.New("mainId 不能为空")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	url, err := utils.GetRecordFileURLByMainID(requestCtx, mainID)
	if err != nil {
		return nil, err
	}
	return &dto.WorkbenchRecordURLResponse{
		MainID:    mainID,
		RecordURL: strings.TrimSpace(url),
	}, nil
}

func (s *workbenchService) ExportCallDataPage(ctx *gin.Context, q dto.WorkbenchCallDataPageRequest, claims *utils.Claims) (string, []byte, error) {
	q.Page = 1
	q.PageSize = 0
	items, _, err := s.queryCallDataPage(ctx, q, claims, 0)
	if err != nil {
		return "", nil, err
	}
	content, err := buildCallDataPageExcel(items)
	if err != nil {
		return "", nil, err
	}
	fileName := "通话列表文件.xls"
	return fileName, content, nil
}

type callDataPageSummaryDisplay struct {
	TemplateName string
	Remark       string
}

func (s *workbenchService) loadCallDataPageAsyncData(ctx *gin.Context, requestCtx context.Context, mainIDs []string, readCallRepo dao.TaskCallRepository) (map[string]string, map[string]callDataPageSummaryDisplay, map[string][]dto.WorkbenchCallTransferRecordItem) {
	relatedPhonesMap := make(map[string]string, len(mainIDs))
	summaryDisplayByMainID := make(map[string]callDataPageSummaryDisplay, len(mainIDs))
	transferRecordListByMainID := make(map[string][]dto.WorkbenchCallTransferRecordItem, len(mainIDs))
	if len(mainIDs) == 0 {
		return relatedPhonesMap, summaryDisplayByMainID, transferRecordListByMainID
	}

	readAssociationRepo := dao.NewCallPhoneAssociationRepository(database.GetReadDB())
	summaryRepo := dao.NewTaskCallServiceSummaryRepository(database.GetReadDB())

	const asyncQueryWorkers = 3
	var wg sync.WaitGroup
	wg.Add(asyncQueryWorkers)

	go func() {
		defer wg.Done()
		rows, err := readAssociationRepo.ListGroupedProvidedPhonesByMainIDs(requestCtx, mainIDs)
		if err != nil {
			logger.Errorf(ctx, "queryCallDataPage list grouped related phones failed: err=%v", err)
			return
		}
		for _, row := range rows {
			mid := strings.TrimSpace(row.MainID)
			if mid == "" {
				continue
			}
			if phones := strings.TrimSpace(row.ProvidedPhones); phones != "" {
				relatedPhonesMap[mid] = phones
			}
		}
	}()

	go func() {
		defer wg.Done()
		rows, err := summaryRepo.ListHistorySummaryDisplayByMainIDs(requestCtx, mainIDs)
		if err != nil {
			logger.Errorf(ctx, "queryCallDataPage list summary display failed: err=%v", err)
			return
		}
		for _, row := range rows {
			mid := strings.TrimSpace(row.MainID)
			if mid == "" {
				continue
			}
			templateName := strings.TrimSpace(row.TemplateName)
			if templateName == "" {
				templateName = "-"
			}
			remark := strings.TrimSpace(row.Remark)
			if remark == "" {
				remark = "-"
			}
			summaryDisplayByMainID[mid] = callDataPageSummaryDisplay{TemplateName: templateName, Remark: remark}
		}
	}()

	go func() {
		defer wg.Done()
		rows, err := readCallRepo.ListTransferRecordsByMainIDs(requestCtx, mainIDs)
		if err != nil {
			logger.Errorf(ctx, "queryCallDataPage list transfer records failed: err=%v", err)
			return
		}
		for _, row := range rows {
			mid := strings.TrimSpace(row.MainID)
			if mid == "" {
				continue
			}
			transferRecordListByMainID[mid] = append(transferRecordListByMainID[mid], dto.WorkbenchCallTransferRecordItem{
				ID:              row.ID,
				MainID:          row.MainID,
				TransferRound:   row.TransferRound,
				FromCno:         row.FromCno,
				FromSeatID:      row.FromSeatID,
				FromSeatName:    row.FromSeatName,
				ToCno:           row.ToCno,
				ToSeatID:        row.ToSeatID,
				ToSeatName:      row.ToSeatName,
				ClientName:      row.ClientName,
				EventTime:       row.EventTime,
				StartTimeMillis: row.StartTimeMillis,
				StartTime:       row.StartTime,
				LoginDuration:   row.LoginDuration,
				CustomerNumber:  row.CustomerNumber,
				FromCallID:      row.FromCallID,
				ToCallID:        row.ToCallID,
				Source:          row.Source,
				Action:          row.Action,
				IsValid:         row.IsValid,
				Extra:           row.Extra,
				CreatedAt:       row.CreatedAt,
				UpdatedAt:       row.UpdatedAt,
			})
		}
	}()

	wg.Wait()
	return relatedPhonesMap, summaryDisplayByMainID, transferRecordListByMainID
}

//nolint:maintidx
func (s *workbenchService) queryCallDataPage(ctx *gin.Context, q dto.WorkbenchCallDataPageRequest, claims *utils.Claims, pageSizeOverride int) ([]dto.WorkbenchCallDataItem, int64, error) {
	if claims == nil {
		return nil, 0, errors.New("claims is nil")
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}
	queryPageSize := q.PageSize
	if pageSizeOverride >= 0 {
		queryPageSize = pageSizeOverride
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	var startTime *time.Time
	var endTime *time.Time
	if strings.TrimSpace(q.StartTime) != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(q.StartTime), loc); err == nil {
			startTime = &t
		}
	}
	if strings.TrimSpace(q.EndTime) != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(q.EndTime), loc); err == nil {
			endTime = &t
		}
	}
	if startTime == nil && endTime == nil {
		now := time.Now().In(loc)
		st := now.AddDate(0, -1, 0)
		startTime = &st
		endTime = &now
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	readCallRepo := s.getReadRepo()
	departCodes := make([]string, 0, len(q.DepartmentIDs))
	for _, id := range q.DepartmentIDs {
		if id > 0 {
			departCodes = append(departCodes, strconv.FormatUint(uint64(id), 10))
		}
	}
	relatedPhone := strings.TrimSpace(q.RelatedPhone)
	templateID := strings.TrimSpace(q.TemplateID)
	if templateID == "" {
		templateID = strings.TrimSpace(q.TemplateIDRaw)
	}
	seatID := strings.TrimSpace(q.AnswerSeat.String())
	mainIDFilter := strings.TrimSpace(q.MainID)
	if mainIDFilter == "" {
		mainIDFilter = strings.TrimSpace(q.CallID)
	}
	trunkNumber := strings.TrimSpace(q.TrunkNumber)
	if q.IsTransfer != nil && *q.IsTransfer != 1 && *q.IsTransfer != 2 {
		return nil, 0, errors.New("isTransfer 仅支持 1 或 2")
	}

	calls, total, err := readCallRepo.FindCallsForCallDataPage(
		requestCtx,
		strings.TrimSpace(q.CustomerPhone),
		relatedPhone,
		templateID,
		seatID,
		trunkNumber,
		mainIDFilter,
		q.CallType,
		q.CallStatus,
		q.IsTransfer,
		departCodes,
		startTime,
		endTime,
		q.Page,
		queryPageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	filtered := make([]dto.WorkbenchCallDataItem, 0, len(calls))
	userRepo := dao.NewUserRepository(database.GetReadDB())
	mainIDs := make([]string, 0, len(calls))
	mainIDSeen := make(map[string]struct{}, len(calls))
	for _, c := range calls {
		mid := strings.TrimSpace(c.MainID)
		if mid == "" {
			continue
		}
		if _, ok := mainIDSeen[mid]; ok {
			continue
		}
		mainIDSeen[mid] = struct{}{}
		mainIDs = append(mainIDs, mid)
	}
	relatedPhonesMap, summaryDisplayByMainID, transferRecordListByMainID := s.loadCallDataPageAsyncData(ctx, requestCtx, mainIDs, readCallRepo)
	nicknameBySeatID := make(map[string]string, len(calls))
	userIDSet := make(map[uint]struct{}, len(calls))
	addUserIDFromRaw := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		uid, parseErr := strconv.ParseUint(raw, 10, 64)
		if parseErr != nil || uid == 0 {
			return
		}
		userIDSet[uint(uid)] = struct{}{}
	}
	for _, c := range calls {
		addUserIDFromRaw(c.SeatId)
		addUserIDFromRaw(c.FirstCallCno)
	}
	if len(userIDSet) > 0 {
		userIDs := make([]uint, 0, len(userIDSet))
		for id := range userIDSet {
			userIDs = append(userIDs, id)
		}
		nicknameByUserID, findErr := userRepo.FindNicknamesByIDs(requestCtx, userIDs)
		if findErr != nil {
			logger.Errorf(ctx, "queryCallDataPage find users by ids failed: err=%v", findErr)
		} else {
			for id, nickname := range nicknameByUserID {
				if strings.TrimSpace(nickname) == "" {
					continue
				}
				nicknameBySeatID[strconv.FormatUint(uint64(id), 10)] = nickname
			}
		}
	}
	resolveNicknameByRawID := func(raw string) string {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return ""
		}
		if v := strings.TrimSpace(nicknameBySeatID[raw]); v != "" {
			return v
		}
		uid, parseErr := strconv.ParseUint(raw, 10, 64)
		if parseErr != nil || uid == 0 {
			return ""
		}
		return strings.TrimSpace(nicknameBySeatID[strconv.FormatUint(uid, 10)])
	}
	for _, c := range calls {
		formatCallTime := func(t *time.Time) string {
			if t == nil {
				return "-"
			}
			return t.In(time.Local).Format("2006-01-02 15:04:05")
		}

		serviceCategory := "-"
		summaryExtendFields := "-"
		if summary, ok := summaryDisplayByMainID[strings.TrimSpace(c.MainID)]; ok {
			if name := strings.TrimSpace(summary.TemplateName); name != "" {
				serviceCategory = name
			}
			if remark := strings.TrimSpace(summary.Remark); remark != "" {
				summaryExtendFields = remark
			}
		}

		relatedPhones := "-"
		if v := strings.TrimSpace(relatedPhonesMap[strings.TrimSpace(c.MainID)]); v != "" {
			relatedPhones = v
		}

		callResult := answerStatusName(c.CallStatus)
		if v := strings.TrimSpace(q.CallResult); v != "" && !strings.Contains(callResult, v) {
			continue
		}

		if v := strings.TrimSpace(q.ServiceCategory); v != "" {
			if v == "-" {
				if serviceCategory != "-" {
					continue
				}
			} else if !strings.Contains(serviceCategory, v) {
				continue
			}
		}

		callStartTime := formatCallTime(c.CallStartTime)

		trunk := strings.TrimSpace(c.TrunkNumber)
		if trunk == "" {
			trunk = "-"
		}
		seat := "-"
		if strings.TrimSpace(c.SeatName) != "" {
			seat = strings.TrimSpace(c.SeatName)
		}

		recPlay := strings.TrimSpace(c.RecordingURL)
		transferRecordList := transferRecordListByMainID[strings.TrimSpace(c.MainID)]
		if transferRecordList == nil {
			transferRecordList = make([]dto.WorkbenchCallTransferRecordItem, 0)
		}
		nickname := "-"
		if v := resolveNicknameByRawID(c.SeatId); v != "" {
			nickname = v
		}
		firstNickName := "-"
		if v := resolveNicknameByRawID(c.FirstCallCno); v != "" {
			firstNickName = v
		}

		filtered = append(filtered, dto.WorkbenchCallDataItem{
			CallTime:            callStartTime,
			CallStartTime:       callStartTime,
			RingingTime:         formatCallTime(c.RingingTime),
			ConnectTime:         formatCallTime(c.ConnectTime),
			CallEndTime:         formatCallTime(c.CallEndTime),
			CallID:              c.CallID,
			CallType:            c.CallType,
			CallTypeName:        enum.CallType(c.CallType).String(),
			CustomerPhone:       c.CustomerPhone,
			TrunkNumber:         trunk,
			AnswerSeat:          seat,
			TransferRecord:      "",
			TransferRecordList:  transferRecordList,
			FirstNickName:       firstNickName,
			Nickname:            nickname,
			CallResult:          callResult,
			ServiceCategory:     serviceCategory,
			RelatedPhones:       relatedPhones,
			SummaryExtendFields: summaryExtendFields,
			CallDuration:        c.DurationSeconds,
			HangupBy:            c.HangupBy,
			HangupByDesc:        mapHangupByDesc(c.CallType, c.HangupBy),
			RecordingPlayURL:    recPlay,
			MainID:              c.MainID,
		})
	}

	if len(filtered) == 0 {
		return []dto.WorkbenchCallDataItem{}, total, nil
	}
	return filtered, total, nil
}

func mapHangupByDesc(callType, hangupBy int) string {
	switch hangupBy {
	case 1:
		switch callType {
		case 1:
			return "客户挂断"
		case 2:
			return "坐席挂断"
		default:
			return "首叫挂断"
		}
	case 2:
		switch callType {
		case 1:
			return "坐席挂断"
		case 2:
			return "用户挂断"
		default:
			return "被叫挂断"
		}
	case 3:
		return "系统挂断"
	case 4:
		return "设备挂断"
	case 5:
		return "强拆挂断"
	default:
		return "-"
	}
}

func buildCallDataPageExcel(items []dto.WorkbenchCallDataItem) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	buf.WriteString("<html><head><meta http-equiv=\"Content-Type\" content=\"text/html; charset=utf-8\"></head><body>")
	buf.WriteString("<table border=\"1\"><tr>")
	headers := []string{"通话时间", "通话ID", "主通话ID", "呼叫类型", "客户手机号", "中继号码", "接听坐席", "转接记录", "通话结果", "挂断方", "服务分类", "关联手机号", "通话时长(秒)", "录音URL"}
	for _, h := range headers {
		buf.WriteString("<th>")
		buf.WriteString(html.EscapeString(h))
		buf.WriteString("</th>")
	}
	buf.WriteString("</tr>")
	for _, item := range items {
		buf.WriteString("<tr>")
		cells := []string{
			item.CallTime,
			item.CallID,
			item.MainID,
			item.CallTypeName,
			item.CustomerPhone,
			item.TrunkNumber,
			item.AnswerSeat,
			item.TransferRecord,
			item.CallResult,
			item.HangupByDesc,
			item.ServiceCategory,
			item.RelatedPhones,
			strconv.Itoa(item.CallDuration),
			item.RecordingPlayURL,
		}
		for _, cell := range cells {
			buf.WriteString("<td>")
			buf.WriteString(html.EscapeString(strings.TrimSpace(cell)))
			buf.WriteString("</td>")
		}
		buf.WriteString("</tr>")
	}
	buf.WriteString("</table></body></html>")
	return buf.Bytes(), nil
}

// GetCallDataPage 通话数据页面查询
func (s *workbenchService) GetCallDataPage(ctx *gin.Context, q dto.WorkbenchCallDataPageRequest, claims *utils.Claims) ([]dto.WorkbenchCallDataItem, int64, error) {
	return s.queryCallDataPage(ctx, q, claims, -1)
}

// InboundCount 统计手机号48小时内呼入已接通次数
func (s *workbenchService) InboundCount(ctx *gin.Context, phone string) (int, error) {
	if !isLikelyPhone(phone) {
		return 0, nil
	}
	repo := s.getRepo()
	now := time.Now()
	start := now.Add(-48 * time.Hour)
	return repo.CountInboundByPhone(ctx.Request.Context(), phone, start)
}

// CountInboundCalls 统计手机号在指定时间段内的进线次数（智齿+蛋挞）
func (s *workbenchService) CountInboundCalls(ctx *gin.Context, req dto.WorkbenchInboundCountRequest) (*dto.WorkbenchInboundCountResponse, error) {
	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		return nil, errors.New("phone 不能为空")
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	var startTime time.Time
	var err error
	if strings.TrimSpace(req.StartTime) != "" {
		startTime, err = time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(req.StartTime), loc)
		if err != nil {
			return nil, errors.New("startTime 时间格式错误，请使用 2006-01-02 15:04:05 格式")
		}
	} else {
		startTime = time.Now().In(loc).AddDate(0, -1, 0)
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	s.getZhichiRepo()
	// 智齿数据库查询（毫秒时间戳）
	var zhichiInboundCallCount int64
	if s.zhichiRepo != nil {
		zhichiInboundCallCount, err = s.zhichiRepo.CountInboundByPhone(requestCtx, phone, startTime.UnixMilli())
		if err != nil {
			logger.Errorf(ctx, "CountInboundCalls query zhichi inbound calls error: phone=%s err=%v", phone, err)
			zhichiInboundCallCount = 0
		}
	}
	s.getRepo()
	// 蛋挞数据库查询
	var eggtartInboundCallCount int64
	eggtartInboundCallCount, err = s.readRepo.CountInboundByPhoneAndTime(requestCtx, phone, startTime)
	if err != nil {
		logger.Errorf(ctx, "CountInboundCalls query eggtart inbound calls error: phone=%s err=%v", phone, err)
		eggtartInboundCallCount = 0
	}

	return &dto.WorkbenchInboundCountResponse{
		Count: zhichiInboundCallCount + eggtartInboundCallCount,
	}, nil
}

func (s *workbenchService) GetLatestPendingMainID(ctx *gin.Context, claims *utils.Claims) (string, bool, error) {
	if claims == nil {
		return "", false, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	since := time.Now().Add(-5 * time.Minute)
	return s.readRepo.FindLatestPendingMainIDBySeatID(requestCtx, claims.UserID, since)
}

func (s *workbenchService) GetInsuranceSignature(ctx *gin.Context, reqBody map[string]any, claims *utils.Claims) (map[string]any, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetInsuranceSignature 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetInsuranceSignature third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	resp, err := client.GetInsuranceSignature(requestCtx, loginBody.Token, reqBody)
	if err != nil {
		logger.Errorf(ctx, "GetInsuranceSignature third-party request failed: err=%v", err)
		return nil, err
	}

	// 提取 body 字段，避免嵌套
	if resp != nil {
		if body, ok := resp["body"]; ok {
			if m, ok := body.(map[string]any); ok {
				return m, nil
			}
		}
	}
	return resp, nil
}

func (s *workbenchService) GetLatestInsuranceSignature(ctx *gin.Context, req dto.WorkbenchGetLatestInsuranceSignatureRequest, claims *utils.Claims) (*dto.WorkbenchGetLatestInsuranceSignatureResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetLatestInsuranceSignature 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetLatestInsuranceSignature third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)

	resp, err := client.GetLatestInsuranceSignature(requestCtx, loginBody.Token, req)
	if err != nil {
		logger.Errorf(ctx, "GetLatestInsuranceSignature third-party request failed: err=%v", err)
		return nil, err
	}

	var result dto.WorkbenchGetLatestInsuranceSignatureResponse
	if resp != nil {
		if body, ok := resp["body"]; ok {
			if bodyMap, ok := body.(map[string]any); ok {
				data, _ := json.Marshal(bodyMap)
				_ = json.Unmarshal(data, &result)
			}
		}
	}
	return &result, nil
}

func (s *workbenchService) GetIncomingCallTrunkList(ctx *gin.Context, claims *utils.Claims) ([]string, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetIncomingCallTrunkList 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetIncomingCallTrunkList third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	list, err := client.IncomingCallTrunkList(requestCtx, loginBody.Token)
	if err != nil {
		logger.Errorf(ctx, "GetIncomingCallTrunkList third-party request failed: err=%v", err)
		return nil, err
	}
	if list == nil {
		return []string{}, nil
	}
	return list, nil
}

func (s *workbenchService) GetAutoCallPhoneList(ctx *gin.Context, claims *utils.Claims) ([]string, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetAutoCallPhoneList 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetAutoCallPhoneList third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	list, err := client.AutoCallPhoneList(requestCtx, loginBody.Token)
	if err != nil {
		logger.Errorf(ctx, "GetAutoCallPhoneList third-party request failed: err=%v", err)
		return nil, err
	}
	if list == nil {
		return []string{}, nil
	}
	return list, nil
}

func (s *workbenchService) GetEggtartAIStream(ctx *gin.Context, claims *utils.Claims) (any, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetEggtartAIStream 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetEggtartAIStream third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	body, err := client.EggtartAIStream(requestCtx, loginBody.Token)
	if err != nil {
		logger.Errorf(ctx, "GetEggtartAIStream third-party request failed: err=%v", err)
		return nil, err
	}
	if body == nil {
		return map[string]any{}, nil
	}
	return body, nil
}

func (s *workbenchService) GetGigiDynamicConfigGetPage(ctx *gin.Context, req dto.WorkbenchGigiDynamicConfigGetPageRequest, claims *utils.Claims) (*dto.WorkbenchGigiDynamicConfigGetPageResponse, error) {
	if claims == nil {
		return nil, errors.New("claims is nil")
	}

	requestCtx := context.Background()
	if ctx != nil && ctx.Request != nil {
		requestCtx = ctx.Request.Context()
	}

	user, err := GetUserService().GetByID(requestCtx, claims.UserID)
	if err != nil {
		logger.Errorf(ctx, "GetGigiDynamicConfigGetPage 获取登录用户信息失败: user_id=%d err=%v", claims.UserID, err)
		return nil, err
	}

	email := ""
	if user != nil {
		email = strings.TrimSpace(user.Email)
	}
	if email == "" {
		return nil, errors.New("current user email is empty")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(requestCtx, email)
	if err != nil {
		logger.Errorf(ctx, "GetGigiDynamicConfigGetPage third-party login failed: email=%s err=%v", email, err)
		return nil, err
	}

	client := milkteaapi.NewClient("", nil)
	body, err := client.GigiDynamicConfigGetPage(requestCtx, loginBody.Token, milkteaapi.GigiDynamicConfigGetPageRequest{
		Current:   req.Current,
		PageSize:  req.PageSize,
		Category:  strings.TrimSpace(req.Category),
		ConfigKey: strings.TrimSpace(req.ConfigKey),
		Doc:       strings.TrimSpace(req.Doc),
	})
	if err != nil {
		logger.Errorf(ctx, "GetGigiDynamicConfigGetPage third-party request failed: err=%v", err)
		return nil, err
	}

	resp := &dto.WorkbenchGigiDynamicConfigGetPageResponse{
		List:       []dto.WorkbenchGigiDynamicConfigItem{},
		Pagination: map[string]any{},
	}
	if body == nil {
		return resp, nil
	}
	if body.Pagination != nil {
		resp.Pagination = body.Pagination
	}
	for _, it := range body.List {
		resp.List = append(resp.List, dto.WorkbenchGigiDynamicConfigItem{
			ID:          it.ID,
			Category:    it.Category,
			ConfigKey:   it.ConfigKey,
			ConfigValue: it.ConfigValue,
			ConfigType:  it.ConfigType,
			Doc:         it.Doc,
			Operator:    it.Operator,
			CreatedAt:   it.CreatedAt,
			UpdatedAt:   it.UpdatedAt,
			OperatorCn:  it.OperatorCn,
		})
	}
	return resp, nil
}
