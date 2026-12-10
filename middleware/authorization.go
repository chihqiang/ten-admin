package middleware

import (
	"context"
	"net/http"

	"github.com/chihqiang/ten-go/core/logger"
	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/svc"
)

type grantKey struct{}

// AuthorizationMiddleware 把当前账号的授权快照加载到上下文。
type AuthorizationMiddleware struct {
	core *svc.ServiceContext
}

// NewAuthorizationMiddleware 创建授权上下文中间件。
func NewAuthorizationMiddleware(core *svc.ServiceContext) *AuthorizationMiddleware {
	return &AuthorizationMiddleware{core: core}
}

// Handle 包装下一个 Handler。
func (m *AuthorizationMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := authz.UID(r.Context())
		if !ok {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		grant, err := m.core.Authz.Grant(r.Context(), uid)
		if err != nil {
			logger.ErrorCtx(r.Context(), "authz: 加载授权失败", logger.Err(err))
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrServerUnavailable)
			return
		}
		ctx := context.WithValue(r.Context(), grantKey{}, grant)
		next(w, r.WithContext(ctx))
	}
}

func grantFromContext(ctx context.Context) (authz.Grant, bool) {
	grant, ok := ctx.Value(grantKey{}).(authz.Grant)
	return grant, ok
}
