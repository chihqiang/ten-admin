package middleware

import (
	"errors"
	"net/http"

	"github.com/chihqiang/ten-go/core/logger"
	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
)

// AccountSessionMiddleware 负责后台账号会话校验。
type AccountSessionMiddleware struct {
	sessions session.AccountSession
}

// NewAccountSessionMiddleware 创建后台账号会话中间件。
func NewAccountSessionMiddleware(sessions session.AccountSession) *AccountSessionMiddleware {
	return &AccountSessionMiddleware{sessions: sessions}
}

// Handle 包装下一个 Handler。
func (m *AccountSessionMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := authz.UID(r.Context())
		if !ok {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		sid, _ := session.SID(r.Context())
		if err := m.sessions.Validate(r.Context(), uid, sid); err != nil {
			if !errors.Is(err, session.ErrInvalidAccountSession) {
				logger.ErrorCtx(r.Context(), "session: 校验会话失败", logger.Err(err))
				_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrServerUnavailable)
				return
			}
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		next(w, r)
	}
}
