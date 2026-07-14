package controller

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/model"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/feishu"
	"eggtart-backend/pkg/ipregion"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"github.com/gin-gonic/gin"
)

const loginIPAlertTimeout = 8 * time.Second

type AuthController struct {
	userService              service.UserService
	departmentLoginIPService service.DepartmentLoginIPService
}

type loginUserData struct {
	permissions     []model.Permission
	roles           []model.Role
	department      *model.Department
	clientIP        string
	abnormalLoginIP bool
}

func NewAuthController() *AuthController {
	return &AuthController{
		userService:              service.GetUserService(),
		departmentLoginIPService: service.NewDepartmentLoginIPService(),
	}
}

// Login 用户登录
func (ac *AuthController) Login(ctx *gin.Context) {
	req, ok := bindLoginRequest(ctx)
	if !ok {
		return
	}
	reqCtx := ctx.Request.Context()
	user, ok := ac.authenticateLoginUser(ctx, reqCtx, req)
	if !ok {
		return
	}
	data, ok := ac.loadLoginUserData(ctx, reqCtx, user)
	if !ok {
		return
	}
	token, ok := issueLoginToken(ctx, user, req.Username)
	if !ok {
		return
	}
	if data.abnormalLoginIP {
		notifyAbnormalLoginIP(reqCtx, user, data)
	}
	userInfo := buildLoginUserInfo(user, data)
	attachMilkteaInfo(ctx, reqCtx, user, &userInfo)
	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.LoginResponse{Token: token, UserInfo: userInfo}))
}

func bindLoginRequest(ctx *gin.Context) (dto.LoginRequest, bool) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return dto.LoginRequest{}, false
	}
	return req, true
}

func (ac *AuthController) authenticateLoginUser(
	ctx *gin.Context,
	reqCtx context.Context,
	req dto.LoginRequest,
) (*model.User, bool) {
	user, err := ac.userService.FindByUsername(reqCtx, req.Username)
	if err != nil || !utils.CheckPassword(req.Password, user.Password) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户名或密码错误"))
		return nil, false
	}
	if user.Status != 1 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "账号已被禁用"))
		return nil, false
	}
	return user, true
}

func (ac *AuthController) loadLoginUserData(
	ctx *gin.Context,
	reqCtx context.Context,
	user *model.User,
) (loginUserData, bool) {
	permissions, err := ac.userService.FindPermissionsByUserID(reqCtx, user.ID)
	if err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户权限失败"))
		return loginUserData{}, false
	}
	roles, err := ac.userService.FindRolesByUserID(reqCtx, user.ID)
	if err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户角色失败"))
		return loginUserData{}, false
	}
	department, err := ac.userService.FindDepartmentByID(reqCtx, user.DepartmentID)
	if err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取部门信息失败"))
		return loginUserData{}, false
	}
	clientIP := ctx.ClientIP()
	abnormalLoginIP := ac.isAbnormalLoginIP(ctx, reqCtx, user, clientIP)
	return loginUserData{
		permissions: permissions, roles: roles, department: department,
		clientIP: clientIP, abnormalLoginIP: abnormalLoginIP,
	}, true
}

func (ac *AuthController) isAbnormalLoginIP(
	ctx *gin.Context,
	reqCtx context.Context,
	user *model.User,
	clientIP string,
) bool {
	configured, allowed, err := ac.departmentLoginIPService.IsAllowed(reqCtx, user.DepartmentID, clientIP)
	if err != nil {
		logger.Errorf(ctx, "检查部门登录IP失败，当前登录放行: user_id=%d department_id=%d ip=%s err=%v",
			user.ID, user.DepartmentID, clientIP, err)
		return false
	}
	return configured && !allowed
}

func issueLoginToken(ctx *gin.Context, user *model.User, username string) (string, bool) {
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "生成Token失败"))
		return "", false
	}
	err = database.GetRedis().Set(ctx, username, token, 24*time.Hour).Err() //nolint:mnd
	if err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "生成Token失败"))
		return "", false
	}
	return token, true
}

func notifyAbnormalLoginIP(reqCtx context.Context, user *model.User, data loginUserData) {
	roleNames := make([]string, 0, len(data.roles))
	for _, role := range data.roles {
		roleNames = append(roleNames, role.Name)
	}
	alert := feishu.LoginIPAlert{
		Username: user.Username, AgentName: user.Nickname, IPAddress: data.clientIP,
		DepartmentName: data.department.Name, RoleNames: roleNames,
	}
	go sendLoginIPAlert(reqCtx, user, alert)
}

func sendLoginIPAlert(parent context.Context, user *model.User, alert feishu.LoginIPAlert) {
	baseCtx := context.WithoutCancel(parent)
	lookupCtx, cancelLookup := context.WithTimeout(baseCtx, loginIPAlertTimeout)
	alert.IPAddressLocation = ipregion.GetAddress(lookupCtx, alert.IPAddress)
	cancelLookup()

	recordCtx, cancelRecord := context.WithTimeout(baseCtx, loginIPAlertTimeout)
	if err := service.GetAbnormalLoginIPService().Record(recordCtx, service.AbnormalLoginIPRecord{
		UserID: user.ID, Username: user.Username, AgentName: user.Nickname,
		DepartmentID: user.DepartmentID, DepartmentName: alert.DepartmentName,
		IPAddress: alert.IPAddress, IPAddressLocation: alert.IPAddressLocation,
		RoleNames: alert.RoleNames, LoginAt: time.Now(),
	}); err != nil {
		logger.ErrorfCtxf(recordCtx,
			"异常登录IP落库失败: username=%s ip=%s department_id=%d err=%v",
			user.Username, alert.IPAddress, user.DepartmentID, err)
	}
	cancelRecord()

	alertCtx, cancelAlert := context.WithTimeout(baseCtx, loginIPAlertTimeout)
	defer cancelAlert()
	logger.InfofCtxf(alertCtx,
		"event=abnormal_login_ip username=%s agent_name=%s department_id=%d ip=%s address=%s",
		user.Username, user.Nickname, user.DepartmentID, alert.IPAddress, alert.IPAddressLocation)
	if err := feishu.SendLoginIPAlertToBotChats(alertCtx, alert); err != nil {
		logger.ErrorfCtxf(alertCtx,
			"发送登录IP异常飞书告警失败: username=%s ip=%s address=%s department_id=%d err=%v",
			user.Username, alert.IPAddress, alert.IPAddressLocation, user.DepartmentID, err)
	}
}

func buildLoginUserInfo(user *model.User, data loginUserData) dto.UserInfo {
	return dto.UserInfo{
		ID:             user.ID,
		Username:       user.Username,
		Nickname:       user.Nickname,
		Email:          user.Email,
		Cno:            fmt.Sprintf("%04d", user.ID),
		Phone:          user.Phone,
		DepartmentID:   user.DepartmentID,
		Status:         user.Status,
		Permissions:    data.permissions,
		Roles:          data.roles,
		DepartmentName: data.department.Name,
	}
}

func attachMilkteaInfo(ctx *gin.Context, reqCtx context.Context, user *model.User, userInfo *dto.UserInfo) {
	email := strings.TrimSpace(user.Email)
	if email == "" {
		return
	}
	loginBody, err := utils.GetCachedSupportLoginToken(reqCtx, email)
	if err != nil {
		logger.Errorf(ctx, "third-party login failed: email=%s err=%v", email, err)
		return
	}
	userInfo.MilkteaInfo = &dto.MilkteaInfo{
		Token: loginBody.Token, LarkState: loginBody.LarkState, KefuLevel: loginBody.KefuLevel,
	}
}

// Register 用户注册
func (ac *AuthController) Register(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()

	// 检查用户名是否已存在
	existingUser, _ := ac.userService.FindByUsername(reqCtx, req.Username)
	if existingUser != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户名已存在"))
		return
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "密码加密失败"))
		return
	}

	// 创建用户
	user := dto.UserCreateRequest{
		Username: req.Username,
		Password: hashedPassword,
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Status:   1,
	}

	if err := ac.userService.Create(reqCtx, user); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "注册失败"))
		return
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(map[string]interface{}{
		"username": user.Username,
		"nickname": user.Nickname,
	}))
}

// GetUserInfo 获取当前登录用户信息
func (ac *AuthController) GetUserInfo(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	logger.Infof(ctx, "获取用户信息")
	if !exists {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeUnauthorized, "未登录"))
		return
	}
	reqCtx := ctx.Request.Context()

	user, err := ac.userService.FindByID(reqCtx, userID.(uint)) //nolint:forcetypeassert
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeNotFound, "用户不存在"))
		return
	}
	permissions, err := ac.userService.FindPermissionsByUserID(reqCtx, user.ID)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户权限失败"))
		return
	}
	// 获取角色
	roles, err := ac.userService.FindRolesByUserID(reqCtx, user.ID)
	if err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户角色失败"))
		return
	}
	// 获取部门信息
	department, err := ac.userService.FindDepartmentByID(reqCtx, user.DepartmentID)
	if err != nil {
		logger.Errorf(ctx, "%s", err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取部门信息失败"))
		return
	}

	// 返回用户信息（不包含密码）
	userInfo := dto.UserInfo{
		ID:             user.ID,
		Username:       user.Username,
		Nickname:       user.Nickname,
		Email:          user.Email,
		Cno:            fmt.Sprintf("%04d", user.ID),
		Phone:          user.Phone,
		DepartmentID:   user.DepartmentID,
		Status:         user.Status,
		Permissions:    permissions,
		Roles:          roles,
		DepartmentName: department.Name,
	}

	// 非阻断：尝试获取第三方登录信息（带缓存），失败不影响 /me 原返回
	email := strings.TrimSpace(user.Email)
	if email != "" {
		loginBody, thirdErr := utils.GetCachedSupportLoginToken(reqCtx, email)
		if thirdErr != nil {
			logger.Errorf(ctx, "third-party login failed in /me: email=%s err=%v", email, thirdErr)
		} else {
			userInfo.MilkteaInfo = &dto.MilkteaInfo{
				Token:     loginBody.Token,
				LarkState: loginBody.LarkState,
				KefuLevel: loginBody.KefuLevel,
			}
		}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(userInfo))
}
