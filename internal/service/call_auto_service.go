package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto"
	"eggtart-backend/pkg/client/clinkcc"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
)

const (
	callAutoBatchNameTimeFormat = "20060102150405"
	callAutoImportIsRepeat      = 3
	callAutoPropertyNameKey     = "name"
)

type CallAutoService interface {
	StartAutoTask(ctx context.Context, req *dto.CallAutoTaskOperateRequest) (*dto.CallAutoTaskOperateResponse, error)
	StopAutoTask(ctx context.Context, req *dto.CallAutoTaskOperateRequest) (*dto.CallAutoTaskOperateResponse, error)
	PauseAutoTask(ctx context.Context, req *dto.CallAutoTaskPauseRequest) (*dto.CallAutoTaskOperateResponse, error)
	ImportAutoTaskFileTel(ctx context.Context, req *dto.CallAutoImportTaskFileTelRequest) (*clinkcc.ImportAutoTaskFileTelData, error)
	GetAutoTaskFile(ctx context.Context, req *dto.CallAutoGetTaskFileRequest) (*dto.CallAutoGetTaskFileResponse, error)
	HandleOpenCallback(ctx context.Context, rawBody []byte, query map[string][]string) error
}

type callAutoService struct {
	autoInspectionPhoneRepo     dao.AutoInspectionPhoneRepository
	autoInspectionPhoneRepoOnce sync.Once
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

func (s *callAutoService) getAutoInspectionPhoneRepo() dao.AutoInspectionPhoneRepository {
	s.autoInspectionPhoneRepoOnce.Do(func() {
		s.autoInspectionPhoneRepo = dao.NewAutoInspectionPhoneRepository(database.GetReadDB())
	})
	return s.autoInspectionPhoneRepo
}

func (s *callAutoService) StartAutoTask(_ context.Context, req *dto.CallAutoTaskOperateRequest) (*dto.CallAutoTaskOperateResponse, error) {
	if req == nil || req.TaskID <= 0 {
		return nil, fmt.Errorf("taskId不能为空")
	}

	resp, err := clinkcc.GetClient().StartAutoTask(&clinkcc.AutoTaskRequest{TaskID: req.TaskID})
	if err != nil {
		return nil, fmt.Errorf("start clink auto task: %w", err)
	}

	return &dto.CallAutoTaskOperateResponse{
		Result:      resp.Result,
		RequestID:   resp.RequestID,
		Description: resp.Description,
	}, nil
}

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

	pauseDuration := 0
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
	if req == nil || req.TaskID <= 0 {
		return nil, fmt.Errorf("taskId不能为空")
	}

	inspectionPhones, err := s.getAutoInspectionPhoneRepo().ListEnabled(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询巡检手机号名单失败: %w", err)
	}
	if len(inspectionPhones) == 0 {
		return nil, fmt.Errorf("巡检手机号名单为空")
	}

	now := time.Now()
	batchName := now.Format(callAutoBatchNameTimeFormat)
	isRepeat := callAutoImportIsRepeat

	telList := make([]clinkcc.AutoTaskTel, 0, len(inspectionPhones))
	for _, item := range inspectionPhones {
		phone := strings.TrimSpace(item.Phone)
		if phone == "" {
			continue
		}
		property := ""
		if name := strings.TrimSpace(item.Name); name != "" {
			if b, marshalErr := json.Marshal(map[string]string{callAutoPropertyNameKey: name}); marshalErr == nil {
				property = string(b)
			}
		}
		telList = append(telList, clinkcc.AutoTaskTel{
			Tel:      phone,
			Property: property,
		})
	}
	if len(telList) == 0 {
		return nil, fmt.Errorf("巡检手机号名单无有效手机号")
	}

	resp, err := clinkcc.GetClient().ImportAutoTaskFileTel(&clinkcc.ImportAutoTaskFileTelRequest{
		Name:               batchName,
		TaskID:             req.TaskID,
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

	return &resp.Data, nil
}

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
