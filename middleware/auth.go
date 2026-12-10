package middleware

import (
	"net/http"

	resthandler "github.com/chihqiang/ten-go/rest/handler"

	"chihqiang/ten-admin/svc"
)

// AuthMiddleware 负责 JWT 认证。
type AuthMiddleware struct {
	secret     string
	prevSecret string
}

// NewAuthMiddleware 创建 JWT 认证中间件。
func NewAuthMiddleware(core *svc.ServiceContext) *AuthMiddleware {
	return &AuthMiddleware{secret: core.Config.JWT.Secret, prevSecret: core.Config.JWT.PrevSecret}
}

// Handle 包装下一个 Handler。
func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return resthandler.NewAuthHandler(resthandler.AuthConfig{
		Secret: m.secret, PrevSecret: m.prevSecret,
	}).Handle(next)
}
