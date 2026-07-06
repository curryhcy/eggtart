package utils

import (
	"crypto/md5"
	"fmt"
)

// MD5String 对字符串进行 MD5 加密并返回小写 32 位十六进制字符串。
func MD5String(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}
