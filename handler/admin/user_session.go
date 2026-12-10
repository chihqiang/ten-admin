package admin

import (
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/repository/session"
)

// UserSessionHandler 处理后台用户会话管理接口。
type UserSessionHandler struct {
	sessions session.UserSession
}

// NewUserSessionHandler 创建 UserSessionHandler。
func NewUserSessionHandler(sessions session.UserSession) *UserSessionHandler {
	return &UserSessionHandler{sessions: sessions}
}

// List 处理 GET /api/v1/user-sessions。
func (h *UserSessionHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := session.UserListQuery{
		Page:      httpx.QueryInt(r, "page"),
		Size:      httpx.QueryInt(r, "size"),
		Username:  rest.QueryParam(r, "username"),
		IP:        rest.QueryParam(r, "ip"),
		UserAgent: rest.QueryParam(r, "userAgent"),
	}
	if raw := rest.QueryParam(r, "userId"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.UserID = value
	}
	if raw := rest.QueryParam(r, "includeExpired"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.IncludeExpired = value
	}
	result, err := h.sessions.List(ctx, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Revoke 处理 DELETE /api/v1/user-sessions/{id}。
func (h *UserSessionHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sid := rest.PathParam(r, "id")
	if sid == "" {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	if err := h.sessions.RevokeByID(ctx, sid); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// RevokeUser 处理 DELETE /api/v1/user-sessions/user/{userId}。
func (h *UserSessionHandler) RevokeUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raw := rest.PathParam(r, "userId")
	userID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || userID <= 0 {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	if err := h.sessions.RevokeAll(ctx, userID); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
