package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"net/http"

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
	// 获取登录用户信息
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Error(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(401, "Token 无效或缺失"))
		return
	}
	userID := claims.UserID
	// 根据 userId 查询登录账号信息，取邮箱作为参数
	userSvc := service.GetUserService()
	user, err := userSvc.GetByID(ctx.Request.Context(), userID)
	if err != nil {
		logger.Error(ctx, "获取登录用户信息失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(500, "获取登录用户信息失败"))
		return
	}
	email := ""
	if user != nil {
		email = user.Email
	}
	logger.Info(ctx, "GetCustomerInfo called by user user_id=%d username=%s email=%s", userID, claims.Username, email)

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

	// TODO: 这里可以用 email 作为参数调用外部客户信息接口，当前先返回固定的客户信息
	resp := dto.CustomerInfo{
		InsuredName:       "苏鑫",
		CustomerName:      "苏鑫",
		CustomerPhone:     "13271785184",
		CustomerAge:       48,
		CustomerLevel:     "A",
		CustomerIsBlack:   false,
		CustomerSex:       "女",
		HasKnowledgeOrder: false,
		PhoneLocation:     "河南/南阳",
		IDCardLocation:    "河南省-南阳市-市辖区-卧龙区",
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

	// pass a context that carries *gin.Context so service can access headers/claims if needed
	//svcCtx := context.WithValue(ctx.Request.Context(), "gin_ctx", ctx)
	claims, err := utils.ParseClaimsFromGin(ctx)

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
