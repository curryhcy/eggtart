package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/dto/req"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type TaskCallController struct {
}

func NewTaskCallController() *TaskCallController {
	return &TaskCallController{}
}

func (c TaskCallController) AddTaskCall(ctx *gin.Context) {
	logger.Info(ctx, "AddTaskRecordCall start")
	var callRecordData model.TiCallRecord
	if err := ctx.ShouldBindJSON(&callRecordData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	logger.InfoJSON(ctx, "AddTaskRecordCall request body", callRecordData)
	if err := service.GetTaskCallService().AddTaskRecordCall(ctx, callRecordData); err != nil {
		logger.Error(ctx, err.Error())
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	// 新增逻辑：当 Code 为 BUSY 时返回指定信息，否则返回空（保持原有逻辑）
	if callRecordData.Code == "BUSY" {
		// TODO 临时写死
		customerName := "任亚磊"
		// 时间优先取 StartTimeMillis（毫秒），如果为 0，尝试使用 StartTime（假定为秒）并转换为毫秒
		var ts int64
		if callRecordData.StartTimeMillis != 0 {
			ts = callRecordData.StartTimeMillis
		} else if callRecordData.StartTime != 0 {
			ts = callRecordData.StartTime * 1000
		}
		// 将时间格式化为 HH:MM
		callTime := ""
		if ts != 0 {
			t := time.Unix(0, ts*int64(time.Millisecond))
			callTime = t.Format("15:04")
		}
		customerPhone := callRecordData.CustomerNumber
		// model TiCallRecord 中没有省市字段，customerArea 暂时写死或可由外部数据补充
		customerArea := "上海-上海"

		resp := dto.BusyResponse{
			CustomerName:  customerName,
			CustomerPhone: customerPhone,
			CustomerArea:  customerArea,
			CallTime:      callTime,
		}
		ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

}

// TiCallBack 接收天润回调并处理，增强日志以便追踪关键字段与处理耗时
func (c TaskCallController) TiCallBack(ctx *gin.Context) {
	start := time.Now()
	logger.Info(ctx, "TiCallBack start")
	var callBackData req.TiCallBackReq
	if err := ctx.ShouldBindJSON(&callBackData); err != nil {
		// 记录解析失败与简要请求信息
		logger.Error(ctx, "TiCallBack parse error: %v", err)
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	// 将原始请求体也作为 JSON 记录（可选，InfoJSON 会把对象序列化）
	logger.InfoJSON(ctx, "TiCallBack full payload", callBackData)

	reqCtx := ctx.Request.Context()
	if err := service.GetTaskCallService().TiCallBackHandle(reqCtx, callBackData); err != nil {
		logger.Error(ctx, "TiCallBack handle error: mainUniqueId=%s err=%v", callBackData.MainUniqueId, err)
		_ = ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	duration := time.Since(start)
	logger.Info(ctx, "TiCallBack processed: mainUniqueId=%s duration=%s", callBackData.MainUniqueId, duration.String())
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
