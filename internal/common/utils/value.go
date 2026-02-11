package utils

// Or 返回第一个非零值，如果 a 为零值则返回 b
func Or[T comparable](a T, b T) T {
	var zero T
	if a != zero {
		return a
	}

	return b
}

// Ternary 根据 condition 返回 first 或 second。
func Ternary[T any](condition bool, first, second T) T {
	if condition {
		return first
	}

	return second
}

// ValOf 返回指针指向的值，nil 时返回类型零值。
func ValOf[T any](value *T) T {
	if value == nil {
		var zero T
		return zero
	}

	return *value
}

// PtrOf 返回 value 的指针。
func PtrOf[T any](value T) *T {
	return &value
}

// Number 为数值类型约束（整型与浮点）。
type Number interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64 | float32 | float64
}

// Integer 为整型约束。
type Integer interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64
}

// IsInRangeWithKB 判断 number 是否在 (min, max] 区间；K 表示开，B 表示闭。
func IsInRangeWithKB[N Number](number, minVal, maxVal N) bool {
	return number > minVal && number <= maxVal
}

// IsInRangeWithKK 判断 number 是否在 (minVal, maxVal) 开区间。
func IsInRangeWithKK[N Number](number, minVal, maxVal N) bool {
	return number > minVal && number < maxVal
}

// IsInRangeWithBK 判断 number 是否在 [minVal, maxVal) 区间。
func IsInRangeWithBK[N Number](number, minVal, maxVal N) bool {
	return number >= minVal && number < maxVal
}

// IsInRangeWithBB 判断 number 是否在 [minVal, maxVal] 闭区间。
func IsInRangeWithBB[N Number](number, minVal, maxVal N) bool {
	return number >= minVal && number <= maxVal
}
