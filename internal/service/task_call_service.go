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
	if data.MainUniqueId != "" { // 注意：这里应该是 MainUniqueId
		updateData["main_id"] = data.MainUniqueId // 数据库字段可能是 main_id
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

	// 号码类型转换
	if data.CustomerNumberType != "" {
		numberType := 1 // 默认手机号
		if data.CustomerNumberType == "2" {
			numberType = 1 // 手机号
		} else if data.CustomerNumberType == "3" {
			numberType = 2 // 固话
		}
		updateData["display_number_type"] = numberType
	}

	// 呼叫类型转换
	if data.CallType != "" {
		callType := 0 // 默认0
		if data.CallType == "4" {
			callType = 2 // 呼出
		}
		if data.CallType == "1" { // 呼入
			callType = 1 // 呼入
		}
		updateData["call_type"] = callType

		// 根据呼叫类型设置主叫和被叫号码
		if data.CallType == "1" { // 呼入
			updateData["caller_phone"] = data.CustomerNumber
			updateData["callee_phone"] = data.NumberTrunk
		} else if data.CallType == "4" { // 外呼
			updateData["caller_phone"] = data.Clid
			updateData["callee_phone"] = data.CustomerNumber
		}
	}

	// 通话状态转换
	if data.Status != "" {
		callStatus := 1 // 默认未接通
		switch data.Status {
		case "33": // 已接通
			callStatus = 2
		case "1": // 已接通
			callStatus = 2
		case "34": // 已挂断/未接通
			callStatus = 1
		}
		updateData["call_status"] = callStatus
	}

	// 坐席信息
	if data.Cno != "" {
		updateData["seat_code"] = data.Cno
	}
	//if data.AgentNumber != "" {
	//	updateData["agent_number"] = data.AgentNumber
	//}

	// 通话时间处理
	if data.StartTime != "" && data.StartTime != "0" {
		startTime, err := convertTimestampToTime(data.StartTime)
		if err == nil {
			updateData["call_start_time"] = startTime
		}
	}
	if data.AnswerTime != "" && data.AnswerTime != "0" {
		answerTime, err := convertTimestampToTime(data.AnswerTime)
		if err == nil {
			updateData["connect_time"] = answerTime
		}
	}
	if data.BridgeTime != "" && data.BridgeTime != "0" {
		bridgeTime, err := convertTimestampToTime(data.BridgeTime)
		if err == nil {
			updateData["ringing_time"] = bridgeTime
		}
	}
	if data.EndTime != "" && data.EndTime != "0" {
		endTime, err := convertTimestampToTime(data.EndTime)
		if err == nil {
			updateData["call_end_time"] = endTime
		}
	}

	// 通话时长计算
	if data.StartTime != "" && data.EndTime != "" && data.StartTime != "0" && data.EndTime != "0" {
		start, _ := strconv.ParseInt(data.StartTime, 10, 64)
		end, _ := strconv.ParseInt(data.EndTime, 10, 64)
		if end > start {
			updateData["duration_seconds"] = int(end - start)
		}
	}

	if data.AnswerTime != "" && data.EndTime != "" && data.AnswerTime != "0" && data.EndTime != "0" {
		answer, _ := strconv.ParseInt(data.AnswerTime, 10, 64)
		end, _ := strconv.ParseInt(data.EndTime, 10, 64)
		if end > answer {
			updateData["connect_duration"] = int(end - answer)
		}
	}

	// 挂断方处理
	if data.EndReason != "" {
		hangupBy := 4 // 默认系统挂断
		switch data.EndReason {
		case "1001": // 坐席挂断
			hangupBy = 1 // 主叫方
		case "1002": // 客户挂断
			hangupBy = 2 // 被叫方
		case "1003": // 网络异常
			hangupBy = 3
		}
		updateData["hangup_by"] = hangupBy
	}

	// 录音文件
	if data.RecordFile1 != "" {
		updateData["recording_name"] = data.RecordFile1
	}

	// 中继信息
	if data.NumberTrunk != "" {
		updateData["trunk_number"] = data.NumberTrunk
	}

	// 企业ID
	if data.EnterpriseId != "" {
		updateData["company_code"] = data.EnterpriseId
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

// 辅助函数：时间戳转换
func convertTimestampToTime(timestamp string) (*time.Time, error) {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, err
	}

	// 判断时间戳长度，10位是秒，13位是毫秒
	var t time.Time
	if len(timestamp) == 10 {
		t = time.Unix(ts, 0)
	} else if len(timestamp) == 13 {
		t = time.Unix(0, ts*int64(time.Millisecond))
	} else {
		return nil, fmt.Errorf("不支持的时间戳格式: %s", timestamp)
	}

	return &t, nil
}
