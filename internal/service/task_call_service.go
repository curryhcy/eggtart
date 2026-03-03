package service

import (
	"context"
	"eggtart-backend/internal/dao"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/logger"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TaskCallService interface {
	AddTaskRecordCall(ctx *gin.Context, data model.TiCallRecord) error
	TiCallBackHandle(ctx context.Context, data req.TiCallBackReq) error
}

type taskCallService struct {
	repo dao.TaskCallRepository
}

var (
	taskCallServiceInstance *taskCallService
	taskCallOnce            sync.Once
)

func GetTaskCallService() TaskCallService {
	taskCallOnce.Do(func() {
		taskCallServiceInstance = &taskCallService{
			repo: dao.NewTaskCallRepository(database.GetDB()),
		}
	})
	return taskCallServiceInstance
}

// TiCallBackHandle 处理回调
func (s *taskCallService) TiCallBackHandle(ctx context.Context, callBackData req.TiCallBackReq) error {
	exists, err := s.checkTaskCallExists(ctx, callBackData.MainUniqueId)
	if err != nil {
		return fmt.Errorf("检查任务通话记录失败: %w", err)
	}

	if exists {
		return s.updateExistingTaskCall(ctx, callBackData)
	} else {
		// TODO 任务通话记录不存在，返回明确错误信息 待观察数据 兜底新建
		return fmt.Errorf("TiCallBackHandle 处理回调失败: 任务通话记录不存在无法更新, MainUniqueId=%s", callBackData.MainUniqueId)
	}
}

// AddTaskRecordCall 添加通话记录
func (s *taskCallService) AddTaskRecordCall(ctx *gin.Context, data model.TiCallRecord) error {
	// 首先执行基础的数据库操作
	if err := s.repo.AddTaskRecordCall(ctx.Request.Context(), data); err != nil {
		logger.Error(ctx, "添加通话记录call_record失败: MainUniqueId=%s, UUID=%s, 错误=%v", data.MainUniqueId, data.UUID, err)
	}
	logger.Info(ctx, "添加通话记录call_record成功: MainUniqueId=%s, UUID=%s", data.MainUniqueId, data.UUID)
	// 当uuid和mainUniqueId都不为空时，处理任务通话创建
	if data.UUID != "" && data.MainUniqueId != "" {
		s.handleTaskCallCreation(ctx, data)
	}

	return nil
}

// handleTaskCallCreation 处理任务通话创建
func (s *taskCallService) handleTaskCallCreation(ctx *gin.Context, data model.TiCallRecord) {
	exists, err := s.checkTaskCallExists(ctx.Request.Context(), data.MainUniqueId)
	if err != nil {
		logger.Error(ctx, "检查任务通话记录失败: MainUniqueId=%s, 错误=%v",
			data.MainUniqueId, err)
		return
	}

	if exists {
		logger.Info(ctx, "任务通话记录已存在，跳过创建: MainUniqueId=%s", data.MainUniqueId)
		return
	}

	// 创建新的任务通话记录
	taskCall := model.TaskCall{
		MainID:        data.MainUniqueId,
		CustomerPhone: data.CustomerNumber,
	}

	if err := s.repo.CreateTaskCall(ctx.Request.Context(), taskCall); err != nil {
		logger.Error(ctx, "创建任务通话记录task_call失败: MainUniqueId=%s, CustomerPhone=%s, 错误=%v", data.MainUniqueId, data.CustomerNumber, err)
		return
	}

	logger.Info(ctx, "创建任务通话记录task_call成功: MainUniqueId=%s, CustomerPhone=%s",
		data.MainUniqueId, data.CustomerNumber)
}

// checkTaskCallExists 检查任务通话是否存在
func (s *taskCallService) checkTaskCallExists(ctx context.Context, mainUniqueId string) (bool, error) {
	_, exists, err := s.repo.FindTaskCallByMainUniqueId(ctx, mainUniqueId)
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, err
	}
	return exists, nil
}

func (s *taskCallService) updateExistingTaskCall(ctx context.Context, data req.TiCallBackReq) error {
	// 构建更新数据
	updateData := make(map[string]interface{})

	// 基础信息
	if data.MainUniqueId != "" { // 主通话ID
		updateData["main_id"] = data.MainUniqueId
	}
	// call_id 使用 UniqueId（子通话ID）如果存在，否则回退为 MainUniqueId
	if data.UniqueId != "" {
		updateData["call_id"] = data.UniqueId
	} else if data.MainUniqueId != "" {
		updateData["call_id"] = data.MainUniqueId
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

	// 呼叫类型转换（Ti 的 callType 为 int）
	if data.CallType != 0 {
		callType := 0 // 默认0(未知)
		if data.CallType == 4 {
			callType = 2 // 外呼 -> 2
		} else if data.CallType == 1 {
			callType = 1 // 呼入 -> 1
		}
		updateData["call_type"] = callType

		// 根据呼叫类型设置主叫和被叫号码
		if data.CallType == 1 { // 呼入
			updateData["caller_phone"] = data.CustomerNumber
			updateData["callee_phone"] = data.NumberTrunk
		} else if data.CallType == 4 { // 外呼
			// 外呼时使用 ClientNumber（首呼座席电话）作为主叫，客户号码为被叫
			if data.ClientNumber != "" {
				updateData["caller_phone"] = data.ClientNumber
			}
			updateData["callee_phone"] = data.CustomerNumber
		}
	}

	// 通话状态转换, 使用 StatusResult 字段
	if data.StatusResult != "" {
		callStatus := 1 // 默认未接通
		switch data.StatusResult {
		case "33": // 已接通
			callStatus = 2
		case "1": // 已接通
			callStatus = 2
		case "34": // 已挂断/未接通
			callStatus = 1
		}
		updateData["call_status"] = callStatus
	}

	// 坐席信息：使用 FirstCallCno
	if data.FirstCallCno != "" {
		updateData["seat_code"] = data.FirstCallCno
	}

	// 通话时间处理 (Ti 回调使用 int 时间戳)
	if data.StartTime != 0 {
		if startTime, err := convertTimestampIntToTime(data.StartTime); err == nil {
			updateData["call_start_time"] = startTime
		}
	}
	if data.AnswerTime != 0 {
		if answerTime, err := convertTimestampIntToTime(data.AnswerTime); err == nil {
			updateData["connect_time"] = answerTime
		}
	}
	if data.BridgeTime != 0 {
		if bridgeTime, err := convertTimestampIntToTime(data.BridgeTime); err == nil {
			updateData["ringing_time"] = bridgeTime
		}
	}
	if data.EndTime != 0 {
		if endTime, err := convertTimestampIntToTime(data.EndTime); err == nil {
			updateData["call_end_time"] = endTime
		}
	}

	// 通话时长计算 (秒)
	if data.StartTime != 0 && data.EndTime != 0 {
		start := int64(data.StartTime)
		end := int64(data.EndTime)
		if end > start {
			updateData["duration_seconds"] = int(end - start)
		}
	}

	if data.AnswerTime != 0 && data.EndTime != 0 {
		answer := int64(data.AnswerTime)
		end := int64(data.EndTime)
		if end > answer {
			updateData["connect_duration"] = int(end - answer)
		}
	}

	// 挂断方处理 (OnHookSource)
	if data.OnHookSource != 0 {
		hangupBy := 4 // 默认系统挂断
		switch data.OnHookSource {
		case 1001:
			hangupBy = 1
		case 1002:
			hangupBy = 2
		case 1003:
			hangupBy = 3
		}
		updateData["hangup_by"] = hangupBy
	}

	// 录音文件: DTO uses RecordFile
	if data.RecordFile != "" {
		updateData["recording_name"] = data.RecordFile
	}

	// 中继信息
	if data.NumberTrunk != "" {
		updateData["trunk_number"] = data.NumberTrunk
	}

	// 企业ID (int -> string)
	if data.EnterpriseId != 0 {
		updateData["company_code"] = strconv.Itoa(data.EnterpriseId)
	}

	// 更新时间
	updateData["updated_at"] = time.Now()

	// 如果没有要更新的数据，直接返回
	if len(updateData) <= 1 { // 只有 updated_at 的话就不更新
		return nil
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

// 新的辅助函数：将 int 时间戳转换为 *time.Time
func convertTimestampIntToTime(ts int) (*time.Time, error) {
	if ts == 0 {
		return nil, nil
	}
	var t time.Time
	// 判断是秒 (10 位) 还是毫秒 (13 位) 或更长
	if ts > 1e12 {
		// 毫秒
		t = time.Unix(0, int64(ts)*int64(time.Millisecond))
	} else {
		// 秒
		t = time.Unix(int64(ts), 0)
	}
	return &t, nil
}
