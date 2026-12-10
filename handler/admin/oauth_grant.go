package admin

import (
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	adminlogic "chihqiang/ten-admin/logic/admin"
)

// OAuthGrantHandler 处理后台 OAuth 授权和令牌管理接口。
type OAuthGrantHandler struct {
	logic *adminlogic.OAuthGrantLogic
}

// NewOAuthGrantHandler 创建 OAuthGrantHandler。
func NewOAuthGrantHandler(logic *adminlogic.OAuthGrantLogic) *OAuthGrantHandler {
	return &OAuthGrantHandler{logic: logic}
}

// Consents 处理 GET /api/v1/oauth-consents。
func (h *OAuthGrantHandler) Consents(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	result, err := h.logic.ListConsents(r.Context(), page, size, r.URL.Query().Get("keyword"))
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// RevokeConsent 处理 DELETE /api/v1/oauth-consents/{id}。
func (h *OAuthGrantHandler) RevokeConsent(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(rest.PathParam(r, "id"), 10, 64)
	if err := h.logic.RevokeConsent(r.Context(), id); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]bool{"ok": true})
}

// Tokens 处理 GET /api/v1/oauth-tokens。
func (h *OAuthGrantHandler) Tokens(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	result, err := h.logic.ListTokens(r.Context(), page, size, r.URL.Query().Get("keyword"))
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// RefreshTokens 处理 GET /api/v1/oauth-refresh-tokens。
func (h *OAuthGrantHandler) RefreshTokens(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	result, err := h.logic.ListRefreshTokens(r.Context(), page, size, r.URL.Query().Get("keyword"))
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// RevokeRefreshToken 处理 DELETE /api/v1/oauth-refresh-tokens/{id}。
func (h *OAuthGrantHandler) RevokeRefreshToken(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(rest.PathParam(r, "id"), 10, 64)
	if err := h.logic.RevokeRefreshToken(r.Context(), id); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]bool{"ok": true})
}

// RevokeToken 处理 DELETE /api/v1/oauth-tokens/{id}。
func (h *OAuthGrantHandler) RevokeToken(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(rest.PathParam(r, "id"), 10, 64)
	if err := h.logic.RevokeToken(r.Context(), id); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]bool{"ok": true})
}
