package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ServiceSummaryController struct {
	service              service.ServiceSummaryService
	templateService      service.ServiceSummaryTemplateService
	summaryRecordService service.TaskCallServiceSummaryService
}

// serviceSummaryTemplateFieldDetailResp 仅用于字段详情接口返回
type serviceSummaryTemplateFieldDetailResp struct {
	ID             uint   `json:"id"`
	FieldID        string `json:"fieldId"`
	FieldName      string `json:"fieldName"`
	FieldType      string `json:"fieldType"`
	FieldTypeName  string `json:"fieldTypeName"`
	IsRequired     int8   `json:"isRequired"`
	IsRequiredName string `json:"IsRequiredName"`
	FieldDesc      string `json:"fieldDesc"`
	IsEnabled      int8   `json:"isEnabled"`
	IsEnabledName  string `json:"isEnabledName"`
	SelectOptions  string `json:"selectOptions,omitempty"`
}

func buildTemplateFieldDetailResp(item *dto.ServiceSummaryTemplateFieldListItem) serviceSummaryTemplateFieldDetailResp {
	resp := serviceSummaryTemplateFieldDetailResp{
		ID:             item.ID,
		FieldID:        item.FieldID,
		FieldName:      item.FieldName,
		FieldType:      item.FieldType,
		FieldTypeName:  item.FieldTypeName,
		IsRequired:     item.IsRequired,
		IsRequiredName: item.IsRequiredName,
		FieldDesc:      item.FieldDesc,
		IsEnabled:      item.IsEnabled,
		IsEnabledName:  item.IsEnabledName,
	}

	var cfg struct {
		SelectOptions []dto.ServiceSummarySelectOption `json:"selectOptions"`
	}
	if len(item.FieldConfig) > 0 && json.Unmarshal(item.FieldConfig, &cfg) == nil && len(cfg.SelectOptions) > 0 {
		if b, err := json.Marshal(cfg.SelectOptions); err == nil {
			resp.SelectOptions = string(b)
		}
	}
	return resp
}

func NewServiceSummaryController() *ServiceSummaryController {
	return &ServiceSummaryController{
		service:              service.GetServiceSummaryTemplateFieldService(),
		templateService:      service.GetServiceSummaryTemplateService(),
		summaryRecordService: service.GetTaskCallServiceSummaryService(),
	}
}

// GetServiceSummaryTemplateFields 字段列表分页查询
func (c *ServiceSummaryController) GetServiceSummaryTemplateFields(ctx *gin.Context) {
	var req dto.ServiceSummaryTemplateFieldPageReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		if err2 := ctx.ShouldBindJSON(&req); err2 != nil {
			logger.Errorf(ctx, "GetServiceSummaryTemplateFields 参数错误: %v", err2)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
			return
		}
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	list, total, err := c.service.GetServiceSummaryTemplateFields(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "GetServiceSummaryTemplateFields 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询字段列表失败"))
		return
	}

	respList := make([]serviceSummaryTemplateFieldDetailResp, 0, len(list))
	for i := range list {
		respList = append(respList, buildTemplateFieldDetailResp(&list[i]))
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.PageResp[serviceSummaryTemplateFieldDetailResp]{
		List:     respList,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}))
}

// DeleteServiceSummaryTemplateField 删除字段
func (c *ServiceSummaryController) DeleteServiceSummaryTemplateField(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效ID"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	if err := c.service.DeleteServiceSummaryTemplateField(ctx.Request.Context(), uint(id), updatedBy); err != nil {
		logger.Errorf(ctx, "DeleteServiceSummaryTemplateField 删除失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "删除字段失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// UpdateServiceSummaryTemplateFieldStatus 启用/禁用字段（仅支持 isEnabled）
func (c *ServiceSummaryController) UpdateServiceSummaryTemplateFieldStatus(ctx *gin.Context) {
	var req dto.UpdateServiceSummaryTemplateFieldStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "UpdateServiceSummaryTemplateFieldStatus 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.ID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "id 不能为空"))
		return
	}

	if req.IsEnabled == nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "isEnabled 不能为空"))
		return
	}
	isEnabled := *req.IsEnabled
	if isEnabled != 0 && isEnabled != 1 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "isEnabled 仅支持 0/1"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	if err := c.service.UpdateStatus(ctx.Request.Context(), req.ID, isEnabled, updatedBy); err != nil {
		logger.Errorf(ctx, "UpdateServiceSummaryTemplateFieldStatus 更新失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "更新状态失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// GetServiceSummaryTemplateFieldByID 根据ID查询字段详情
func (c *ServiceSummaryController) GetServiceSummaryTemplateFieldByID(ctx *gin.Context) {
	idStr := strings.TrimSpace(ctx.Param("id"))
	if idStr == "" {
		idStr = strings.TrimSpace(ctx.Query("id"))
	}
	if idStr == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "参数不能为空"))
		return
	}
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "参数非法"))
		return
	}

	item, err := c.service.GetServiceSummaryTemplateFieldByID(ctx.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "字段不存在"))
			return
		}
		logger.Errorf(ctx, "GetServiceSummaryTemplateFieldByID 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询字段详情失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(buildTemplateFieldDetailResp(item)))
}

// CreateServiceSummaryTemplateField 新增字段（POST）
func (c *ServiceSummaryController) CreateServiceSummaryTemplateField(ctx *gin.Context) {
	var req dto.SaveServiceSummaryTemplateFieldReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "CreateServiceSummaryTemplateField 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.ID != 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "新增时不允许传 id"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	item, err := c.service.SaveServiceSummaryTemplateField(ctx.Request.Context(), req, updatedBy)
	if err != nil {
		logger.Errorf(ctx, "CreateServiceSummaryTemplateField 保存失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(buildTemplateFieldDetailResp(item)))
}

// UpdateServiceSummaryTemplateField 更新字段（PUT）
func (c *ServiceSummaryController) UpdateServiceSummaryTemplateField(ctx *gin.Context) {
	var req dto.SaveServiceSummaryTemplateFieldReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "UpdateServiceSummaryTemplateField 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	idStr := strings.TrimSpace(ctx.Param("id"))
	if idStr != "" {
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "路径 id 非法"))
			return
		}
		if req.ID != 0 && req.ID != uint(id) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "路径 id 与请求体 id 不一致"))
			return
		}
		req.ID = uint(id)
	}
	if req.ID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "更新时 id 不能为空"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	item, err := c.service.SaveServiceSummaryTemplateField(ctx.Request.Context(), req, updatedBy)
	if err != nil {
		logger.Errorf(ctx, "UpdateServiceSummaryTemplateField 保存失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(buildTemplateFieldDetailResp(item)))
}

// SaveServiceSummaryTemplate 保存/编辑模板
func (c *ServiceSummaryController) SaveServiceSummaryTemplate(ctx *gin.Context) {
	var req dto.SaveServiceSummaryTemplateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "SaveServiceSummaryTemplate 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	item, err := c.templateService.SaveServiceSummaryTemplate(ctx.Request.Context(), req, updatedBy)
	if err != nil {
		logger.Errorf(ctx, "SaveServiceSummaryTemplate 保存失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(item))
}

// CreateServiceSummaryTemplate 新增模板（POST）
func (c *ServiceSummaryController) CreateServiceSummaryTemplate(ctx *gin.Context) {
	var req dto.SaveServiceSummaryTemplateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "CreateServiceSummaryTemplate 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.ID != 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "新增时不允许传 id"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	item, err := c.templateService.SaveServiceSummaryTemplate(ctx.Request.Context(), req, updatedBy)
	if err != nil {
		logger.Errorf(ctx, "CreateServiceSummaryTemplate 保存失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(item))
}

// UpdateServiceSummaryTemplate 更新模板（PUT）
func (c *ServiceSummaryController) UpdateServiceSummaryTemplate(ctx *gin.Context) {
	var req dto.SaveServiceSummaryTemplateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "UpdateServiceSummaryTemplate 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	idStr := strings.TrimSpace(ctx.Param("id"))
	if idStr != "" {
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "路径 id 非法"))
			return
		}
		if req.ID != 0 && req.ID != uint(id) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "路径 id 与请求体 id 不一致"))
			return
		}
		req.ID = uint(id)
	}
	if req.ID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "更新时 id 不能为空"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	item, err := c.templateService.SaveServiceSummaryTemplate(ctx.Request.Context(), req, updatedBy)
	if err != nil {
		logger.Errorf(ctx, "UpdateServiceSummaryTemplate 保存失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(item))
}

// GetServiceSummaryTemplateByID 根据ID查看模板
func (c *ServiceSummaryController) GetServiceSummaryTemplateByID(ctx *gin.Context) {
	idStr := strings.TrimSpace(ctx.Param("id"))
	if idStr == "" {
		idStr = strings.TrimSpace(ctx.Query("id"))
	}
	if idStr == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "参数不能为空"))
		return
	}
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "参数非法"))
		return
	}

	item, err := c.templateService.GetServiceSummaryTemplateByID(ctx.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "模板不存在"))
			return
		}
		logger.Errorf(ctx, "GetServiceSummaryTemplateByID 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询模板详情失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(item))
}

// GetServiceSummaryTemplateList 模板列表分页（支持模板名称/状态搜索）
func (c *ServiceSummaryController) GetServiceSummaryTemplateList(ctx *gin.Context) {
	var req dto.ServiceSummaryTemplatePageReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		if err2 := ctx.ShouldBindJSON(&req); err2 != nil {
			logger.Errorf(ctx, "GetServiceSummaryTemplateList 参数错误: %v", err2)
			ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
			return
		}
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	list, total, err := c.templateService.GetServiceSummaryTemplatePage(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, "GetServiceSummaryTemplateList 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询模板列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.PageResp[dto.ServiceSummaryTemplateListItem]{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}))
}

// GetServiceSummaryTemplateOptions 查询全部模板ID和名称
func (c *ServiceSummaryController) GetServiceSummaryTemplateOptions(ctx *gin.Context) {
	list, err := c.templateService.GetServiceSummaryTemplateOptions(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, "GetServiceSummaryTemplateOptions 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询模板下拉失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(list))
}

// ChangeServiceSummaryTemplateStatus
func (c *ServiceSummaryController) UpdateServiceSummaryTemplateStatus(ctx *gin.Context) {
	var req dto.UpdateServiceSummaryTemplateStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "ChangeServiceSummaryTemplateStatus 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	if req.ID == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "id 不能为空"))
		return
	}
	if req.IsEnabled == nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "isEnabled 不能为空"))
		return
	}
	if req.IsDeleted != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "该接口仅支持 isEnabled"))
		return
	}
	if *req.IsEnabled != 0 && *req.IsEnabled != 1 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "isEnabled 仅支持 0/1"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	if err := c.templateService.ChangeServiceSummaryTemplateStatus(ctx.Request.Context(), req, updatedBy); err != nil {
		logger.Errorf(ctx, "ChangeServiceSummaryTemplateStatus 更新失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// DeleteServiceSummaryTemplate 删除模板
func (c *ServiceSummaryController) DeleteServiceSummaryTemplate(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效ID"))
		return
	}

	updatedBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		updatedBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	isDeleted := int8(1)
	req := dto.UpdateServiceSummaryTemplateStatusReq{
		ID:        uint(id),
		IsDeleted: &isDeleted,
	}
	if err := c.templateService.ChangeServiceSummaryTemplateStatus(ctx.Request.Context(), req, updatedBy); err != nil {
		logger.Errorf(ctx, "DeleteServiceSummaryTemplate 删除失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
}

// SaveTaskCallServiceSummary 保存一条服务总结（按主通话记录）
func (c *ServiceSummaryController) SaveTaskCallServiceSummary(ctx *gin.Context) {
	var req dto.SaveTaskCallServiceSummaryReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "SaveTaskCallServiceSummary 参数错误: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	submitBy := ""
	if claims, parseErr := utils.ParseClaimsFromGin(ctx); parseErr == nil && claims != nil {
		submitBy = strconv.FormatUint(uint64(claims.UserID), 10)
	}

	resp, err := c.summaryRecordService.SaveTaskCallServiceSummary(ctx.Request.Context(), req, submitBy)
	if err != nil {
		logger.Errorf(ctx, "SaveTaskCallServiceSummary 保存失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}
	service.GetTaskCallService().TryAsyncMarkUserRiskTagBySummary(req)
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetLatestTaskCallServiceSummaryByMainID 按 mainId 查询最新一条服务总结
func (c *ServiceSummaryController) GetLatestTaskCallServiceSummaryByMainID(ctx *gin.Context) {
	mainID := strings.TrimSpace(ctx.Query("mainId"))
	if mainID == "" {
		mainID = strings.TrimSpace(ctx.Param("mainId"))
	}
	if mainID == "" {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "mainId 不能为空"))
		return
	}

	resp, err := c.summaryRecordService.GetLatestTaskCallServiceSummaryByMainID(ctx.Request.Context(), mainID)
	if err != nil {
		if service.IsSummaryNotFound(err) {
			ctx.JSON(http.StatusOK, dto.SuccessResponse(nil))
			return
		}
		logger.Errorf(ctx, "GetLatestTaskCallServiceSummaryByMainID 查询失败: %v", err)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询最新服务总结失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}
