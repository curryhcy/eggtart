package controller

import (
	"errors"
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TicketDictController struct {
	ticketDictService service.TicketDictService
}

func NewTicketDictController() *TicketDictController {
	return &TicketDictController{
		ticketDictService: service.GetTicketDictService(),
	}
}

func (c *TicketDictController) List(ctx *gin.Context) {
	var req dto.TicketDictListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := c.ticketDictService.List(ctx.Request.Context(), req)
	if err != nil {
		c.writeError(ctx, "TicketDict List failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *TicketDictController) CreateCategory(ctx *gin.Context) {
	var req dto.TicketDictCategoryCreateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.CreateCategory(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict CreateCategory failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) UpdateCategory(ctx *gin.Context) {
	var req dto.TicketDictCategoryUpdateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.UpdateCategory(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict UpdateCategory failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) ChangeCategoryStatus(ctx *gin.Context) {
	var req dto.TicketDictStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.ChangeCategoryStatus(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict ChangeCategoryStatus failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) ReorderCategory(ctx *gin.Context) {
	var req dto.TicketDictReorderReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.ReorderCategory(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict ReorderCategory failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) CreateComplaintSource(ctx *gin.Context) {
	var req dto.TicketDictComplaintSourceCreateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.CreateComplaintSource(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict CreateComplaintSource failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) UpdateComplaintSource(ctx *gin.Context) {
	var req dto.TicketDictComplaintSourceUpdateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.UpdateComplaintSource(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict UpdateComplaintSource failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) ChangeComplaintSourceStatus(ctx *gin.Context) {
	var req dto.TicketDictStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.ChangeComplaintSourceStatus(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict ChangeComplaintSourceStatus failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) ReorderComplaintSource(ctx *gin.Context) {
	var req dto.TicketDictReorderReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if err := c.ticketDictService.ReorderComplaintSource(ctx.Request.Context(), req, ctx.GetUint("user_id")); err != nil {
		c.writeError(ctx, "TicketDict ReorderComplaintSource failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

func (c *TicketDictController) FormOptions(ctx *gin.Context) {
	var req dto.TicketDictFormOptionsReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	resp, err := c.ticketDictService.FormOptions(ctx.Request.Context(), req, ctx.GetUint("user_id"))
	if err != nil {
		c.writeError(ctx, "TicketDict FormOptions failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *TicketDictController) FilterOptions(ctx *gin.Context) {
	resp, err := c.ticketDictService.FilterOptions(ctx.Request.Context())
	if err != nil {
		c.writeError(ctx, "TicketDict FilterOptions failed", err)
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

func (c *TicketDictController) writeError(ctx *gin.Context, message string, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "字典项不存在"))
		return
	}
	logger.Errorf(ctx, "%s: %v", message, err)
	ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
}
