package utils

import (
	"regexp"
	"strings"
)

const (
	idCardLen15       = 15
	idCardLen18       = 18
	idCardBodyLen18   = 17 // 18位身份证前17位用于校验位计算
	idCardChecksumMod = 11
)

var (
	idCard15Pattern = regexp.MustCompile(`^[1-9]\d{14}$`)
	idCard18Pattern = regexp.MustCompile(`^[1-9]\d{5}(18|19|20)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[\dX]$`)
	idCardChecksumWeights = [idCardBodyLen18]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	idCardChecksumChars   = "10X98765432"
)

// CheckIDCard 校验身份证号（15位/18位）
// 返回值: true=合法, false=非法, 附带错误信息
func CheckIDCard(idCard string) (bool, string) {
	idCard = strings.TrimSpace(idCard)
	if idCard == "" {
		return true, ""
	}
	idCard = strings.ToUpper(idCard)

	switch len(idCard) {
	case idCardLen15:
		if !idCard15Pattern.MatchString(idCard) {
			return false, "15位身份证号格式不正确"
		}
		return true, ""
	case idCardLen18:
		if !idCard18Pattern.MatchString(idCard) {
			return false, "18位身份证号格式不正确"
		}
		sum := 0
		for i := 0; i < idCardBodyLen18; i++ {
			sum += int(idCard[i]-'0') * idCardChecksumWeights[i]
		}
		if idCardChecksumChars[sum%idCardChecksumMod] != idCard[idCardBodyLen18] {
			return false, "18位身份证号校验位不正确"
		}
		return true, ""
	default:
		return false, "身份证号长度应为15位或18位"
	}
}
