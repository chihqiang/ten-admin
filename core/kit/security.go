package kit

import (
	"encoding/json"
	"strings"
)

// sensitiveJSONKeys 是审计日志中必须脱敏的 JSON 字段。比较时忽略大小写。
var sensitiveJSONKeys = map[string]struct{}{
	"password":      {},
	"oldpassword":   {},
	"newpassword":   {},
	"token":         {},
	"refreshtoken":  {},
	"secret":        {},
	"authorization": {},
}

// RedactSensitiveJSON 把 JSON 中的密码、令牌等敏感字段替换为 "***"。
// 非 JSON 或解析失败时原样返回，避免影响审计内容。
func RedactSensitiveJSON(raw string) string {
	if raw == "" {
		return ""
	}
	var body any
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		return raw
	}
	encoded, err := json.Marshal(redactJSONValue(body))
	if err != nil {
		return raw
	}
	return string(encoded)
}

// redactJSONValue 递归处理嵌套对象与数组，避免 password 放在子对象里逃逸。
func redactJSONValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			if _, sensitive := sensitiveJSONKeys[strings.ToLower(key)]; sensitive {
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
