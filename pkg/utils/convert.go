package utils

// BoolToInt 将 bool 转换为 int：true -> 1，false -> 0
func BoolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
