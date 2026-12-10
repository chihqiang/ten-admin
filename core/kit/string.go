package kit

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

// TruncateString 按字节截断字符串，避免超出数据库列宽。
func TruncateString(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

// ValidEmail 报告 email 是否是裸地址（不接受 "Name <mail>" 形式）。
func ValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return address.Address == email && strings.Contains(email, "@")
}

// WithinRunes 报告字符串的字符数是否不超过 max。
func WithinRunes(value string, max int) bool {
	return max >= 0 && utf8.RuneCountInString(value) <= max
}
