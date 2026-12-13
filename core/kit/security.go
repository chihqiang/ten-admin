package kit

import (
	"encoding/json"
	"strings"
)

// sensitiveJSONKeys 是审计日志中必须脱敏的 JSON 字段（已去掉下划线和连字符）。
// 比较时同时做大小写归一并忽略 `_`/`-`，覆盖 camelCase、snake_case、kebab-case。
var sensitiveJSONKeys = map[string]struct{}{
	"password":      {},
	"oldpassword":   {},
	"newpassword":   {},
	"token":         {},
	"refreshtoken":  {},
	"accesstoken":   {},
	"idtoken":       {},
	"secret":        {},
	"clientsecret":  {},
	"authorization": {},
	"codeverifier":  {},
	"credential":    {},
	"privatekey":    {},
	"apikey":        {},
}

// RedactSensitiveJSON 把 JSON 中的密码、令牌等敏感字段替换为 "***"。
// 解析失败时返回空字符串：无法保证脱敏的内容不应原样写入审计日志。
func RedactSensitiveJSON(raw string) string {
	if raw == "" {
		return ""
	}
	var body any
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		return ""
	}
	encoded, err := json.Marshal(redactJSONValue(body))
	if err != nil {
		return ""
	}
	return string(encoded)
}

// redactJSONValue 递归处理嵌套对象与数组，避免 password 放在子对象里逃逸。
func redactJSONValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			if sensitiveJSONKey(key) {
				typed[key] = "***"
				continue
			}
			typed[key] = redactJSONValue(item)
		}
		return typed
	case []any:
		for i := range typed {
			typed[i] = redactJSONValue(typed[i])
		}
		return typed
	default:
		return value
	}
}

// sensitiveJSONKey 归一化字段名后判断是否属于敏感字段。
func sensitiveJSONKey(key string) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	normalized = strings.NewReplacer("_", "", "-", "").Replace(normalized)
	_, ok := sensitiveJSONKeys[normalized]
	return ok
}

// MaskSecret 只保留前后少量字符，用于日志或后台展示中的令牌/摘要脱敏。
// 长度不足时完全隐藏，避免短值被推断。
func MaskSecret(value string) string {
	if len(value) <= 12 {
		return "***"
	}
	return value[:8] + "..." + value[len(value)-4:]
}
