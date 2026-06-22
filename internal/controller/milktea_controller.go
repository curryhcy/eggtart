package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type MilkTeaController struct {
	service service.MilkTeaService
}

func NewMilkTeaController() *MilkTeaController {
	return &MilkTeaController{service: service.GetMilkTeaService()}
}

func (c *MilkTeaController) ListMenu(ctx *gin.Context) {
	menu, err := c.service.ListMenu(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取菜单失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(menu))
}

func (c *MilkTeaController) PlaceOrder(ctx *gin.Context) {
	var req dto.MilkTeaOrderRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := c.service.PlaceOrder(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "下单失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *MilkTeaController) GetCallRecordsByPhone(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.MilkTeaCallRecordsByPhoneRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetCallRecordsByPhone(ctx.Request.Context(), req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCallRecordsByPhone failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询通话记录失败"))
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

func (c *MilkTeaController) GetCallTranscriptDetail(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.MilkTeaCallTranscriptDetailRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	resp, err := c.service.GetCallTranscriptDetail(ctx.Request.Context(), req, claims)
	if err != nil {
		logger.Errorf(ctx, "GetCallTranscriptDetail failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询通话转写详情失败"))
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

func (c *MilkTeaController) UnsignByPhone(ctx *gin.Context) {
	claims, err := utils.ParseClaimsFromGin(ctx)
	if err != nil {
		logger.Errorf(ctx, "Parse token failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "Token 无效或缺失"))
		return
	}

	var req dto.MilkTeaUnsignByPhoneRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "phone 和 remark 不能为空"))
		return
	}
	if strings.TrimSpace(req.Phone) == "" || strings.TrimSpace(req.Remark) == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "phone 和 remark 不能为空"))
		return
	}

	if err := c.service.UnsignByPhone(ctx.Request.Context(), req, claims); err != nil {
		logger.Errorf(ctx, "UnsignByPhone failed: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
