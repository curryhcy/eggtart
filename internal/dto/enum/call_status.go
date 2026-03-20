package enum

// CallStatus 定义通话状态枚举，对应数据库中的 call_status 值
type CallStatus int

const (
	CallStatusUnknown      CallStatus = 0
	CallStatusNotConnected CallStatus = 1 // 未接通
	CallStatusConnected    CallStatus = 2 // 已接通
	CallStatusInCall       CallStatus = 3 // 通话中
	CallStatusHungUp       CallStatus = 4 // 已挂断
)

// String 返回 CallStatus 的中文描述
func (s CallStatus) String() string {
	//nolint:exhaustive
	switch s {
	case CallStatusNotConnected:
		return "未接通"
	case CallStatusConnected:
		return "已接通"
	case CallStatusInCall:
		return "通话中"
	case CallStatusHungUp:
		return "已挂断"
	default:
		return "未知"
	}
}
