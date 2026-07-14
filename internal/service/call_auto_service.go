package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/feishu"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"

	"gorm.io/gorm"
)

const (
	callAutoBatchNameTimeFormat = "20060102150405"
	callAutoImportIsRepeat      = 3
	callAutoPropertyNameKey     = "name"
	callAutoOperatorUserID      = 31

	callAutoDefaultIntValue = 0
	callAutoEnabledValue    = 1

	callAutoBase10    = 10
	callAutoBitSize64 = 64

	callAutoCallTypeInbound = 1

	callAutoCdrStatusConnected = 2

	callAutoCustomerNumberTypeMobile = "2"
	callAutoCustomerNumberTypeTel    = "3"

	callAutoDisplayNumberTypeMobile = 1
	callAutoDisplayNumberTypeTel    = 2

	callAutoProviderCodeInspection = "TI-Inspection"
	callAutoProviderCodeTIAI       = "TI-AI"

	callAutoRemarkInspection = "巡检数据"

	callAutoOnHookSourceCustomer = 1000
	callAutoOnHookSourceAgent    = 1001
	callAutoOnHookSourceNetwork  = 1002
	callAutoOnHookSourceSystem   = 1003
	callAutoOnHookSourceOther    = 1004

	callAutoHangupByCustomer = 1
	callAutoHangupByAgent    = 2
	callAutoHangupByNetwork  = 3
	callAutoHangupBySystem   = 4
	callAutoHangupByOther    = 5

	callAutoStartAlertFeishuAppID     = "cli_aac4ed2635f89cdb"
	callAutoStartAlertFeishuAppSecret = "G5o9qcaJIrWbJU3oMgZw9ArTJOTp6LQF"
	callAutoStartAlertFeishuChatID    = "oc_073dba9a75fc36441cde735cc8790b36"
	callAutoStartAlertTitle           = "自动外呼任务启动通知"
	callAutoImportAlertTitle          = "自动外呼号码导入通知"
	callAutoImportStatusAlertTitle    = "自动外呼接通统计播报"
	callAutoStartAlertTimeout         = 5 * time.Second
	callAutoImportStatusDelay         = 2 * time.Minute
	callAutoImportStatusReportWindow  = 10 * time.Minute
	callAutoImportStatusReportTimeout = 20 * time.Second
	callAutoTaskDictKey               = "auto_inspection_task"
	callAutoTaskStatusDictKey         = "auto_inspection_task_status"
)

type CallAutoService interface {
	StartAutoTask(ctx context.Context, req *dto.CallAutoTaskOperateRequest) (*dto.CallAutoTaskOperateResponse, error)
	StopAutoTask(ctx context.Context, req *dto.CallAutoTaskOperateRequest) (*dto.CallAutoTaskOperateResponse, error)
	PauseAutoTask(ctx context.Context, req *dto.CallAutoTaskPauseRequest) (*dto.CallAutoTaskOperateResponse, error)
	ImportAutoTaskFileTel(ctx context.Context, req *dto.CallAutoImportTaskFileTelRequest) (*clinkcc.ImportAutoTaskFileTelData, error)
	GetAutoTaskFile(ctx context.Context, req *dto.CallAutoGetTaskFileRequest) (*dto.CallAutoGetTaskFileResponse, error)
	HandleOpenCallback(ctx context.Context, rawBody []byte, query map[string][]string) error
	TiCallHangUpInspectionHandle(ctx context.Context, callHangUpData req.TiCallHangUpReq) error
	TiCallBackInspectionHandle(ctx context.Context, callBackData req.TiCallBackReq) error
}

type callAutoService struct {
	//autoInspectionPhoneRepo     dao.AutoInspectionPhoneRepository
	//autoInspectionPhoneRepoOnce sync.Once
	//callAutoImportBatchRepo     dao.CallAutoImportBatchRepository
	//callAutoImportBatchRepoOnce sync.Once
	//callAutoImportPhoneRepo     dao.CallAutoImportPhoneRepository
	//callAutoImportPhoneRepoOnce sync.Once
	userRepo     dao.UserRepository
	userRepoOnce sync.Once
}

var (
	callAutoServiceInstance CallAutoService
	callAutoServiceOnce     sync.Once
)

func GetCallAutoService() CallAutoService {
	callAutoServiceOnce.Do(func() {
		callAutoServiceInstance = &callAutoService{}
	})
	return callAutoServiceInstance
}

//func (s *callAutoService) getAutoInspectionPhoneRepo() dao.AutoInspectionPhoneRepository {
//	s.autoInspectionPhoneRepoOnce.Do(func() {
//		s.autoInspectionPhoneRepo = dao.NewAutoInspectionPhoneRepository(database.GetReadDB())
//	})
//	return s.autoInspectionPhoneRepo
//}

func (s *callAutoService) getUserRepo() dao.UserRepository {
	s.userRepoOnce.Do(func() {
		s.userRepo = dao.NewUserRepository(database.GetReadDB())
	})
	return s.userRepo
}

//func (s *callAutoService) getCallAutoImportBatchRepo() dao.CallAutoImportBatchRepository {
//	s.callAutoImportBatchRepoOnce.Do(func() {
//		s.callAutoImportBatchRepo = dao.NewCallAutoImportBatchRepository(database.GetDB())
//	})
//	return s.callAutoImportBatchRepo
//}

//func (s *callAutoService) getCallAutoImportPhoneRepo() dao.CallAutoImportPhoneRepository {
//	s.callAutoImportPhoneRepoOnce.Do(func() {
//		s.callAutoImportPhoneRepo = dao.NewCallAutoImportPhoneRepository(database.GetDB())
//	})
//	return s.callAutoImportPhoneRepo
//}

func (s *callAutoService) StartAutoTask(ctx context.Context, req *dto.CallAutoTaskOperateRequest) (*dto.CallAutoTaskOperateResponse, error) {
	if req == nil || req.TaskID <= 0 {
		return nil, fmt.Errorf("taskId不能为空")
	}

	resp, err := clinkcc.GetClient().StartAutoTask(&clinkcc.AutoTaskRequest{TaskID: req.TaskID})
	if err != nil {
		return nil, fmt.Errorf("start clink auto task: %w", err)
	}

	//if err := s.sendStartAutoTaskAlert(ctx, req.TaskID, resp.RequestID, resp.Description); err != nil {
	//	logger.Errorf(nil, "发送自动外呼启动飞书告警失败: %v", err)
	//}

	return &dto.CallAutoTaskOperateResponse{
		Result:      resp.Result,
		RequestID:   resp.RequestID,
		Description: resp.Description,
	}, nil
}

//func (s *callAutoService) sendStartAutoTaskAlert(ctx context.Context, taskID int, requestID, description string) error {
//	if ctx == nil {
//		ctx = context.Background()
//	}
//	alertCtx, cancel := context.WithTimeout(ctx, callAutoStartAlertTimeout)
//	defer cancel()
//
//	markdown := fmt.Sprintf("任务ID：`%d`\n请求ID：`%s`\n返回描述：%s", taskID, requestID, description)
//	return feishu.SendCardMarkdownByAppCredential(
//		alertCtx,
//		callAutoStartAlertFeishuAppID,
//		callAutoStartAlertFeishuAppSecret,
//		callAutoStartAlertFeishuChatID,
//		callAutoStartAlertTitle,
//		markdown,
//	)
//}

func (s *callAutoService) StopAutoTask(_ context.Context, req *dto.CallAutoTaskOperateRequest) (*dto.CallAutoTaskOperateResponse, error) {
	if req == nil || req.TaskID <= 0 {
		return nil, fmt.Errorf("taskId不能为空")
	}

	resp, err := clinkcc.GetClient().StopAutoTask(&clinkcc.AutoTaskRequest{TaskID: req.TaskID})
	if err != nil {
		return nil, fmt.Errorf("stop clink auto task: %w", err)
	}

	return &dto.CallAutoTaskOperateResponse{
		Result:      resp.Result,
		RequestID:   resp.RequestID,
		Description: resp.Description,
	}, nil
}

func (s *callAutoService) PauseAutoTask(_ context.Context, req *dto.CallAutoTaskPauseRequest) (*dto.CallAutoTaskOperateResponse, error) {
	if req == nil || req.TaskID <= 0 {
		return nil, fmt.Errorf("taskId不能为空")
	}

	pauseDuration := callAutoDefaultIntValue
	if req.PauseDuration != nil {
		pauseDuration = *req.PauseDuration
	}

	resp, err := clinkcc.GetClient().PauseAutoTask(&clinkcc.AutoTaskRequest{
		TaskID:        req.TaskID,
		PauseDuration: &pauseDuration,
	})
	if err != nil {
		return nil, fmt.Errorf("pause clink auto task: %w", err)
	}

	return &dto.CallAutoTaskOperateResponse{
		Result:      resp.Result,
		RequestID:   resp.RequestID,
		Description: resp.Description,
	}, nil
}

func (s *callAutoService) ImportAutoTaskFileTel(ctx context.Context, req *dto.CallAutoImportTaskFileTelRequest) (*clinkcc.ImportAutoTaskFileTelData, error) {
	if req == nil {
		req = &dto.CallAutoImportTaskFileTelRequest{}
	}

	shouldExecute, err := s.shouldExecuteImportAutoTask(ctx)
	if err != nil {
		return nil, err
	}
	if !shouldExecute {
		logger.InfofCtxf(ctx, "ImportAutoTaskFileTel skipped: dict %s is not enabled", callAutoTaskStatusDictKey)
		return &clinkcc.ImportAutoTaskFileTelData{}, nil
	}

	taskID, err := s.resolveImportTaskID(ctx, req)
	if err != nil {
		return nil, err
	}

	inspectionPhones, err := s.getInspectionPhonesFromAutoCallPhoneList(ctx, callAutoOperatorUserID)
	if err != nil {
		return nil, fmt.Errorf("查询巡检手机号名单失败: %w", err)
	}
	logger.InfofCtxf(ctx, "ImportAutoTaskFileTel inspectionPhones=%v", inspectionPhones)
	if len(inspectionPhones) == 0 {
		return nil, fmt.Errorf("巡检手机号名单为空")
	}

	now := time.Now()
	batchName := now.Format(callAutoBatchNameTimeFormat)
	isRepeat := callAutoImportIsRepeat

	telList := make([]clinkcc.AutoTaskTel, 0, len(inspectionPhones))
	for _, item := range inspectionPhones {
		phone := strings.TrimSpace(item)
		if phone == "" {
			continue
		}
		telList = append(telList, clinkcc.AutoTaskTel{
			Tel: phone,
		})
	}
	if len(telList) == 0 {
		return nil, fmt.Errorf("巡检手机号名单无有效手机号")
	}

	resp, err := clinkcc.GetClient().ImportAutoTaskFileTel(&clinkcc.ImportAutoTaskFileTelRequest{
		Name:               batchName,
		TaskID:             taskID,
		FileID:             req.FileID,
		Priority:           req.Priority,
		IsRepeat:           &isRepeat,
		BridgeVoicePath:    req.BridgeVoicePath,
		BridgeVoiceType:    req.BridgeVoiceType,
		TaskTelList:        telList,
		ImportTelAutoStart: req.ImportTelAutoStart,
	})
	if err != nil {
		return nil, fmt.Errorf("import clink auto task file tel: %w", err)
	}

	if err := s.persistCallAutoImportData(ctx, taskID, batchName, telList, resp); err != nil {
		return nil, err
	}

	//if err := s.sendImportAutoTaskFileTelAlert(ctx, taskID, batchName, &resp.Data); err != nil {
	//	logger.Errorf(nil, "发送自动外呼号码导入飞书告警失败: %v", err)
	//}

	if _, err := s.StartAutoTask(ctx, &dto.CallAutoTaskOperateRequest{TaskID: taskID}); err != nil {
		return nil, fmt.Errorf("start auto task after import: %w", err)
	}
	//nolint:contextcheck
	s.scheduleImportCallStatusReport(taskID)
	return &resp.Data, nil
}

func (s *callAutoService) getInspectionPhonesFromAutoCallPhoneList(ctx context.Context, operatorUserID uint) ([]string, error) {
	if operatorUserID == 0 {
		return nil, fmt.Errorf("operator user id is required")
	}

	operator, err := s.getUserRepo().FindByID(ctx, operatorUserID)
	if err != nil {
		return nil, fmt.Errorf("查询操作人失败: %w", err)
	}
	if operator == nil {
		return nil, fmt.Errorf("操作人不存在")
	}

	email := strings.TrimSpace(operator.Email)
	if email == "" {
		return nil, fmt.Errorf("操作人邮箱为空")
	}

	loginBody, err := utils.GetCachedSupportLoginToken(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("第三方登录失败: %w", err)
	}

	phones, err := milkteaapi.NewClient("", nil).AutoCallPhoneList(ctx, loginBody.Token)
	if err != nil {
		return nil, fmt.Errorf("查询 autoCallPhoneList 失败: %w", err)
	}

	if len(phones) == 0 {
		return []string{}, nil
	}

	phoneSet := make(map[string]struct{}, len(phones))
	result := make([]string, 0, len(phones))
	for _, phone := range phones {
		phone = strings.TrimSpace(phone)
		if phone == "" {
			continue
		}
		if _, exists := phoneSet[phone]; exists {
			continue
		}
		phoneSet[phone] = struct{}{}
		result = append(result, phone)
	}

	return result, nil
}

func (s *callAutoService) scheduleImportCallStatusReport(taskID int) {
	if taskID <= 0 {
		return
	}

	go func() {
		timer := time.NewTimer(callAutoImportStatusDelay)
		defer timer.Stop()
		<-timer.C

		reportCtx, cancel := context.WithTimeout(context.Background(), callAutoImportStatusReportTimeout)
		defer cancel()

		if err := s.reportImportCallStatus(reportCtx, taskID); err != nil {
			logger.Errorf(nil, "自动外呼接通统计播报失败: task_id=%d err=%v", taskID, err)
		}
	}()
}

//nolint:maintidx
func (s *callAutoService) reportImportCallStatus(ctx context.Context, taskID int) error {
	readDB := database.GetReadDB()
	if readDB == nil {
		return fmt.Errorf("read db is nil")
	}

	var latestBatch model.CallAutoImportBatch
	err := readDB.WithContext(ctx).
		Where("task_id = ? AND is_deleted = 0", taskID).
		Order("id DESC").
		First(&latestBatch).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return fmt.Errorf("query latest import batch failed: %w", err)
	}

	var importPhones []model.CallAutoImportPhone
	err = readDB.WithContext(ctx).
		Where("batch_id = ? AND is_deleted = 0", latestBatch.ID).
		Order("line_no ASC, id ASC").
		Find(&importPhones).Error
	if err != nil {
		return fmt.Errorf("query import phones failed: %w", err)
	}

	phoneSet := make(map[string]struct{}, len(importPhones))
	phones := make([]string, 0, len(importPhones))
	for _, row := range importPhones {
		phone := strings.TrimSpace(row.Phone)
		if phone == "" {
			continue
		}
		if _, exists := phoneSet[phone]; exists {
			continue
		}
		phoneSet[phone] = struct{}{}
		phones = append(phones, phone)
	}
	if len(phones) == 0 {
		return nil
	}

	sinceTime := latestBatch.CreatedAt.Add(-callAutoImportStatusReportWindow)
	var inspections []model.TaskCallInspection
	err = readDB.WithContext(ctx).
		Where("customer_phone IN ?", phones).
		Where("created_at >= ?", sinceTime).
		Order("customer_phone ASC, call_start_time DESC, id DESC").
		Find(&inspections).Error
	if err != nil {
		return fmt.Errorf("query task call inspections failed: %w", err)
	}

	latestByPhone := make(map[string]model.TaskCallInspection, len(phones))
	for _, row := range inspections {
		phone := strings.TrimSpace(row.CustomerPhone)
		if phone == "" {
			continue
		}
		if _, exists := latestByPhone[phone]; exists {
			continue
		}
		latestByPhone[phone] = row
	}

	connectedCount := 0
	unconnectedCount := 0
	noRecordCount := 0
	unconnectedPhones := make([]string, 0)
	for _, phone := range phones {
		row, exists := latestByPhone[phone]
		if !exists {
			noRecordCount++
			continue
		}
		if row.CallStatus == callAutoCdrStatusConnected {
			connectedCount++
		} else {
			unconnectedCount++
			unconnectedPhones = append(unconnectedPhones, phone)
		}
	}

	if unconnectedCount == 0 {
		logger.InfofCtxf(ctx, "auto call import status report skipped: task_id=%d all calls connected", taskID)
		return nil
	}

	unconnectedPhoneText := "无"
	if len(unconnectedPhones) > 0 {
		unconnectedPhoneText = strings.Join(unconnectedPhones, ",")
	}

	markdown := fmt.Sprintf(
		"任务ID：`%d`\n批次文件ID：`%d`\n统计窗口：`%s` 至 `%s`\n导入号码数：`%d`\n已接通：`%d`\n未接通：`%d`\n未接通号码：%s\n未匹配到通话记录：`%d`",
		latestBatch.TaskID,
		latestBatch.FileID,
		sinceTime.Format("2006-01-02 15:04:05"),
		time.Now().Format("2006-01-02 15:04:05"),
		len(phones),
		connectedCount,
		unconnectedCount,
		unconnectedPhoneText,
		noRecordCount,
	)

	return feishu.SendCardMarkdownByAppCredential(
		ctx,
		callAutoStartAlertFeishuAppID,
		callAutoStartAlertFeishuAppSecret,
		callAutoStartAlertFeishuChatID,
		callAutoImportStatusAlertTitle,
		markdown,
	)
}

func (s *callAutoService) persistCallAutoImportData(ctx context.Context, taskID int, batchName string, telList []clinkcc.AutoTaskTel, resp *clinkcc.ImportAutoTaskFileTelResponse) error {
	if resp == nil {
		return fmt.Errorf("import auto task response is nil")
	}

	db := database.GetDB()
	if db == nil {
		return fmt.Errorf("db is nil")
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		batchRepo := dao.NewCallAutoImportBatchRepository(tx)
		phoneRepo := dao.NewCallAutoImportPhoneRepository(tx)

		successTotal := parseFlexibleCount(resp.Data.SuccessTotal)
		invalidTotal := parseFlexibleCount(resp.Data.InvalidTotal)

		batch := &model.CallAutoImportBatch{
			TaskID:       taskID,
			FileID:       resp.Data.FileID,
			BatchName:    batchName,
			ImportTotal:  resp.Data.ImportTotal,
			SuccessTotal: successTotal,
			InvalidTotal: invalidTotal,
			RequestID:    resp.RequestID,
			Description:  resp.Description,
			Source:       1,
		}
		if err := batchRepo.Create(ctx, batch); err != nil {
			return fmt.Errorf("create auto import batch failed: %w", err)
		}

		phones := make([]*model.CallAutoImportPhone, 0, len(telList))
		for i, item := range telList {
			propertyJSON := normalizePropertyJSON(item.Property)
			phones = append(phones, &model.CallAutoImportPhone{
				BatchID:      batch.ID,
				TaskID:       taskID,
				FileID:       resp.Data.FileID,
				LineNo:       i + 1,
				Phone:        strings.TrimSpace(item.Tel),
				ContactName:  extractContactName(item.Property),
				PropertyJSON: propertyJSON,
				ImportStatus: 1,
			})
		}
		if err := phoneRepo.BatchCreate(ctx, phones); err != nil {
			return fmt.Errorf("batch create auto import phones failed: %w", err)
		}

		return nil
	})
}

func (s *callAutoService) shouldExecuteImportAutoTask(ctx context.Context) (bool, error) {
	dictResp, err := GetDictService().GetDictData(ctx, callAutoTaskStatusDictKey, "")
	if err != nil {
		return false, fmt.Errorf("查询字典[%s]失败: %w", callAutoTaskStatusDictKey, err)
	}
	if dictResp == nil || len(dictResp.List) == 0 {
		return false, nil
	}

	for _, item := range dictResp.List {
		status, parseErr := parseIntFromDictValue(item.Value)
		if parseErr == nil {
			return status == callAutoEnabledValue, nil
		}
	}

	return false, nil
}

func (s *callAutoService) resolveImportTaskID(ctx context.Context, req *dto.CallAutoImportTaskFileTelRequest) (int, error) {
	if req != nil && req.TaskID > 0 {
		return req.TaskID, nil
	}

	dictResp, err := GetDictService().GetDictData(ctx, callAutoTaskDictKey, "")
	if err != nil {
		return 0, fmt.Errorf("查询字典[%s]失败: %w", callAutoTaskDictKey, err)
	}
	if dictResp == nil || len(dictResp.List) == 0 {
		return 0, fmt.Errorf("字典[%s]未配置任务ID", callAutoTaskDictKey)
	}

	for _, item := range dictResp.List {
		taskID, parseErr := parseIntFromDictValue(item.Value)
		if parseErr == nil && taskID > 0 {
			return taskID, nil
		}
	}

	return 0, fmt.Errorf("字典[%s]任务ID格式不正确", callAutoTaskDictKey)
}

func parseIntFromDictValue(value any) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("parse int from dict value: %w", err)
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("unsupported int type: %T", value)
	}
}

func parseFlexibleCount(value clinkcc.FlexibleString) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(string(value)))
	if err != nil {
		return 0
	}
	return parsed
}

func extractContactName(property string) string {
	if strings.TrimSpace(property) == "" {
		return ""
	}

	var payload map[string]string
	if err := json.Unmarshal([]byte(property), &payload); err != nil {
		return ""
	}

	return strings.TrimSpace(payload[callAutoPropertyNameKey])
}

func normalizePropertyJSON(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "{}"
	}
	if !json.Valid([]byte(raw)) {
		return "{}"
	}
	return raw
}

//func (s *callAutoService) sendImportAutoTaskFileTelAlert(ctx context.Context, taskID int, batchName string, data *clinkcc.ImportAutoTaskFileTelData) error {
//	if data == nil {
//		return fmt.Errorf("import auto task response data is nil")
//	}
//
//	if ctx == nil {
//		ctx = context.Background()
//	}
//	alertCtx, cancel := context.WithTimeout(ctx, callAutoStartAlertTimeout)
//	defer cancel()
//
//	markdown := fmt.Sprintf(
//		"任务ID：`%d`\n批次名：`%s`\n批次文件ID：`%d`\n导入总数：`%d`\n成功总数：`%s`\n无效总数：`%s`",
//		taskID,
//		batchName,
//		data.FileID,
//		data.ImportTotal,
//		string(data.SuccessTotal),
//		string(data.InvalidTotal),
//	)
//
//	return feishu.SendCardMarkdownByAppCredential(
//		alertCtx,
//		callAutoStartAlertFeishuAppID,
//		callAutoStartAlertFeishuAppSecret,
//		callAutoStartAlertFeishuChatID,
//		callAutoImportAlertTitle,
//		markdown,
//	)
//}

func (s *callAutoService) GetAutoTaskFile(_ context.Context, req *dto.CallAutoGetTaskFileRequest) (*dto.CallAutoGetTaskFileResponse, error) {
	if req == nil || req.TaskID <= 0 {
		return nil, fmt.Errorf("taskId不能为空")
	}
	if req.FileID <= 0 {
		return nil, fmt.Errorf("fileId不能为空")
	}

	resp, err := clinkcc.GetClient().GetAutoTaskFile(&clinkcc.GetAutoTaskFileRequest{
		TaskID: req.TaskID,
		FileID: req.FileID,
	})
	if err != nil {
		return nil, fmt.Errorf("get clink auto task file: %w", err)
	}

	file := resp.Data.TaskFileResponse.TaskFile
	return &dto.CallAutoGetTaskFileResponse{
		Result: resp.Result,
		TaskFile: dto.CallAutoTaskFile{
			ID:                file.ID,
			TaskID:            file.TaskID,
			Name:              file.Name,
			ImportTotalCount:  file.ImportTotalCount,
			ImportCount:       file.ImportCount,
			ImportFailCount:   file.ImportFailCount,
			RepeatCount:       file.RepeatCount,
			RestrictCount:     file.RestrictCount,
			Status:            file.Status,
			Priority:          file.Priority,
			Property:          file.Property,
			CurrentCount:      file.CurrentCount,
			CalledCount:       file.CalledCount,
			UnCallCount:       file.UnCallCount,
			DeleteCount:       file.DeleteCount,
			DeleteCalledCount: file.DeleteCalledCount,
			DeleteUnCallCount: file.DeleteUnCallCount,
			CreateTime:        file.CreateTime,
			UpdateTime:        file.UpdateTime,
		},
		RestrictTelList: resp.Data.TaskFileResponse.RestrictTelList,
		RequestID:       resp.RequestID,
		Description:     resp.Description,
	}, nil
}

func (s *callAutoService) HandleOpenCallback(ctx context.Context, rawBody []byte, query map[string][]string) error {
	logger.InfofCtxf(ctx, "CallAuto open callback body=%s", string(rawBody))
	if len(query) == 0 {
		return nil
	}
	b, err := json.Marshal(query)
	if err != nil {
		return fmt.Errorf("marshal callback query failed: %w", err)
	}
	logger.InfofCtxf(ctx, "CallAuto open callback query=%s", string(b))
	return nil
}

// TiCallHangUpInspectionHandle 按挂机回调逻辑写入巡检通话表。
func (s *callAutoService) TiCallHangUpInspectionHandle(ctx context.Context, callHangUpData req.TiCallHangUpReq) error {
	exists, err := s.checkTaskCallInspectionExists(ctx, callHangUpData.MainUniqueId)
	if err != nil {
		return fmt.Errorf("检查巡检通话记录失败: %w", err)
	}

	if exists {
		return s.updateHangUpTaskCallInspection(ctx, callHangUpData)
	}
	return s.createHangUpTaskCallInspection(ctx, callHangUpData)
}

// TiCallBackInspectionHandle 复制 TiCallBackHandle 逻辑，更新巡检通话表。
func (s *callAutoService) TiCallBackInspectionHandle(ctx context.Context, callBackData req.TiCallBackReq) error {
	time.Sleep(callbackUpdateDelay)

	taskCall, exists, err := s.getTaskCallInspectionByMainUniqueId(ctx, callBackData.MainUniqueId)
	if err != nil {
		return fmt.Errorf("检查巡检通话记录失败: %w", err)
	}

	if !exists {
		return fmt.Errorf("TiCallBackInspectionHandle 处理回调失败: 巡检通话记录不存在无法更新, MainUniqueId=%s", callBackData.MainUniqueId)
	}

	if err := s.updateExistingTaskCallInspectionByBill(ctx, taskCall, callBackData); err != nil {
		return err
	}

	return nil
}

func (s *callAutoService) getTaskCallInspectionByMainUniqueId(ctx context.Context, mainUniqueID string) (*model.TaskCallInspection, bool, error) {
	mainID := strings.TrimSpace(mainUniqueID)
	if mainID == "" {
		return nil, false, nil
	}

	var row model.TaskCallInspection
	err := database.GetReadDB().WithContext(ctx).Where("main_id = ?", mainID).First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}

	return &row, true, nil
}

func (s *callAutoService) checkTaskCallInspectionExists(ctx context.Context, mainUniqueID string) (bool, error) {
	mainID := strings.TrimSpace(mainUniqueID)
	if mainID == "" {
		return false, fmt.Errorf("mainUniqueId 不能为空")
	}

	var row model.TaskCallInspection
	err := database.GetReadDB().WithContext(ctx).Where("main_id = ?", mainID).First(&row).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *callAutoService) createHangUpTaskCallInspection(ctx context.Context, data req.TiCallHangUpReq) error {
	mainID := strings.TrimSpace(data.MainUniqueId)
	if mainID == "" {
		return fmt.Errorf("mainUniqueId 不能为空")
	}

	seatID := ""
	seatName := ""
	departCode := ""
	calleeCno := strings.TrimSpace(data.CalleeCno)
	if calleeCno != "" {
		userID, parseErr := strconv.ParseUint(calleeCno, callAutoBase10, callAutoBitSize64)
		if parseErr != nil {
			logger.Errorf(nil, "巡检通话解析 cdr_callee_cno 失败: callee_cno=%s err=%v", calleeCno, parseErr)
		} else if userID > 0 {
			user, findErr := s.getUserRepo().FindByID(ctx, uint(userID))
			if findErr != nil {
				logger.Errorf(nil, "巡检通话根据 cdr_callee_cno 查询用户失败: callee_cno=%s user_id=%d err=%v", calleeCno, userID, findErr)
			} else if user != nil {
				seatID = strconv.FormatUint(uint64(user.ID), 10)
				departCode = strconv.FormatUint(uint64(user.DepartmentID), 10)
				seatName = strings.TrimSpace(user.Username)
			}
		}
	}

	callType := callAutoCallTypeInbound
	var waitSeconds int
	callStatus := callAutoCallTypeInbound
	if data.Status != callAutoDefaultIntValue {
		callStatus = mapCdrStatusToCallStatus(data.Status)
		if callStatus == callAutoDefaultIntValue {
			callStatus = callAutoCallTypeInbound
		}
		if callStatus == callAutoCdrStatusConnected {
			waitSeconds = diffTimestampSeconds(data.BridgeTime, data.JoinQueueTime)
		} else {
			waitSeconds = diffTimestampSeconds(data.EndTime, data.JoinQueueTime)
		}
	}
	var callerPhone string
	var calleePhone string
	var callerDisplay string
	var calleeDisplay string

	callerPhone = data.CustomerNumber
	calleePhone = data.NumberTrunk
	callerDisplay = data.CustomerNumber
	calleeDisplay = data.Hotline

	seatCode := strings.TrimSpace(data.Cno)
	if seatCode == "" {
		seatCode = strings.TrimSpace(data.CalleeCno)
	}

	inspection := model.TaskCallInspection{
		MainID:              mainID,
		CallID:              strings.TrimSpace(data.CallId),
		ProviderCode:        callAutoProviderCodeInspection,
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
		CallStartTime:       convertTimestampStringToTimePtr(data.StartTime),
		CallEndTime:         convertTimestampStringToTimePtr(data.EndTime),
		WaitQueueDuration:   waitSeconds,
		CallerDisplayNumber: strings.TrimSpace(callerDisplay),
		CalleeDisplayNumber: strings.TrimSpace(calleeDisplay),
		QueueNumber:         strings.TrimSpace(data.Queue),
		Remark:              callAutoRemarkInspection,
	}
	if err := database.GetDB().WithContext(ctx).Create(&inspection).Error; err != nil {
		return fmt.Errorf("创建巡检通话记录失败: %w", err)
	}

	logger.Infof(nil, "挂机回调兜底创建巡检通话记录成功: main_id=%s", mainID)
	return nil
}

func (s *callAutoService) updateHangUpTaskCallInspection(ctx context.Context, data req.TiCallHangUpReq) error {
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
	updateData["caller_phone"] = data.CustomerNumber
	updateData["callee_phone"] = data.NumberTrunk
	updateData["caller_display_number"] = data.CustomerNumber
	updateData["callee_display_number"] = data.Hotline

	if data.Status != callAutoDefaultIntValue {
		callStatus := mapCdrStatusToCallStatus(data.Status)
		if callStatus == callAutoDefaultIntValue {
			callStatus = callAutoCallTypeInbound
		}
		updateData["call_status"] = callStatus

		if callStatus == callAutoCdrStatusConnected {
			if waitSeconds := diffTimestampSeconds(data.BridgeTime, data.JoinQueueTime); waitSeconds > callAutoDefaultIntValue {
				updateData["wait_queue_duration"] = waitSeconds
			}
		} else {
			if waitSeconds := diffTimestampSeconds(data.EndTime, data.JoinQueueTime); waitSeconds > callAutoDefaultIntValue {
				updateData["wait_queue_duration"] = waitSeconds
			}
		}
	}

	if data.CustomerNumberType != "" {
		numberType := callAutoDisplayNumberTypeMobile
		switch data.CustomerNumberType {
		case callAutoCustomerNumberTypeMobile:
			numberType = callAutoDisplayNumberTypeMobile
		case callAutoCustomerNumberTypeTel:
			numberType = callAutoDisplayNumberTypeTel
		}
		updateData["display_number_type"] = numberType
	}

	if data.EnterpriseId != "" {
		updateData["company_code"] = data.EnterpriseId
	}
	if len(updateData) == 0 {
		return nil
	}

	if startTime := convertTimestampStringToTimePtr(data.StartTime); startTime != nil {
		updateData["call_start_time"] = startTime
	}
	if endTime := convertTimestampStringToTimePtr(data.EndTime); endTime != nil {
		updateData["call_end_time"] = endTime
	}

	result := database.GetDB().WithContext(ctx).
		Model(&model.TaskCallInspection{}).
		Where("main_id = ?", strings.TrimSpace(data.MainUniqueId)).
		Updates(updateData)
	if result.Error != nil {
		return fmt.Errorf("更新巡检通话记录失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("未找到需要更新的巡检通话记录: %s", data.MainUniqueId)
	}
	return nil
}

//nolint:maintidx
func (s *callAutoService) updateExistingTaskCallInspectionByBill(ctx context.Context, taskCall *model.TaskCallInspection, data req.TiCallBackReq) error {
	updateData := make(map[string]interface{})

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
	if data.StatusRobot != callAutoDefaultIntValue {
		updateData["provider_code"] = callAutoProviderCodeTIAI
	}

	updateData["call_type"] = callAutoCallTypeInbound

	switch data.CallType {
	case callAutoCallTypeInbound:
		if data.CustomerNumber != "" {
			updateData["caller_phone"] = data.CustomerNumber
		}
		if data.Hotline != "" {
			updateData["callee_phone"] = data.Hotline
		}
	}

	if data.ClientNumber != "" {
		updateData["seat_code"] = data.ClientNumber
	}

	if data.StartTime != callAutoDefaultIntValue {
		if startTime, err := convertTimestampIntToTime(data.StartTime); err == nil {
			updateData["call_start_time"] = startTime
		}
	}
	if data.BridgeTime != callAutoDefaultIntValue {
		if connectTime, err := convertTimestampIntToTime(data.BridgeTime); err == nil {
			updateData["connect_time"] = connectTime
		}
	}
	if data.BridgeTime != callAutoDefaultIntValue {
		if bridgeTime, err := convertTimestampIntToTime(data.BridgeTime); err == nil {
			updateData["bridge_time"] = bridgeTime
		}
	}
	if data.EndTime != callAutoDefaultIntValue {
		if endTime, err := convertTimestampIntToTime(data.EndTime); err == nil {
			updateData["call_end_time"] = endTime
		}
	}
	if data.RecordFile != "" {
		if data.StartTime != callAutoDefaultIntValue && data.EndTime != callAutoDefaultIntValue {
			start := int64(data.StartTime)
			end := int64(data.EndTime)
			if end > start {
				updateData["duration_seconds"] = int(end - start)
			}
		}

		if data.BridgeTime != callAutoDefaultIntValue && data.EndTime != callAutoDefaultIntValue {
			answer := int64(data.BridgeTime)
			end := int64(data.EndTime)
			if end > answer {
				updateData["connect_duration"] = int(end - answer)
			}
		}
	}

	if data.OnHookSource != callAutoDefaultIntValue {
		hangupBy := mapCallAutoOnHookSourceToHangupBy(data.OnHookSource)
		updateData["hangup_by"] = hangupBy
	}

	if len(updateData) == 0 {
		return nil
	}

	result := database.GetDB().WithContext(ctx).
		Model(&model.TaskCallInspection{}).
		Where("main_id = ?", strings.TrimSpace(data.MainUniqueId)).
		Updates(updateData)
	if result.Error != nil {
		return fmt.Errorf("更新巡检通话记录失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("未找到需要更新的巡检通话记录: %s", data.MainUniqueId)
	}

	logger.InfoJSON(nil, "TiCallBack inspection payload updated", taskCall)
	return nil
}

func mapCallAutoOnHookSourceToHangupBy(onHookSource int) int {
	switch onHookSource {
	case callAutoOnHookSourceCustomer:
		return callAutoHangupByCustomer
	case callAutoOnHookSourceAgent:
		return callAutoHangupByAgent
	case callAutoOnHookSourceNetwork:
		return callAutoHangupByNetwork
	case callAutoOnHookSourceSystem:
		return callAutoHangupBySystem
	case callAutoOnHookSourceOther:
		return callAutoHangupByOther
	default:
		return callAutoDefaultIntValue
	}
}
