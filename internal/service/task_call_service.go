//nolint:all
package service

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/client/httptrace"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/client/sms"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/feishu"
	"eggtart-backend/pkg/logger"
	oss "eggtart-backend/pkg/oss"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type TaskCallService interface {
	AddTaskRecordCall(ctx *gin.Context, data model.TiCallRecord) error
	TiCallBackHandle(ctx context.Context, data req.TiCallBackReq) error
	TiCallHangUpHandle(ctx context.Context, data req.TiCallHangUpReq) interface{}
	ListCallLossDetails(ctx context.Context, req dto.TaskCallLossDetailListReq) ([]dto.TaskCallLossDetailItem, int64, error)
	ListMyCallLossDetails(ctx context.Context, userID uint, req dto.TaskCallLossDetailListReq) ([]dto.TaskCallLossDetailItem, int64, error)
	AssignCallLossDetails(ctx context.Context, req dto.TaskCallLossAssignReq) (*dto.TaskCallLossAssignResp, error)
	InComingCallBackHandle(ctx context.Context, data req.TiIncomingCallBackReq) error
	TiChildCallBackHandle(ctx context.Context, data req.TiChildCallBackReq) error
	TiRealtimeTranscribeCallBackHandle(ctx context.Context, data req.TiRealtimeTranscribeCallBackReq, rawBody string) error
	LLMAnalysisHandle(ctx context.Context, data req.LLMAnalysisRequest, rawBody string) error
	SaveLLMAnalysisHitResult(ctx context.Context, data req.LLMAnalysisRequest, rawBody string) (uint64, error)
	GetIncomingCallNumberTrunkByMainID(ctx context.Context, mainId string) (*dto.IncomingCallNumberTrunkResp, error)
	GetCallDetailFromClinkByMainID(ctx context.Context, mainId string) (*clinkcc.DetailCdrIbResponse, error)
	GetOutboundCallDetailFromClinkByMainID(ctx context.Context, mainId string) (*clinkcc.CdrObDetailsResponse, error)
	TryAsyncCreateCallLossRecord(tiCall req.TiCallBackReq)
	TryAsyncUpdateUserRiskTag(hangupReq req.TiCallHangUpReq)
	TryAsyncHandleOutboundFailSMS(hangupReq req.TiCallHangUpReq)
	TryAsyncMarkUserRiskTagBySummary(summaryReq dto.SaveTaskCallServiceSummaryReq)
	// GetRealtimeTranscribeByCno 根据 cno 查询最新通话的实时转写记录
	GetRealtimeTranscribeByCno(ctx context.Context, cno string) (*dto.RealtimeTranscribeResp, error)
	StartRealtimeTranscribeRawCleanup(ctx context.Context, req dto.RealtimeTranscribeRawCleanupStartReq) (*dto.RealtimeTranscribeRawCleanupStartResp, error)
	StopRealtimeTranscribeRawCleanup(ctx context.Context) (*dto.RealtimeTranscribeRawCleanupStopResp, error)
	GetRealtimeTranscribeRawCleanupStatus(ctx context.Context) dto.RealtimeTranscribeRawCleanupStatusResp
	RunRealtimeTranscribeRawCleanup(ctx context.Context) error
	// 异步保单手机号绑定
	TryAsyncBindPolicyPhoneBySummary(summaryReq dto.SaveTaskCallServiceSummaryReq, operator string)
}

const (
	callLossAlertChatID        = "oc_30cc64453d161104afa90b69ed62b90a"
	callLostAlertMinCount      = 10
	callLossAlertCooldownKey   = "eggtart:call_loss:last_alert"
	tiActionRingingTransfer    = "ringingTransfer"
	tiActionBusyTransfer       = "busyTransfer"
	tiEventRinging             = "ringing"
	tiBusyIb                   = "busyIb"
	llmAnalysisURL             = "https://eggtart-ai.tianjinzhaofa.cn/api/v1/llm_analysis"
	llmAnalysisTimeout         = 5 * time.Second
	complaintThreatCategory    = "COMPLAINT_THREAT"
	haloMentionCategory        = "HALO_METION"
	lawEnforcementSubType      = "LAW_ENFORCEMENT"
	payMentSubType             = "PAYMENT_CHANNEL"
	extremeBehaviorSubType     = "EXTREME_BEHAVIOR"
	complaintThreatInboundMin  = 2
	riskTagLevelS              = "S"
	riskTagNameComplaint       = "LLM检测投诉"
	riskTagCodeTransferPhone   = "TransferPhone"
	riskTagNameTransferPhone   = "支付通道转接"
	riskTagSourceSystemEggtart = "SYSTEM-EGGTART"
	llmUsersDictKey            = "llm_users"
	summaryTemplateIDOfficial  = "T6NJNBZ7S"
	summaryTemplateIDMedia     = "T6UFZCZUL"
)

var (
	callLossAlertAtUserIDs = []string{
		feishu.GuZuoYouUserID,
		//feishu.XiaoYangUserID,
		//feishu.AYangUserID,
		//feishu.ShuYingUserID,
		//feishu.LiuSuUserID,
		feishu.ChenQiErUserID,
		feishu.WanNingUserID,
		feishu.DaWeiUserID,
		feishu.XinDiUserID,
	}
)

type taskCallService struct {
	repo                   dao.TaskCallRepository
	readRepo               dao.TaskCallRepository
	ticketRecordRepo       dao.TicketRecordRepository
	userRepo               dao.UserRepository
	readUserRepo           dao.UserRepository
	dictRepo               dao.DictRepository
	associationRepo        dao.CallPhoneAssociationRepository
	ticketFeedbackLineRepo dao.TicketFeedbackFirstLineRepository
	ticketRepo             dao.TicketRepository
	subsidiaryRepo         dao.TaskCallSubsidiaryRepository
	recordingRetryRepo     dao.RecordingRetryTaskRepository
	smsSendLogRepo         dao.SMSSendLogRepository
	smsSendLogReadRepo     dao.SMSSendLogRepository
	cleanupManager         *realtimeTranscribeRawCleanupManager
}

var (
	taskCallServiceInstance *taskCallService
	taskCallOnce            sync.Once
)

const callbackUpdateDelay = 1000 * time.Millisecond

func GetTaskCallService() TaskCallService {
	taskCallOnce.Do(func() {
		taskCallServiceInstance = &taskCallService{
			repo:                   dao.NewTaskCallRepository(database.GetDB()),
			readRepo:               dao.NewTaskCallRepository(database.GetReadDB()),
			ticketRecordRepo:       dao.NewTicketRecordRepository(database.GetDB()),
			userRepo:               dao.NewUserRepository(database.GetDB()),
			readUserRepo:           dao.NewUserRepository(database.GetReadDB()),
			dictRepo:               dao.NewDictRepository(database.GetDB()),
			associationRepo:        dao.NewCallPhoneAssociationRepository(database.GetDB()),
			ticketFeedbackLineRepo: dao.NewTicketFeedbackFirstLineRepository(database.GetDB()),
			ticketRepo:             dao.NewTicketRepository(database.GetDB()),
			subsidiaryRepo:         dao.NewTaskCallSubsidiaryRepository(database.GetDB()),
			recordingRetryRepo:     dao.NewRecordingRetryTaskRepository(database.GetDB()),
			smsSendLogRepo:         dao.NewSMSSendLogRepository(database.GetDB()),
			smsSendLogReadRepo:     dao.NewSMSSendLogRepository(database.GetReadDB()),
		}
		taskCallServiceInstance.cleanupManager = newRealtimeTranscribeRawCleanupManager(taskCallServiceInstance)
	})
	return taskCallServiceInstance
}

func (s *taskCallService) getCleanupManager() *realtimeTranscribeRawCleanupManager {
	if s.cleanupManager == nil {
		s.cleanupManager = newRealtimeTranscribeRawCleanupManager(s)
	}
	return s.cleanupManager
}

// TryAsyncBindPolicyPhoneBySummary 异步保单手机号绑定逻辑
func (s *taskCallService) TryAsyncBindPolicyPhoneBySummary(summaryReq dto.SaveTaskCallServiceSummaryReq, operator string) {
	go s.asyncBindPolicyPhoneBySummary(summaryReq, operator)
}

func (s *taskCallService) asyncBindPolicyPhoneBySummary(summaryReq dto.SaveTaskCallServiceSummaryReq, operator string) {
	mainID := strings.TrimSpace(summaryReq.MainID)
	if mainID == "" || s.associationRepo == nil || s.repo == nil {
		return
	}
	for _, v := range summaryReq.Values {
		fieldID := strings.TrimSpace(v.FieldID)
		if fieldID != "FV886HAMG" {
			continue
		}
		fieldValue := ""
		switch val := v.FieldValue.(type) {
		case string:
			fieldValue = strings.TrimSpace(val)
		case float64:
			fieldValue = strconv.FormatFloat(val, 'f', 0, 64)
		case int:
			fieldValue = strconv.Itoa(val)
		default:
			if b, err := json.Marshal(val); err == nil {
				fieldValue = strings.Trim(string(b), "\"")
			}
		}
		if !isValidPhone(fieldValue) {
			continue
		}
		// 仅按 mainID 判断是否已存在有效关联
		exist, _ := s.associationRepo.FindLatestActiveByMainID(context.Background(), mainID)
		if exist != nil {
			continue
		}
		// 查询主通话 customerPhone
		taskCall, exists, _ := s.readRepo.FindTaskCallByMainUniqueId(context.Background(), mainID)
		if !exists || taskCall == nil {
			continue
		}
		customerPhone := strings.TrimSpace(taskCall.CustomerPhone)
		if customerPhone == "" || customerPhone == fieldValue {
			continue
		}
		// 插入关联
		row := &model.CallPhoneAssociation{
			MainID:        mainID,
			IncomingPhone: customerPhone,
			ProvidedPhone: fieldValue,
			CreatedBy:     operator,
			UpdatedBy:     operator,
		}
		_ = s.associationRepo.Create(context.Background(), row)
	}
}

// TiCallBackHandle 处理回调
func (s *taskCallService) TiCallBackHandle(ctx context.Context, callBackData req.TiCallBackReq) error {
	time.Sleep(callbackUpdateDelay)
	taskCall, exists, err := s.getTaskCallByMainUniqueId(ctx, callBackData.MainUniqueId)
	if err != nil {
		return fmt.Errorf("检查任务通话记录失败: %w", err)
	}

	if exists {
		if err := s.updateExistingTaskCall(ctx, taskCall, callBackData); err != nil {
			return err
		}
		return nil
	} else {
		return fmt.Errorf("TiCallBackHandle 处理回调失败: 任务通话记录不存在无法更新, MainUniqueId=%s", callBackData.MainUniqueId)
	}
}

func (s *taskCallService) TryAsyncCreateCallLossRecord(tiCall req.TiCallBackReq) {

	go s.asyncCreateCallLossRecord(tiCall)

	go s.asyncCreateTaskCallSubsidiary(tiCall)

	go s.asyncSaveTaskCallAIDetailByMainID(tiCall)
}

func (s *taskCallService) asyncSaveTaskCallAIDetailByMainID(tiCall req.TiCallBackReq) {
	mainID := strings.TrimSpace(tiCall.MainUniqueId)
	if mainID == "" {
		logger.Infof(nil, "异步保存AI机器人通话详情跳过: main_id为空")
		return
	}

	if _, err := GetClinkService().DetailCdrIntelligentAgent(context.Background(), mainID); err != nil {
		logger.Errorf(nil, "异步保存AI机器人通话详情失败: main_id=%s err=%v", mainID, err)
		return
	}

	logger.Infof(nil, "异步保存AI机器人通话详情成功: main_id=%s", mainID)
}

func (s *taskCallService) TryAsyncUpdateUserRiskTag(hangupReq req.TiCallHangUpReq) {

	go s.asyncUpdateUserRiskTag(hangupReq)
}

func (s *taskCallService) TryAsyncHandleOutboundFailSMS(hangupReq req.TiCallHangUpReq) {
	go s.asyncHandleOutboundFailSMS(hangupReq)
}

func (s *taskCallService) asyncUpdateUserRiskTag(hangupReq req.TiCallHangUpReq) {
	s.markUserRiskTag(milkteaapi.MarkUserRiskTagRequest{
		CallBackType:   milkteaapi.MarkUserRiskTagCallBackTypeCall,
		NumberTrunk:    strings.TrimSpace(hangupReq.NumberTrunk),
		CustomerNumber: strings.TrimSpace(hangupReq.CustomerNumber),
		MainUniqueID:   strings.TrimSpace(hangupReq.MainUniqueId),
	})
}

func (s *taskCallService) asyncHandleOutboundFailSMS(hangupReq req.TiCallHangUpReq) {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf(nil, "异步外呼失败短信处理panic: main_id=%s panic=%v", strings.TrimSpace(hangupReq.MainUniqueId), r)
		}
	}()
	mainID := strings.TrimSpace(hangupReq.MainUniqueId)
	if mainID == "" || s.userRepo == nil {
		return
	}

	if strings.TrimSpace(hangupReq.CallType) != "4" {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s call_type=%s 非外呼", mainID, strings.TrimSpace(hangupReq.CallType))
		return
	}

	callStatus := mapCdrStatusToCallStatus(hangupReq.Status)
	if callStatus != 1 {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s cdr_status=%d call_status=%d 非失败", mainID, hangupReq.Status, callStatus)
		return
	}

	phone := strings.TrimSpace(hangupReq.CustomerNumber)
	if !isValidPhone(phone) {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s customer_number=%s 非手机号", mainID, phone)
		return
	}

	cno := strings.TrimSpace(hangupReq.Cno)
	if cno == "" {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s cdr_cno为空", mainID)
		return
	}

	bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if s.smsSendLogReadRepo != nil {
		now := time.Now()
		startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		exists, existsErr := s.smsSendLogReadRepo.ExistsByScenePhoneAndCreatedAtRange(bgCtx, phone, startOfDay)
		if existsErr != nil {
			logger.Errorf(nil, "异步外呼失败短信处理查询发送记录失败: main_id=%s customer_phone=%s err=%v", mainID, phone, existsErr)
			return
		} else if exists {
			logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s customer_phone=%s 当天已发送", mainID, phone)
			return
		}
	}

	users, err := s.userRepo.FindByCnos(bgCtx, []string{cno})
	if err != nil {
		logger.Errorf(nil, "异步外呼失败短信处理查询用户失败: main_id=%s cdr_cno=%s err=%v", mainID, cno, err)
		return
	}
	if len(users) == 0 {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s cdr_cno=%s 用户不存在", mainID, cno)
		return
	}

	user := users[0]
	if !containsQno(user.Qnos, "0002") {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s cdr_cno=%s qnos=%v 非二线员工组", mainID, cno, user.Qnos)
		return
	}

	operatorEmail := strings.TrimSpace(user.Email)
	if operatorEmail == "" {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s cdr_cno=%s email为空", mainID, cno)
		return
	}

	loginBody, err := utils.GetCachedSupportLoginToken(bgCtx, operatorEmail)
	if err != nil {
		logger.Errorf(nil, "异步外呼失败短信处理登录失败: main_id=%s email=%s err=%v", mainID, operatorEmail, err)
		return
	}
	if loginBody == nil || strings.TrimSpace(loginBody.Token) == "" {
		logger.Errorf(nil, "异步外呼失败短信处理登录失败: main_id=%s email=%s token为空", mainID, operatorEmail)
		return
	}

	client := milkteaapi.NewClient("", nil)
	customerBody, err := client.GetCustomerInfo(bgCtx, strings.TrimSpace(loginBody.Token), milkteaapi.GetCustomerInfoRequest{TradeNo: phone})
	if err != nil {
		logger.Errorf(nil, "异步外呼失败短信处理查询客户信息失败: main_id=%s customer_number=%s err=%v", mainID, phone, err)
		return
	}

	customerName := ""
	customerGender := ""
	if customerBody != nil && len(customerBody.CustomerInfos) > 0 {
		customerName = strings.TrimSpace(customerBody.CustomerInfos[0].CustomerName)
		customerGender = strings.TrimSpace(customerBody.CustomerInfos[0].CustomerSex)
	}

	s.sendOutboundFailSMSPlaceholder(mainID, phone, cno, customerName, customerGender)
}

func containsQno(qnos []string, target string) bool {
	target = strings.TrimSpace(target)
	if target == "" {
		return false
	}
	for _, qno := range qnos {
		if strings.TrimSpace(qno) == target {
			return true
		}
	}
	return false
}

func (s *taskCallService) sendOutboundFailSMSPlaceholder(mainID, customerPhone, cno, customerName, customerGender string) {
	name := strings.TrimSpace(customerName)
	if name == "" {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s customer_phone=%s cdr_cno=%s customer_name为空", mainID, customerPhone, cno)
		return
	}

	sex := normalizeSMSGender(customerGender)
	if sex == "" {
		logger.Infof(nil, "异步外呼失败短信处理跳过: main_id=%s customer_phone=%s cdr_cno=%s customer_gender无效 original_gender=%s", mainID, customerPhone, cno, strings.TrimSpace(customerGender))
		return
	}

	msgID, err := sms.SendOutboundFailFollowupSMS(context.Background(), strings.TrimSpace(customerPhone), name, sex)
	if err != nil {
		logger.Errorf(nil, "异步外呼失败短信发送失败: main_id=%s customer_phone=%s cdr_cno=%s customer_name=%s customer_gender=%s err=%v", mainID, customerPhone, cno, name, sex, err)
		return
	}

	if s.smsSendLogRepo != nil {
		if saveErr := s.smsSendLogRepo.Create(context.Background(), &model.SMSSendLog{
			SMSScene:      "outbound_fail_followup",
			CustomerPhone: strings.TrimSpace(customerPhone),
			MainID:        strings.TrimSpace(mainID),
		}); saveErr != nil {
			logger.Errorf(nil, "异步外呼失败短信发送记录落库失败: main_id=%s customer_phone=%s cdr_cno=%s msg_id=%s err=%v", mainID, customerPhone, cno, msgID, saveErr)
		}
	}

	logger.Infof(nil, "异步外呼失败短信发送成功: main_id=%s customer_phone=%s cdr_cno=%s customer_name=%s customer_gender=%s msg_id=%s", mainID, customerPhone, cno, name, sex, msgID)
}

func normalizeSMSGender(gender string) string {
	g := strings.TrimSpace(gender)
	if g == "" {
		return ""
	}

	switch strings.ToLower(g) {
	case "1", "m", "male", "man", "男", "先生":
		return "先生"
	case "2", "f", "female", "woman", "女", "女士":
		return "女士"
	default:
		return ""
	}
}

func (s *taskCallService) TryAsyncMarkUserRiskTagBySummary(summaryReq dto.SaveTaskCallServiceSummaryReq) {

	go s.asyncMarkUserRiskTagBySummary(summaryReq)
}

func (s *taskCallService) asyncMarkUserRiskTagBySummary(summaryReq dto.SaveTaskCallServiceSummaryReq) {
	templateID := strings.TrimSpace(summaryReq.TemplateID)
	var calltype string
	if strings.EqualFold(templateID, summaryTemplateIDOfficial) {
		calltype = "官方来电"
	} else if strings.EqualFold(templateID, summaryTemplateIDMedia) {
		calltype = "媒体来电"
	} else {
		return
	}

	mainID := strings.TrimSpace(summaryReq.MainID)
	taskCall, exists, _ := s.readRepo.FindTaskCallByMainUniqueId(context.Background(), mainID)
	if !exists || taskCall == nil {
		logger.Infof(nil, "异步标记用户风险标签跳过: main_id=%s 任务通话记录不存在", mainID)
		return
	}

	incomingPhone := strings.TrimSpace(taskCall.CustomerPhone)
	targetPhone := incomingPhone
	if s.associationRepo != nil {
		if row, _ := s.associationRepo.FindLatestActiveByMainID(context.Background(), mainID); row != nil {
			relatedPhone := strings.TrimSpace(row.ProvidedPhone)
			if isValidPhone(relatedPhone) {
				targetPhone = relatedPhone
			}
		}
	}

	// 优先级：关联手机号 > 投保绑定手机号 > 来电手机号
	if targetPhone == incomingPhone && s.ticketFeedbackLineRepo != nil && s.ticketRepo != nil {
		firstLine, _ := s.ticketFeedbackLineRepo.FindLatestByMainID(context.Background(), mainID)
		if firstLine != nil && firstLine.TicketID > 0 {
			if ticket, _ := s.ticketRepo.FindByID(context.Background(), firstLine.TicketID); ticket != nil {
				policyholderPhone := strings.TrimSpace(ticket.PolicyholderPhone)
				if isValidPhone(policyholderPhone) {
					targetPhone = policyholderPhone
				}
			}
		}
	}

	s.markUserRiskTag(milkteaapi.MarkUserRiskTagRequest{
		CallBackType:   milkteaapi.MarkUserRiskTagCallBackTypeServiceSummary,
		CustomerNumber: targetPhone,
		CallType:       calltype,
		MainUniqueID:   mainID,
	})
}

func (s *taskCallService) markUserRiskTag(reqBody milkteaapi.MarkUserRiskTagRequest) {
	if !isValidPhone(reqBody.CustomerNumber) {
		matchedTrunk, err := s.isIncomingTrunkNumber(reqBody)
		if err != nil {
			logger.Errorf(nil, "异步标记用户风险标签跳过: customer_number=%s 不是有效手机号且查询中继号失败 err=%v", reqBody.CustomerNumber, err)
			return
		}
		if !matchedTrunk {
			logger.Infof(nil, "异步标记用户风险标签跳过: customer_number=%s 不是有效手机号且不在中继号列表", reqBody.CustomerNumber)
			return
		}
		if err := s.createTransferPhoneRiskTagByMainID(strings.TrimSpace(reqBody.MainUniqueID)); err != nil {
			logger.Errorf(nil, "异步标记用户风险标签失败: customer_number=%s 命中中继号列表后处理失败 err=%v", reqBody.CustomerNumber, err)
		}
		return
	}
	client := milkteaapi.NewClient("", nil)

	resp, err := client.MarkUserRiskTag(context.Background(), reqBody)
	if err != nil {
		logger.Errorf(nil, "异步请求风险标记失败: customer_phone=%s err=%v", reqBody.CustomerNumber, err)
		return
	}
	logger.Infof(nil, "异步请求风险标记成功: customer_phone=%s code=%d message=%s", reqBody.CustomerNumber, resp.Code, resp.Message)
}

func (s *taskCallService) createTransferPhoneRiskTagByMainID(mainID string) error {
	if s.associationRepo == nil {
		return errors.New("call phone association repository is nil")
	}
	if mainID == "" {
		return errors.New("main_id is empty")
	}

	association, err := s.associationRepo.FindLatestActiveByMainID(context.Background(), mainID)
	if err != nil {
		return fmt.Errorf("find latest active association by main_id failed: %w", err)
	}
	if association == nil {
		logger.Infof(nil, "异步标记用户风险标签跳过: main_id=%s 未找到手机号关联记录", mainID)
		return nil
	}

	providedPhone := strings.TrimSpace(association.ProvidedPhone)
	if !isValidPhone(providedPhone) {
		logger.Infof(nil, "异步标记用户风险标签跳过: main_id=%s provided_phone=%s 不是有效手机号", mainID, providedPhone)
		return nil
	}

	token, err := s.getSupportLoginTokenByMainUniqueID(mainID)
	if err != nil {
		return fmt.Errorf("get support login token failed: %w", err)
	}

	client := milkteaapi.NewClient("", nil)
	_, err = client.CreateUserRiskTag(context.Background(), token, milkteaapi.CreateUserRiskTagRequest{
		Phone:     providedPhone,
		TagLevel:  riskTagLevelS,
		TagCode:   riskTagCodeTransferPhone,
		TagName:   riskTagNameTransferPhone,
		TagSource: riskTagSourceSystemEggtart,
		Remark:    mainID,
	})
	if err != nil {
		return fmt.Errorf("create user risk tag failed: %w", err)
	}

	logger.Infof(nil, "异步标记用户风险标签成功: main_id=%s provided_phone=%s tag_code=%s", mainID, providedPhone, riskTagCodeTransferPhone)
	return nil
}

func (s *taskCallService) isIncomingTrunkNumber(reqBody milkteaapi.MarkUserRiskTagRequest) (bool, error) {
	numberTrunk := strings.TrimSpace(reqBody.NumberTrunk)
	if numberTrunk == "" {
		return false, nil
	}

	bearerToken, err := s.getSupportLoginTokenByMainUniqueID(strings.TrimSpace(reqBody.MainUniqueID))
	if err != nil {
		return false, err
	}

	client := milkteaapi.NewClient("", nil)
	list, err := client.IncomingCallTrunkList(context.Background(), bearerToken)
	if err != nil {
		return false, err
	}

	for _, trunkNumber := range list {
		if strings.TrimSpace(trunkNumber) == numberTrunk {
			return true, nil
		}
	}

	return false, nil
}

func (s *taskCallService) getSupportLoginTokenByMainUniqueID(mainUniqueID string) (string, error) {
	if s.repo == nil {
		return "", errors.New("task call repository is nil")
	}
	if s.userRepo == nil {
		return "", errors.New("user repository is nil")
	}
	if mainUniqueID == "" {
		return "", errors.New("main_unique_id is empty")
	}

	taskCall, exists, err := s.readRepo.FindTaskCallByMainUniqueId(context.Background(), mainUniqueID)
	if err != nil {
		return "", fmt.Errorf("find task call by main_unique_id failed: %w", err)
	}
	if !exists || taskCall == nil {
		return "", fmt.Errorf("task call not found by main_unique_id=%s", mainUniqueID)
	}

	seatName := strings.TrimSpace(taskCall.SeatName)
	if seatName == "" {
		return "", fmt.Errorf("seat_code is empty by main_unique_id=%s", mainUniqueID)
	}

	user, err := s.userRepo.FindByUsername(context.Background(), seatName)
	if err != nil {
		return "", fmt.Errorf("find user by username failed: username=%s err=%w", seatName, err)
	}
	if user == nil {
		return "", fmt.Errorf("user not found by username=%s", seatName)
	}

	email := strings.TrimSpace(user.Email)
	if email == "" {
		return "", fmt.Errorf("user email is empty: username=%s", seatName)
	}

	loginBody, err := utils.GetCachedSupportLoginToken(context.Background(), email)
	if err != nil {
		return "", fmt.Errorf("get cached support login token failed: email=%s err=%w", email, err)
	}
	if loginBody == nil || strings.TrimSpace(loginBody.Token) == "" {
		return "", fmt.Errorf("support login token is empty: email=%s", email)
	}

	return strings.TrimSpace(loginBody.Token), nil
}

func (s *taskCallService) asyncCreateTaskCallSubsidiary(tiCall req.TiCallBackReq) {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf(nil, "异步保存通话标签附属表panic: main_id=%s panic=%v", strings.TrimSpace(tiCall.MainUniqueId), r)
		}
	}()

	if s.subsidiaryRepo == nil {
		logger.Infof(nil, "异步保存通话标签附属表跳过: repository 未初始化")
		return
	}

	mainID := strings.TrimSpace(tiCall.MainUniqueId)
	if mainID == "" {
		logger.Infof(nil, "异步保存通话标签附属表跳过: main_id为空")
		return
	}

	phone := strings.TrimSpace(tiCall.CustomerNumber)
	if !isValidPhone(phone) {
		logger.Infof(nil, "异步保存通话标签附属表跳过: main_id=%s customer_phone=%s 非法", mainID, phone)
		return
	}

	bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client := milkteaapi.NewClient("", nil)
	resp, err := client.LatestUserRiskTag(bgCtx, phone)
	if err != nil {
		logger.Errorf(nil, "异步保存通话标签附属表查询标签失败: main_id=%s customer_phone=%s err=%v", mainID, phone, err)
		return
	}

	// 仅在三方成功返回且有有效标签信息时入库。
	if resp == nil || resp.Code != 0 || resp.Body == nil {
		logger.Infof(nil, "异步保存通话标签附属表跳过: main_id=%s customer_phone=%s 三方响应不满足入库条件", mainID, phone)
		return
	}

	tagCode := strings.TrimSpace(resp.Body.TagCode)
	tagName := strings.TrimSpace(resp.Body.TagName)
	if tagCode == "" || tagName == "" {
		logger.Infof(nil, "异步保存通话标签附属表跳过: main_id=%s customer_phone=%s 标签信息为空", mainID, phone)
		return
	}

	row := &model.TaskCallSubsidiary{
		MainID:        mainID,
		CustomerPhone: phone,
		TagCode:       tagCode,
		TagLevel:      strings.TrimSpace(resp.Body.TagLevel),
		TagName:       tagName,
		IsDeleted:     0,
	}
	if err := s.subsidiaryRepo.Create(bgCtx, row); err != nil {
		logger.Errorf(nil, "异步保存通话标签附属表失败: main_id=%s customer_phone=%s err=%v", mainID, phone, err)
		return
	}

	logger.Infof(nil, "异步保存通话标签附属表成功: main_id=%s customer_phone=%s tag_code=%s", mainID, phone, tagCode)
}

func isValidPhone(phone string) bool {
	if phone == "" {
		return false
	}

	// 去除可能的空格和特殊字符
	phone = strings.TrimSpace(phone)
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, phone)

	return matched
}

//nolint:all
func (s *taskCallService) asyncCreateCallLossRecord(tiCall req.TiCallBackReq) {
	const (
		maxRetry      = 3
		retryInterval = 5 * time.Second
	)

	defer func() {
		if r := recover(); r != nil {
			logger.Errorf(nil, "异步呼损处理panic: main_id=%s panic=%v", strings.TrimSpace(tiCall.MainUniqueId), r)
		}
	}()

	mainID := strings.TrimSpace(tiCall.MainUniqueId)
	if mainID == "" {
		logger.Infof(nil, "异步呼损处理跳过: main_id为空")
		return
	}

	// callStatus: 1=未接通, 2=已接通
	callStatus := mapCdrStatusToCallStatus(tiCall.CdrStatus)
	if callStatus == 0 {
		logger.Infof(nil, "异步呼损处理跳过: main_id=%s 未识别的cdr_status=%d", mainID, tiCall.CdrStatus)
		return
	}

	// 已接通走更新分支：按手机号批量更新为已处理。
	if callStatus == 2 {
		customerPhone := strings.TrimSpace(tiCall.CustomerNumber)
		if customerPhone == "" {
			logger.Infof(nil, "异步呼损处理更新分支跳过: main_id=%s customer_phone为空", mainID)
			return
		}

		rowsAffected, updateErr := s.repo.UpdateTaskCallLossCdrHandleStatusByCustomerPhone(context.Background(), customerPhone)
		if updateErr != nil {
			logger.Errorf(nil, "异步呼损处理更新分支失败: main_id=%s customer_phone=%s err=%v", mainID, customerPhone, updateErr)
			return
		}
		if rowsAffected == 0 {
			logger.Infof(nil, "异步呼损处理更新分支未命中记录: main_id=%s customer_phone=%s", mainID, customerPhone)
			return
		}

		logger.Infof(nil, "异步呼损处理更新分支成功: main_id=%s customer_phone=%s updated=%d", mainID, customerPhone, rowsAffected)
		return
	}

	// 处理呼入（1）。外呼不进入呼损新增/更新流程。
	if tiCall.CallType != 1 {
		logger.Infof(nil, "异步呼损处理跳过: main_id=%s call_type=%d 非呼入", mainID, tiCall.CallType)
		return
	}
	//调用三方接口 执行自主退短信任务
	s.tryAsyncSaveSMSCallTask(tiCall)
	var (
		cdrDetail *clinkcc.DetailCdrIbResponse
		err       error
	)
	// 仅有“呼入未接通”会走到这里，执行新增逻辑。

	for attempt := 1; attempt <= maxRetry; attempt++ {
		cdrDetail, err = s.GetCallDetailFromClinkByMainID(context.Background(), mainID)
		if err == nil && cdrDetail != nil {
			logger.Infof(nil, "异步新增呼损记录-获取话单详情成功: main_id=%s attempt=%d/%d call_status=%d call_type=%d cdr_detail=%+v", mainID, attempt, maxRetry, callStatus, tiCall.CallType, cdrDetail)
			logger.InfoJSON(nil, "异步新增呼损记录-获取话单详情成功 JSON", cdrDetail)
			break
		}

		if attempt < maxRetry {
			time.Sleep(retryInterval)
		}
	}

	if err != nil || cdrDetail == nil {
		logger.Errorf(nil, "异步新增呼损记录-获取话单详情重试失败: main_id=%s err=%v detail_nil=%t", mainID, err, cdrDetail == nil)
		return
	}

	records, buildErr := buildTaskCallLossCdrDetails(cdrDetail)
	if buildErr != nil {
		logger.Errorf(nil, "异步新增呼损记录-构建话单详情保存数据失败: main_id=%s err=%v", mainID, buildErr)
		return
	}
	if len(records) == 0 {
		logger.Infof(nil, "异步新增呼损记录-无需保存话单详情: main_id=%s", mainID)
		return
	}

	for _, record := range records {
		//实际只会循环一次
		nextCallMissCount, countErr := s.readRepo.GetNextCallMissCountByCustomerPhone(context.Background(), record.CustomerNumber)
		if countErr != nil {
			logger.Errorf(nil, "异步新增呼损记录-计算call_miss_count失败: main_id=%s customer_phone=%s err=%v", record.MainUniqueID, record.CustomerNumber, countErr)
			continue
		}
		record.CallMissCount = nextCallMissCount

		if saveErr := s.repo.CreateTaskCallLossCdrDetail(context.Background(), record); saveErr != nil {
			logger.Errorf(nil, "异步新增呼损记录-保存话单详情失败: main_id=%s request_id=%s call_id=%s err=%v", record.MainUniqueID, record.RequestID, record.CallID, saveErr)
			continue
		}
		logger.Infof(nil, "异步新增呼损记录-保存话单详情成功: main_id=%s request_id=%s call_id=%s call_miss_count=%d", record.MainUniqueID, record.RequestID, record.CallID, record.CallMissCount)
	}
}

func (s *taskCallService) ListCallLossDetails(ctx context.Context, req dto.TaskCallLossDetailListReq) ([]dto.TaskCallLossDetailItem, int64, error) {
	query, err := buildTaskCallLossQuery(req, "")
	if err != nil {
		return nil, 0, err
	}

	rows, total, err := s.readRepo.FindTaskCallLossCdrDetails(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	return buildTaskCallLossDetailItems(rows), total, nil
}

func (s *taskCallService) ListMyCallLossDetails(ctx context.Context, userID uint, req dto.TaskCallLossDetailListReq) ([]dto.TaskCallLossDetailItem, int64, error) {
	if userID == 0 {
		return nil, 0, fmt.Errorf("用户ID无效")
	}

	query, err := buildTaskCallLossQuery(req, strconv.FormatUint(uint64(userID), 10))
	if err != nil {
		return nil, 0, err
	}

	rows, total, err := s.readRepo.FindTaskCallLossCdrDetails(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	return buildTaskCallLossDetailItems(rows), total, nil
}

func (s *taskCallService) AssignCallLossDetails(ctx context.Context, req dto.TaskCallLossAssignReq) (*dto.TaskCallLossAssignResp, error) {
	if len(req.AssignRules) == 0 {
		return nil, fmt.Errorf("assignRules 不能为空")
	}

	targetIDs := make([]uint64, 0)
	if req.AllSelected {
		query, err := buildTaskCallLossQuery(req.Query, "")
		if err != nil {
			return nil, err
		}

		ids, err := s.readRepo.FindTaskCallLossCdrDetailIDs(ctx, query)
		if err != nil {
			return nil, err
		}
		targetIDs = ids
	} else {
		targetIDs = append(targetIDs, req.SelectedIDs...)
	}

	targetIDs = dedupUint64KeepOrder(targetIDs)
	resp := &dto.TaskCallLossAssignResp{
		TotalTarget: len(targetIDs),
		RuleResults: make([]dto.TaskCallLossAssignRuleResult, 0, len(req.AssignRules)),
	}
	if len(targetIDs) == 0 {
		return resp, nil
	}

	cursor := 0
	for _, rule := range req.AssignRules {
		seatID := strings.TrimSpace(strconv.Itoa(rule.SeatID))
		seatName := strings.TrimSpace(rule.SeatName)
		requested := rule.Count
		result := dto.TaskCallLossAssignRuleResult{SeatID: seatID, SeatName: seatName, RequestedCount: requested}
		if seatID == "" || requested <= 0 || cursor >= len(targetIDs) {
			resp.RuleResults = append(resp.RuleResults, result)
			continue
		}

		end := cursor + requested
		if end > len(targetIDs) {
			end = len(targetIDs)
		}
		chunk := targetIDs[cursor:end]
		rows, err := s.repo.BatchUpdateTaskCallLossCdrSeatIDByIDs(ctx, chunk, seatID, seatName)
		if err != nil {
			return nil, err
		}
		result.AssignedCount = int(rows)
		resp.AssignedCount += int(rows)
		resp.RuleResults = append(resp.RuleResults, result)
		cursor = end
	}

	if len(targetIDs)-cursor > 0 {
		resp.UnassignedCount = len(targetIDs) - cursor
	}

	return resp, nil
}

func buildTaskCallLossQuery(req dto.TaskCallLossDetailListReq, seatID string) (dao.TaskCallLossCdrDetailsQuery, error) {
	var (
		startFrom *time.Time
		startTo   *time.Time
	)

	if from := strings.TrimSpace(req.StartTimeFrom); from != "" {
		parsed, parseErr := time.ParseInLocation("2006-01-02 15:04:05", from, time.Local)
		if parseErr != nil {
			return dao.TaskCallLossCdrDetailsQuery{}, fmt.Errorf("开始时间格式错误，应为yyyy-MM-dd HH:mm:ss")
		}
		startFrom = &parsed
	}
	if to := strings.TrimSpace(req.StartTimeTo); to != "" {
		parsed, parseErr := time.ParseInLocation("2006-01-02 15:04:05", to, time.Local)
		if parseErr != nil {
			return dao.TaskCallLossCdrDetailsQuery{}, fmt.Errorf("结束时间格式错误，应为yyyy-MM-dd HH:mm:ss")
		}
		startTo = &parsed
	}

	return dao.TaskCallLossCdrDetailsQuery{
		CustomerNumber: req.CustomerNumber,
		MainUniqueID:   req.MainUniqueID,
		DepartCode:     req.DepartCode,
		StatusResult:   req.StatusResult,
		Hotline:        req.Hotline,
		SeatID:         seatID,
		SeatName:       req.SeatName,
		FirstCallQno:   req.FirstCallQno,
		StartTimeFrom:  startFrom,
		StartTimeTo:    startTo,
		HandleStatus:   req.HandleStatus,
		Page:           req.Page,
		PageSize:       req.PageSize,
	}, nil
}

func buildTaskCallLossDetailItems(rows []model.TaskCallLossCdrDetail) []dto.TaskCallLossDetailItem {
	items := make([]dto.TaskCallLossDetailItem, 0, len(rows))
	for _, row := range rows {
		callStartTime := ""
		if row.CallStartTime != nil {
			callStartTime = row.CallStartTime.Format("2006-01-02 15:04:05")
		} else if row.StartTime > 0 {
			callStartTime = time.Unix(int64(row.StartTime), 0).Format("2006-01-02 15:04:05")
		}

		inboundIVR := extractFirstIVRName(row.IvrFlows)
		if inboundIVR == "" {
			inboundIVR = strings.TrimSpace(row.IvrName)
		}

		items = append(items, dto.TaskCallLossDetailItem{
			ID:             row.ID,
			MainUniqueID:   strings.TrimSpace(row.MainUniqueID),
			DepartCode:     strings.TrimSpace(row.DepartCode),
			CustomerNumber: strings.TrimSpace(row.CustomerNumber),
			Hotline:        strings.TrimSpace(row.Hotline),
			InboundIVR:     inboundIVR,
			StatusResult:   strings.TrimSpace(row.StatusResult),
			CallStartTime:  callStartTime,
			HandleSeconds:  row.HandleSeconds,
			HandleSecondsS: row.HandleSeconds,
			HandleTimeText: formatDurationZh(row.HandleSeconds),
			FirstCallQname: strings.TrimSpace(row.FirstCallQname),
			FirstCallCname: strings.TrimSpace(row.FirstCallCname),
			FirstCallCno:   strings.TrimSpace(row.FirstCallCno),
			CallMissCount:  row.CallMissCount,
			HandleStatus:   row.HandleStatus,
			SeatName:       strings.TrimSpace(row.SeatName),
			Remark:         strings.TrimSpace(row.Remark),
		})
	}

	return items
}

func dedupUint64KeepOrder(ids []uint64) []uint64 {
	seen := make(map[uint64]struct{}, len(ids))
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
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

const smsCallTaskBusinessScene = 59

func (s *taskCallService) tryAsyncSaveSMSCallTask(tiCall req.TiCallBackReq) {
	callID := strings.TrimSpace(tiCall.MainUniqueId)
	customerNumber := strings.TrimSpace(tiCall.CustomerNumber)
	gatewayNumber := strings.TrimSpace(tiCall.NumberTrunk)
	if callID == "" || customerNumber == "" || gatewayNumber == "" {
		logger.Infof(nil, "异步自主退短信任务跳过: main_id=%s customer_number=%s gateway_number=%s", callID, customerNumber, gatewayNumber)
		return
	}

	ctx := context.Background()
	operatorEmail, err := s.resolveSMSCallTaskOperatorEmail(ctx, tiCall)
	if err != nil {
		logger.Errorf(nil, "异步自主退短信任务获取操作人失败: main_id=%s err=%v", callID, err)
		return
	}
	if operatorEmail == "" {
		logger.Infof(nil, "异步自主退短信任务跳过: main_id=%s 未找到可用邮箱", callID)
		return
	}

	client := milkteaapi.NewClient("", nil)
	loginBody, err := utils.GetCachedSupportLoginToken(ctx, operatorEmail)
	if err != nil {
		logger.Errorf(nil, "异步自主退短信任务登录失败: main_id=%s email=%s err=%v", callID, operatorEmail, err)
		return
	}

	err = client.SaveSMSCallTask(ctx, loginBody.Token, callID, customerNumber, tiCall.StartTime, tiCall.EndTime, gatewayNumber, smsCallTaskBusinessScene)
	if err != nil {
		logger.Errorf(nil, "异步自主退短信任务调用失败: main_id=%s err=%v", callID, err)
		return
	}

	logger.Infof(nil, "异步自主退短信任务调用成功: main_id=%s customer_number=%s gateway_number=%s", callID, customerNumber, gatewayNumber)
}

func (s *taskCallService) resolveSMSCallTaskOperatorEmail(ctx context.Context, tiCall req.TiCallBackReq) (string, error) {
	cnos := make([]string, 0, 2)
	for _, cno := range []string{tiCall.CdrCno, tiCall.FirstCallCno} {
		trimmed := strings.TrimSpace(cno)
		if trimmed == "" {
			continue
		}
		cnos = append(cnos, trimmed)
	}
	if len(cnos) == 0 {
		return "", nil
	}

	users, err := s.userRepo.FindByCnos(ctx, cnos)
	if err != nil {
		return "", err
	}
	if len(users) == 0 {
		return "", nil
	}

	userByCno := make(map[string]model.User, len(users))
	for _, user := range users {
		userByCno[fmt.Sprintf("%04d", user.ID)] = user
	}

	for _, cno := range cnos {
		user, ok := userByCno[cno]
		if !ok {
			continue
		}
		email := strings.TrimSpace(user.Email)
		if email != "" {
			return email, nil
		}
	}

	return "", nil
}

func formatDurationZh(seconds int) string {
	if seconds <= 0 {
		return "0秒"
	}

	day := seconds / 86400
	seconds %= 86400
	hour := seconds / 3600
	seconds %= 3600
	minute := seconds / 60
	second := seconds % 60

	parts := make([]string, 0, 4)
	if day > 0 {
		parts = append(parts, fmt.Sprintf("%d天", day))
	}
	if day > 0 || hour > 0 {
		parts = append(parts, fmt.Sprintf("%d小时", hour))
	}
	if day > 0 || hour > 0 || minute > 0 {
		parts = append(parts, fmt.Sprintf("%d分", minute))
	}
	parts = append(parts, fmt.Sprintf("%d秒", second))

	return strings.Join(parts, "")
}

func mapCdrStatusToCallStatus(cdrStatus int) int {
	switch cdrStatus {
	case 1, 31, 33, 41, 43, 50, 52:
		return 2
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 30, 32, 34, 40, 42, 51:
		return 1
	default:
		// Unknown status is treated as not connected.
		return 0
	}
}

func buildTaskCallLossCdrDetails(resp *clinkcc.DetailCdrIbResponse) ([]model.TaskCallLossCdrDetail, error) {
	if resp == nil || len(resp.CdrIbDetail) == 0 {
		return nil, nil
	}

	records := make([]model.TaskCallLossCdrDetail, 0, len(resp.CdrIbDetail))
	for _, detail := range resp.CdrIbDetail {
		record, err := buildTaskCallLossCdrDetail(resp.RequestID, detail)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

func buildTaskCallLossCdrDetail(requestID string, detail clinkcc.CdrIbDetailItem) (model.TaskCallLossCdrDetail, error) {
	userField, err := normalizeJSONString(detail.UserField)
	if err != nil {
		return model.TaskCallLossCdrDetail{}, fmt.Errorf("marshal user_field failed: %w", err)
	}
	tagNames, err := marshalJSONString(detail.TagNames)
	if err != nil {
		return model.TaskCallLossCdrDetail{}, fmt.Errorf("marshal tag_names failed: %w", err)
	}
	investigation, err := marshalJSONString(detail.Investigation)
	if err != nil {
		return model.TaskCallLossCdrDetail{}, fmt.Errorf("marshal investigation failed: %w", err)
	}
	ivrFlows, err := marshalJSONString(detail.IvrFlows)
	if err != nil {
		return model.TaskCallLossCdrDetail{}, fmt.Errorf("marshal ivr_flows failed: %w", err)
	}
	callStartTime, err := convertTimestampIntToTime(detail.StartTime)
	if err != nil {
		return model.TaskCallLossCdrDetail{}, fmt.Errorf("convert start_time failed: %w", err)
	}

	return model.TaskCallLossCdrDetail{
		RequestID:             strings.TrimSpace(requestID),
		MainUniqueID:          strings.TrimSpace(detail.MainUniqueID),
		CallID:                strings.TrimSpace(detail.CallID),
		CustomerNumber:        strings.TrimSpace(detail.CustomerNumber),
		CustomerNumberEncrypt: strings.TrimSpace(detail.CustomerNumberEncrypt),
		CustomerProvince:      strings.TrimSpace(detail.CustomerProvince),
		CustomerCity:          strings.TrimSpace(detail.CustomerCity),
		FirstCallNumber:       strings.TrimSpace(detail.FirstCallNumber),
		FirstCallCno:          strings.TrimSpace(detail.FirstCallCno),
		FirstCallCname:        strings.TrimSpace(detail.FirstCallCname),
		FirstCallQno:          strings.TrimSpace(detail.FirstCallQno),
		FirstCallQname:        strings.TrimSpace(detail.FirstCallQname),
		IvrName:               strings.TrimSpace(detail.IvrName),
		Hotline:               strings.TrimSpace(detail.Hotline),
		HotlineName:           strings.TrimSpace(detail.HotlineName),
		Xnumber:               strings.TrimSpace(detail.Xnumber),
		Status:                strings.TrimSpace(detail.Status),
		StatusResult:          strings.TrimSpace(detail.StatusResult),
		StatusRobot:           strings.TrimSpace(detail.StatusRobot),
		WebrtcCallID:          strings.TrimSpace(detail.WebrtcCallID),
		RecordFile:            strings.TrimSpace(detail.RecordFile),
		OnHookSource:          strings.TrimSpace(detail.OnHookSource),
		InvestigationKeys:     detail.InvestigationKeys,
		AgentAnswerInTime:     strings.TrimSpace(detail.AgentAnswerInTime),
		Evaluation:            strings.TrimSpace(detail.Evaluation),
		UserField:             userField,
		TagNames:              tagNames,
		HandleStatus:          0,
		Investigation:         investigation,
		IvrFlows:              ivrFlows,
		StartTime:             detail.StartTime,
		CallStartTime:         callStartTime,
		EndTime:               detail.EndTime,
		BridgeTime:            detail.BridgeTime,
		BridgeDuration:        detail.BridgeDuration,
		TotalDuration:         detail.TotalDuration,
		FirstJoinQueueTime:    detail.FirstJoinQueueTime,
		FirstLeaveQueueTime:   detail.FirstLeaveQueueTime,
		FirstQueueDuration:    int(detail.FirstQueueDuration),
		SayVoiceDuration:      detail.SayVoiceDuration,
		MarkData:              detail.MarkData,
		RtcUID:                strings.TrimSpace(detail.RtcUID),
		BindType:              detail.BindType,
	}, nil
}

func marshalJSONString(v any) (*string, error) {
	bytes, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	result := string(bytes)
	return &result, nil
}

func normalizeJSONString(raw string) (*string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if json.Valid([]byte(raw)) {
		return &raw, nil
	}
	return marshalJSONString(raw)
}

func extractFirstIVRName(ivrFlows *string) string {
	if ivrFlows == nil {
		return ""
	}
	raw := strings.TrimSpace(*ivrFlows)
	if raw == "" {
		return ""
	}

	var flows []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(raw), &flows); err != nil || len(flows) == 0 {
		return ""
	}
	return strings.TrimSpace(flows[0].Name)
}

// GetCallDetailFromClinkByMainID 查询Clink呼入话单详情（对外复用入口）
func (s *taskCallService) GetCallDetailFromClinkByMainID(ctx context.Context, mainId string) (*clinkcc.DetailCdrIbResponse, error) {
	_ = ctx
	mainId = strings.TrimSpace(mainId)
	if mainId == "" {
		return nil, fmt.Errorf("mainId 不能为空")
	}

	return s.getCallDetailFromClink(mainId)
}

// GetOutboundCallDetailFromClinkByMainID 查询Clink外呼话单详情（对外复用入口）
func (s *taskCallService) GetOutboundCallDetailFromClinkByMainID(ctx context.Context, mainId string) (*clinkcc.CdrObDetailsResponse, error) {
	_ = ctx
	mainId = strings.TrimSpace(mainId)
	if mainId == "" {
		return nil, fmt.Errorf("mainId 不能为空")
	}

	return s.getOutboundCallDetailFromClink(mainId)
}

// getCallDetailFromClink 从Clink获取话单详情
func (s *taskCallService) getCallDetailFromClink(mainId string) (*clinkcc.DetailCdrIbResponse, error) {
	client := clinkcc.GetClient()
	if client == nil {
		return nil, fmt.Errorf("clink client not initialized")
	}

	resp, err := client.DetailCdrIb(&clinkcc.DetailCdrIbRequest{
		MainUniqueID: mainId,
	})
	if err != nil {
		return nil, fmt.Errorf("调用Clink detail_cdr_ib接口失败: %w", err)
	}

	return resp, nil
}

// getOutboundCallDetailFromClink 从Clink获取外呼话单详情
func (s *taskCallService) getOutboundCallDetailFromClink(mainId string) (*clinkcc.CdrObDetailsResponse, error) {
	client := clinkcc.GetClient()
	if client == nil {
		return nil, fmt.Errorf("clink client not initialized")
	}

	resp, err := client.CdrObDetails(&clinkcc.CdrObDetailsRequest{
		MainUniqueID: mainId,
	})
	if err != nil {
		return nil, fmt.Errorf("调用Clink cdr_ob_details接口失败: %w", err)
	}

	return resp, nil
}

// convertTimestampIntToTimeForLoss 将时间戳转换为time.Time（用于呼损记录）
//func convertTimestampIntToTimeForLoss(ts int64) time.Time {
//	if ts == 0 {
//		return time.Now()
//	}
//	// 判断是秒还是毫秒
//	if ts > 1e12 { //nolint:mnd
//		// 毫秒
//		return time.Unix(0, ts*int64(time.Millisecond))
//	}
//	// 秒
//	return time.Unix(ts, 0)
//}

func (s *taskCallService) TiChildCallBackHandle(ctx context.Context, data req.TiChildCallBackReq) error {
	mainUniqueID := req.TiChildValueToString(data.MainUniqueID)
	if mainUniqueID == "" {
		return fmt.Errorf("mainUniqueId 不能为空")
	}

	row := model.TiChildCallBackRaw{
		MainUniqueID:   mainUniqueID,
		UniqueID:       req.TiChildValueToString(data.UniqueID),
		EnterpriseID:   req.TiChildValueToInt(data.EnterpriseID),
		CallType:       req.TiChildValueToInt(data.CallType),
		DetailCallType: req.TiChildValueToInt(data.DetailCallType),
		StartTime:      req.TiChildValueToInt64(data.StartTime),
		AnswerTime:     req.TiChildValueToInt64(data.AnswerTime),
		EndTime:        req.TiChildValueToInt64(data.EndTime),
		CustomerNumber: req.TiChildValueToString(data.CustomerNumber),
		Cno:            req.TiChildValueToString(data.Cno),
		RecordFile:     req.TiChildValueToString(data.RecordFile),
		ObSipCause:     req.TiChildValueToString(data.ObSipCause),
		ObSipCauseRaw:  req.TiChildValueToString(data.ObSipCauseRaw),
	}

	if err := s.repo.CreateTiChildCallBackRaw(ctx, row); err != nil {
		return fmt.Errorf("保存子话单回调数据失败: %w", err)
	}
	return nil
}

func (s *taskCallService) TiRealtimeTranscribeCallBackHandle(ctx context.Context, data req.TiRealtimeTranscribeCallBackReq, rawBody string) error {
	mainUniqueID := data.GetMainUniqueID()
	if mainUniqueID == "" {
		return fmt.Errorf("mainUniqueId 不能为空")
	}

	sentenceID := data.GetSentenceID()
	if sentenceID == "" {
		sentenceID = buildFallbackSentenceID(data, rawBody)
	}

	row := model.TiRealtimeTranscribeCallBackRaw{
		MainUniqueID:           mainUniqueID,
		UniqueID:               strings.TrimSpace(data.UniqueID),
		SentenceID:             sentenceID,
		SentenceIndex:          &data.SentenceIndex,
		SentenceBeginTimestamp: &data.SentenceBeginTimestamp,
		MonitorSide:            &data.MonitorSide,
		Finish:                 &data.Finish,
		EnterpriseID:           &data.EnterpriseID,
		Cno:                    strings.TrimSpace(data.Cno),
		Text:                   strings.TrimSpace(data.Text),
		BeginTime:              &data.BeginTime,
		EndTime:                &data.EndTime,
		SentenceType:           strings.TrimSpace(data.SentenceType),
		RawBody:                strings.TrimSpace(rawBody),
	}

	if err := s.repo.CreateTiRealtimeTranscribeCallBackRaw(ctx, row); err != nil {
		return fmt.Errorf("保存实时转写回调数据失败: %w", err)
	}

	//shouldForward, err := s.shouldForwardRealtimeTranscribeToLLMAnalysis(ctx, data.Cno)
	//if err != nil {
	//	logger.ErrorfCtxf(ctx, "查询 LLM 分析用户字典失败，忽略错误继续返回成功: mainUniqueId=%s sentenceId=%s cno=%s err=%v", mainUniqueID, sentenceID, data.Cno, err)
	//	return nil
	//}
	//if shouldForward {
	analysisReq := data
	analysisReq.SentenceID = sentenceID
	if err := forwardRealtimeTranscribeToLLMAnalysis(ctx, analysisReq); err != nil {
		logger.ErrorfCtxf(ctx, "转发实时转写数据到 LLM 分析服务失败，忽略错误继续返回成功: mainUniqueId=%s sentenceId=%s err=%v", mainUniqueID, sentenceID, err)
	}
	//}

	return nil
}

func (s *taskCallService) shouldForwardRealtimeTranscribeToLLMAnalysis(ctx context.Context, cno string) (bool, error) {
	cno = strings.TrimSpace(cno)
	if cno == "" || s.dictRepo == nil {
		return false, nil
	}
	return s.dictRepo.ExistsEnabledValue(ctx, llmUsersDictKey, cno)
}

func forwardRealtimeTranscribeToLLMAnalysis(ctx context.Context, data req.TiRealtimeTranscribeCallBackReq) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	reqCtx := ctx
	cancel := func() {}
	if _, ok := ctx.Deadline(); !ok {
		reqCtx, cancel = context.WithTimeout(ctx, llmAnalysisTimeout)
	}
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, llmAnalysisURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := httptrace.NewClient("llm_analysis", llmAnalysisTimeout).Do(httpReq)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("响应状态异常: status=%d body=%s", resp.StatusCode, string(body))
	}

	return nil
}

func (s *taskCallService) LLMAnalysisHandle(ctx context.Context, data req.LLMAnalysisRequest, rawBody string) error {
	var extra *string
	if extraValue := strings.TrimSpace(string(data.LLMResult.Extra)); extraValue != "" {
		extra = &extraValue
	}

	row := model.LLMAnalysisResult{
		Cno:                    strings.TrimSpace(data.Cno),
		SentenceBeginTimestamp: data.SentenceBeginTimestamp,
		MonitorSide:            data.MonitorSide,
		MainUniqueID:           data.GetMainUniqueID(),
		Text:                   strings.TrimSpace(data.Text),
		Hit:                    data.LLMResult.Hit,
		Category:               strings.TrimSpace(data.LLMResult.Category),
		SubType:                strings.TrimSpace(data.LLMResult.SubType),
		Reason:                 strings.TrimSpace(data.LLMResult.Reason),
		Extra:                  extra,
		RawBody:                strings.TrimSpace(rawBody),
	}

	if err := s.repo.CreateLLMAnalysisResult(ctx, row); err != nil {
		return fmt.Errorf("保存 LLM 分析结果失败: %w", err)
	}
	if err := GetLLMRiskAlertService().Evaluate(ctx, row.MainUniqueID); err != nil {
		return err
	}
	s.publishLLMAnalysisToSeat(ctx, data, rawBody)
	return nil
}

func (s *taskCallService) SaveLLMAnalysisHitResult(ctx context.Context, data req.LLMAnalysisRequest, rawBody string) (uint64, error) {
	var extra *string
	if extraValue := strings.TrimSpace(string(data.LLMResult.Extra)); extraValue != "" {
		extra = &extraValue
	}
	recognizedCorrect := true
	if data.RecognizedCorrect != nil {
		recognizedCorrect = *data.RecognizedCorrect
	}

	row := model.LLMAnalysisHitResult{
		Cno:                    strings.TrimSpace(data.Cno),
		SentenceBeginTimestamp: data.SentenceBeginTimestamp,
		MonitorSide:            data.MonitorSide,
		MainUniqueID:           data.GetMainUniqueID(),
		Text:                   strings.TrimSpace(data.Text),
		Hit:                    data.LLMResult.Hit,
		RecognizedCorrect:      recognizedCorrect,
		Category:               strings.TrimSpace(data.LLMResult.Category),
		SubType:                strings.TrimSpace(data.LLMResult.SubType),
		Reason:                 strings.TrimSpace(data.LLMResult.Reason),
		Extra:                  extra,
		RawBody:                strings.TrimSpace(rawBody),
	}

	if err := s.repo.CreateLLMAnalysisHitResult(ctx, row); err != nil {
		return 0, fmt.Errorf("保存 LLM 分析命中结果失败: %w", err)
	}

	return row.ID, nil
}

func (s *taskCallService) publishLLMAnalysisToSeat(ctx context.Context, data req.LLMAnalysisRequest, rawBody string) {
	mainID := data.GetMainUniqueID()
	if mainID == "" {
		logger.Infof(nil, "LLM 分析流式推送跳过: mainUniqueId 为空")
		return
	}

	taskCall, exists, err := s.readRepo.FindTaskCallByMainUniqueId(ctx, mainID)
	if err != nil {
		logger.Errorf(nil, "LLM 分析流式推送查询通话失败: main_id=%s err=%v", mainID, err)
		return
	}
	if !exists || taskCall == nil {
		logger.Infof(nil, "LLM 分析流式推送跳过: main_id=%s 通话记录不存在", mainID)
		return
	}

	userID := s.resolveLatestTiCallRecordCnoUserID(ctx, mainID)
	if userID == 0 {
		logger.Infof(nil, "LLM 分析流式推送跳过: main_id=%s 未找到坐席用户", mainID)
		return
	}

	payload := map[string]any{
		"mainUniqueId":           mainID,
		"cno":                    strings.TrimSpace(data.Cno),
		"sentenceBeginTimestamp": data.SentenceBeginTimestamp,
		"monitorSide":            data.MonitorSide,
		"sentenceIndex":          data.SentenceIndex,
		"sentenceId":             strings.TrimSpace(data.SentenceID),
		"finish":                 data.Finish,
		"enterpriseId":           data.EnterpriseID,
		"text":                   strings.TrimSpace(data.Text),
		"beginTime":              data.BeginTime,
		"endTime":                data.EndTime,
		"sentenceType":           strings.TrimSpace(data.SentenceType),
		"uniqueId":               strings.TrimSpace(data.UniqueID),
		"llmResult":              data.LLMResult,
		"targetUserId":           userID,
		"taskCallSeatId":         strings.TrimSpace(taskCall.SeatId),
		"taskCallSeatCode":       strings.TrimSpace(taskCall.SeatCode),
		"taskCallCdrCno":         strings.TrimSpace(taskCall.CdrCno),
		"taskCallFirstCallCno":   strings.TrimSpace(taskCall.FirstCallCno),
		"rawBody":                strings.TrimSpace(rawBody),
	}

	count := GetNotificationStreamHub().PublishToUser(userID, "llm_analysis", payload)
	logger.Infof(nil, "LLM 分析流式推送完成: main_id=%s user_id=%d connections=%d", mainID, userID, count)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf(nil, "LLM 投诉威胁标签异步任务 panic: main_id=%s user_id=%d panic=%v", mainID, userID, r)
			}
		}()
		s.asyncCreateComplaintThreatRiskTag(data, taskCall, userID)
	}()

}

func (s *taskCallService) asyncCreateComplaintThreatRiskTag(data req.LLMAnalysisRequest, taskCall *model.TaskCall, userID uint64) {
	if taskCall == nil {
		return
	}

	mainID := data.GetMainUniqueID()
	category := strings.TrimSpace(data.LLMResult.Category)
	subType := strings.TrimSpace(data.LLMResult.SubType)

	tagCode := ""
	if subType == lawEnforcementSubType {
		tagCode = subType
	} else if category == haloMentionCategory {
		tagCode = category
	} else if (category == complaintThreatCategory && subType != extremeBehaviorSubType) || category == payMentSubType {
		hasBoth, err := s.readRepo.HasComplaintThreatAndPaymentCategoryByMainID(context.Background(), mainID, complaintThreatCategory, payMentSubType, extremeBehaviorSubType)
		if err != nil {
			logger.Errorf(nil, "LLM 投诉威胁标签推送跳过: main_id=%s 查询分类失败 err=%v", mainID, err)
			return
		}
		if hasBoth {
			tagCode = payMentSubType
		} else if category == complaintThreatCategory {
			tagCode = complaintThreatCategory
		}
	}

	if tagCode == "" {
		return
	}
	phone := strings.TrimSpace(taskCall.CustomerPhone)

	phones := s.resolveAssociatedPhonesForRiskTag(context.Background(), mainID, phone)
	logger.Infof(nil, "LLM 投诉威胁标签推送手机号列表: main_id=%s phones=%v", mainID, phones)
	if len(phones) == 0 {
		logger.Infof(nil, "LLM 投诉威胁标签推送跳过: main_id=%s customer_phone=%s 无可用手机号", mainID, phone)
		return
	}

	if tagCode == complaintThreatCategory {
		answeredInboundCount, err := s.readRepo.CountAnsweredInboundByPhones(context.Background(), phones)
		if err != nil {
			logger.Errorf(nil, "LLM 投诉威胁标签推送跳过: main_id=%s phones=%v 查询呼入已接通次数失败 err=%v", mainID, phones, err)
			return
		}
		if answeredInboundCount < complaintThreatInboundMin {
			logger.Infof(nil, "LLM 投诉威胁标签推送跳过: main_id=%s phones=%v 呼入已接通次数不足 count=%d required=%d", mainID, phones, answeredInboundCount, complaintThreatInboundMin)
			return
		}
	}

	token, err := s.resolveCreateRiskTagToken(context.Background(), userID)
	if err != nil {
		logger.Errorf(nil, "LLM 投诉威胁标签推送失败: main_id=%s user_id=%d 获取登录 token 失败 err=%v", mainID, userID, err)
		return
	}

	client := milkteaapi.NewClient("", nil)
	payAmountLimit, err := s.getRiskPayAmountLimit(context.Background())
	if err != nil {
		logger.Errorf(nil, "LLM 投诉威胁标签推送失败: main_id=%s 查询金额阈值失败 dict_key=%s err=%v", mainID, workbenchRiskPayAmountDictKey, err)
		return
	}
	logger.Infof(nil, "LLM 投诉威胁标签推送金额阈值: main_id=%s dict_key=%s pay_amount_limit=%d", mainID, workbenchRiskPayAmountDictKey, payAmountLimit)

	for _, targetPhone := range phones {
		customerBody, customerErr := client.GetCustomerInfo(context.Background(), token, milkteaapi.GetCustomerInfoRequest{TradeNo: targetPhone})
		if customerErr != nil {
			logger.Errorf(nil, "LLM 投诉威胁标签推送失败: main_id=%s customer_phone=%s 查询客户信息失败 err=%v", mainID, targetPhone, customerErr)
			continue
		}
		if customerBody == nil || len(customerBody.CustomerInfos) == 0 {
			logger.Infof(nil, "LLM 投诉威胁标签推送金额判断放行: main_id=%s customer_phone=%s 客户信息不存在", mainID, targetPhone)
			continue
		}

		totalPayAmount := customerBody.CustomerInfos[0].TotalPayAmount
		if totalPayAmount >= payAmountLimit {
			logger.Infof(nil, "LLM 投诉威胁标签推送跳过S标签: main_id=%s customer_phone=%s total_pay_amount=%d pay_amount_limit=%d", mainID, targetPhone, totalPayAmount, payAmountLimit)
			return
		}
	}

	for _, targetPhone := range phones {
		reqBody := milkteaapi.CreateUserRiskTagRequest{
			Phone:     targetPhone,
			TagLevel:  riskTagLevelS,
			TagCode:   tagCode,
			TagName:   riskTagNameComplaint,
			TagSource: riskTagSourceSystemEggtart,
			Remark:    mainID,
		}

		if _, err := client.CreateUserRiskTag(context.Background(), token, reqBody); err != nil {
			logger.Errorf(nil, "LLM 投诉威胁标签推送失败: main_id=%s customer_phone=%s err=%v", mainID, targetPhone, err)
			continue
		}

		logger.Infof(nil, "LLM 投诉威胁标签推送成功: main_id=%s customer_phone=%s", mainID, targetPhone)
	}
}

func (s *taskCallService) getRiskPayAmountLimit(ctx context.Context) (int64, error) {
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

// resolveAssociatedPhonesForRiskTag 模拟 queryAll 的手机号聚合逻辑：
// 1) incomingPhone 为手机号时按 incomingPhone 查关联；否则按 mainID 查。
// 2) 关联结果为空时回退到当前 incomingPhone。
func (s *taskCallService) resolveAssociatedPhonesForRiskTag(ctx context.Context, mainID, incomingPhone string) []string {
	incomingPhone = strings.TrimSpace(incomingPhone)
	mainID = strings.TrimSpace(mainID)

	appendPhone := func(phones []string, seen map[string]struct{}, phone string) []string {
		phone = strings.TrimSpace(phone)
		if !isValidPhone(phone) {
			return phones
		}
		if _, ok := seen[phone]; ok {
			return phones
		}
		seen[phone] = struct{}{}
		return append(phones, phone)
	}

	phones := make([]string, 0, 4)
	seen := make(map[string]struct{}, 4)

	if s.associationRepo == nil {
		if isValidPhone(incomingPhone) {
			return appendPhone(phones, seen, incomingPhone)
		}
		return phones
	}

	var (
		rows []model.CallPhoneAssociation
		err  error
	)
	if isValidPhone(incomingPhone) {
		rows, err = s.associationRepo.FindActiveByIncomingPhone(ctx, incomingPhone)
	} else {
		rows, err = s.associationRepo.FindActiveByMainID(ctx, mainID)
	}
	if err != nil {
		logger.Errorf(nil, "LLM 投诉威胁标签查询关联手机号失败: main_id=%s incoming_phone=%s err=%v", mainID, incomingPhone, err)
		if isValidPhone(incomingPhone) {
			return appendPhone(phones, seen, incomingPhone)
		}
		return phones
	}

	for _, row := range rows {
		phones = appendPhone(phones, seen, row.IncomingPhone)
		phones = appendPhone(phones, seen, row.ProvidedPhone)
	}
	if len(phones) == 0 && isValidPhone(incomingPhone) {
		phones = appendPhone(phones, seen, incomingPhone)
	}

	return phones
}

func (s *taskCallService) resolveCreateRiskTagToken(ctx context.Context, userID uint64) (string, error) {
	if userID == 0 {
		return "", fmt.Errorf("user_id is required")
	}
	if s.userRepo == nil {
		return "", fmt.Errorf("user repository is nil")
	}

	user, err := s.userRepo.FindByID(ctx, uint(userID))
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", fmt.Errorf("user not found: user_id=%d", userID)
	}

	email := strings.TrimSpace(user.Email)
	if email == "" {
		return "", fmt.Errorf("user email is empty: user_id=%d", userID)
	}

	loginBody, err := utils.GetCachedSupportLoginToken(ctx, email)
	if err != nil {
		return "", err
	}
	if loginBody == nil || strings.TrimSpace(loginBody.Token) == "" {
		return "", fmt.Errorf("support login token is empty: email=%s", email)
	}

	return strings.TrimSpace(loginBody.Token), nil
}

func (s *taskCallService) resolveTaskCallSeatUserID(ctx context.Context, taskCall *model.TaskCall) uint64 {
	if taskCall == nil {
		return 0
	}

	if seatID := strings.TrimSpace(taskCall.SeatId); seatID != "" {
		if parsed, err := strconv.ParseUint(seatID, 10, 64); err == nil && parsed > 0 {
			return parsed
		}
	}

	cnos := make([]string, 0, 3)
	for _, cno := range []string{taskCall.SeatCode, taskCall.CdrCno, taskCall.FirstCallCno} {
		trimmed := strings.TrimSpace(cno)
		if trimmed != "" {
			cnos = append(cnos, trimmed)
		}
	}
	if len(cnos) == 0 || s.userRepo == nil {
		return 0
	}

	users, err := s.userRepo.FindByCnos(ctx, cnos)
	if err != nil {
		logger.Errorf(nil, "LLM 分析流式推送按 cno 查询用户失败: cnos=%v err=%v", cnos, err)
		return 0
	}
	if len(users) == 0 {
		return 0
	}

	userIDByCno := make(map[string]uint64, len(users)*2)
	for _, user := range users {
		userID := uint64(user.ID)
		userIDByCno[strconv.FormatUint(userID, 10)] = userID
		userIDByCno[fmt.Sprintf("%04d", user.ID)] = userID
	}
	for _, cno := range cnos {
		if userID := userIDByCno[strings.TrimSpace(cno)]; userID > 0 {
			return userID
		}
	}

	return uint64(users[0].ID)
}

func (s *taskCallService) resolveLatestTiCallRecordCnoUserID(ctx context.Context, mainID string) uint64 {
	mainID = strings.TrimSpace(mainID)
	if mainID == "" || s.readRepo == nil {
		return 0
	}

	record, found, err := s.readRepo.FindLatestTiCallRecordByMainUniqueID(ctx, mainID)
	if err != nil {
		logger.Errorf(nil, "LLM 分析流式推送查询最新坐席记录失败: main_id=%s err=%v", mainID, err)
		return 0
	}
	if !found || record == nil {
		logger.Infof(nil, "LLM 分析流式推送跳过: main_id=%s 未找到最新坐席记录", mainID)
		return 0
	}

	cno := strings.TrimLeft(strings.TrimSpace(record.Cno), "0")
	if cno == "" {
		logger.Infof(nil, "LLM 分析流式推送跳过: main_id=%s 最新坐席记录 cno 为空", mainID)
		return 0
	}

	userID, err := strconv.ParseUint(cno, 10, 64)
	if err != nil || userID == 0 {
		logger.Infof(nil, "LLM 分析流式推送跳过: main_id=%s 最新坐席记录 cno 非法: %s", mainID, record.Cno)
		return 0
	}

	return userID
}

func buildFallbackSentenceID(data req.TiRealtimeTranscribeCallBackReq, rawBody string) string {
	base := strings.TrimSpace(rawBody)
	if base == "" {
		base = fmt.Sprintf("%s|%s|%d|%d|%d|%d|%s|%d",
			strings.TrimSpace(data.MainUniqueID),
			strings.TrimSpace(data.UniqueID),
			data.SentenceIndex,
			data.SentenceBeginTimestamp,
			data.BeginTime,
			data.EndTime,
			strings.TrimSpace(data.Text),
			data.MonitorSide,
		)
	}

	sum := sha1.Sum([]byte(base))
	return "auto_" + hex.EncodeToString(sum[:])
}

func (s *taskCallService) InComingCallBackHandle(ctx context.Context, data req.TiIncomingCallBackReq) error {
	mainID := data.GetMainID()
	numberTrunk := data.GetNumberTrunk()
	ringTimeUnix := req.IncomingValueToInt64(data.RingTime)
	if mainID == "" {
		return fmt.Errorf("mainUniqueId 不能为空")
	}
	if numberTrunk == "" {
		return fmt.Errorf("numberTrunk 不能为空")
	}

	raw := model.IncomingCallCallbackRaw{
		CallID:                 req.IncomingValueToString(data.CallID),
		Event:                  req.IncomingValueToString(data.Event),
		UniqueID:               req.IncomingValueToString(data.UniqueID),
		EnterpriseID:           req.IncomingValueToString(data.EnterpriseID),
		MainUniqueID:           mainID,
		Hotline:                req.IncomingValueToString(data.Hotline),
		Cno:                    req.IncomingValueToString(data.Cno),
		BindTel:                req.IncomingValueToString(data.BindTel),
		CustomerNumber:         req.IncomingValueToString(data.CustomerNumber),
		CustomerNumberEncrypt:  req.IncomingValueToString(data.CustomerNumberEncrypt),
		CustomerNumberType:     req.IncomingValueToInt(data.CustomerNumberType),
		CustomerNumberAreaCode: data.GetCustomerAreaCode(),
		CallType:               req.IncomingValueToInt(data.CallType),
		NumberTrunk:            numberTrunk,
		RingTime:               req.IncomingValueToInt64(data.RingTime),
		Qno:                    req.IncomingValueToString(data.Qno),
		ConsulterCno:           req.IncomingValueToString(data.ConsulterCno),
		TransferCno:            req.IncomingValueToString(data.TransferCno),
	}
	if err := s.repo.CreateIncomingCallBackRaw(ctx, raw); err != nil {
		return fmt.Errorf("保存来电回调数据失败: %w", err)
	}

	time.Sleep(callbackUpdateDelay)

	var ringingTime *time.Time
	if ringTimeUnix != nil && *ringTimeUnix > 0 {
		t := time.Unix(*ringTimeUnix, 0)
		ringingTime = &t
	}

	rowsAffected, err := s.repo.UpdateTaskCallTrunkNumberByMainID(ctx, mainID, numberTrunk, ringingTime)
	if err != nil {
		return fmt.Errorf("更新任务通话中继号失败: %w", err)
	}
	if rowsAffected == 0 {
		logger.Infof(nil, "未找到需要更新的任务通话记录: %s", mainID)
		return nil
	}
	return nil
}

//nolint:all
func (s *taskCallService) GetIncomingCallNumberTrunkByMainID(ctx context.Context, mainId string) (*dto.IncomingCallNumberTrunkResp, error) {
	numberTrunk, found, err := s.readRepo.FindIncomingNumberTrunkByMainID(ctx, strings.TrimSpace(mainId))
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}

	return &dto.IncomingCallNumberTrunkResp{
		MainID:      strings.TrimSpace(mainId),
		NumberTrunk: numberTrunk,
	}, nil
}

func (s *taskCallService) TiCallHangUpHandle(ctx context.Context, callHangUpData req.TiCallHangUpReq) interface{} {
	// 处理工单外呼回调：当call_back_type为1且channel_type为work_order_outcall时
	// 需要将cdr_callid写入工单记录表的call_id字段
	if callHangUpData.CallBackType == "1" && callHangUpData.ChannalType == "WORK_ORDER_OUTCALL" {
		if err := s.handleWorkOrderOutCall(ctx, callHangUpData); err != nil {
			logger.Errorf(nil, "处理工单外呼回调失败: %v", err)
			// 不返回错误，继续处理任务通话记录
		}
	}
	exists, err := s.checkTaskCallExists(ctx, callHangUpData.MainUniqueId)
	if err != nil {
		return fmt.Errorf("检查任务通话记录失败: %w", err)
	}

	if exists {
		return s.updateHangUpTaskCall(ctx, callHangUpData)
	} else {
		return s.createHangUpTaskCall(ctx, callHangUpData)
	}
}

// createHangUpTaskCall 在挂机回调找不到主记录时，按回调数据兜底新建一条通话记录。
//
//nolint:maintidx,mnd
func (s *taskCallService) createHangUpTaskCall(ctx context.Context, data req.TiCallHangUpReq) error {
	mainID := strings.TrimSpace(data.MainUniqueId)
	if mainID == "" {
		return fmt.Errorf("mainUniqueId 不能为空")
	}

	seatID := ""
	seatName := ""
	departCode := ""
	calleeCno := strings.TrimSpace(data.CalleeCno)
	if calleeCno != "" && s.userRepo != nil {
		userID, parseErr := strconv.ParseUint(calleeCno, 10, 64)
		if parseErr != nil {
			logger.Errorf(nil, "解析 cdr_callee_cno 失败: callee_cno=%s err=%v", calleeCno, parseErr)
		} else if userID > 0 {
			user, findErr := s.userRepo.FindByID(ctx, uint(userID))
			if findErr != nil {
				logger.Errorf(nil, "根据 cdr_callee_cno 查询用户失败: callee_cno=%s user_id=%d err=%v", calleeCno, userID, findErr)
			} else if user != nil {
				seatID = strconv.FormatUint(uint64(user.ID), 10)
				departCode = strconv.FormatUint(uint64(user.DepartmentID), 10)
				seatName = strings.TrimSpace(user.Username)
			}
		}
	}

	callType := 1
	switch data.CallType {
	case "4":
		callType = 2
	case "1":
		callType = 1
	}

	var waitSeconds int
	callStatus := 1
	// 通话状态转换
	if data.Status != 0 {
		callStatus = mapCdrStatusToCallStatus(data.Status)
		if callStatus == 0 {
			callStatus = 1 // 未识别状态默认按未接通处理
		}
		// 计算队列到结果节点的秒数：
		// - 已接通：bridgeTime - joinQueueTime
		// - 未接通：endTime - joinQueueTime
		if callStatus == 2 {
			waitSeconds = diffTimestampSeconds(data.BridgeTime, data.JoinQueueTime)
		} else {
			waitSeconds = diffTimestampSeconds(data.EndTime, data.JoinQueueTime)
		}
	}
	callerPhone := ""
	calleePhone := ""
	callerDisplay := ""
	calleeDisplay := ""
	switch data.CallType {
	case "1":
		callerPhone = data.CustomerNumber
		calleePhone = data.NumberTrunk
		callerDisplay = data.CustomerNumber
		calleeDisplay = data.Hotline
	case "4":
		callerPhone = data.Clid
		calleePhone = data.CustomerNumber
		callerDisplay = data.Clid
		calleeDisplay = data.CustCalleeClid
	}

	seatCode := strings.TrimSpace(data.Cno)
	if seatCode == "" {
		seatCode = strings.TrimSpace(data.CalleeCno)
	}
	//if seatName == "" {
	//	seatName = seatCode
	//}
	callStartTime := convertTimestampStringToTimePtr(data.StartTime)
	callID := strings.TrimSpace(data.CallId)
	taskCall := model.TaskCall{
		MainID:              mainID,
		CallID:              callID,
		ProviderCode:        "TI",
		DepartCode:          departCode,
		SeatId:              seatID,
		SeatName:            seatName,
		SeatCode:            seatCode,
		CallType:            callType,
		CallStatus:          callStatus,
		CustomerPhone:       strings.TrimSpace(data.CustomerNumber),
		CustomerProvince:    strings.TrimSpace(data.CustomerProvince),
		CustomerCity:        strings.TrimSpace(data.CustomerCity),
		CallerPhone:         strings.TrimSpace(callerPhone),
		CalleePhone:         strings.TrimSpace(calleePhone),
		CallStartTime:       callStartTime,
		WaitQueueDuration:   waitSeconds,
		CallerDisplayNumber: strings.TrimSpace(callerDisplay),
		CalleeDisplayNumber: strings.TrimSpace(calleeDisplay),
		//DisplayNumberType:   displayNumberType,
		QueueNumber: strings.TrimSpace(data.Queue),
		Remark:      "兜底新建",
	}

	if err := s.repo.CreateTaskCall(ctx, taskCall); err != nil {
		return fmt.Errorf("兜底新建测试 创建任务通话记录失败: %w", err)
	}

	logger.Infof(nil, "兜底新建 挂机回调兜底创建任务通话记录成功: main_id=%s", mainID)
	return nil
}

// handleWorkOrderOutCall 处理工单外呼回调
// 从extend_params中解析ticket_record_id，并将cdr_callid写入工单记录表
func (s *taskCallService) handleWorkOrderOutCall(ctx context.Context, data req.TiCallHangUpReq) error {
	// 解析extend_params
	if data.ExtendParams == "" {
		return fmt.Errorf("extend_params为空")
	}

	// 先进行URL解码，因为extend_params可能是URL编码格式
	extendParamsStr, err := url.QueryUnescape(data.ExtendParams)
	if err != nil {
		// URL解码失败，使用原始值继续尝试
		extendParamsStr = data.ExtendParams
	}
	logger.Infof(nil, "处理工单外呼回调: 原始extend_params=%s, URL解码后=%s", data.ExtendParams, extendParamsStr)

	// 尝试解析ticket_record_id
	var ticketRecordID uint64

	// 方法1: 尝试标准JSON解析
	var extendParams struct {
		TicketRecordID uint64 `json:"ticket_record_id"`
	}
	if err := json.Unmarshal([]byte(extendParamsStr), &extendParams); err == nil {
		ticketRecordID = extendParams.TicketRecordID
		logger.Infof(nil, "标准JSON解析成功: ticket_record_id=%d", ticketRecordID)
	} else {
		// 方法2: 兼容非标准格式 {ticket_record_id:60}（键名无引号）
		// 使用正则提取数字
		logger.Infof(nil, "标准JSON解析失败: %v, 尝试正则提取", err)
		re := regexp.MustCompile(`ticket_record_id[:\s]*(\d+)`)
		matches := re.FindStringSubmatch(extendParamsStr)
		logger.Infof(nil, "正则匹配结果: matches=%v", matches)
		const minMatches = 2
		if len(matches) >= minMatches {
			if id, err := strconv.ParseUint(matches[1], 10, 64); err == nil {
				ticketRecordID = id
				logger.Infof(nil, "正则提取成功: ticket_record_id=%d", ticketRecordID)
			}
		}
	}

	if ticketRecordID == 0 {
		return fmt.Errorf("extend_params中ticket_record_id为空或无效")
	}

	if data.CallId == "" {
		return fmt.Errorf("cdr_callid为空")
	}

	// 更新工单记录的call_id
	if err := s.ticketRecordRepo.UpdateCallID(ctx, ticketRecordID, data.CallId); err != nil {
		return fmt.Errorf("更新工单记录call_id失败: ticket_record_id=%d, call_id=%s, err=%w",
			ticketRecordID, data.CallId, err)
	}

	logger.Infof(nil, "工单外呼回调处理成功: ticket_record_id=%d, call_id=%s", ticketRecordID, data.CallId)
	return nil
}

// AddTaskRecordCall 添加通话记录
func (s *taskCallService) AddTaskRecordCall(ctx *gin.Context, data model.TiCallRecord) error {
	// 首先执行基础的数据库操作
	if err := s.repo.AddTaskRecordCall(ctx.Request.Context(), data); err != nil {
		logger.Errorf(ctx, "添加通话记录call_record失败: MainUniqueId=%s, UUID=%s, 错误=%v", data.MainUniqueId, data.UUID, err)
	}
	logger.Infof(ctx, "添加通话记录call_record成功: MainUniqueId=%s, UUID=%s", data.MainUniqueId, data.UUID)
	// 当uuid和mainUniqueId都不为空时，处理任务通话创建
	if data.UUID != "" && data.MainUniqueId != "" {
		s.handleTaskCallCreation(ctx, data)
		s.tryAsyncUpdateTaskCallCustomerName(ctx, data)
	}

	return nil
}

func (s *taskCallService) tryAsyncUpdateTaskCallCustomerName(ctx *gin.Context, data model.TiCallRecord) {
	mainID := strings.TrimSpace(data.MainUniqueId)
	phone := strings.TrimSpace(data.CustomerNumber)
	if mainID == "" || phone == "" {
		return
	}

	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil || claims == nil || claims.UserID == 0 {
		logger.Errorf(ctx, "异步更新客户姓名跳过: MainUniqueId=%s, CustomerNumber=%s, claims无效: %v", mainID, phone, err)
		return
	}
	userID := claims.UserID

	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf(nil, "异步更新客户姓名panic: MainUniqueId=%s, CustomerNumber=%s, panic=%v", mainID, phone, r)
			}
		}()

		if s.repo == nil || s.userRepo == nil {
			logger.Errorf(nil, "异步更新客户姓名失败: repo为空, MainUniqueId=%s", mainID)
			return
		}

		bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		user, err := s.userRepo.FindByID(bgCtx, userID)
		if err != nil {
			logger.Errorf(nil, "异步更新客户姓名查询用户失败: MainUniqueId=%s, user_id=%d, err=%v", mainID, userID, err)
			return
		}
		if user == nil || strings.TrimSpace(user.Email) == "" {
			logger.Errorf(nil, "异步更新客户姓名跳过: MainUniqueId=%s, user_id=%d, email为空", mainID, userID)
			return
		}

		loginBody, err := utils.GetCachedSupportLoginToken(bgCtx, strings.TrimSpace(user.Email))
		if err != nil {
			logger.Errorf(nil, "异步更新客户姓名三方登录失败: MainUniqueId=%s, email=%s, err=%v", mainID, user.Email, err)
			return
		}
		if loginBody == nil || strings.TrimSpace(loginBody.Token) == "" {
			logger.Errorf(nil, "异步更新客户姓名三方登录失败: MainUniqueId=%s, email=%s, token为空", mainID, user.Email)
			return
		}

		client := milkteaapi.NewClient("", nil)
		customerBody, err := client.GetCustomerInfo(bgCtx, strings.TrimSpace(loginBody.Token), milkteaapi.GetCustomerInfoRequest{TradeNo: phone})
		if err != nil {
			logger.Errorf(nil, "异步更新客户姓名查询三方客户信息失败: MainUniqueId=%s, CustomerNumber=%s, err=%v", mainID, phone, err)
			return
		}
		if customerBody == nil || len(customerBody.CustomerInfos) == 0 {
			return
		}

		name := strings.TrimSpace(customerBody.CustomerInfos[0].CustomerName)
		if name == "" {
			return
		}

		rowsAffected, err := s.repo.UpdateTaskCall(bgCtx, mainID, map[string]interface{}{"customer_name": name})
		if err != nil {
			logger.Errorf(nil, "异步更新客户姓名写入失败: MainUniqueId=%s, CustomerNumber=%s, name=%s, err=%v", mainID, phone, name, err)
			return
		}
		logger.Infof(nil, "异步更新客户姓名完成: MainUniqueId=%s, CustomerNumber=%s, rows=%d", mainID, phone, rowsAffected)
	}()
}

// handleTaskCallCreation 处理任务通话创建
//
//nolint:mnd,maintidx
func (s *taskCallService) handleTaskCallCreation(ctx *gin.Context, data model.TiCallRecord) {
	transferTargetCno := ""
	if strings.TrimSpace(data.Action) == tiActionRingingTransfer || strings.TrimSpace(data.Action) == tiActionBusyTransfer {
		transferTargetCno = strings.TrimSpace(data.Cno)
		// 异步存储转接关系
		s.tryAsyncSaveTaskCallTransfer(data)
	}

	exists, err := s.checkTaskCallExists(ctx.Request.Context(), data.MainUniqueId)
	if err != nil {
		logger.Errorf(ctx, "检查任务通话记录失败: MainUniqueId=%s, 错误=%v", data.MainUniqueId, err)
		return
	}

	if exists {
		logger.Infof(ctx, "任务通话记录已存在，执行更新: MainUniqueId=%s", data.MainUniqueId)
		// 如果存在根据data.Cno 更新 SeatId、SeatName、SeatCode、DepartCode
		seatID := ""
		seatName := ""
		seatLevel := ""
		departCode := ""
		seatCode := strings.TrimSpace(data.Cno)
		if strings.TrimSpace(data.Action) == tiBusyIb && seatCode != "" && s.userRepo != nil {

			userID, parseErr := strconv.ParseUint(seatCode, 10, 64)
			if parseErr != nil {
				logger.Errorf(nil, "解析 cno 失败: cno=%s err=%v", seatCode, parseErr)
			} else if userID > 0 {
				user, findErr := s.readUserRepo.FindByID(ctx, uint(userID))
				if findErr != nil {
					logger.Errorf(nil, "根据 cno 查询用户失败: cno=%s user_id=%d err=%v", seatCode, userID, findErr)
				} else if user != nil {
					seatID = strconv.FormatUint(uint64(user.ID), 10)
					departCode = strconv.FormatUint(uint64(user.DepartmentID), 10)
					seatName = strings.TrimSpace(user.Username)
					seatLevel = strings.TrimSpace(user.SeatLevel)
				}
			}
			updateData := make(map[string]interface{})
			if seatID != "" {
				updateData["seat_id"] = seatID
			}
			if seatName != "" {
				updateData["seat_name"] = seatName
			}
			if seatCode != "" {
				updateData["seat_code"] = seatCode
			}
			if departCode != "" {
				updateData["depart_code"] = departCode
			}
			if seatLevel != "" {
				updateData["seat_level"] = seatLevel
			}
			if data.NumberTrunk != "" {
				updateData["trunk_number"] = data.NumberTrunk
			}
			if data.TransferCno != "" {
				updateData["transfer_cno"] = data.TransferCno
			}
			if transferTargetCno != "" {
				updateData["transfer_target_cno"] = transferTargetCno
			}
			if len(updateData) == 0 {
				return
			}

			rowsAffected, updateErr := s.repo.UpdateTaskCall(ctx.Request.Context(), data.MainUniqueId, updateData)
			if updateErr != nil {
				logger.Errorf(ctx, "handleTaskCallCreation 更新已存在任务通话坐席信息失败: MainUniqueId=%s, 错误=%v", data.MainUniqueId, updateErr)
				return
			}
			if rowsAffected == 0 {
				logger.Infof(ctx, "handleTaskCallCreation 更新已存在任务通话坐席信息未命中记录: MainUniqueId=%s", data.MainUniqueId)
				return
			}
			logger.Infof(ctx, "handleTaskCallCreation 更新已存在任务通话坐席信息成功: MainUniqueId=%s", data.MainUniqueId)
			return

		} else if strings.TrimSpace(data.Action) == tiActionBusyTransfer {
			updateData := make(map[string]interface{})
			updateData["state"] = data.State
			if data.StateAction != "" {
				updateData["state_action"] = data.StateAction
			}
			if len(updateData) == 0 {
				return
			}

			rowsAffected, updateErr := s.repo.UpdateTaskCall(ctx.Request.Context(), data.MainUniqueId, updateData)
			if updateErr != nil {
				logger.Errorf(ctx, "handleTaskCallCreation 更新已存在任务通话转接信息失败: MainUniqueId=%s, 错误=%v", data.MainUniqueId, updateErr)
				return
			}
			if rowsAffected == 0 {
				logger.Infof(ctx, "handleTaskCallCreation 更新已存在任务通话转接信息未命中记录: MainUniqueId=%s", data.MainUniqueId)
				return
			}
			logger.Infof(ctx, "handleTaskCallCreation 更新已存在任务通话转接信息成功: MainUniqueId=%s", data.MainUniqueId)
			return
		}
		return
	}

	// 仅在code为空字符串时执行新增，例如: "code":""
	if strings.TrimSpace(data.Code) != "" {
		logger.Infof(ctx, "跳过创建任务通话记录: MainUniqueId=%s, code=%s", data.MainUniqueId, data.Code)
		return
	}

	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	// 获取登录用户信息
	userID := claims.UserID
	username := claims.Username
	logger.Infof(ctx, "GetCustomerInfo called by user user_id=%d username=%s email=%s", userID, claims.Username, username)

	callStatus := 0 // 默认状态
	if data.DeviceStatus != 0 && data.DeviceStatus == 4 {
		callStatus = 2 // 设备通话中
	}

	callType := 0
	if data.CallType != nil {
		// 呼叫类型常量映射
		switch *data.CallType {
		case 4:
			callType = 2 // 外呼 -> 2
		case 1:
			callType = 1 // 呼入 -> 1
		}
	}
	// 默认使用当前时间
	var callStartTime *time.Time

	now := time.Now()
	callStartTime = &now

	// 如果有有效的时间戳且转换成功，则使用转换后的时间
	if data.StartTime != 0 {
		if startTimePtr, err := convertTimestampIntToTime(data.StartTime); err == nil && startTimePtr != nil {
			callStartTime = startTimePtr
		}
	}

	// 获取用户信息，写入部门ID
	departCode := ""
	user, err := s.userRepo.FindByID(ctx.Request.Context(), userID)
	if err == nil && user != nil {
		departCode = strconv.Itoa(int(user.DepartmentID))
	}

	// 创建新的任务通话记录
	taskCall := model.TaskCall{
		MainID:            data.MainUniqueId,
		CustomerPhone:     data.CustomerNumber,
		ProviderCode:      "TI",
		CallStatus:        callStatus,
		SeatId:            strconv.Itoa(int(userID)),
		SeatCode:          data.Cno,
		SeatName:          username,
		CallType:          callType,
		TrunkNumber:       data.NumberTrunk,
		CallStartTime:     callStartTime,
		DepartCode:        departCode,
		StateAction:       data.StateAction,
		State:             data.State,
		TransferCno:       data.TransferCno,
		TransferTargetCno: transferTargetCno,
	}

	if err := s.repo.CreateTaskCall(ctx.Request.Context(), taskCall); err != nil {
		//logger.Errorf(ctx, "创建任务通话记录task_call失败: MainUniqueId=%s, CustomerPhone=%s, 错误=%v", data.MainUniqueId, data.CustomerNumber, err)
		return
	}

	logger.Infof(ctx, "创建任务通话记录task_call成功: MainUniqueId=%s, CustomerPhone=%s", data.MainUniqueId, data.CustomerNumber)
}

// 2) 新增方法（建议放在 handleTaskCallCreation 下方）

func (s *taskCallService) tryAsyncSaveTaskCallTransfer(data model.TiCallRecord) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf(nil, "异步保存转接关联panic: main_id=%s panic=%v", strings.TrimSpace(data.MainUniqueId), r)
			}
		}()
		s.saveTaskCallTransfer(context.Background(), data)
	}()
}

func (s *taskCallService) saveTaskCallTransfer(ctx context.Context, data model.TiCallRecord) {
	mainID := strings.TrimSpace(data.MainUniqueId)
	fromCno := strings.TrimSpace(data.TransferCno) // 转出坐席
	toCno := strings.TrimSpace(data.Cno)           // 转入坐席

	if mainID == "" || fromCno == "" || toCno == "" || fromCno == toCno {
		return
	}

	// 转接发生时间：优先用 startTime（秒），没有则用当前时间
	eventTime := time.Now()
	if t, err := convertTimestampIntToTime(data.StartTime); err == nil && t != nil {
		eventTime = *t
	}
	startTimeMillisAt := convertTimestampMillisToTimePtr(data.StartTimeMillis)
	startTimeAt, _ := convertTimestampIntToTime(data.StartTime)

	if s.repo == nil {
		logger.Errorf(nil, "异步保存转接关联失败: repo为空, main_id=%s", mainID)
		return
	}

	fromSeatID, fromSeatName := s.resolveSeatInfoByCno(ctx, fromCno)
	toSeatID, toSeatName := s.resolveSeatInfoByCno(ctx, toCno)

	// 轻量幂等：避免重复消费导致重复插入
	exists, err := s.readRepo.CountTaskCallTransfer(ctx, mainID, fromCno, toCno, eventTime)
	if err != nil {
		logger.Errorf(nil, "查询转接关联失败: main_id=%s from=%s to=%s err=%v", mainID, fromCno, toCno, err)
		return
	}
	if exists > 0 {
		return
	}

	// 计算 transfer_round（同一main_id递增）
	maxRound, err := s.readRepo.GetMaxTaskCallTransferRound(ctx, mainID)
	if err != nil {
		logger.Errorf(nil, "查询transfer_round失败: main_id=%s err=%v", mainID, err)
		return
	}

	extraBytes, _ := json.Marshal(map[string]any{
		"action":      strings.TrimSpace(data.Action),
		"event":       strings.TrimSpace(data.Event),
		"uuid":        strings.TrimSpace(data.UUID),
		"stateAction": strings.TrimSpace(data.StateAction),
	})

	loginDurationMillis := data.LoginDuration
	if loginDurationMillis < 0 {
		loginDurationMillis = 0
	}

	transfer := model.TaskCallTransfer{
		MainID:          mainID,
		TransferRound:   maxRound + 1,
		FromCno:         fromCno,
		FromSeatID:      fromSeatID,
		FromSeatName:    fromSeatName,
		ToCno:           toCno,
		ToSeatID:        toSeatID,
		ToSeatName:      toSeatName,
		ClientName:      strings.TrimSpace(data.ClientName),
		EventTime:       eventTime,
		StartTimeMillis: startTimeMillisAt,
		StartTime:       startTimeAt,
		LoginDuration:   loginDurationMillis,
		CustomerNumber:  strings.TrimSpace(data.CustomerNumber),
		Source:          "add_task_call_async",
		Action:          strings.TrimSpace(data.Action),
		IsValid:         1,
		Extra:           string(extraBytes),
	}

	if err := s.repo.CreateTaskCallTransfer(ctx, transfer); err != nil {
		logger.Errorf(nil, "插入转接关联失败: main_id=%s from=%s to=%s err=%v", mainID, fromCno, toCno, err)
		return
	}

	logger.Infof(nil, "插入转接关联成功: main_id=%s round=%d from=%s to=%s", mainID, maxRound+1, fromCno, toCno)
}

func (s *taskCallService) resolveSeatInfoByCno(ctx context.Context, cno string) (string, string) {
	if s.readUserRepo == nil && s.userRepo == nil {
		return "", ""
	}

	trimmedCno := strings.TrimSpace(cno)
	if trimmedCno == "" {
		return "", ""
	}

	userID, parseErr := strconv.ParseUint(trimmedCno, 10, 64)
	if parseErr != nil || userID == 0 {
		logger.Infof(nil, "根据cno解析seat_id失败: cno=%s err=%v", trimmedCno, parseErr)
		return "", ""
	}

	queryRepo := s.readUserRepo
	if queryRepo == nil {
		queryRepo = s.userRepo
	}

	user, err := queryRepo.FindByID(ctx, uint(userID))
	if err != nil || user == nil {
		if err != nil {
			logger.Errorf(nil, "根据seat_id查询用户失败: cno=%s seat_id=%d err=%v", trimmedCno, userID, err)
		}
		return "", ""
	}

	seatName := strings.TrimSpace(user.Nickname)
	if seatName == "" {
		seatName = strings.TrimSpace(user.Username)
	}

	return strconv.FormatUint(uint64(user.ID), 10), seatName
}

// checkTaskCallExists 检查任务通话是否存在
func (s *taskCallService) checkTaskCallExists(ctx context.Context, mainUniqueId string) (bool, error) {
	_, exists, err := s.getTaskCallByMainUniqueId(ctx, mainUniqueId)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *taskCallService) getTaskCallByMainUniqueId(ctx context.Context, mainUniqueId string) (*model.TaskCall, bool, error) {
	return s.readRepo.FindTaskCallByMainUniqueId(ctx, mainUniqueId)
}

//nolint:maintidx,mnd
func (s *taskCallService) updateHangUpTaskCall(ctx context.Context, data req.TiCallHangUpReq) error {
	// 构建更新数据
	updateData := make(map[string]interface{})

	if data.CallId != "" {
		updateData["call_id"] = data.CallId
	}

	if data.CustomerProvince != "" {
		updateData["customer_province"] = data.CustomerProvince
	}
	if data.Queue != "" {
		updateData["queue_number"] = data.Queue
	}

	// 呼叫类型转换（Ti 的 callType 为 string）
	switch data.CallType {
	case "4":
		updateData["call_type"] = 2 // 外呼 -> 2
	case "1":
		updateData["call_type"] = 1 // 呼入 -> 1
	}

	// 根据呼叫类型设置主叫和被叫号码
	switch data.CallType {
	case "1": // 呼入
		updateData["caller_phone"] = data.CustomerNumber
		updateData["callee_phone"] = data.NumberTrunk
		updateData["caller_display_number"] = data.CustomerNumber //坐席侧外显号码
		updateData["callee_display_number"] = data.Hotline        //客户侧外显号码
	case "4": // 外呼
		updateData["caller_phone"] = data.Clid
		updateData["callee_phone"] = data.CustomerNumber
		updateData["caller_display_number"] = data.Clid           //坐席侧外显号码
		updateData["callee_display_number"] = data.CustCalleeClid //客户侧外显号码
	}

	// 通话状态转换
	if data.Status != 0 {
		callStatus := mapCdrStatusToCallStatus(data.Status)
		if callStatus == 0 {
			callStatus = 1 // 未识别状态默认按未接通处理
		}
		updateData["call_status"] = callStatus

		// 计算队列到结果节点的秒数：
		// - 已接通：bridgeTime - joinQueueTime
		// - 未接通：endTime - joinQueueTime
		var waitSeconds int

		if callStatus == 2 {
			waitSeconds = diffTimestampSeconds(data.BridgeTime, data.JoinQueueTime)
		} else {
			waitSeconds = diffTimestampSeconds(data.EndTime, data.JoinQueueTime)
		}
		if waitSeconds > 0 {
			updateData["wait_queue_duration"] = waitSeconds
		}
	}

	// 号码类型转换
	if data.CustomerNumberType != "" {
		numberType := 1 // 默认手机号
		switch data.CustomerNumberType {
		case "2":
			numberType = 1 // 手机号
		case "3":
			numberType = 2 // 固话
		}
		updateData["display_number_type"] = numberType
	}

	// 企业ID
	if data.EnterpriseId != "" {
		updateData["company_code"] = data.EnterpriseId
	}
	// 如果没有要更新的数据，直接返回（只有 updated_at 不作为需要更新）
	if len(updateData) == 1 {
		if _, ok := updateData["updated_at"]; ok {
			return nil
		}
	}

	// 执行更新
	rowsAffected, err := s.repo.UpdateTaskCall(ctx, data.MainUniqueId, updateData)
	if err != nil {
		return fmt.Errorf("更新任务通话记录失败: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("未找到需要更新的任务通话记录: %s", data.MainUniqueId)
	}

	return nil
}

//nolint:maintidx,mnd,contextcheck
func (s *taskCallService) updateExistingTaskCall(ctx context.Context, taskCall *model.TaskCall, data req.TiCallBackReq) error {
	// 构建更新数据
	updateData := make(map[string]interface{})

	if data.CustomerNumber != "" {
		updateData["customer_phone"] = data.CustomerNumber
	}
	if data.CustomerNumber != "" {
		updateData["customer_phone"] = data.CustomerNumber
	}
	if data.CustomerProvince != "" {
		updateData["customer_province"] = data.CustomerProvince
	}
	if data.CustomerCity != "" {
		updateData["customer_city"] = data.CustomerCity
	}
	if data.Hotline != "" {
		updateData["trunk_number"] = data.Hotline
	}
	if data.FirstCallQno != "" {
		updateData["first_call_qno"] = data.FirstCallQno
	}
	if data.FirstCallCno != "" {
		updateData["first_call_cno"] = data.FirstCallCno
	}
	if data.CdrCno != "" {
		updateData["cdr_cno"] = data.CdrCno
	}
	updateData["status_robot"] = data.StatusRobot
	if data.StatusRobot != 0 {
		updateData["provider_code"] = "TI-AI"
	}

	// 呼叫类型转换（Ti 的 callType 为 int）
	switch data.CallType {
	case 4:
		updateData["call_type"] = 2 // 外呼 -> 2
	case 1:
		updateData["call_type"] = 1 // 呼入 -> 1
	}

	// 根据呼叫类型设置主叫和被叫号码
	switch data.CallType {
	case 1: // 呼入
		if data.CustomerNumber != "" {
			updateData["caller_phone"] = data.CustomerNumber
		}
		if data.Hotline != "" {
			updateData["callee_phone"] = data.Hotline
		}
	case 4: // 外呼
		// 外呼时使用 hotline/ClientNumber 作为主叫的回退选择
		if data.Hotline != "" {
			updateData["caller_phone"] = data.Hotline
		} else if data.ClientNumber != "" {
			updateData["caller_phone"] = data.ClientNumber
		}
		if data.CustomerNumber != "" {
			updateData["callee_phone"] = data.CustomerNumber
		}
	}

	// 通话状态转换：保留原来注释的实现（不主动处理）
	if data.ClientNumber != "" {
		updateData["seat_code"] = data.ClientNumber
	}

	// 通话时间处理 (Ti 回调使用 int 时间戳)
	if data.StartTime != 0 {
		if startTime, err := convertTimestampIntToTime(data.StartTime); err == nil {
			updateData["call_start_time"] = startTime
		}
	}
	if data.BridgeTime != 0 {
		if connectTime, err := convertTimestampIntToTime(data.BridgeTime); err == nil {
			updateData["connect_time"] = connectTime
		}
	}
	if data.BridgeTime != 0 {
		if bridgeTime, err := convertTimestampIntToTime(data.BridgeTime); err == nil {
			updateData["bridge_time"] = bridgeTime
		}

	}
	if data.EndTime != 0 {
		if endTime, err := convertTimestampIntToTime(data.EndTime); err == nil {
			updateData["call_end_time"] = endTime
		}
	}
	if data.RecordFile != "" {
		if data.StartTime != 0 && data.EndTime != 0 {
			start := int64(data.StartTime)
			end := int64(data.EndTime)
			if end > start {
				updateData["duration_seconds"] = int(end - start)
			}
		}

		if data.BridgeTime != 0 && data.EndTime != 0 {
			answer := int64(data.BridgeTime)
			end := int64(data.EndTime)
			if end > answer {
				updateData["connect_duration"] = int(end - answer)
			}
		}
	}

	// 挂断方处理 (OnHookSource)
	if data.OnHookSource != 0 {
		hangupBy := 0 // 默认系统挂断
		switch data.OnHookSource {
		case 1000:
			hangupBy = 1
		case 1001:
			hangupBy = 2
		case 1002:
			hangupBy = 3
		case 1003:
			hangupBy = 4
		case 1004:
			hangupBy = 5
		}
		updateData["hangup_by"] = hangupBy
	}
	// 企业ID (int -> string)
	//if data.EnterpriseId != 0 {
	//	updateData["company_code"] = strconv.Itoa(data.EnterpriseId)
	//}
	// 如果没有要更新的数据，直接返回（只有 updated_at 不作为需要更新）
	if len(updateData) == 1 {
		if _, ok := updateData["updated_at"]; ok {
			return nil
		}
	}

	// 执行更新
	rowsAffected, err := s.repo.UpdateTaskCall(ctx, data.MainUniqueId, updateData)
	if err != nil {
		return fmt.Errorf("更新任务通话记录失败: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("未找到需要更新的任务通话记录: %s", data.MainUniqueId)
	}

	logger.InfoJSON(nil, "TiCallBack full payload 开始异步上传录音到OSS", taskCall)
	s.tryAsyncUploadRecordingToOSS(taskCall, data)

	return nil
}

func (s *taskCallService) tryAsyncUploadRecordingToOSS(taskCall *model.TaskCall, data req.TiCallBackReq) {
	if data.RecordFile == "" {
		return
	}

	logger.Infof(nil, "%s已接通，开始异步上传录音到OSS", data.MainUniqueId)

	mainID := data.MainUniqueId
	fileName := buildRecordingFileName(taskCall, data)
	go func(mainID string) {
		defer func() {
			if r := recover(); r != nil {
				logger.Errorf(nil, "异步上传录音到OSS发生panic: %v", r)
				s.saveRecordingRetryFailure(mainID, data.RecordFile, "ASYNC_UPLOAD_PANIC", fmt.Sprintf("panic: %v", r), map[string]interface{}{
					"stage":     "panic",
					"file_name": fileName,
				})
			}
		}()

		recordURL, recordURLErrCode, err := getRecordURLWithRetry(mainID)
		if err != nil {
			logger.Errorf(nil, "获取录音文件URL失败，放弃上传: mainID=%s err=%v", mainID, err)
			s.saveRecordingRetryFailure(mainID, data.RecordFile, recordURLErrCode, err.Error(), map[string]interface{}{
				"stage":     "get_record_url",
				"file_name": fileName,
			})
			return
		}

		resp, err := http.Get(recordURL)
		if err != nil {
			logger.Errorf(nil, "mainID=%s 下载录音文件失败: %v", mainID, err)
			s.saveRecordingRetryFailure(mainID, data.RecordFile, "DOWNLOAD_RECORD_FAILED", err.Error(), map[string]interface{}{
				"stage":      "download_record",
				"record_url": recordURL,
				"file_name":  fileName,
			})
			return
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			errMsg := fmt.Sprintf("unexpected status code: %d", resp.StatusCode)
			logger.Errorf(nil, "mainID=%s 下载录音文件失败，状态码: %d", mainID, resp.StatusCode)
			s.saveRecordingRetryFailure(mainID, data.RecordFile, "DOWNLOAD_RECORD_STATUS_INVALID", errMsg, map[string]interface{}{
				"stage":       "download_record",
				"record_url":  recordURL,
				"status_code": resp.StatusCode,
				"file_name":   fileName,
			})
			return
		}
		dataBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			logger.Errorf(nil, "mainID=%s 读取录音文件内容失败: %v", mainID, err)
			s.saveRecordingRetryFailure(mainID, data.RecordFile, "READ_RECORD_BYTES_FAILED", err.Error(), map[string]interface{}{
				"stage":      "read_record_bytes",
				"record_url": recordURL,
				"file_name":  fileName,
			})
			return
		}
		ossClient := oss.GetClient()
		if ossClient == nil {
			logger.Errorf(nil, "OSS客户端未初始化")
			s.saveRecordingRetryFailure(mainID, data.RecordFile, "OSS_CLIENT_NOT_INITIALIZED", "oss client is nil", map[string]interface{}{
				"stage":     "upload_oss",
				"file_name": fileName,
			})
			return
		}
		var mainIDUint uint64
		if id, err := strconv.ParseUint(mainID, 10, 64); err == nil {
			mainIDUint = id
		}
		ossURL, _, err := ossClient.UploadRecordingFromBytes(dataBytes, UNKNOW, fileName, mainIDUint)
		if err != nil {
			logger.Errorf(nil, "上传录音到OSS失败: %v", err)
			s.saveRecordingRetryFailure(mainID, data.RecordFile, "UPLOAD_OSS_FAILED", err.Error(), map[string]interface{}{
				"stage":     "upload_oss",
				"file_name": fileName,
			})
			return
		}
		logger.Infof(nil, "录音异步上传OSS成功: %s", ossURL)
		update := map[string]interface{}{
			"recording_url":   ossURL,
			"has_oss_storage": 1,
		}
		rowsAffected, updateErr := s.repo.UpdateTaskCall(context.Background(), mainID, update)
		if updateErr != nil {
			logger.Errorf(nil, "回填录音URL失败: mainID=%s err=%v", mainID, updateErr)
			s.saveRecordingRetryFailure(mainID, data.RecordFile, "UPDATE_TASK_CALL_FAILED", updateErr.Error(), map[string]interface{}{
				"stage":         "update_task_call",
				"file_name":     fileName,
				"recording_url": ossURL,
				"rows_affected": rowsAffected,
			})
			return
		}
		if rowsAffected == 0 {
			errMsg := "update task call affected 0 rows"
			logger.Errorf(nil, "回填录音URL未命中记录: mainID=%s", mainID)
			s.saveRecordingRetryFailure(mainID, data.RecordFile, "UPDATE_TASK_CALL_NO_ROWS", errMsg, map[string]interface{}{
				"stage":         "update_task_call",
				"file_name":     fileName,
				"recording_url": ossURL,
			})
		}
	}(mainID)
}

func (s *taskCallService) saveRecordingRetryFailure(mainID, recordFile, errorCode, errorMsg string, payload map[string]interface{}) {
	if s.recordingRetryRepo == nil {
		return
	}
	mainID = strings.TrimSpace(mainID)
	recordFile = strings.TrimSpace(recordFile)
	if mainID == "" {
		return
	}

	var payloadText *string
	if len(payload) > 0 {
		if b, err := json.Marshal(payload); err == nil {
			payloadStr := string(b)
			payloadText = &payloadStr
		}
	}

	now := time.Now()
	row := &model.RecordingRetryTask{
		MainID:        mainID,
		RecordFile:    recordFile,
		Status:        0,
		LastErrorCode: strings.TrimSpace(errorCode),
		LastErrorMsg:  strings.TrimSpace(errorMsg),
		LastErrorAt:   &now,
		Payload:       payloadText,
	}

	if err := s.recordingRetryRepo.CreateOrUpdateFailure(context.Background(), row); err != nil {
		logger.Errorf(nil, "写入录音失败重试任务失败: mainID=%s err=%v", mainID, err)
	}
}

// NewTaskCallService 创建任务通话服务
func NewTaskCallService() TaskCallService {
	return GetTaskCallService()
}

// TaskCallJobService 首呼未接通监控定时任务服务
type TaskCallJobService interface {
	CheckUnansweredCalls(ctx context.Context)
	RetryUploadFailedRecordings(ctx context.Context)
}

// taskCallJobService 首呼未接通监控定时任务服务实现
type taskCallJobService struct {
	repo               dao.TaskCallRepository
	recordingRetryRepo dao.RecordingRetryTaskRepository
	once               sync.Once
}

var (
	taskCallJobServiceInstance TaskCallJobService
	taskCallJobOnce            sync.Once
)

// GetTaskCallJobService 获取首呼未接通监控定时任务服务实例
func GetTaskCallJobService() TaskCallJobService {
	taskCallJobOnce.Do(func() {
		taskCallJobServiceInstance = &taskCallJobService{}
	})
	return taskCallJobServiceInstance
}

func (s *taskCallJobService) initRepo() {
	s.once.Do(func() {
		s.repo = dao.NewTaskCallRepository(database.GetDB())
		s.recordingRetryRepo = dao.NewRecordingRetryTaskRepository(database.GetDB())
	})
}

// CheckUnansweredCalls 检查首呼未接通数量
func (s *taskCallJobService) CheckUnansweredCalls(ctx context.Context) {
	s.initRepo()

	logger.InfofCtxf(ctx, "开始检查蛋挞呼损")

	now := time.Now()
	oneHourAgo := now.Add(-1 * time.Hour)

	count, err := dao.NewTaskCallRepository(database.GetReadDB()).CountUnansweredWithFirstCallByTimeRange(ctx, oneHourAgo, now)
	if err != nil {
		logger.Errorf(nil, "查询首呼未接通数量失败: %v", err)
		return
	}

	logger.InfofCtxf(ctx, "首呼未接通数量: %d, 阈值: %d", count, callLostAlertMinCount)

	if count >= callLostAlertMinCount {
		s.sendAlert(ctx, count)
	}
}

func (s *taskCallJobService) RetryUploadFailedRecordings(ctx context.Context) {
	s.initRepo()
	if s.recordingRetryRepo == nil {
		logger.ErrorfCtxf(ctx, "RetryUploadFailedRecordings skipped: recordingRetryRepo is nil")
		return
	}

	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	const batchSize = 400
	rows, err := dao.NewRecordingRetryTaskRepository(database.GetReadDB()).ListByStatusAndCreatedAtRange(ctx, 0, dayStart, now, batchSize)
	if err != nil {
		logger.ErrorCtx2f(ctx, err, "查询录音重试任务失败")
		return
	}
	if len(rows) == 0 {
		logger.InfofCtxf(ctx, "当日无待重试录音任务")
		return
	}

	logger.InfofCtxf(ctx, "开始重试录音上传任务, dayStart=%s now=%s count=%d", dayStart.Format("2006-01-02 15:04:05"), now.Format("2006-01-02 15:04:05"), len(rows))
	for i := range rows {
		s.retryUploadSingleRecordingTask(ctx, rows[i])
	}
	logger.InfofCtxf(ctx, "重试录音上传任务完成, count=%d", len(rows))
}

func (s *taskCallJobService) retryUploadSingleRecordingTask(ctx context.Context, row model.RecordingRetryTask) {
	mainID := strings.TrimSpace(row.MainID)
	if mainID == "" {
		return
	}

	taskCall, exists, err := dao.NewTaskCallRepository(database.GetReadDB()).FindTaskCallByMainUniqueId(ctx, mainID)
	if err != nil {
		s.saveRetryFailure(mainID, row.RecordFile, "FIND_TASK_CALL_FAILED", err.Error(), map[string]interface{}{"stage": "find_task_call"})
		logger.ErrorCtx2f(ctx, err, "重试录音任务查询通话记录失败, mainID=%s", mainID)
		return
	}

	fileName := strings.TrimSpace(row.RecordFile)
	if fileName == "" {
		var data req.TiCallBackReq
		data.MainUniqueId = mainID
		if exists {
			fileName = buildRecordingFileName(taskCall, data)
		} else {
			fileName = mainID + ".mp3"
		}
	}

	recordURL, errCode, err := getRecordURLWithRetry(mainID)
	if err != nil {
		s.saveRetryFailure(mainID, row.RecordFile, errCode, err.Error(), map[string]interface{}{"stage": "get_record_url", "file_name": fileName})
		logger.ErrorCtx2f(ctx, err, "重试录音任务获取录音URL失败, mainID=%s", mainID)
		return
	}

	resp, err := http.Get(recordURL)
	if err != nil {
		s.saveRetryFailure(mainID, row.RecordFile, "DOWNLOAD_RECORD_FAILED", err.Error(), map[string]interface{}{"stage": "download_record", "record_url": recordURL, "file_name": fileName})
		logger.ErrorCtx2f(ctx, err, "重试录音任务下载录音失败, mainID=%s", mainID)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("unexpected status code: %d", resp.StatusCode)
		s.saveRetryFailure(mainID, row.RecordFile, "DOWNLOAD_RECORD_STATUS_INVALID", errMsg, map[string]interface{}{"stage": "download_record", "record_url": recordURL, "status_code": resp.StatusCode, "file_name": fileName})
		logger.ErrorfCtxf(ctx, "重试录音任务下载录音状态异常, mainID=%s status=%d", mainID, resp.StatusCode)
		return
	}

	dataBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		s.saveRetryFailure(mainID, row.RecordFile, "READ_RECORD_BYTES_FAILED", err.Error(), map[string]interface{}{"stage": "read_record_bytes", "record_url": recordURL, "file_name": fileName})
		logger.ErrorCtx2f(ctx, err, "重试录音任务读取录音内容失败, mainID=%s", mainID)
		return
	}

	ossClient := oss.GetClient()
	if ossClient == nil {
		s.saveRetryFailure(mainID, row.RecordFile, "OSS_CLIENT_NOT_INITIALIZED", "oss client is nil", map[string]interface{}{"stage": "upload_oss", "file_name": fileName})
		logger.ErrorfCtxf(ctx, "重试录音任务上传失败: oss client is nil, mainID=%s", mainID)
		return
	}

	var mainIDUint uint64
	if id, parseErr := strconv.ParseUint(mainID, 10, 64); parseErr == nil {
		mainIDUint = id
	}
	ossURL, _, err := ossClient.UploadRecordingFromBytes(dataBytes, UNKNOW, fileName, mainIDUint)
	if err != nil {
		s.saveRetryFailure(mainID, row.RecordFile, "UPLOAD_OSS_FAILED", err.Error(), map[string]interface{}{"stage": "upload_oss", "file_name": fileName})
		logger.ErrorCtx2f(ctx, err, "重试录音任务上传OSS失败, mainID=%s", mainID)
		return
	}

	rowsAffected, updateErr := s.repo.UpdateTaskCall(ctx, mainID, map[string]interface{}{"recording_url": ossURL, "has_oss_storage": 1})
	if updateErr != nil {
		s.saveRetryFailure(mainID, row.RecordFile, "UPDATE_TASK_CALL_FAILED", updateErr.Error(), map[string]interface{}{"stage": "update_task_call", "recording_url": ossURL, "rows_affected": rowsAffected, "file_name": fileName})
		logger.ErrorCtx2f(ctx, updateErr, "重试录音任务回填t_task_call失败, mainID=%s", mainID)
		return
	}
	if rowsAffected == 0 {
		errMsg := "update task call affected 0 rows"
		s.saveRetryFailure(mainID, row.RecordFile, "UPDATE_TASK_CALL_NO_ROWS", errMsg, map[string]interface{}{"stage": "update_task_call", "recording_url": ossURL, "file_name": fileName})
		logger.ErrorfCtxf(ctx, "重试录音任务回填t_task_call未命中, mainID=%s", mainID)
		return
	}

	if _, err = s.recordingRetryRepo.UpdateStatusByMainID(ctx, mainID, 2); err != nil {
		logger.ErrorCtx2f(ctx, err, "更新录音重试任务状态失败, mainID=%s", mainID)
		return
	}
	logger.InfofCtxf(ctx, "重试录音任务成功, mainID=%s recordingURL=%s", mainID, ossURL)
}

func (s *taskCallJobService) saveRetryFailure(mainID, recordFile, errorCode, errorMsg string, payload map[string]interface{}) {
	if s.recordingRetryRepo == nil {
		return
	}
	mainID = strings.TrimSpace(mainID)
	recordFile = strings.TrimSpace(recordFile)
	if mainID == "" {
		return
	}

	var payloadText *string
	if len(payload) > 0 {
		if b, err := json.Marshal(payload); err == nil {
			payloadStr := string(b)
			payloadText = &payloadStr
		}
	}

	now := time.Now()
	row := &model.RecordingRetryTask{
		MainID:        mainID,
		RecordFile:    recordFile,
		Status:        3,
		LastErrorCode: strings.TrimSpace(errorCode),
		LastErrorMsg:  strings.TrimSpace(errorMsg),
		LastErrorAt:   &now,
		Payload:       payloadText,
	}

	if err := s.recordingRetryRepo.CreateOrUpdateFailure(context.Background(), row); err != nil {
		logger.Errorf(nil, "重试录音任务写入失败信息失败: mainID=%s err=%v", mainID, err)
	}
}

// sendAlert 发送飞书告警消息
func (s *taskCallJobService) sendAlert(ctx context.Context, count int64) {
	exists, err := database.GetRedis().Exists(ctx, callLossAlertCooldownKey).Result()
	if err != nil {
		logger.ErrorCtx2f(ctx, err, "检查告警冷却时间失败")
	} else if exists > 0 {
		logger.InfofCtxf(ctx, "30分钟内已告警过，跳过本次告警")
		return
	}

	title := "呼损超过预警"
	now := time.Now()
	oneHourAgo := now.Add(-1 * time.Hour)
	content := fmt.Sprintf("%s~%s，数量：%d\n\n请及时关注", oneHourAgo.Format("2006-01-02 15:04"), now.Format("2006-01-02 15:04"), count)

	// 发送飞书消息
	messageID, err := sendFeishuPostMsg(ctx, title, content)
	if err != nil {
		logger.Errorf(nil, "发送飞书消息失败: %v", err)
		return
	}
	logger.Infof(nil, "飞书消息已发送, messageID: %s", messageID)

	// 电话加急
	err = sendUrgentPhone(ctx, messageID)
	if err != nil {
		logger.Errorf(nil, "发送电话加急失败: %v", err)
		return
	}

	logger.Infof(nil, "首呼未接通报警已发送, 数量: %d", count)

	// 设置30分钟冷却
	database.GetRedis().Set(ctx, callLossAlertCooldownKey, "1", 30*time.Minute) //nolint:mnd
}

// sendFeishuPostMsg 发送飞书富文本消息（带@）
func sendFeishuPostMsg(ctx context.Context, title, content string) (string, error) {
	elements := []feishu.PostElement{feishu.NewPostText(content)}
	for _, uid := range callLossAlertAtUserIDs {
		elements = append(elements, feishu.NewPostAt(uid))
	}
	post := feishu.PostContent{
		Title:   title,
		Content: [][]feishu.PostElement{elements},
	}
	return feishu.SendPostMessageByClient(ctx, "chat_id", callLossAlertChatID, post)
}

// sendUrgentPhone 发送电话加急
func sendUrgentPhone(ctx context.Context, messageID string) error {
	return feishu.UrgentPhoneMessageByClient(ctx, messageID, callLossAlertAtUserIDs, "user_id")
}

// GetRealtimeTranscribeByCno 根据 cno (seat_code) 查询该坐席最新通话的实时转写记录
func (s *taskCallService) GetRealtimeTranscribeByCno(ctx context.Context, cno string) (*dto.RealtimeTranscribeResp, error) {
	cno = strings.TrimSpace(cno)
	if cno == "" {
		return nil, fmt.Errorf("cno 不能为空")
	}

	mainID, found, err := s.readRepo.FindLatestMainIDBySeatCode(ctx, cno)
	if err != nil {
		return nil, fmt.Errorf("查询最新通话记录失败: %w", err)
	}
	if !found || mainID == "" {
		return &dto.RealtimeTranscribeResp{
			MainID: "",
			List:   []dto.RealtimeTranscribeItem{},
		}, nil
	}

	records, err := s.readRepo.FindTranscribeRecordsByMainID(ctx, mainID)
	if err != nil {
		return nil, fmt.Errorf("查询实时转写记录失败: %w", err)
	}

	beginTimestamps := make([]int64, 0, len(records))
	seenBeginTimestamps := make(map[int64]struct{}, len(records))
	for _, r := range records {
		if r.SentenceBeginTimestamp == nil {
			continue
		}
		beginTimestamp := *r.SentenceBeginTimestamp
		if _, ok := seenBeginTimestamps[beginTimestamp]; ok {
			continue
		}
		seenBeginTimestamps[beginTimestamp] = struct{}{}
		beginTimestamps = append(beginTimestamps, beginTimestamp)
	}

	analysisResults, err := s.readRepo.FindLLMAnalysisResultsByMainIDAndBeginTimestamps(ctx, mainID, beginTimestamps)
	if err != nil {
		return nil, fmt.Errorf("查询 LLM 分析结果失败: %w", err)
	}
	analysisResultMap := make(map[int64]*model.LLMAnalysisResult, len(analysisResults))
	for i := range analysisResults {
		result := &analysisResults[i]
		if _, exists := analysisResultMap[result.SentenceBeginTimestamp]; !exists {
			analysisResultMap[result.SentenceBeginTimestamp] = result
		}
	}

	items := make([]dto.RealtimeTranscribeItem, 0, len(records))
	for _, r := range records {
		var analysisResult *model.LLMAnalysisResult
		if r.SentenceBeginTimestamp != nil {
			analysisResult = analysisResultMap[*r.SentenceBeginTimestamp]
		}
		items = append(items, dto.RealtimeTranscribeItem{
			ID:                     r.ID,
			MainUniqueID:           r.MainUniqueID,
			UniqueID:               r.UniqueID,
			SentenceID:             r.SentenceID,
			SentenceIndex:          r.SentenceIndex,
			SentenceBeginTimestamp: r.SentenceBeginTimestamp,
			MonitorSide:            r.MonitorSide,
			Finish:                 r.Finish,
			Cno:                    r.Cno,
			Text:                   r.Text,
			BeginTime:              r.BeginTime,
			EndTime:                r.EndTime,
			SentenceType:           r.SentenceType,
			CreatedAt:              r.CreatedAt.Format("2006-01-02 15:04:05"),
			LLMAnalysisResult:      analysisResult,
		})
	}

	return &dto.RealtimeTranscribeResp{
		MainID: mainID,
		List:   items,
	}, nil
}

func buildRecordingFileName(taskCall *model.TaskCall, data req.TiCallBackReq) string {
	phone := UNKNOW
	if data.CustomerNumber != "" {
		phone = strings.TrimSpace(data.CustomerNumber)
	} else if taskCall != nil && strings.TrimSpace(taskCall.CustomerPhone) != "" {
		phone = strings.TrimSpace(taskCall.CustomerPhone)
	}

	callTime := time.Now().Format("200601021504")
	if data.StartTime != 0 {
		if t, err := convertTimestampIntToTime(data.StartTime); err == nil && t != nil {
			callTime = t.Format("200601021504")
		}
	} else if taskCall != nil && taskCall.CallStartTime != nil {
		callTime = taskCall.CallStartTime.Format("200601021504")
	}

	seatName := UNKNOW
	if taskCall != nil && strings.TrimSpace(taskCall.SeatName) != "" {
		seatName = strings.TrimSpace(taskCall.SeatName)
	}

	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_", " ", "_")
	phone = replacer.Replace(phone)
	seatName = replacer.Replace(seatName)

	return fmt.Sprintf("%s-%s-%s", phone, callTime, seatName)
}

func convertTimestampIntToTime(ts int) (*time.Time, error) {
	if ts == 0 {
		return nil, nil //nolint:nilnil
	}
	var t time.Time
	if ts > 1e12 {
		t = time.Unix(0, int64(ts)*int64(time.Millisecond))
	} else {
		t = time.Unix(int64(ts), 0)
	}
	return &t, nil
}

func convertTimestampMillisToTimePtr(ts int64) *time.Time {
	if ts <= 0 {
		return nil
	}
	t := time.Unix(0, ts*int64(time.Millisecond))
	return &t
}

func diffTimestampSeconds(endTS, startTS string) int {
	end, ok := parseTimestampToSeconds(endTS)
	if !ok {
		return 0
	}
	start, ok := parseTimestampToSeconds(startTS)
	if !ok {
		return 0
	}
	if end <= start {
		return 0
	}
	return int(end - start)
}

func parseTimestampToSeconds(ts string) (int64, bool) {
	ts = strings.TrimSpace(ts)
	if ts == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return 0, false
	}
	if v > 1e12 {
		v = v / 1000
	}
	return v, true
}

func convertTimestampStringToTimePtr(ts string) *time.Time {
	v, ok := parseTimestampToSeconds(ts)
	if !ok || v <= 0 {
		return nil
	}
	t := time.Unix(v, 0)
	return &t
}

func getRecordURLWithRetry(mainID string) (string, string, error) {
	const maxAttempts = 2
	const maxAttemptsNotReady = 2
	const retryInterval = 10 * time.Second

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		recordURL, err := utils.GetRecordFileURLByMainID(context.Background(), mainID)
		if err == nil {
			recordURL = strings.TrimSpace(recordURL)
			if recordURL != "" {
				return recordURL, "", nil
			}
			lastErr = fmt.Errorf("empty record url")
		} else {
			lastErr = err
			if clinkErr, ok := extractClinkAPIError(err); ok {
				switch clinkErr.Code {
				case "DownloadRecordFileError":
					// 该错误表示通话本身没有录音，继续重试没有意义。
					return "", "GET_RECORD_URL_NO_RECORDING", fmt.Errorf("no recording for mainID=%s: %w", mainID, err)
				case "DownloadNotExistsError":
					// 该错误可能是录音还在生成中；限制重试次数，避免长时间无效等待。
					if attempt >= maxAttemptsNotReady {
						return "", "GET_RECORD_URL_NOT_READY_TIMEOUT", fmt.Errorf("record not ready after retries for mainID=%s: %w", mainID, err)
					}
				}
			}
		}

		if attempt < maxAttempts {
			time.Sleep(retryInterval)
		}
	}

	return "", "GET_RECORD_URL_RETRY_EXHAUSTED", fmt.Errorf("get record url retry exhausted: %w", lastErr)
}

func extractClinkAPIError(err error) (*clinkcc.APIError, bool) {
	if err == nil {
		return nil, false
	}
	var apiErr *clinkcc.APIError
	if errors.As(err, &apiErr) && apiErr != nil {
		return apiErr, true
	}
	return nil, false
}
