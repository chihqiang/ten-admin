package user

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/session"
	logicuser "chihqiang/ten-admin/logic/user"
	"chihqiang/ten-admin/svc"
)

// UserAuthHandler 处理 C 端用户认证接口。
type UserAuthHandler struct {
	auth           *logicuser.UserAuthLogic
	clientIP       *httpx.IPResolver
	captcha        *kit.CaptchaService
	captchaEnabled bool
}

// NewUserAuthHandler 创建 UserAuthHandler。
func NewUserAuthHandler(auth *logicuser.UserAuthLogic, core *svc.ServiceContext) *UserAuthHandler {
	return &UserAuthHandler{
		auth: auth, clientIP: core.IPResolver, captcha: core.Captcha,
		captchaEnabled: core.Config.Security.Captcha.Enabled,
	}
}

// Captcha 处理 GET /api/v1/user/auth/captcha。
func (h *UserAuthHandler) Captcha(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !h.captchaEnabled || h.captcha == nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusNotFound, "验证码未启用"))
		return
	}
	challenge, err := h.captcha.Generate(ctx)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, challenge)
}

// Login 处理 POST /api/v1/user/auth/login。
func (h *UserAuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicuser.UserLoginRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if h.captchaEnabled {
		if h.captcha == nil || !h.captcha.Verify(ctx, req.CaptchaID, req.CaptchaCode) {
			_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadRequest, "验证码错误或已过期"))
			return
		}
	}
	result, err := h.auth.Login(ctx, &req, logicuser.UserLoginMeta{
		IP: h.clientIP.ClientIP(r), UserAgent: r.UserAgent(),
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Register 处理 POST /api/v1/user/auth/register。
func (h *UserAuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicuser.UserRegisterRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if h.captchaEnabled {
		if h.captcha == nil || !h.captcha.Verify(ctx, req.CaptchaID, req.CaptchaCode) {
			_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadRequest, "验证码错误或已过期"))
			return
		}
	}
	user, err := h.auth.Register(ctx, &req, logicuser.UserLoginMeta{
		IP: h.clientIP.ClientIP(r), UserAgent: r.UserAgent(),
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, user)
}

// Refresh 处理 POST /api/v1/user/auth/refresh。
func (h *UserAuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicuser.RefreshRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	result, err := h.auth.Refresh(ctx, req.RefreshToken, h.clientIP.ClientIP(r))
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Logout 处理 POST /api/v1/user/auth/logout。
func (h *UserAuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	sid, _ := session.SID(ctx)
	if err := h.auth.Logout(ctx, uid, sid); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// Sessions 处理 GET /api/v1/user/sessions。
func (h *UserAuthHandler) Sessions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	items, err := h.auth.Sessions(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	current, _ := session.SID(ctx)
	type sessionItem struct {
		session.UserItem
		Current bool `json:"current"`
	}
	result := make([]sessionItem, 0, len(items))
	for _, item := range items {
		result = append(result, sessionItem{UserItem: item, Current: item.ID == current})
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// RevokeSession 处理 DELETE /api/v1/user/sessions/{id}。
func (h *UserAuthHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.auth.RevokeSession(ctx, uid, r.PathValue("id")); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// DeleteAccount 处理 DELETE /api/v1/user/auth/account。
func (h *UserAuthHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.DeleteUserAccountRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.auth.DeleteAccount(ctx, uid, req.Password); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// Profile 处理 GET /api/v1/user/auth/profile。
func (h *UserAuthHandler) Profile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	user, err := h.auth.Profile(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, user)
}

// UpdateProfile 处理 PUT /api/v1/user/auth/profile。
func (h *UserAuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.UpdateUserProfileRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	user, err := h.auth.UpdateProfile(ctx, uid, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, user)
}

// ChangePassword 处理 PUT /api/v1/user/auth/password。
func (h *UserAuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.ChangeUserPasswordRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.auth.ChangePassword(ctx, uid, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
