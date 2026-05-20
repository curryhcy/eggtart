package utils

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"eggtart-backend/pkg/client/milkteaapi"

	"github.com/gin-gonic/gin"
)

// ParseTokenFromHeader 从 gin.Context 的 Authorization header 中解析 token 并返回 Claims
// Header 格式要求: "Authorization: Bearer <token>"
//
//nolint:mnd
func ParseTokenFromHeader(c *gin.Context) (*Claims, error) {
	if c == nil {
		return nil, errors.New("missing context")
	}
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return nil, errors.New("missing Authorization header")
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, errors.New("invalid auth header")
	}
	token := parts[1]
	claims, err := ParseToken(token)
	if err != nil {
		return nil, err
	}
	return claims, nil
}

// ParseClaimsFromGin is a convenience wrapper that parses claims from a *gin.Context
func ParseClaimsFromGin(c *gin.Context) (*Claims, error) {
	return ParseTokenFromHeader(c)
}

// ClaimsContextKey context key 类型，避免使用内置 string 类型
type ClaimsContextKey struct{}

// ParseClaimsFromContext 从一般的 context.Context 中解析出 Claims（兼容 *gin.Context 和普通 context）
// 支持的提取来源：
// - 如果 ctx 是 *gin.Context，读取 Authorization header
// - ctx.Value("Authorization"), ctx.Value("authorization"), ctx.Value("token") 中的字符串
// - ctx.Value(ClaimsContextKey{}) 或 ctx.Value("user_claims") 中的 *Claims
// 返回解析后的 Claims 或错误
func ParseClaimsFromContext(ctx context.Context) (*Claims, error) {
	if ctx == nil {
		return nil, errors.New("missing context")
	}
	// if it's actually a *gin.Context, reuse existing parser
	if gc, ok := ctx.(*gin.Context); ok {
		return ParseTokenFromHeader(gc)
	}
	// sometimes middleware stores the *gin.Context under a key
	if v := ctx.Value("gin_ctx"); v != nil {
		if gc, ok := v.(*gin.Context); ok {
			return ParseTokenFromHeader(gc)
		}
	}

	// check if claims already present in context
	if v := ctx.Value(ClaimsContextKey{}); v != nil {
		switch c := v.(type) {
		case *Claims:
			return c, nil
		case Claims:
			return &c, nil
		}
	}
	if v := ctx.Value("user_claims"); v != nil {
		switch c := v.(type) {
		case *Claims:
			return c, nil
		case Claims:
			return &c, nil
		}
	}

	// check for token string in common keys
	keys := []string{"Authorization", "authorization", "authHeader", "token"}
	for _, k := range keys {
		if v := ctx.Value(k); v != nil {
			if s, ok := v.(string); ok && s != "" {
				return parseTokenFromString(s)
			}
		}
	}

	// nothing found
	return nil, errors.New("no auth token or claims found in context")
}

// parseTokenFromString accepts either "Bearer <token>" or raw token and parses claims
//
//nolint:mnd // 包含字符串分割常量
func parseTokenFromString(s string) (*Claims, error) {
	if s == "" {
		return nil, errors.New("empty token string")
	}
	parts := strings.SplitN(s, " ", 2)
	var token string
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		token = parts[1]
	} else {
		token = s
	}
	return ParseToken(token)
}

// GetClaimsFromContext is alias to ParseClaimsFromContext for clarity
func GetClaimsFromContext(ctx context.Context) (*Claims, error) {
	return ParseClaimsFromContext(ctx)
}

// UserProfile 提供座席展示所需的最小用户信息
// 放在 utils 内避免直接依赖具体 service/model，便于复用
// ID/Username/Nickname/Email 足够生成 seatName/seatCode
type UserProfile struct {
	ID       uint
	Username string
	Nickname string
	Email    string
}

// UserLookupFunc 可选的用户查询回调
// 调用方可传入自己的查询逻辑（如 service.GetUserService().GetByID 包装）
type UserLookupFunc func(ctx context.Context, userID uint) (*UserProfile, error)

// ResolveSeatInfoFromContext 统一解析登录座席信息：
// 1) 从上下文解析 claims（token）
// 2) claims 作为默认回退值（seatName=claims.Username, seatCode=claims.UserID）
// 3) 如果提供 lookup，则尝试查询用户并覆盖 seatName/seatCode
func ResolveSeatInfoFromContext(ctx context.Context, lookup UserLookupFunc) (seatName string, seatCode string, claims *Claims, err error) {
	claims, err = GetClaimsFromContext(ctx)
	if err != nil || claims == nil {
		return "", "", nil, err
	}

	// claims 默认回退
	seatName = claims.Username
	seatCode = strconv.Itoa(int(claims.UserID))

	if lookup == nil {
		return seatName, seatCode, claims, nil
	}

	profile, lookupErr := lookup(ctx, claims.UserID)
	if lookupErr != nil || profile == nil {
		// 查询失败时返回 claims 回退值，不中断业务
		return seatName, seatCode, claims, nil //nolint:nilerr
	}

	if profile.Nickname != "" {
		seatName = profile.Nickname
	} else if profile.Username != "" {
		seatName = profile.Username
	} else if profile.Email != "" {
		seatName = profile.Email
	}

	if profile.Username != "" {
		seatCode = profile.Username
	} else if profile.ID != 0 {
		seatCode = strconv.Itoa(int(profile.ID))
	}

	return seatName, seatCode, claims, nil
}

// 兼容旧代码：以下类型别名到公共客户端定义，避免调用方改动
type SupportLoginRequest = milkteaapi.SupportLoginRequest
type SupportLoginResponse = milkteaapi.SupportLoginResponse
type SupportLoginBody = milkteaapi.SupportLoginBody

// GetSupportLoginToken 使用默认地址调用第三方接口并返回登录信息（含 token）
func GetSupportLoginToken(ctx context.Context, agentEmail string) (*SupportLoginBody, error) {
	client := milkteaapi.NewClient("", nil)
	return client.Login(ctx, agentEmail)
}

// GetSupportLoginTokenWithURL 调用指定地址获取第三方登录信息
func GetSupportLoginTokenWithURL(ctx context.Context, endpointURL, agentEmail string) (*SupportLoginBody, error) {
	client := milkteaapi.NewClient("", nil)
	return client.LoginWithURL(ctx, endpointURL, agentEmail)
}

const supportLoginTokenTTL = 12 * time.Hour

func supportLoginCacheKey(email string) string {
	return "support_login_token:" + email
}

// GetCachedSupportLoginToken 带 Redis 缓存的 GetSupportLoginToken。
// 同一个 email 在 TTL 内不会重复调用第三方登录接口。
func GetCachedSupportLoginToken(ctx context.Context, agentEmail string) (*SupportLoginBody, error) {
	key := supportLoginCacheKey(agentEmail)
	return RedisGetOrLoadJSON(ctx, key, supportLoginTokenTTL, func(ctx context.Context) (*SupportLoginBody, error) {
		return GetSupportLoginToken(ctx, agentEmail)
	})
}
