// Package resultcode 定义业务错误码
package resultcode

// ResultCode is the result code of the API.
type ResultCode int

// 成功与公共错误码
const (
	// OK 表示成功
	OK ResultCode = 0
)

// 公共错误码
const (
	InternalError = iota + 10000 // 内部错误
	Unauthorized                 // 未登录，请先登录
	LoginExpire                  // 登录已过期，请重新登录
	InvalidParams                // 参数错误
	TokenChanged
)

var resultCodeStrings = map[ResultCode]string{
	OK:            "操作成功",
	InternalError: "内部错误，稍后再试",
	InvalidParams: "参数错误",
	Unauthorized:  "未登录，请先登录",
	LoginExpire:   "登录已过期，请重新登录",
	TokenChanged:  "TOKEN变更，请重新登录",
}

func (c ResultCode) String() string {
	if str, ok := resultCodeStrings[c]; ok {
		return str
	}

	return "内部错误"
}
