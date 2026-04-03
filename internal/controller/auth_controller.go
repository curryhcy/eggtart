package controller

import (
	"eggtart-backend/internal/dto"
	"eggtart-backend/internal/service"
	"eggtart-backend/pkg/client/milkteaapi"
	"eggtart-backend/pkg/database"
	"eggtart-backend/pkg/errno"
	"eggtart-backend/pkg/logger"
	"eggtart-backend/pkg/utils"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	userService service.UserService
}

func NewAuthController() *AuthController {
	return &AuthController{
		userService: service.GetUserService(),
	}
}

// Login 用户登录
//
//nolint:maintidx
func (ac *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请求参数错误"))
		return
	}
	reqCtx := ctx.Request.Context()

	// 查找用户
	user, err := ac.userService.FindByUsername(reqCtx, req.Username)
	if err != nil {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户名或密码错误"))
		return
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.Password) {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "用户名或密码错误"))
		return
	}

	// 检查用户状态
	if user.Status != 1 {
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "账号已被禁用"))
		return
	}

	// 登录前：检查是否已通过人脸校验（一次性）
	rdb := database.GetRedis()
	if rdb == nil {
		logger.Errorf(ctx, "redis not initialized")
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "登录服务暂不可用"))
		return
	}
	// verifyKey := faceVerifyRedisKeyPrefix + req.Username
	// val, err := rdb.GetDel(ctx, verifyKey).Result()
	// if err != nil {
	// 	// 只要 key 不存在就拒绝；其他错误按内部错误
	// 	if err == redis.Nil {
	// 		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请先通过人脸校验"))
	// 		return
	// 	}
	// 	logger.Errorf(ctx, "redis getdel failed: %v", err)
	// 	ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "登录服务暂不可用"))
	// 	return
	// }
	// if strings.TrimSpace(val) == "" {
	// 	ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeBadRequest, "请先通过人脸校验"))
	// 	return
	// }

	// 获取权限
	permissions, err := ac.userService.FindPermissionsByUserID(reqCtx, user.ID)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户权限失败"))
		return
	}
	// 获取角色
	roles, err := ac.userService.FindRolesByUserID(reqCtx, user.ID)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取用户角色失败"))
		return
	}
	// 获取部门信息
	department, err := ac.userService.FindDepartmentByID(reqCtx, user.DepartmentID)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "获取部门信息失败"))
		return
	}

	// 生成 token
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "生成Token失败"))
		return
	}
	// 设置redis
	err = rdb.Set(ctx, req.Username, token, 24*time.Hour).Err() //nolint:mnd
	if err != nil {
		logger.Errorf(ctx, err.Error())
		ctx.JSON(http.StatusOK, dto.ErrorResponse(errno.ErrCodeInternal, "生成Token失败"))
		return
	}

	// 返回用户信息（不包含密码）
	userInfo := dto.UserInfo{
		ID:             user.ID,
		Username:       user.Username,
		Nickname:       user.Nickname,
		Email:          user.Email,
		Phone:          user.Phone,
		DepartmentID:   user.DepartmentID,
		Status:         user.Status,
		Permissions:    permissions,
		Roles:          roles,
		DepartmentName: department.Name,
	}

	// 非阻断：主登录成功后再尝试获取第三方登录信息，失败不影响登录接口返回
	email := strings.TrimSpace(user.Email)
	if email != "" {
		thirdClient := milkteaapi.NewClient("", nil)
		loginBody, thirdErr := thirdClient.Login(reqCtx, email)
		if thirdErr != nil {
			logger.Errorf(ctx, "third-party login failed: email=%s err=%v", email, thirdErr)
		} else {
			userInfo.MilkteaInfo = &dto.MilkteaInfo{
				Token:     loginBody.Token,
				LarkState: loginBody.LarkState,
				KefuLevel: loginBody.KefuLevel,
			}
		}
	}

	ctx.JSON(http.StatusOK, dto.SuccessResponse(dto.LoginResponse{
		Token:    token,
		UserInfo: userInfo,
	}))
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
		Phone:          user.Phone,
		DepartmentID:   user.DepartmentID,
		Status:         user.Status,
		Permissions:    permissions,
		Roles:          roles,
		DepartmentName: department.Name,
	}

	// 非阻断：尝试获取第三方登录信息，失败不影响 /me 原返回
	email := strings.TrimSpace(user.Email)
	if email != "" {
		thirdClient := milkteaapi.NewClient("", nil)
		loginBody, thirdErr := thirdClient.Login(reqCtx, email)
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
