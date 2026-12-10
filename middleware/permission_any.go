package middleware

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/svc"
)

// PermissionAnyMiddleware 满足任意一个权限码即可通过。
type PermissionAnyMiddleware struct {
	core  *svc.ServiceContext
	codes []string
}

// NewPermissionAnyMiddleware 创建任意权限码中间件。
func NewPermissionAnyMiddleware(core *svc.ServiceContext, codes ...string) *PermissionAnyMiddleware {
	return &PermissionAnyMiddleware{core: core, codes: codes}
}

// Handle 包装下一个 Handler。
func (m *PermissionAnyMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		grant, ok := grantFromContext(r.Context())
		if !ok {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		if grant.HasRole(m.core.Authz.SuperRoles()) {
			next(w, r)
			return
		}
		for _, code := range m.codes {
			if grant.Contains(code) {
				next(w, r)
				return
			}
		}
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrForbidden)
	}
}
