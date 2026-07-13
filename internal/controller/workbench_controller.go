package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

type WorkbenchController struct {
	service service.WorkbenchService
}

const (
	restrictedWorkbenchUserID1506 uint = 1506
	restrictedWorkbenchUserID1507 uint = 1507
	restrictedWorkbenchUserID1508 uint = 1508
)

func NewWorkbenchController() *WorkbenchController {
	return &WorkbenchController{service: service.GetWorkbenchService()}
}

// GetCustomerInfo POST /api/v1/workbench/customerInfo
// 请求体: { "customerPhone": "136..." }
func (c *WorkbenchController) GetCustomerInfo(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var body dto.WorkbenchCustomerInfoQuery
	if err := ctx.ShouldBindJSON(&body); err != nil {
		logger.Errorf(ctx, "GetCustomerInfo 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	resp, err := c.service.GetCustomerInfo(ctx, body, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfo service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询客户信息失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "当前搜索条件暂无客户信息,请根据保单绑定手机号或身份证进行查询:)"))
		return
	}
	if isRestrictedWorkbenchUser(claims.UserID) {
		restrictedResp := restrictedCustomerInfo(resp)
		ctx.JSON(http.StatusOK, dto.SuccessResponse(restrictedResp))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCallPhoneByRealPhone POST /api/v1/workbench/callPhoneByRealPhone
// 请求体: {"realPhone":"136..."}
func (c *WorkbenchController) GetCallPhoneByRealPhone(ctx *gin.Context) {
	var req dto.WorkbenchCallPhoneByRealPhoneRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: strings.TrimSpace(req.RealPhone)}))
		return
	}
	req.RealPhone = strings.TrimSpace(req.RealPhone)
	if req.RealPhone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "realPhone 不能为空"))
		return
	}

	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: req.RealPhone}))
		return
	}

	resp, err := c.service.GetCallPhoneByRealPhone(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCallPhoneByRealPhone service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: req.RealPhone}))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchCallPhoneByRealPhoneResponse{CallPhone: req.RealPhone}))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func isRestrictedWorkbenchUser(userID uint) bool {
	switch userID {
	case restrictedWorkbenchUserID1506, restrictedWorkbenchUserID1507, restrictedWorkbenchUserID1508:
		return true
	default:
		return false
	}
}

func restrictedCustomerInfo(info *dto.CustomerInfo) *dto.RestrictedCustomerInfo {
	return &dto.RestrictedCustomerInfo{
		InsuredName:       info.InsuredName,
		CustomerName:      info.CustomerName,
		TotalPayAmount:    info.TotalPayAmount,
		TotalRefundAmount: info.TotalRefundAmount,
		CustomerAge:       info.CustomerAge,
		PhoneLocation:     info.PhoneLocation,
		IDCardLocation:    info.IDCardLocation,
		CustomerPhone:     info.CustomerPhone,
	}
}

// GetCustomerInfoList POST /api/v1/workbench/getCustomerInfolist
// 请求体与 customerInfo 一致，返回奶茶 customer_infos 原始列表
func (c *WorkbenchController) GetCustomerInfoList(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var body dto.WorkbenchCustomerInfoQuery
	if err := ctx.ShouldBindJSON(&body); err != nil {
		logger.Errorf(ctx, "GetCustomerInfoList 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	resp, err := c.service.GetCustomerInfoList(ctx, body, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerInfoList service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询客户信息列表失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCustomerRiskV2 POST /api/v1/workbench/customerRiskV2
// 请求体: {"phone":"136..."}
func (c *WorkbenchController) GetCustomerRiskV2(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchIndustryQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetCustomerRiskV2 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Phone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "phone 不能为空"))
		return
	}

	resp, err := c.service.GetCustomerRiskV2(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCustomerRiskV2 service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询客户风险标签失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// AddRisk POST /api/v1/workbench/addRisk
// 请求体: {"mainId":"...","riskType":"ring"}
func (c *WorkbenchController) AddRisk(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchAddRiskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "AddRisk 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	req.MainID = strings.TrimSpace(req.MainID)
	req.CustomerPhone = strings.TrimSpace(req.CustomerPhone)
	req.RiskType = strings.TrimSpace(req.RiskType)
	if req.MainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}
	if req.RiskType != "ring" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "riskType 仅支持 ring"))
		return
	}

	resp, err := c.service.AddRisk(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "AddRisk service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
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
			logger.Errorf(ctx, err2.Error())
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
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
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	summaries, total, err := c.service.GetAllCallSummariesV2(ctx, q, claims)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询通话记录失败"))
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

// GetAllCallsV2 POST /api/v1/workbench/allCalls_v2
func (c *WorkbenchController) GetAllCallsV2(ctx *gin.Context) {
	var q dto.WorkbenchCallQuery
	if err := ctx.ShouldBindJSON(&q); err != nil {
		if err2 := ctx.ShouldBindQuery(&q); err2 != nil {
			logger.Errorf(ctx, err2.Error())
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
			return
		}
	}

	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}

	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	summaries, total, err := c.service.GetAllCallSummariesV2(ctx, q, claims)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询通话记录失败"))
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

// OperateCallFavorite POST /api/v1/workbench/callFavorite/operate
// 请求体: {"mainId":"xxx","type":1} type: 1=收藏, 2=取消收藏
func (c *WorkbenchController) OperateCallFavorite(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchCallFavoriteOperateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "OperateCallFavorite 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	req.MainID = strings.TrimSpace(req.MainID)
	if req.MainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}
	if req.Type != dto.WorkbenchCallFavoriteTypeAdd && req.Type != dto.WorkbenchCallFavoriteTypeRemove {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "type 仅支持 1(收藏) 或 2(取消收藏)"))
		return
	}

	switch req.Type {
	case dto.WorkbenchCallFavoriteTypeAdd:
		if err := c.service.AddCallFavorite(ctx, dto.WorkbenchCallFavoriteAddRequest{MainID: req.MainID}, claims); err != nil {
			logger.Errorf(ctx, "OperateCallFavorite add service failed: %v", err)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
			return
		}
	case dto.WorkbenchCallFavoriteTypeRemove:
		if err := c.service.RemoveCallFavorite(ctx, dto.WorkbenchCallFavoriteRemoveRequest{MainID: req.MainID}, claims); err != nil {
			logger.Errorf(ctx, "OperateCallFavorite remove service failed: %v", err)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "取消收藏失败"))
			return
		}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// GetCallFavoriteList POST /api/v1/workbench/callFavorite/list
func (c *WorkbenchController) GetCallFavoriteList(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var q dto.WorkbenchCallFavoriteListQuery
	if err := ctx.ShouldBindJSON(&q); err != nil {
		if err2 := ctx.ShouldBindQuery(&q); err2 != nil {
			logger.Errorf(ctx, "GetCallFavoriteList 参数解析失败: %v", err2)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
			return
		}
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}

	list, total, err := c.service.GetCallFavoriteList(ctx, q, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCallFavoriteList service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询收藏列表失败"))
		return
	}

	resp := dto.PageResp[dto.WorkbenchCallSummary]{
		List:     list,
		Total:    total,
		Page:     q.Page,
		PageSize: q.PageSize,
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCallDataPage POST /api/v1/workbench/callDataPage
func (c *WorkbenchController) GetCallDataPage(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var q dto.WorkbenchCallDataPageRequest
	if err := ctx.ShouldBindJSON(&q); err != nil {
		if err2 := ctx.ShouldBindQuery(&q); err2 != nil {
			logger.Errorf(ctx, "GetCallDataPage 参数解析失败: %v", err2)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
			return
		}
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}

	list, total, err := c.service.GetCallDataPage(ctx, q, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCallDataPage service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询通话数据失败"))
		return
	}

	resp := dto.PageResp[dto.WorkbenchCallDataItem]{
		List:     list,
		Total:    total,
		Page:     q.Page,
		PageSize: q.PageSize,
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ExportCallDataPage POST /api/v1/workbench/callDataPage/export
func (c *WorkbenchController) ExportCallDataPage(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var q dto.WorkbenchCallDataPageRequest
	if err := ctx.ShouldBindJSON(&q); err != nil {
		if err2 := ctx.ShouldBindQuery(&q); err2 != nil {
			logger.Errorf(ctx, "ExportCallDataPage 参数解析失败: %v", err2)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
			return
		}
	}

	fileName, content, err := c.service.ExportCallDataPage(ctx, q, claims)
	if err != nil {
		logger.Errorf(ctx, "ExportCallDataPage service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "导出通话数据失败"))
		return
	}

	escapedFileName := strings.ReplaceAll(url.QueryEscape(fileName), "+", "%20")
	ctx.Header("Content-Type", "application/vnd.ms-excel; charset=utf-8")
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", escapedFileName))
	ctx.Data(http.StatusOK, "application/vnd.ms-excel; charset=utf-8", content)
}

// GetCallDetailByMainID POST /api/v1/workbench/callDetail
func (c *WorkbenchController) GetCallDetailByMainID(ctx *gin.Context) {
	var req dto.WorkbenchRecordURLRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetCallDetailByMainID 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if strings.TrimSpace(req.MainID) == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}

	resp, err := c.service.GetCallDetailByMainID(ctx, req)
	if err != nil {
		logger.Errorf(ctx, "GetCallDetailByMainID service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询通话详情失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetRecordURLByMainID POST /api/v1/workbench/recordFileUrl
func (c *WorkbenchController) GetRecordURLByMainID(ctx *gin.Context) {
	var req dto.WorkbenchRecordURLRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetRecordURLByMainID 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if strings.TrimSpace(req.MainID) == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}

	resp, err := c.service.GetRecordURLByMainID(ctx, req)
	if err != nil {
		logger.Errorf(ctx, "GetRecordURLByMainID service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询录音地址失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetPaymentOrders POST /api/v1/workbench/paymentOrders
func (c *WorkbenchController) GetPaymentOrders(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchFindPaymentsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetPaymentOrders 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	resp, err := c.service.GetPaymentOrders(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetPaymentOrders service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询订单信息失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))

		//ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "未查询到订单信息"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// InitSessionWithPaymentOrders POST /api/v1/workbench/session/init
func (c *WorkbenchController) InitSessionWithPaymentOrders(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSessionInitRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "InitSessionWithPaymentOrders 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.MainUniqueID = strings.TrimSpace(req.MainUniqueID)
	req.CustomerNumber = strings.TrimSpace(req.CustomerNumber)
	if req.MainUniqueID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainUniqueId 不能为空"))
		return
	}
	if req.CustomerNumber == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "customerNumber 不能为空"))
		return
	}

	resp, err := c.service.InitSessionWithPaymentOrders(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "InitSessionWithPaymentOrders service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "初始化会话失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetInsurancePolicies POST /api/v1/workbench/insurancePolicies
func (c *WorkbenchController) GetInsurancePolicies(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchInsuranceIndexRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetInsurancePolicies 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	resp, err := c.service.GetInsurancePolicies(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetInsurancePolicies service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询保单信息失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
		//ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "未查询到保单信息"))
		return
	}
	if isRestrictedWorkbenchUser(claims.UserID) {
		resp = restrictedInsurancePolicies(resp)
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

var restrictedInsurancePolicyFields = [...]string{
	"status",
	"pre_proposal_paid_no",
	"last_pay_sequence_time",
	"created_at",
	"last_pay_sequence_amount",
	"total_amount",
	"refund_amount",
	"insurance_company",
	"company_paid_cn",
	"policy_no",
}

func restrictedInsurancePolicies(resp *dto.WorkbenchInsuranceIndexResponse) *dto.WorkbenchInsuranceIndexResponse {
	list := make([]map[string]any, 0, len(resp.List))
	for _, policy := range resp.List {
		insuranceCompany, ok := policy["insurance_company"].(string)
		if !ok || !strings.HasPrefix(strings.TrimSpace(insuranceCompany), "融盛") {
			continue
		}

		item := make(map[string]any, len(restrictedInsurancePolicyFields))
		for _, field := range restrictedInsurancePolicyFields {
			if value, exists := policy[field]; exists {
				item[field] = value
			}
		}
		list = append(list, item)
	}

	return &dto.WorkbenchInsuranceIndexResponse{
		List:     list,
		Total:    int64(len(list)),
		Page:     resp.Page,
		PageSize: resp.PageSize,
	}
}

// GetIndustryByPhone POST /api/v1/workbench/industryQuery
// 请求体: {"phone":"15226686135"}
func (c *WorkbenchController) GetIndustryByPhone(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchIndustryQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetIndustryByPhone 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Phone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "phone 不能为空"))
		return
	}

	resp, err := c.service.GetIndustryByPhone(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetIndustryByPhone service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询行业信息失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCallHistoryByParam POST /api/v1/workbench/callHistory
// 请求体: {"paramNum":"callId或手机号","page":1,"pageSize":10}
func (c *WorkbenchController) GetCallHistoryByParam(ctx *gin.Context) {
	var req dto.WorkbenchCallHistoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetCallHistoryByParam 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	req.ParamNum = strings.TrimSpace(req.ParamNum)
	req.MainID = strings.TrimSpace(req.MainID)
	if req.ParamNum == "" && req.MainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "paramNum 和 mainId 不能同时为空"))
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
		logger.Errorf(ctx, "GetCallHistoryByParam service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询通话历史失败"))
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

// CreateUpgradeTicket POST /api/v1/workbench/upgradeTicket
func (c *WorkbenchController) CreateUpgradeTicket(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchUpgradeTicketRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "CreateUpgradeTicket 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	resp, err := c.service.CreateUpgradeTicket(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "CreateUpgradeTicket service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(ticketMutationErrorCode(err), err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCustomerSMSRecords POST /api/v1/workbench/customerSmsRecords
// 请求体: {"phone_number":"137...","page":1,"page_size":20}
func (c *WorkbenchController) GetCustomerSMSRecords(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchCustomerSMSRecordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetCustomerSMSRecords 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	if req.PhoneNumber == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "phone_number 不能为空"))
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
		logger.Errorf(ctx, "GetCustomerSMSRecords service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询短信记录失败"))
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
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchInsuranceBlockUserSaveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "SaveInsuranceBlockUser 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.ShieldType = strings.TrimSpace(req.ShieldType)
	if req.ShieldType == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "shieldType 不能为空"))
		return
	}

	resp, err := c.service.SaveInsuranceBlockUser(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "SaveInsuranceBlockUser service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.WorkbenchInsuranceBlockUserSaveResponse{Code: dto.SuccessCode, Message: "操作成功"})
		return
	}
	if resp.Code == 0 {
		resp.Code = dto.SuccessCode
	}
	ctx.JSON(http.StatusOK, resp)
}

// GetSMSQuerySign POST /api/v1/workbench/smsQuerySign
// 请求体: {"product_no":"...","pay_scene":138}
func (c *WorkbenchController) GetSMSQuerySign(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSMSQuerySignRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetSMSQuerySign 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.ProductNo = strings.TrimSpace(req.ProductNo)
	if req.ProductNo == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "product_no 不能为空"))
		return
	}
	if req.PayScene <= 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "pay_scene 不能为空"))
		return
	}

	resp, err := c.service.GetSMSQuerySign(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetSMSQuerySign service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询短信签名失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchSMSQuerySignResponse{Signature: ""}))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetSMSSignOptions POST /api/v1/workbench/smsSignOptions
// 请求体: {"platform":"dahan","product_tag":2}
func (c *WorkbenchController) GetSMSSignOptions(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSMSSignOptionsRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetSMSSignOptions 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.Platform = strings.TrimSpace(req.Platform)
	if req.Platform == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "platform 不能为空"))
		return
	}
	if req.ProductTag <= 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "product_tag 不能为空"))
		return
	}

	resp, err := c.service.GetSMSSignOptions(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetSMSSignOptions service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询短信签名选项失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchSMSSignOptionsResponse{Options: []dto.WorkbenchSMSSignOptionItem{}}))
		return
	}
	if resp.Options == nil {
		resp.Options = []dto.WorkbenchSMSSignOptionItem{}
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetSMSTemplateSelfIndex POST /api/v1/workbench/smsTemplateSelfIndex
// 请求体: {"application_scopes":["customer_service_send"],"productTag":2,"pageSize":1000}
func (c *WorkbenchController) GetSMSTemplateSelfIndex(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSMSTemplateSelfIndexRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetSMSTemplateSelfIndex 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	if req.ProductTag <= 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "productTag 不能为空"))
		return
	}
	if req.PageSize <= 0 {
		req.PageSize = 1000
	}

	resp, err := c.service.GetSMSTemplateSelfIndex(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetSMSTemplateSelfIndex service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询短信模板失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchSMSTemplateSelfIndexResponse{List: []dto.WorkbenchSMSTemplateSelfTemplateItem{}, Pagination: map[string]any{}}))
		return
	}
	if resp.List == nil {
		resp.List = []dto.WorkbenchSMSTemplateSelfTemplateItem{}
	}
	if resp.Pagination == nil {
		resp.Pagination = map[string]any{}
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetSMSInsurancePlaceholderQuery POST /api/v1/workbench/smsInsurancePlaceholderQuery
// 请求体: {"sms_sign":"源泰保","policy_no":"...","out_trade_no":"","phone_number":"136...","template_id":244}
func (c *WorkbenchController) GetSMSInsurancePlaceholderQuery(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSMSPlaceholderQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetSMSInsurancePlaceholderQuery 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.SMSSign = strings.TrimSpace(req.SMSSign)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	if req.SMSSign == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "sms_sign 不能为空"))
		return
	}
	if req.PhoneNumber == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "phone_number 不能为空"))
		return
	}
	if req.TemplateID <= 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "template_id 不能为空"))
		return
	}

	resp, err := c.service.GetSMSInsurancePlaceholderQuery(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsurancePlaceholderQuery service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询短信占位符失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchSMSPlaceholderQueryResponse{Items: []dto.WorkbenchSMSPlaceholderItem{}, Source: ""}))
		return
	}
	if resp.Items == nil {
		resp.Items = []dto.WorkbenchSMSPlaceholderItem{}
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetSMSInsuranceSend POST /api/v1/workbench/smsInsuranceSend
// 请求体: {"sms_sign":"源泰保","policy_no":"...","out_trade_no":"","phone_number":"136...","template_id":244,"params":[{"key":"single_policy_url","value":"..."}],"source":"huanping-zhonghui"}
func (c *WorkbenchController) GetSMSInsuranceSend(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSMSInsuranceSendRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetSMSInsuranceSend 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.SMSSign = strings.TrimSpace(req.SMSSign)
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	if req.SMSSign == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "sms_sign 不能为空"))
		return
	}
	if req.PhoneNumber == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "phone_number 不能为空"))
		return
	}
	if req.TemplateID <= 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "template_id 不能为空"))
		return
	}

	resp, err := c.service.GetSMSInsuranceSend(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetSMSInsuranceSend service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "发送短信失败"))
		return
	}

	if resp == nil || resp.Code == 0 {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetSMSSendExist POST /api/v1/workbench/smsSendExist
// 请求体: {"phone_number":"136...","template_id":244}
func (c *WorkbenchController) GetSMSSendExist(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSMSSendExistRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetSMSSendExist 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	if req.PhoneNumber == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "phone_number 不能为空"))
		return
	}
	if req.TemplateID <= 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "template_id 不能为空"))
		return
	}

	resp, err := c.service.GetSMSSendExist(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetSMSSendExist service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询短信发送状态失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// SaveSmsSendBatch POST /api/v1/workbench/smsSendBatchSave
// 批量发送短信保存，转发到奶茶 management-be-go /api/vip/sms_send_batch/save
func (c *WorkbenchController) SaveSmsSendBatch(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchSmsSendBatchSaveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "SaveSmsSendBatch 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "name 不能为空"))
		return
	}
	if len(req.PhoneNumbers) == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "phone_numbers 不能为空"))
		return
	}

	resp, err := c.service.SaveSmsSendBatch(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "SaveSmsSendBatch service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "批量发送短信保存失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// SaveCallPhoneAssociation POST /api/v1/workbench/callPhoneAssociation
// 请求体: {"mainId":"可选","incomingPhone":"...","providedPhone":"..."}
func (c *WorkbenchController) SaveCallPhoneAssociation(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchCallPhoneAssociationSaveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "SaveCallPhoneAssociation 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.IncomingPhone = strings.TrimSpace(req.IncomingPhone)
	req.ProvidedPhone = strings.TrimSpace(req.ProvidedPhone)
	if req.IncomingPhone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "incomingPhone 不能为空"))
		return
	}
	if req.ProvidedPhone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "providedPhone 不能为空"))
		return
	}

	resp, err := c.service.SaveCallPhoneAssociation(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "SaveCallPhoneAssociation service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// UpsertCallPhoneAssociation POST /api/v1/callPhoneAssociation/upsert
// 请求体: {"list":[{"mainId":"...","phone":"...","phoneSource":"incoming_phone|provided_phone","isPrimaryContact":0,"contactDesc":""}]}
// 规则：mainId 下存在同来源同手机号则更新，否则新增。
func (c *WorkbenchController) UpsertCallPhoneAssociation(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchCallPhoneAssociationUpsertRequest
	if err = ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "UpsertCallPhoneAssociation 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.MainID = strings.TrimSpace(req.MainID)
	req.IncomingPhone = strings.TrimSpace(req.IncomingPhone)
	if len(req.List) == 0 {
		if req.MainID == "" && req.IncomingPhone == "" {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "list 为空时，mainId 或 incomingPhone 必传"))
			return
		}
		_, serviceErr := c.service.UpsertCallPhoneAssociation(ctx, req, claims)
		if serviceErr != nil {
			logger.Errorf(ctx, "UpsertCallPhoneAssociation service failed: %v", serviceErr)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, serviceErr.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
		return
	}
	for i := range req.List {
		req.List[i].MainID = strings.TrimSpace(req.List[i].MainID)
		if req.List[i].MainID == "" {
			req.List[i].MainID = req.MainID
		}
		req.List[i].Phone = strings.TrimSpace(req.List[i].Phone)
		req.List[i].PhoneSource = strings.TrimSpace(req.List[i].PhoneSource)
		req.List[i].ContactDesc = strings.TrimSpace(req.List[i].ContactDesc)
		if req.List[i].MainID == "" {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "list.mainId 不能为空"))
			return
		}
		if req.List[i].Phone == "" {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "list.phone 不能为空"))
			return
		}
	}

	_, err = c.service.UpsertCallPhoneAssociation(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "UpsertCallPhoneAssociation service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// QueryCallPhoneAssociation POST /api/v1/workbench/callPhoneAssociation/query
// 请求体: {"mainId":"...","incomingPhone":"..."}
func (c *WorkbenchController) QueryCallPhoneAssociation(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchCallPhoneAssociationQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "QueryCallPhoneAssociation 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.MainID = strings.TrimSpace(req.MainID)
	req.IncomingPhone = strings.TrimSpace(req.IncomingPhone)
	if req.MainID == "" && req.IncomingPhone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "mainId 和 incomingPhone 不能同时为空"))
		return
	}

	resp, err := c.service.QueryCallPhoneAssociation(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "QueryCallPhoneAssociation service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询关联手机号失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchCallPhoneAssociationQueryResponse{ProvidedPhones: []string{}, MatchBy: "none"}))
		return
	}
	if resp.ProvidedPhones == nil {
		resp.ProvidedPhones = []string{}
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// QueryCallPhoneAssociationAll POST /api/v1/workbench/callPhoneAssociation/queryAll
// 请求体: {"mainId":"...","incomingPhone":"..."}
func (c *WorkbenchController) QueryCallPhoneAssociationAll(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchCallPhoneAssociationQueryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "QueryCallPhoneAssociationAll 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}
	req.MainID = strings.TrimSpace(req.MainID)
	req.IncomingPhone = strings.TrimSpace(req.IncomingPhone)
	if req.MainID == "" && req.IncomingPhone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "mainId 和 incomingPhone 不能同时为空"))
		return
	}

	resp, err := c.service.QueryCallPhoneAssociationAll(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "QueryCallPhoneAssociationAll service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询关联手机号失败"))
		return
	}
	if resp == nil {
		ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.WorkbenchCallPhoneAssociationQueryAllResponse{
			List:    []dto.WorkbenchCallPhoneAssociationQueryAllItem{},
			Records: []dto.WorkbenchCallPhoneAssociationQueryAllRecord{},
			MatchBy: "none",
		}))
		return
	}
	if resp.List == nil {
		resp.List = []dto.WorkbenchCallPhoneAssociationQueryAllItem{}
	}
	if resp.Records == nil {
		resp.Records = []dto.WorkbenchCallPhoneAssociationQueryAllRecord{}
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// InboundCount 统计手机号48小时内进线次数
func (c *WorkbenchController) InboundCount(ctx *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Phone == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "phone 不能为空"))
		return
	}
	count, err := c.service.InboundCount(ctx, req.Phone)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(gin.H{"count": count}))
}

// CountInboundCalls 统计手机号在指定时间段内的进线次数（智齿+蛋挞）
func (c *WorkbenchController) CountInboundCalls(ctx *gin.Context) {
	var req dto.WorkbenchInboundCountRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := c.service.CountInboundCalls(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetLatestPendingMainID POST /api/v1/workbench/latestPendingMainId
func (c *WorkbenchController) GetLatestPendingMainID(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchLatestPendingMainIDRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetLatestPendingMainID 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.CustomerNumber = strings.TrimSpace(req.CustomerNumber)
	if req.CustomerNumber == "" {
		logger.Errorf(ctx, "GetLatestPendingMainID 参数校验失败: customerNumber 为空 user_id=%d", claims.UserID)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "customerNumber 不能为空"))
		return
	}

	logger.Infof(ctx, "GetLatestPendingMainID start: user_id=%d customer_number=%s", claims.UserID, req.CustomerNumber)

	mainID, found, err := c.service.GetLatestPendingMainID(ctx, claims)
	if err != nil {
		logger.Errorf(ctx, "GetLatestPendingMainID service failed: user_id=%d err=%v", claims.UserID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询最新通话失败"))
		return
	}
	if !found {
		logger.Infof(ctx, "GetLatestPendingMainID not found: user_id=%d", claims.UserID)
		ctx.JSON(http.StatusOK, dto.SuccessResponse(gin.H{"mainId": "", "sessionInit": nil}))
		return
	}
	logger.Infof(ctx, "GetLatestPendingMainID found: user_id=%d main_id=%s", claims.UserID, mainID)

	sessionResp, err := c.service.InitSessionWithPaymentOrders(ctx, dto.WorkbenchSessionInitRequest{
		MainUniqueID:   mainID,
		CustomerNumber: req.CustomerNumber,
	}, claims)
	if err != nil {
		logger.Errorf(ctx, "GetLatestPendingMainID session init failed: user_id=%d main_id=%s err=%v", claims.UserID, mainID, err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "初始化会话失败"))
		return
	}
	logger.Infof(ctx, "GetLatestPendingMainID success: user_id=%d main_id=%s", claims.UserID, mainID)

	ctx.JSON(http.StatusOK, dto.SuccessResponse(gin.H{"mainId": mainID, "sessionInit": sessionResp}))
}

// GetInsuranceSignature POST /api/v1/workbench/insuranceSignature
func (c *WorkbenchController) GetInsuranceSignature(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var reqBody map[string]any
	if err := ctx.ShouldBindJSON(&reqBody); err != nil {
		logger.Errorf(ctx, "GetInsuranceSignature 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	resp, err := c.service.GetInsuranceSignature(ctx, reqBody, claims)
	if err != nil {
		logger.Errorf(ctx, "GetInsuranceSignature service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询保险签名失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetLatestInsuranceSignature POST /api/v1/workbench/latestInsuranceSignature
func (c *WorkbenchController) GetLatestInsuranceSignature(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchGetLatestInsuranceSignatureRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetLatestInsuranceSignature 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	resp, err := c.service.GetLatestInsuranceSignature(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetLatestInsuranceSignature service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询最新保单签名失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetIncomingCallTrunkList GET /api/v1/workbench/incomingCallTrunkList
func (c *WorkbenchController) GetIncomingCallTrunkList(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	resp, err := c.service.GetIncomingCallTrunkList(ctx, claims)
	if err != nil {
		logger.Errorf(ctx, "GetIncomingCallTrunkList service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询来电中继号码列表失败"))
		return
	}
	if resp == nil {
		resp = []string{}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetAutoCallPhoneList GET /api/v1/test/autoCallPhoneList
func (c *WorkbenchController) GetAutoCallPhoneList(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	resp, err := c.service.GetAutoCallPhoneList(ctx, claims)
	if err != nil {
		logger.Errorf(ctx, "GetAutoCallPhoneListTest service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询自动外呼号码列表失败"))
		return
	}
	if resp == nil {
		resp = []string{}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetEggtartAIStream GET /api/v1/workbench/eggtartAiStream
// 转发到奶茶 management-be-go /api/vip/gigi_dynamic_config/eggtart_ai_stream。
func (c *WorkbenchController) GetEggtartAIStream(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	resp, err := c.service.GetEggtartAIStream(ctx, claims)
	if err != nil {
		logger.Errorf(ctx, "GetEggtartAIStream service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询 Eggtart AI Stream 配置失败"))
		return
	}
	if resp == nil {
		resp = map[string]any{}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetGigiDynamicConfigGetPage POST /api/v1/workbench/gigiDynamicConfig/index
// 查询动态配置列表，转发到奶茶 management-be-go /api/vip/gigi_dynamic_config/index
func (c *WorkbenchController) GetGigiDynamicConfigGetPage(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.WorkbenchGigiDynamicConfigGetPageRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "GetGigiDynamicConfigGetPage 参数解析失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "请求参数错误"))
		return
	}

	resp, err := c.service.GetGigiDynamicConfigGetPage(ctx, req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetGigiDynamicConfigGetPage service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询动态配置列表失败"))
		return
	}
	if resp == nil {
		resp = &dto.WorkbenchGigiDynamicConfigGetPageResponse{
			List:       []dto.WorkbenchGigiDynamicConfigItem{},
			Pagination: map[string]any{},
		}
	}
	if resp.List == nil {
		resp.List = []dto.WorkbenchGigiDynamicConfigItem{}
	}
	if resp.Pagination == nil {
		resp.Pagination = map[string]any{}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
