package middleware

import (
	"net/http"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/svc"
)

// PrincipalMiddleware 根据 token 类型选择后台账号或 C 端用户校验。
type PrincipalMiddleware struct {
	core *svc.ServiceContext
}

// NewPrincipalMiddleware 创建 Principal 中间件。
func NewPrincipalMiddleware(core *svc.ServiceContext) *PrincipalMiddleware {
	return &PrincipalMiddleware{core: core}
}

// Handle 包装下一个 Handler。
func (m *PrincipalMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chain := AccountAuthenticatedMiddlewares(m.core)
		if authz.IsUser(r.Context()) {
			chain = UserAuthenticatedMiddlewares(m.core)
		}
		handler := next
		for i := len(chain) - 1; i >= 0; i-- {
			handler = chain[i](handler)
		}
		handler(w, r)
	}
}
