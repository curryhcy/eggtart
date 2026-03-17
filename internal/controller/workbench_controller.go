package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type WorkbenchController struct {
	service service.WorkbenchService
}

func NewWorkbenchController() *WorkbenchController {
	return &WorkbenchController{service: service.GetWorkbenchService()}
}

// GetCustomerInfo POST /api/v1/workbench/customerInfo
// 请求体: { "customerPhone": "136..." }
func (c *WorkbenchController) GetCustomerInfo(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Error(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(401, "Token 无效或缺失"))
		return
	}

	var body dto.WorkbenchCustomerInfoQuery
	if err := ctx.ShouldBindJSON(&body); err != nil {
		logger.Error(ctx, "GetCustomerInfo 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
		return
	}

	resp, err := c.service.GetCustomerInfo(ctx, body, claims)
	if err != nil {
		logger.Error(ctx, "GetCustomerInfo service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "查询客户信息失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "未查询到客户信息"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAllCalls POST /api/v1/workbench/calls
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

	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Error(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(401, "Token 无效或缺失"))
		return
	}

	summaries, total, err := c.service.GetAllCallSummaries(ctx, q, claims)
	if err != nil {
		logger.Error(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "查询通话记录失败"))
		return
	}
	resp := dto.PageResp[dto.WorkbenchCallSummary]{
		List:     summaries,
		Total:    total,
		Page:     q.Page,
		PageSize: q.PageSize,
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetPaymentOrders POST /api/v1/workbench/paymentOrders
func (c *WorkbenchController) GetPaymentOrders(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Error(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(401, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchFindPaymentsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "GetPaymentOrders 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
		return
	}

	resp, err := c.service.GetPaymentOrders(ctx, req, claims)
	if err != nil {
		logger.Error(ctx, "GetPaymentOrders service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "查询订单信息失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

		//ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "未查询到订单信息"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetInsurancePolicies POST /api/v1/workbench/insurancePolicies
func (c *WorkbenchController) GetInsurancePolicies(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Error(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(401, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchInsuranceIndexRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "GetInsurancePolicies 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
		return
	}

	resp, err := c.service.GetInsurancePolicies(ctx, req, claims)
	if err != nil {
		logger.Error(ctx, "GetInsurancePolicies service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "查询保单信息失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
		//ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "未查询到保单信息"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCallHistoryByParam POST /api/v1/workbench/callHistory
// 请求体: {"paramNum":"callId或手机号","page":1,"pageSize":10}
func (c *WorkbenchController) GetCallHistoryByParam(ctx *gin.Context) {
	var req dto.WorkbenchCallHistoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "GetCallHistoryByParam 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
		return
	}

	req.ParamNum = strings.TrimSpace(req.ParamNum)
	if req.ParamNum == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "参数 不能为空"))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	list, total, err := c.service.GetCallHistoryByParam(ctx, req)
	if err != nil {
		logger.Error(ctx, "GetCallHistoryByParam service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "查询通话历史失败"))
		return
	}

	resp := dto.PageResp[dto.WorkbenchCallHistoryItem]{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCustomerSMSRecords POST /api/v1/workbench/customerSmsRecords
// 请求体: {"phone_number":"137...","page":1,"page_size":20}
func (c *WorkbenchController) GetCustomerSMSRecords(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Error(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(401, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchCustomerSMSRecordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "GetCustomerSMSRecords 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
		return
	}
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	if req.PhoneNumber == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "phone_number 不能为空"))
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	resp, err := c.service.GetCustomerSMSRecords(ctx, req, claims)
	if err != nil {
		logger.Error(ctx, "GetCustomerSMSRecords service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "查询短信记录失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchCustomerSMSRecordResponse{
			PhoneNumber: req.PhoneNumber,
			Total:       0,
			SendCount:   0,
			ReplyCount:  0,
			Page:        req.Page,
			PageSize:    req.PageSize,
			TotalPages:  0,
			HasNext:     false,
			Records:     []dto.WorkbenchCustomerSMSRecordItem{},
		}))
		return
	}
	if resp.Records == nil {
		resp.Records = []dto.WorkbenchCustomerSMSRecordItem{}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// SaveInsuranceBlockUser POST /api/v1/workbench/insuranceBlockUserSave
func (c *WorkbenchController) SaveInsuranceBlockUser(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Error(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(401, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchInsuranceBlockUserSaveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "SaveInsuranceBlockUser 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "请求参数错误"))
		return
	}
	req.ShieldType = strings.TrimSpace(req.ShieldType)
	if req.ShieldType == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "shieldType 不能为空"))
		return
	}

	resp, err := c.service.SaveInsuranceBlockUser(ctx, req, claims)
	if err != nil {
		logger.Error(ctx, "SaveInsuranceBlockUser service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, err.Error()))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.WorkbenchInsuranceBlockUserSaveResponse{Code: 200, Message: "操作成功"})
		return
	}
	if resp.Code == 0 {
		resp.Code = 200
	}
	ctx.JSON(http.StatusOK, resp)
}
