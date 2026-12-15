package authz

import (
	"context"

	"github.com/chihqiang/ten-go/rest/token"
)

// 令牌主体类型，同时作为 access token 的 aud 取值。
const (
	SubjectTypeAccount = "account"
	SubjectTypeUser    = "user"
)

// JWT 自定义声明名。
const (
	ClaimsUID                = "uid"
	ClaimsUsername           = "username"
	ClaimsRoles              = "roles"
	ClaimsMustChangePassword = "mustChangePassword"
	// ClaimsPasswordExpiresAt 是密码过期时间（Unix 秒）；0 表示未启用过期。
	ClaimsPasswordExpiresAt = "pwdExp"
	// ClaimsSubjectType 标识令牌主体类型：account / user。
	ClaimsSubjectType = "typ"
)

// UID 从认证中间件写入的上下文读取账号 ID。
func UID(ctx context.Context) (int64, bool) {
	value, ok := token.Claim(ctx, ClaimsUID)
	if !ok {
		return 0, false
	}
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}

// PasswordExpiresAt 从认证中间件写入的上下文读取密码过期时间。
func PasswordExpiresAt(ctx context.Context) (int64, bool) {
	value, ok := token.Claim(ctx, ClaimsPasswordExpiresAt)
	if !ok {
		return 0, false
	}
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	default:
		return 0, false
	}
}

// IsUser 判断当前访问令牌是否属于 C 端用户。
func IsUser(ctx context.Context) bool {
	if subjectType, ok := token.Claim(ctx, ClaimsSubjectType); ok {
		return subjectType == SubjectTypeUser
	}
	// 未带 typ 的令牌按后台账号令牌处理：后台令牌始终带 roles claim。
	_, hasRoles := token.Claim(ctx, ClaimsRoles)
	return !hasRoles
}

// Username 从认证中间件写入的上下文读取账号名。
func Username(ctx context.Context) (string, bool) {
	value, ok := token.Claim(ctx, ClaimsUsername)
	if !ok {
		return "", false
	}
	username, ok := value.(string)
	return username, ok && username != ""
}
