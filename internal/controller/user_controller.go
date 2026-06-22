package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService       service.UserService
	departmentService service.DepartmentService
	roleService       service.RoleService
	clinkService      service.ClinkService
}

const userExportMaxRows = 2000

func NewUserController() *UserController {
	return &UserController{
		userService:       service.GetUserService(),
		departmentService: service.GetDepartmentService(),
		roleService:       service.GetRoleService(),
		clinkService:      service.GetClinkService(),
	}
}

// GetUsers 获取所有用户
// @Summary 获取用户列表
// @Tags 用户管理
// @Produce json
// @Success 200 {object} dto.Response
func (c *UserController) GetUsers(ctx *gin.Context) {
	var pageReq dto.UserRequest
	if err := ctx.ShouldBindQuery(&pageReq); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()
	users, total, err := c.userService.GetAll(reqCtx, pageReq)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户列表失败"))
		return
	}
	for i := range users {
		users[i].Cno = fmt.Sprintf("%04d", users[i].ID)
	}
	var resp = dto.PageResp[dto.UserListItem]{
		List:     users,
		Total:    total,
		Page:     pageReq.PageReq.Page,
		PageSize: pageReq.PageReq.PageSize,
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// ExportUsers 导出用户列表（按筛选条件，最多 2000 条）
func (c *UserController) ExportUsers(ctx *gin.Context) {
	var req dto.UserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	// 导出接口固定不分页，最多导出 2000 条。
	req.PageReq.Page = 1
	req.PageReq.PageSize = userExportMaxRows

	content, err := c.userService.ExportUsersExcel(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "导出用户失败"))
		return
	}

	fileName := fmt.Sprintf("users_%s.xlsx", time.Now().Format("20060102150405"))
	escapedFileName := strings.ReplaceAll(url.QueryEscape(fileName), "+", "%20")
	ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	ctx.Header("Content-Disposition", "attachment; filename*=UTF-8''"+escapedFileName)
	ctx.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", content)
}

// GetUserSimpleList 获取所有账号（简洁版：仅返回id和姓名）
// @Summary 获取账号简洁列表
// @Tags 用户管理
// @Produce json
// @Success 200 {object} dto.Response
// @Router /api/v1/users/simple [get]
func (c *UserController) GetUserSimpleList(ctx *gin.Context) {
	items, err := c.userService.GetSimpleList(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取账号列表失败"))
		return
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(items))
}

// ListSeatLevels 获取去重后的坐席等级集合
func (c *UserController) ListSeatLevels(ctx *gin.Context) {
	seatLevels, err := c.userService.ListSeatLevels(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "查询坐席等级失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(seatLevels))
}

// GetUsersGroupByQno 按 qno 分组查询用户
func (c *UserController) GetUsersGroupByQno(ctx *gin.Context) {
	resp, err := c.userService.GetUsersGroupByQno(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "按qno分组查询用户失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetUserByID 根据ID获取用户
// @Summary 获取用户详情
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} dto.Response
// @Router /api/v1/users/:id [get]
func (c *UserController) GetUserByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的用户ID"))
		return
	}

	reqCtx := ctx.Request.Context()
	user, err := c.userService.GetByID(reqCtx, uint(id))
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "用户不存在"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(user))
}

// CreateUser 创建用户
// @Summary 创建用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param user body dto.User true "用户信息"
// @Success 201 {object} dto.Response
// @Router /api/v1/users [post]
func (c *UserController) CreateUser(ctx *gin.Context) {
	var user dto.UserCreateRequest
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	reqCtx := ctx.Request.Context()
	if err := c.userService.Create(reqCtx, user); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, dto.SuccessResponse(user))
}

// UpdateUser 更新用户
// @Summary 更新用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param user body dto.User true "用户信息"
// @Success 200 {object} dto.Response
// @Router /api/v1/users/:id [put]
func (c *UserController) UpdateUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的用户ID"))
		return
	}

	var user dto.UserUpdateRequest
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, err.Error()))
		return
	}

	user.ID = uint(id)
	reqCtx := ctx.Request.Context()
	if err := c.userService.Update(reqCtx, user); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(user))
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} dto.Response
// @Router /api/v1/users/:id [delete]
func (c *UserController) DeleteUser(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的用户ID"))
		return
	}

	reqCtx := ctx.Request.Context()
	if err := c.userService.Delete(reqCtx, uint(id)); err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse("删除成功"))
}

// ResetPassword 重置用户密码并返回新密码（短信发送预留）
// @Summary 重置用户密码
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} dto.Response
// @Router /api/v1/users/:id/reset-password [post]
func (c *UserController) ResetPassword(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "无效的用户ID"))
		return
	}

	reqCtx := ctx.Request.Context()
	resp, err := c.userService.ResetPassword(reqCtx, uint(id))
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// Search 搜索用户（用于工单分配下拉）
// @Summary 搜索用户
// @Description 不传 role 默认搜索二线客服(secondLineSeat)；role=all 搜索全部；role=其他值按角色编码筛选
// @Tags 用户管理
// @Produce json
// @Param keyword query string false "搜索关键词（用户名/姓名）"
// @Param role query string false "角色编码筛选；all 表示全部；不传默认 secondLineSeat"
// @Param page query int false "页码，默认1"
// @Param pageSize query int false "每页数量，默认20"
// @Success 200 {object} dto.Response{data=dto.PageResp[dto.UserSearchItem]} "成功响应"
// @Success 200 {object} dto.Response "成功响应示例: {\"code\":200,\"message\":\"success\",\"data\":{\"list\":[{\"id\":1,\"username\":\"zhangsan\",\"nickname\":\"张三\",\"phone\":\"13800138001\"}],\"total\":1,\"page\":1,\"pageSize\":20}}"
// @Router /api/v1/users/search [get]
//
//nolint:lll
func (c *UserController) Search(ctx *gin.Context) {
	var req dto.UserSearchReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	reqCtx := ctx.Request.Context()
	resp, err := c.userService.Search(reqCtx, req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "搜索用户失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// SearchSeats 搜索坐席（姓名、部门筛选，返回未完结工单数）
// @Summary 搜索坐席
// @Description 按姓名、部门搜索坐席，返回姓名及当前未完结工单数量；不传 role 默认二线客服(secondLineSeat)
// @Tags 用户管理
// @Produce json
// @Param name query string false "姓名（模糊匹配）"
// @Param departmentIds query []int false "部门ID列表（含子部门），支持多选" collectionFormat(multi)
// @Param role query string false "角色编码筛选；all 表示全部；不传默认 secondLineSeat"
// @Param page query int false "页码，默认1"
// @Param pageSize query int false "每页数量，默认20"
// @Success 200 {object} dto.Response{data=dto.PageResp[dto.SeatSearchItem]}
// @Router /api/v1/users/searchSeats [get]
func (c *UserController) SearchSeats(ctx *gin.Context) {
	var req dto.SeatSearchReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	reqCtx := ctx.Request.Context()
	resp, err := c.userService.SearchSeats(reqCtx, req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "搜索坐席失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// BatchImportUsers 批量导入用户
// @Summary 批量导入用户(Excel)
// @Tags 用户管理
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Excel文件"
// @Success 200 {object} dto.Response{data=dto.UserBatchImportResponse}
// @Router /api/v1/users/batch-import [post]
func (c *UserController) BatchImportUsers(ctx *gin.Context) {
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请上传文件"))
		return
	}
	defer func() { _ = file.Close() }()

	const maxFileSize = 20 * 1024 * 1024
	if header.Size > maxFileSize {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "文件大小不能超过20MB"))
		return
	}

	reqCtx := ctx.Request.Context()
	resp, svcErr := c.userService.BatchImportFromExcel(reqCtx, file)
	if svcErr != nil {
		logger.Errorf(ctx, "BatchImportUsers error: %v", svcErr)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, svcErr.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// BatchImportSeatLevel 批量导入坐席等级（Excel: 姓名, 等级）。
func (c *UserController) BatchImportSeatLevel(ctx *gin.Context) {
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请上传文件"))
		return
	}
	defer func() { _ = file.Close() }()

	const maxFileSize = 20 * 1024 * 1024
	if header.Size > maxFileSize {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "文件大小不能超过20MB"))
		return
	}

	resp, svcErr := c.userService.BatchUpdateSeatLevelFromExcel(ctx.Request.Context(), file)
	if svcErr != nil {
		logger.Errorf(ctx, "BatchImportSeatLevel error: %v", svcErr)
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, svcErr.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetUsersGroupByDepartment 按部门分组查询用户
func (c *UserController) GetUsersGroupByDepartment(ctx *gin.Context) {
	var req dto.UserGroupByDepartmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	userIDValue, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	userID, ok := userIDValue.(uint)
	if !ok {
		logger.Errorf(ctx, "invalid user_id type in context")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	req.CurrentUserID = userID

	resp, err := c.userService.GetUsersGroupByDepartment(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "按部门分组查询用户失败"))
		return
	}

	for gi := range resp.List {
		for ui := range resp.List[gi].Users {
			resp.List[gi].Users[ui].Cno = fmt.Sprintf("%04d", resp.List[gi].Users[ui].ID)
		}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetUsersByDepartment 按部门范围聚合查询用户（不分组）
func (c *UserController) GetUsersByDepartment(ctx *gin.Context) {
	var req dto.UserGroupByDepartmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	userIDValue, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	userID, ok := userIDValue.(uint)
	if !ok {
		logger.Errorf(ctx, "invalid user_id type in context")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	req.CurrentUserID = userID

	resp, err := c.userService.GetUsersByDepartment(ctx.Request.Context(), req)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "按部门查询用户失败"))
		return
	}
	for i := range resp.List {
		resp.List[i].Cno = fmt.Sprintf("%04d", resp.List[i].ID)
	}
	ctx.JSON(http.StatusOK, dto.SuccessResponse(resp))
}

// GetDepartmentsForUsers 获取全部部门（用户侧使用）
// @Summary 获取全部部门
// @Tags 用户管理
// @Produce json
// @Success 200 {object} dto.Response
// @Router /api/v1/users/departments [get]
func (c *UserController) GetDepartmentsForUsers(ctx *gin.Context) {
	userIDValue, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		logger.Errorf(ctx, "invalid user_id type in context")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}

	currentUser, err := c.userService.FindByID(ctx.Request.Context(), userID)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "用户不存在"))
		return
	}
	if currentUser.DepartmentID == 0 {
		ctx.JSON(http.StatusOK, dto.SuccessResponse([]dto.DepartmentResponse{}))
		return
	}

	departments, err := c.departmentService.FindAll(ctx.Request.Context())
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取部门列表失败"))
		return
	}

	filtered := findDepartmentSubTree(departments, currentUser.DepartmentID)
	ctx.JSON(http.StatusOK, dto.SuccessResponse(filtered))
}

// GetMySeatLevel 获取当前登录用户的坐席等级
func (c *UserController) GetMySeatLevel(ctx *gin.Context) {
	userIDValue, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		logger.Errorf(ctx, "invalid user_id type in context")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}

	user, err := c.userService.FindByID(ctx.Request.Context(), userID)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "用户不存在"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(gin.H{"seat_level": user.SeatLevel}))
}

func findDepartmentSubTree(departments []dto.DepartmentResponse, departmentID uint) []dto.DepartmentResponse {
	for _, department := range departments {
		if department.ID == departmentID {
			return []dto.DepartmentResponse{department}
		}
		if len(department.Children) == 0 {
			continue
		}
		if childTree := findDepartmentSubTree(department.Children, departmentID); len(childTree) > 0 {
			return childTree
		}
	}
	return []dto.DepartmentResponse{}
}

// ToggleTeamLeader 切换班组长状态
// @Summary 切换班组长状态
// @Tags 用户管理
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} dto.Response
func (c *UserController) ToggleTeamLeader(ctx *gin.Context) {
	userID := ctx.Param("id")
	var req dto.ToggleTeamLeaderRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}

	id, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户ID格式错误"))
		return
	}

	reqCtx := ctx.Request.Context()
	if err := c.userService.ToggleTeamLeader(reqCtx, uint(id), *req.IsTeamLeader); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse("班组长状态切换成功"))
}
