package middleware

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// UserActiveMiddleware 校验 C 端用户是否仍启用。
type UserActiveMiddleware struct {
	core *svc.ServiceContext
}

// NewUserActiveMiddleware 创建用户状态中间件。
func NewUserActiveMiddleware(core *svc.ServiceContext) *UserActiveMiddleware {
	return &UserActiveMiddleware{core: core}
}

// Handle 包装下一个 Handler。
func (m *UserActiveMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := authz.UID(r.Context())
		if !ok {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		var user model.User
		err := m.core.DB.WithContext(r.Context()).Select("id", "status").First(&user, uid).Error
		if err != nil {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		if user.Status != model.StatusEnabled {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(http.StatusForbidden, "用户已被禁用"))
			return
		}
		next(w, r)
	}
}
