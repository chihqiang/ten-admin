package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

var (
	// ErrCaptchaInvalid 表示验证码错误或已过期。
	ErrCaptchaInvalid = rest.NewStatusError(http.StatusBadRequest, "验证码错误或已过期")
	// ErrCaptchaDisabled 表示验证码未启用。
	ErrCaptchaDisabled = rest.NewStatusError(http.StatusNotFound, "验证码未启用")
	// ErrCaptchaRateLimited 表示验证码生成请求过于频繁。
	ErrCaptchaRateLimited = rest.NewStatusError(http.StatusTooManyRequests, "验证码请求过于频繁，请稍后再试")
)

// AuthHandler 处理认证相关接口。
type AuthHandler struct {
	auth           *logicadmin.AuthLogic
	clientIP       *httpx.IPResolver
	captcha        *kit.CaptchaService
	captchaEnabled bool
}

// NewAuthHandler 创建 AuthHandler。resolver 为 nil 时只使用 TCP 对端地址。
func NewAuthHandler(
	auth *logicadmin.AuthLogic,
	resolver *httpx.IPResolver,
	captchaService *kit.CaptchaService,
	captchaEnabled bool,
) *AuthHandler {
	return &AuthHandler{
		auth: auth, clientIP: resolver, captcha: captchaService,
		captchaEnabled: captchaEnabled,
	}
}

// Login 处理 POST /api/v1/auth/login。
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.LoginRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if h.captchaEnabled {
		if h.captcha == nil || !h.captcha.Verify(ctx, req.CaptchaID, req.CaptchaCode) {
			_ = rest.ErrorJSONCtx(ctx, w, ErrCaptchaInvalid)
			return
		}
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

// Captcha 处理 GET /api/v1/auth/captcha，生成登录验证码。
func (h *AuthHandler) Captcha(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !h.captchaEnabled || h.captcha == nil {
		_ = rest.ErrorJSONCtx(ctx, w, ErrCaptchaDisabled)
		return
	}
	if !h.auth.AllowCaptcha(ctx, h.clientIP.ClientIP(r)) {
		_ = rest.ErrorJSONCtx(ctx, w, ErrCaptchaRateLimited)
		return
	}
	challenge, err := h.captcha.Generate(ctx)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, challenge)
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
