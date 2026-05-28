//nolint:all
package feishu

import (
	lark "github.com/larksuite/oapi-sdk-go/v3"
)

const (
	appIDForZqh  = "cli_a33c37ee3438500d"
	secretForZqh = "REDACTED_FEISHU_SECRET"
)

const (
	GuZuoYouUserID = "352"
	XiaoYangUserID = "551"
	AYangUserID    = "595"
	ShuYingUserID  = "785"
	LiuSuUserID    = "746"
	ChenQiErUserID = "947"
	WanNingUserID  = "877"
	DaWeiUserID    = "324"
	XinDiUserID    = "598"
)

var (
	clientForZqh *lark.Client
)

func init() {
	clientForZqh = lark.NewClient(appIDForZqh, secretForZqh, lark.WithEnableTokenCache(true))
}
