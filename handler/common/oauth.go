package common

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/oidc"
	"chihqiang/ten-admin/core/permission"

	"chihqiang/ten-admin/core/repository/authz"
	oauthrepo "chihqiang/ten-admin/core/repository/oauth"
	"chihqiang/ten-admin/core/repository/session"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// OAuthHandler 处理 OAuth2 标准端点。
type OAuthHandler struct {
	logic      *commonlogic.OAuthLogic
	limiter    *kit.Limiter
	ipResolver *httpx.IPResolver
	signer     *oidc.Signer
	// baseURL 是配置的对外访问地址；非空时不再从 Host 推导。
	baseURL string
}

// NewOAuthHandler 创建 OAuthHandler。
func NewOAuthHandler(core *svc.ServiceContext) *OAuthHandler {
	return &OAuthHandler{
		logic: commonlogic.NewOAuthLogic(core), limiter: core.OAuthTokenLimiter,
		ipResolver: core.IPResolver, signer: core.OIDCSigner,
		baseURL: strings.TrimRight(strings.TrimSpace(core.Config.PublicURL), "/"),
	}
}

// Token 处理 POST /oauth/token。
func (h *OAuthHandler) Token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "请求参数无效")
		return
	}
	clientID, secret := r.Form.Get("client_id"), r.Form.Get("client_secret")
	if user, pass, ok := r.BasicAuth(); ok {
		clientID, secret = user, pass
	}
	if h.limiter != nil && h.ipResolver != nil {
		key := "token:" + h.ipResolver.ClientIP(r)
		if clientID != "" {
			key += ":" + clientID
		}
		if !h.limiter.AllowContext(r.Context(), key) {
			h.writeOAuthError(w, http.StatusTooManyRequests, "temporarily_unavailable", "请求过于频繁")
			return
		}
	}
	result, err := h.logic.Exchange(r.Context(), commonlogic.TokenRequest{
		GrantType: r.Form.Get("grant_type"), ClientID: clientID, ClientSecret: secret,
		Code: r.Form.Get("code"), RedirectURI: r.Form.Get("redirect_uri"),
		CodeVerifier: r.Form.Get("code_verifier"), RefreshToken: r.Form.Get("refresh_token"),
	})
	if err != nil {
		h.writeTokenError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	response := map[string]any{
		"access_token": result.AccessToken, "token_type": result.TokenType,
		"expires_in": result.ExpiresIn, "refresh_token": result.RefreshToken, "scope": result.Scope,
	}
	if result.IDToken != "" {
		response["id_token"] = result.IDToken
	}
	h.writeJSON(w, http.StatusOK, response)
}

// ValidateLogout 处理 POST /api/v1/oauth/logout/validate。
func (h *OAuthHandler) ValidateLogout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ClientID              string `json:"clientId"`
		PostLogoutRedirectURI string `json:"postLogoutRedirectUri"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "请求参数无效")
		return
	}
	if err := h.logic.ValidateLogout(r.Context(), req.ClientID, req.PostLogoutRedirectURI); err != nil {
		// 只返回固定描述，避免把数据库等内部错误文本回显给客户端。
		switch {
		case errors.Is(err, commonlogic.ErrInvalidClient):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "客户端无效")
		case errors.Is(err, commonlogic.ErrInvalidRedirectURI):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "回调地址无效")
		default:
			h.writeOAuthError(w, http.StatusInternalServerError, "server_error", "服务器内部错误")
		}
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// Introspect 处理 POST /oauth/introspect。
func (h *OAuthHandler) Introspect(w http.ResponseWriter, r *http.Request) {
	if !h.allowRequest(r, "introspect") {
		h.writeOAuthError(w, http.StatusTooManyRequests, "temporarily_unavailable", "请求过于频繁")
		return
	}
	if err := r.ParseForm(); err != nil {
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "请求参数无效")
		return
	}
	clientID, secret := r.Form.Get("client_id"), r.Form.Get("client_secret")
	if user, pass, ok := r.BasicAuth(); ok {
		clientID, secret = user, pass
	}
	result, err := h.logic.Introspect(r.Context(), r.Form.Get("token"), clientID, secret)
	if err != nil {
		h.writeOAuthError(w, http.StatusUnauthorized, "invalid_client", "客户端认证失败")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	h.writeJSON(w, http.StatusOK, result)
}

// Revoke 处理 POST /oauth/revoke。
func (h *OAuthHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	if !h.allowRequest(r, "revoke") {
		h.writeOAuthError(w, http.StatusTooManyRequests, "temporarily_unavailable", "请求过于频繁")
		return
	}
	if err := r.ParseForm(); err != nil {
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "请求参数无效")
		return
	}
	clientID, secret := r.Form.Get("client_id"), r.Form.Get("client_secret")
	if user, pass, ok := r.BasicAuth(); ok {
		clientID, secret = user, pass
	}
	if err := h.logic.Revoke(r.Context(), r.Form.Get("token"), clientID, secret); err != nil {
		h.writeOAuthError(w, http.StatusUnauthorized, "invalid_client", "客户端认证失败")
		return
	}
	w.WriteHeader(http.StatusOK)
}

// UserInfo 处理 GET /oauth/userinfo。
func (h *OAuthHandler) UserInfo(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token == "" {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		h.writeOAuthError(w, http.StatusUnauthorized, "invalid_token", "缺少访问令牌")
		return
	}
	info, err := h.logic.UserInfo(r.Context(), token)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		h.writeOAuthError(w, http.StatusUnauthorized, "invalid_token", "访问令牌无效")
		return
	}
	payload := map[string]any{
		"sub": info.Subject, "username": info.Username, "nickname": info.Nickname,
		"email": info.Email, "phone": info.Phone,
	}
	h.writeJSON(w, http.StatusOK, payload)
}

// JWKS 处理 GET /.well-known/jwks.json。
func (h *OAuthHandler) JWKS(w http.ResponseWriter, r *http.Request) {
	if h.signer == nil {
		h.writeOAuthError(w, http.StatusNotFound, "not_found", "OIDC 未启用")
		return
	}
	keys, err := h.signer.JWKS()
	if err != nil {
		h.writeOAuthError(w, http.StatusInternalServerError, "server_error", "密钥生成失败")
		return
	}
	h.writeJSON(w, http.StatusOK, keys)
}

// Discovery 处理 GET /.well-known/oauth-authorization-server。
func (h *OAuthHandler) Discovery(w http.ResponseWriter, r *http.Request) {
	base := h.requestBaseURL(r)
	issuer := base
	if h.signer != nil && h.signer.Issuer() != "" {
		issuer = h.signer.Issuer()
	}
	scopes := permission.OAuthAllScopes()
	claims := append([]string{"sub", "iss", "aud", "exp", "iat", "nonce", "sid", "auth_time"}, permission.OAuthAllClaims()...)
	if h.signer == nil {
		filtered := make([]string, 0, len(scopes))
		for _, scope := range scopes {
			if scope != permission.OAuthScopeOpenID {
				filtered = append(filtered, scope)
			}
		}
		scopes = filtered
	}
	metadata := map[string]any{
		"issuer":                                issuer,
		"authorization_endpoint":                base + "/admin/oauth/authorize",
		"token_endpoint":                        base + "/oauth/token",
		"revocation_endpoint":                   base + "/oauth/revoke",
		"introspection_endpoint":                base + "/oauth/introspect",
		"userinfo_endpoint":                     base + "/oauth/userinfo",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post", "none"},
		"scopes_supported":                      scopes,
		"claims_supported":                      claims,
	}
	if h.signer != nil {
		metadata["subject_types_supported"] = []string{"public"}
		metadata["id_token_signing_alg_values_supported"] = []string{"RS256"}
		metadata["end_session_endpoint"] = base + "/admin/oauth/logout"
	}
	h.writeJSON(w, http.StatusOK, metadata)
}

func (h *OAuthHandler) requestBaseURL(r *http.Request) string {
	if h.baseURL != "" {
		return h.baseURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	// 只有来自可信代理的 X-Forwarded-Proto 才采信，避免客户端伪造协议头
	// 污染 OIDC 元数据中的 issuer 与 endpoint。
	if h.ipResolver != nil && h.ipResolver.IsTrustedRemote(r.RemoteAddr) {
		if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); forwarded == "http" || forwarded == "https" {
			scheme = forwarded
		}
	}
	return scheme + "://" + r.Host
}

// writeTokenError 按 RFC 6749 分类映射 /oauth/token 的错误：客户端错误返回
// 明确的 error 码，数据库等内部错误返回 500 server_error，且都不回显内部
// 错误文本，避免泄露实现细节。
func (h *OAuthHandler) writeTokenError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, commonlogic.ErrInvalidClient):
		w.Header().Set("WWW-Authenticate", `Basic realm="oauth"`)
		h.writeOAuthError(w, http.StatusUnauthorized, "invalid_client", "客户端认证失败")
	case errors.Is(err, commonlogic.ErrInvalidGrantType):
		h.writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "不支持的 grant_type")
	case errors.Is(err, commonlogic.ErrInvalidScope):
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_scope", "请求的 scope 无效")
	case errors.Is(err, commonlogic.ErrOIDCUnavailable):
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_scope", "OIDC 未启用")
	case errors.Is(err, commonlogic.ErrPKCERequired):
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "PKCE 校验失败")
	case errors.Is(err, oauthrepo.ErrCodeInvalid),
		errors.Is(err, oauthrepo.ErrTokenInvalid),
		errors.Is(err, oauthrepo.ErrTokenReplay):
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "授权码或刷新令牌无效")
	default:
		h.writeOAuthError(w, http.StatusInternalServerError, "server_error", "服务器内部错误")
	}
}

func (h *OAuthHandler) writeOAuthError(w http.ResponseWriter, status int, code, description string) {
	h.writeJSON(w, status, map[string]string{"error": code, "error_description": description})
}

// allowRequest 按客户端 IP 对 OAuth 端点做限流。
func (h *OAuthHandler) allowRequest(r *http.Request, action string) bool {
	if h.limiter == nil || h.ipResolver == nil {
		return true
	}
	return h.limiter.AllowContext(r.Context(), action+":"+h.ipResolver.ClientIP(r))
}

func (h *OAuthHandler) writeJSON(w http.ResponseWriter, status int, value any) {
	_ = rest.WriteJSON(context.Background(), w, status, value)
}

// Authorize 处理 POST /api/v1/oauth/authorize。
func (h *OAuthHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	if h.limiter != nil && h.ipResolver != nil && !h.limiter.AllowContext(r.Context(), "authorize:"+h.ipResolver.ClientIP(r)) {
		h.writeOAuthError(w, http.StatusTooManyRequests, "temporarily_unavailable", "请求过于频繁")
		return
	}
	var req struct {
		ClientID            string `json:"clientId"`
		RedirectURI         string `json:"redirectUri"`
		ResponseType        string `json:"responseType"`
		Scope               string `json:"scope"`
		State               string `json:"state"`
		CodeChallenge       string `json:"codeChallenge"`
		CodeChallengeMethod string `json:"codeChallengeMethod"`
		Nonce               string `json:"nonce"`
		Consented           bool   `json:"consented"`
		ConsentToken        string `json:"consentToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "请求参数无效")
		return
	}
	uid, ok := authz.UID(r.Context())
	if !ok {
		h.writeOAuthError(w, http.StatusUnauthorized, "invalid_token", "请先登录")
		return
	}
	subjectType := model.OAuthSubjectAccount
	if authz.IsUser(r.Context()) {
		subjectType = model.OAuthSubjectUser
	}
	sid, _ := session.SID(r.Context())
	result, err := h.logic.Authorize(r.Context(), commonlogic.AuthorizeRequest{
		ClientID: req.ClientID, RedirectURI: req.RedirectURI, ResponseType: req.ResponseType,
		Scope: req.Scope, State: req.State, CodeChallenge: req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod, Nonce: req.Nonce, SessionID: sid,
		SubjectType: subjectType, SubjectID: uid, Consented: req.Consented,
		ConsentToken: req.ConsentToken,
	})
	if err != nil {
		if errors.Is(err, commonlogic.ErrConsentRequired) && result != nil {
			h.writeJSON(w, http.StatusOK, map[string]any{
				"consentRequired": true, "clientName": result.Client.Name, "scopes": result.Scopes,
				"consentToken": result.ConsentToken,
			})
			return
		}
		// 已知业务错误返回固定描述，数据库等内部错误返回 server_error，不回显
		// err.Error() 以免泄露实现细节。
		switch {
		case errors.Is(err, commonlogic.ErrInvalidClient):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "客户端无效")
		case errors.Is(err, commonlogic.ErrInvalidRedirectURI):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "回调地址无效")
		case errors.Is(err, commonlogic.ErrInvalidGrantType):
			h.writeOAuthError(w, http.StatusBadRequest, "unsupported_response_type", "response_type 无效")
		case errors.Is(err, commonlogic.ErrInvalidSubject):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "授权主体无效")
		case errors.Is(err, commonlogic.ErrPKCERequired):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_request", "PKCE 校验失败")
		case errors.Is(err, commonlogic.ErrInvalidScope):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_scope", "scope 无效")
		case errors.Is(err, commonlogic.ErrOIDCUnavailable):
			h.writeOAuthError(w, http.StatusBadRequest, "invalid_scope", "OIDC 未启用")
		default:
			h.writeOAuthError(w, http.StatusInternalServerError, "server_error", "服务器内部错误")
		}
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]any{
		"consentRequired": false, "redirectUrl": result.RedirectURL, "scopes": result.Scopes,
	})
}
