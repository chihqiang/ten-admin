package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
	logicadmin "chihqiang/ten-admin/logic/admin"
	commonlogic "chihqiang/ten-admin/logic/common"
)

// AuthHandler 处理认证相关接口。
type AuthHandler struct {
	auth     *logicadmin.AuthLogic
	clientIP *httpx.IPResolver
	captcha  *commonlogic.CaptchaLogic
}

// NewAuthHandler 创建 AuthHandler。resolver 为 nil 时只使用 TCP 对端地址。
func NewAuthHandler(
	auth *logicadmin.AuthLogic,
	resolver *httpx.IPResolver,
	captcha *commonlogic.CaptchaLogic,
) *AuthHandler {
	return &AuthHandler{auth: auth, clientIP: resolver, captcha: captcha}
}

// Login 处理 POST /api/v1/auth/login。
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.LoginRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if h.captcha != nil && !h.captcha.Verify(ctx, req.CaptchaID, req.CaptchaCode) {
		_ = rest.ErrorJSONCtx(ctx, w, commonlogic.ErrCaptchaInvalid)
		return
	}

	result, err := h.auth.LoginWithMeta(ctx, &req, logicadmin.LoginMeta{
		IP:        h.clientIP.ClientIP(r),
		UserAgent: r.UserAgent(),
		RequestID: httpx.RequestID(r),
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Refresh 处理 POST /api/v1/auth/refresh，轮换刷新令牌并签发新的访问 token。
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.RefreshRequest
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

// LogoutAll 处理 POST /api/v1/auth/logout-all，吊销当前账号的全部会话。
func (h *AuthHandler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.auth.LogoutAll(ctx, uid); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// Logout 处理 POST /api/v1/auth/logout。吊销当前会话后，该 token 立即失效。
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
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

// Profile 处理 GET /api/v1/auth/profile。
func (h *AuthHandler) Profile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := authz.UID(ctx)
	if !ok {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrUnauthorized)
		return
	}

	result, err := h.auth.Profile(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// ChangePassword 处理 PUT /api/v1/auth/password。
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := authz.UID(ctx)
	if !ok {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrUnauthorized)
		return
	}

	var req logicadmin.ChangePasswordRequest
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

// UpdateProfile 处理 PUT /api/v1/auth/profile，只允许修改本人资料字段。
func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, ok := authz.UID(ctx)
	if !ok {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrUnauthorized)
		return
	}

	var req logicadmin.UpdateProfileRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	account, err := h.auth.UpdateProfile(ctx, uid, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, account)
}
