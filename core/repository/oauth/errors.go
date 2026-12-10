package oauth

import "errors"

var (
	// ErrClientNotFound 表示 OAuth 客户端不存在。
	ErrClientNotFound = errors.New("oauth: 客户端不存在")
	// ErrCodeInvalid 表示授权码不存在、已使用或已过期。
	ErrCodeInvalid = errors.New("oauth: 授权码无效")
	// ErrTokenInvalid 表示访问令牌或刷新令牌无效。
	ErrTokenInvalid = errors.New("oauth: 令牌无效")
	// ErrTokenReplay 表示刷新令牌被重复使用。
	ErrTokenReplay = errors.New("oauth: 刷新令牌重放")
	// ErrConsentNotFound 表示用户尚未授权该客户端。
	ErrConsentNotFound = errors.New("oauth: 授权记录不存在")
)
