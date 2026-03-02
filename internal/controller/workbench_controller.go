package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WorkbenchController struct {
	service service.WorkbenchService
}

func NewWorkbenchController() *WorkbenchController {
	return &WorkbenchController{service: service.GetWorkbenchService()}
}

func (c *WorkbenchController) GetCustomerInfo(ctx *gin.Context) {
	var body struct {
		CustomerPhone string `json:"customerPhone"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		logger.Error(ctx, "GetCustomerInfo 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
		return
	}

	if body.CustomerPhone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "手机号不能为空"))
		return
	}

	// 暂时未接入外部服务，返回固定的客户/通话信息（写死）
	resp := dto.BusyResponse{
		CustomerName:  "任亚磊",
		CustomerPhone: "",
		CustomerArea:  "上海-上海",
		CallTime:      "16:24",
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
	return

	//原有逻辑注释保留：
	//info, err := c.service.GetAgentInfoByPhone(ctx.Request.Context(), body.CustomerNumber)
	//if err != nil {
	//    logger.Error(ctx, err.Error())
	//    ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "获取座席信息失败"))
	//    return
	//}
	//ctx.JSON(http.StatusOK, dto.SuccessResponse(info))
}

func (c *WorkbenchController) GetAllCalls(ctx *gin.Context) {
	var q dto.WorkbenchCallQuery
	// 优先尝试从 JSON 绑定
	if err := ctx.ShouldBindJSON(&q); err != nil {
		// 如果 body 为空或解析失败，回退到 query 参数
		if err2 := ctx.ShouldBindQuery(&q); err2 != nil {
			logger.Error(ctx, err2.Error())
			ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
			return
		}
	}

	// 设置分页默认值
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}

	calls, total, err := c.service.QueryCallRecords(ctx.Request.Context(), q)
	if err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "查询通话记录失败"))
		return
	}
	resp := dto.PageResp[dto.WorkbenchCallItem]{
		List:     calls,
		Total:    total,
		Page:     q.Page,
		PageSize: q.PageSize,
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
