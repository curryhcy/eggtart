package utils

import (
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"
)

// EncodeEncryptedUsername 将明文用户名编码为“加密后的用户名”（可被 DecodeEncryptedUsername 解码）。
// 使用 base64.RawURLEncoding（URL-safe 且无 padding），适合放在 URL query 里。
func EncodeEncryptedUsername(username string) (string, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return "", fmt.Errorf("empty username")
	}
	if !utf8.ValidString(username) {
		return "", fmt.Errorf("invalid utf8 username")
	}
	return base64.RawURLEncoding.EncodeToString([]byte(username)), nil
}

// DecodeEncryptedUsername 尝试把“加密后的用户名”解码为明文用户名。
// 兼容两种常见前端编码：
// - base64.StdEncoding
// - base64.RawURLEncoding（URL-safe，且无 padding）
//
// 如果解码失败，会返回错误；调用方如需兼容“其实就是明文”，可以在上层做回退。
func DecodeEncryptedUsername(enc string) (string, error) {
	enc = strings.TrimSpace(enc)
	if enc == "" {
		return "", fmt.Errorf("empty encrypted username")
	}

	try := func(b []byte, err error) (string, bool) {
		if err != nil || len(b) == 0 {
			return "", false
		}
		if !utf8.Valid(b) {
			return "", false
		}
		s := strings.TrimSpace(string(b))
		if s == "" {
			return "", false
		}
		return s, true
	}

	if s, ok := try(base64.StdEncoding.DecodeString(enc)); ok {
		return s, nil
	}
	if s, ok := try(base64.RawStdEncoding.DecodeString(enc)); ok {
		return s, nil
	}
	if s, ok := try(base64.RawURLEncoding.DecodeString(enc)); ok {
		return s, nil
	}
	if s, ok := try(base64.URLEncoding.DecodeString(enc)); ok {
		return s, nil
	}

	return "", fmt.Errorf("unsupported encrypted username format")
}

