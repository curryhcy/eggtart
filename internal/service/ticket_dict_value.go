package service

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode"
)

var ticketDictKnownPinyin = []struct {
	keyword string
	value   string
}{
	{keyword: "AI问题回访", value: "ai_question_callback"},
	{keyword: "官方来电", value: "official_call"},
	{keyword: "产品咨询", value: "product_question"},
	{keyword: "退款异常", value: "refund_err"},
	{keyword: "退款失败", value: "refund_failed"},
	{keyword: "退款超时", value: "refund_timeout"},
}

func generateTicketDictValue(label string, exists func(string) bool) string {
	base := normalizeTicketDictValue(label)
	if base == "" {
		base = "dict_" + shortSHA1(label)
	}

	candidate := base
	for i := 2; exists != nil && exists(candidate); i++ {
		candidate = fmt.Sprintf("%s_%d", base, i)
	}
	return candidate
}

func normalizeTicketDictValue(label string) string {
	label = strings.TrimSpace(label)
	for _, item := range ticketDictKnownPinyin {
		if strings.Contains(label, item.keyword) {
			return item.value
		}
	}

	var builder strings.Builder
	lastUnderscore := false
	for _, r := range label {
		if r <= unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			builder.WriteRune(unicode.ToLower(r))
			lastUnderscore = false
			continue
		}
		if !lastUnderscore && builder.Len() > 0 {
			builder.WriteByte('_')
			lastUnderscore = true
		}
	}
	return strings.Trim(builder.String(), "_")
}

func shortSHA1(value string) string {
	sum := sha1.Sum([]byte(strings.TrimSpace(value)))
	return hex.EncodeToString(sum[:])[:8]
}
