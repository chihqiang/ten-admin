package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"

	adminlogic "chihqiang/ten-admin/logic/admin"
)

// OAuthClientHandler 处理后台 OAuth 客户端管理接口。
type OAuthClientHandler struct {
	logic *adminlogic.OAuthClientLogic
}

// NewOAuthClientHandler 创建 OAuthClientHandler。
func NewOAuthClientHandler(logic *adminlogic.OAuthClientLogic) *OAuthClientHandler {
	return &OAuthClientHandler{logic: logic}
}

// Options 处理 GET /api/v1/oauth-clients/options。
func (h *OAuthClientHandler) Options(w http.ResponseWriter, r *http.Request) {
	_ = rest.OkJSONCtx(r.Context(), w, h.logic.Options(r.URL.Query().Get("subjectType")))
}

// List 处理 GET /api/v1/oauth-clients。
func (h *OAuthClientHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.logic.ListOAuthClients(r.Context(), httpx.QueryInt(r, "page"), httpx.QueryInt(r, "size"))
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, items)
}

// Create 处理 POST /api/v1/oauth-clients。
func (h *OAuthClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req adminlogic.OAuthClientRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	view, secret, err := h.logic.CreateOAuthClient(r.Context(), &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]any{"client": view, "clientSecret": secret})
}

// Update 处理 PUT /api/v1/oauth-clients/{clientId}。
func (h *OAuthClientHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req adminlogic.OAuthClientRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	req.ClientID = rest.PathParam(r, "clientId")
	view, err := h.logic.UpdateOAuthClient(r.Context(), &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, view)
}

// Delete 处理 DELETE /api/v1/oauth-clients/{clientId}。
func (h *OAuthClientHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.logic.DeleteOAuthClient(r.Context(), rest.PathParam(r, "clientId")); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]bool{"ok": true})
}

// RotateSecret 处理 POST /api/v1/oauth-clients/{clientId}/secret。
func (h *OAuthClientHandler) RotateSecret(w http.ResponseWriter, r *http.Request) {
	secret, err := h.logic.RotateOAuthSecret(r.Context(), rest.PathParam(r, "clientId"))
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]string{"clientSecret": secret})
}
