package middleware

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/svc"
)

// PermissionMiddleware 校验权限码。
type PermissionMiddleware struct {
	core *svc.ServiceContext
	code string
}

// NewPermissionMiddleware 创建权限中间件。
func NewPermissionMiddleware(core *svc.ServiceContext, code string) *PermissionMiddleware {
	return &PermissionMiddleware{core: core, code: code}
}

// Handle 包装下一个 Handler。
func (m *PermissionMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		grant, ok := grantFromContext(r.Context())
		if !ok {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		allowed := grant.HasRole(m.core.Authz.SuperRoles()) || grant.Contains(m.code)
		if !allowed {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrForbidden)
			return
		}
		next(w, r)
	}
}
