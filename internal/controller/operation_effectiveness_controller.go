//nolint:all
package controller

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type OperationEffectivenessController struct {
	service service.OperationEffectivenessService
}

func NewOperationEffectivenessController() *OperationEffectivenessController {
	return &OperationEffectivenessController{service: service.GetOperationEffectivenessService()}
}

func bindOptionalJSON(ctx *gin.Context, obj any) error {
	if err := ctx.ShouldBindJSON(obj); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	return nil
}

func resolveEmailOverrideFromRequest(ctx *gin.Context, bodyEmail string) string {
	if trimmed := strings.TrimSpace(bodyEmail); trimmed != "" {
		return trimmed
	}
	return strings.TrimSpace(ctx.Query("email"))
}

func isOperationEffectivenessBadRequest(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "rankType") || strings.Contains(msg, "email格式错误") || strings.Contains(msg, "日期格式错误") || strings.Contains(msg, "startDate") || strings.Contains(msg, "endDate")
}

// GetToday POST /api/v1/operationEffectiveness/today
// 根据当前登录用户邮箱，查询 Doris 当天运营效能数据。
func (c *OperationEffectivenessController) GetToday(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	resp, err := c.service.GetToday(ctx, claims)
	if err != nil {
		logger.Errorf(ctx, "GetToday service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询坐席运营数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetRanking POST /api/v1/operationEffectiveness/rankings
// 支持查询今日/本周排行（today/week）。
func (c *OperationEffectivenessController) GetRanking(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessRankingRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetRanking(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetRanking service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询排行失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetRankingV2 POST /api/v1/operationEffectiveness/v2/rankings
// 基于新表查询 day/week/month 排行。
func (c *OperationEffectivenessController) GetRankingV2(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessRankingRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetRankingV2(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetRankingV2 service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询排行失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetUserCaliberMetrics POST /api/v1/operationEffectiveness/userCaliberMetrics
// 查询当前登录用户各项口径数据。
func (c *OperationEffectivenessController) GetUserCaliberMetrics(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessUserCaliberRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetUserCaliberMetrics(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetUserCaliberMetrics service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询用户口径数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetUserCaliberMetricsV2 POST /api/v1/operationEffectiveness/v2/userCaliberMetrics
// 查询新表口径卡片（挽单效率、反水率）。
func (c *OperationEffectivenessController) GetUserCaliberMetricsV2(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessUserCaliberRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetUserCaliberMetricsV2(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetUserCaliberMetricsV2 service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询用户口径数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetTodayV2 POST /api/v1/operationEffectiveness/v2/today
// 查询新表当天运营效能数据。
func (c *OperationEffectivenessController) GetTodayV2(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	resp, err := c.service.GetTodayV2(ctx, claims)
	if err != nil {
		logger.Errorf(ctx, "GetTodayV2 service failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询坐席运营数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetCallConnectRate POST /api/v1/operationEffectiveness/callConnectRate
// 查询当天接通数据（接通数、总数、接通率），默认按登录态邮箱。
func (c *OperationEffectivenessController) GetCallConnectRate(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessCallConnectRateRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.Email = resolveEmailOverrideFromRequest(ctx, req.Email)

	resp, err := c.service.GetCallConnectRate(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetCallConnectRate service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询接通数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetComplaintInfoList POST /api/v1/operationEffectiveness/v2/complaintInfo/list
// 查询当前登录用户今日投诉明细列表。
func (c *OperationEffectivenessController) GetComplaintInfoList(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessComplaintInfoRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetComplaintInfoList(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetComplaintInfoList service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询投诉明细失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetComplaintInfoPage POST /api/v1/operationEffectiveness/v2/complaintInfo/page
// 查询当前登录用户投诉明细分页列表（支持日期区间）。
func (c *OperationEffectivenessController) GetComplaintInfoPage(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessComplaintInfoPageRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	req.Email = resolveEmailOverrideFromRequest(ctx, req.Email)

	resp, err := c.service.GetComplaintInfoPage(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetComplaintInfoPage service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询投诉明细失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetDepartmentReport POST /api/v1/operationEffectiveness/departmentReport
// 查询部门维度报表（支持部门、坐席等级、日期区间筛选）。
func (c *OperationEffectivenessController) GetDepartmentReport(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessDepartmentReportRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetDepartmentReport(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetDepartmentReport service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询部门报表失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetSeatReport POST /api/v1/operationEffectiveness/seatReport
// 查询坐席维度报表（支持部门、坐席等级、日期区间筛选）。
func (c *OperationEffectivenessController) GetSeatReport(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessDepartmentReportRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetSeatReport(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "GetSeatReport service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询坐席报表失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ExportDepartmentReport POST /api/v1/operationEffectiveness/departmentReport/export
func (c *OperationEffectivenessController) ExportDepartmentReport(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessDepartmentReportRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	fileName, content, err := c.service.ExportDepartmentReport(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "ExportDepartmentReport service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "导出部门报表失败"))
		return
	}

	escapedFileName := strings.ReplaceAll(url.QueryEscape(fileName), "+", "%20")
	ctx.Header("Content-Type", "text/csv; charset=utf-8")
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", escapedFileName))
	ctx.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}

// ExportSeatReport POST /api/v1/operationEffectiveness/seatReport/export
func (c *OperationEffectivenessController) ExportSeatReport(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusUnauthorized, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.OperationEffectivenessDepartmentReportRequest
	if err := bindOptionalJSON(ctx, &req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	fileName, content, err := c.service.ExportSeatReport(ctx, claims, req)
	if err != nil {
		logger.Errorf(ctx, "ExportSeatReport service failed: %v", err)
		if isOperationEffectivenessBadRequest(err) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "导出坐席报表失败"))
		return
	}

	escapedFileName := strings.ReplaceAll(url.QueryEscape(fileName), "+", "%20")
	ctx.Header("Content-Type", "text/csv; charset=utf-8")
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", escapedFileName))
	ctx.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}
