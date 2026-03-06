package errno

// 统一业务错误码
const (
	ErrCodeBadRequest = 400 // 参数错误
	ErrCodeNotFound   = 404 // 资源不存在
	ErrCodeInternal   = 500 // 服务内部错误
)
