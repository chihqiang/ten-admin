package middleware

import (
	"errors"
	"net/http"

	"github.com/chihqiang/ten-go/core/logger"
	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
)

// UserSessionMiddleware 负责 C 端用户会话校验。
type UserSessionMiddleware struct {
	sessions session.UserSession
}

// NewUserSessionMiddleware 创建用户会话中间件。
func NewUserSessionMiddleware(sessions session.UserSession) *UserSessionMiddleware {
	return &UserSessionMiddleware{sessions: sessions}
}

// Handle 包装下一个 Handler。
func (m *UserSessionMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := authz.UID(r.Context())
		if !ok {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		sid, _ := session.SID(r.Context())
		if err := m.sessions.Validate(r.Context(), uid, sid); err != nil {
			if !errors.Is(err, session.ErrInvalidUserSession) {
				logger.ErrorCtx(r.Context(), "session: 校验用户会话失败", logger.Err(err))
				_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrServerUnavailable)
				return
			}
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		next(w, r)
	}
}
