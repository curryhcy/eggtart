package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

type PublicOpinionArticleController struct {
	service service.PublicOpinionArticleService
}

func NewPublicOpinionArticleController() *PublicOpinionArticleController {
	return &PublicOpinionArticleController{service: service.GetPublicOpinionArticleService()}
}

// Receive POST /api/v1/publicOpinion/article/receive
// 接收舆情文章数据并落库。字段允许缺失、null 或空字符串。
func (c *PublicOpinionArticleController) Receive(ctx *gin.Context) {
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		logger.Errorf(ctx, "Failed to read public opinion article body: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeInternal, "读取请求体失败"))
		return
	}
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	rawBody := string(body)
	logger.Infof(ctx, "Received public opinion article payload: %s", rawBody)

	var req dto.PublicOpinionArticleReceiveRequest
	if err := json.Unmarshal(body, &req); err != nil {
		logger.Errorf(ctx, "Parse PublicOpinionArticleReceiveRequest error: %v, body: %s", err, rawBody)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数格式错误"))
		return
	}

	if err := c.service.Receive(ctx.Request.Context(), req, rawBody); err != nil {
		logger.Errorf(ctx, "Receive public opinion article failed: %v", err)
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse(errno.ErrCodeInternal, "处理舆情文章数据失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}
