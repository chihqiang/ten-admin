package middleware

import (
	"net/http"
	"time"

	"github.com/chihqiang/ten-go/rest"
	"github.com/chihqiang/ten-go/rest/token"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/svc"
)

// PasswordMiddleware 校验密码是否已过期。
type PasswordMiddleware struct {
	expireDays int
}

// NewPasswordMiddleware 创建密码过期中间件。
func NewPasswordMiddleware(core *svc.ServiceContext) *PasswordMiddleware {
	return &PasswordMiddleware{expireDays: core.Config.Security.Password.ExpireDays}
}

// Handle 包装下一个 Handler。
func (m *PasswordMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if value, ok := token.Claim(r.Context(), authz.ClaimsMustChangePassword); ok {
			if mustChange, _ := value.(bool); mustChange {
				_ = rest.ErrorJSONCtx(r.Context(), w, authz.ErrPasswordChangeRequired)
				return
			}
		}
		if m.expireDays <= 0 {
			next(w, r)
			return
		}
		expiresAt, ok := authz.PasswordExpiresAt(r.Context())
		if !ok || expiresAt <= 0 || time.Now().Unix() >= expiresAt {
			_ = rest.ErrorJSONCtx(r.Context(), w, authz.ErrPasswordChangeRequired)
			return
		}
		next(w, r)
	}
}
