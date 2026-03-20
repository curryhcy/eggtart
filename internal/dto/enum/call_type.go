package enum

// CallType 定义通话类型枚举，对应数据库中的 call_type 值
type CallType int

const (
	CallTypeUnknown  CallType = 0
	CallTypeInbound  CallType = 1 // 呼入
	CallTypeOutbound CallType = 2 // 呼出
)

// String 返回 CallType 的中文描述
func (t CallType) String() string {
	//nolint:exhaustive
	switch t {
	case CallTypeInbound:
		return "呼入"
	case CallTypeOutbound:
		return "呼出"
	default:
		return "未知"
	}
}
