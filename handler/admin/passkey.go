package admin

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/repository/authz"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// PasskeyHandler 处理 WebAuthn 注册、登录与凭证管理。
type PasskeyHandler struct {
	logic    *logicadmin.PasskeyLogic
	clientIP *httpx.IPResolver
}

// NewPasskeyHandler 创建 PasskeyHandler。
func NewPasskeyHandler(passkeys *logicadmin.PasskeyLogic, resolver *httpx.IPResolver) *PasskeyHandler {
	return &PasskeyHandler{logic: passkeys, clientIP: resolver}
}

// RegisterOptions 处理 POST /api/v1/auth/passkeys/register/options。
func (h *PasskeyHandler) RegisterOptions(w http.ResponseWriter, r *http.Request) {
	uid, ok := authz.UID(r.Context())
	if !ok {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	options, err := h.logic.BeginRegistration(
		r.Context(), uid, req.Password, h.clientIP.ClientIP(r),
	)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, options)
}

type passkeyCredentialRequest struct {
	ChallengeID string          `json:"challengeId"`
	Name        string          `json:"name"`
	Credential  json.RawMessage `json:"credential"`
}

// Register 处理 POST /api/v1/auth/passkeys/register。
func (h *PasskeyHandler) Register(w http.ResponseWriter, r *http.Request) {
	uid, ok := authz.UID(r.Context())
	if !ok {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
		return
	}
	var req passkeyCredentialRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	if len(req.Credential) == 0 {
		_ = rest.ErrorJSONCtx(r.Context(), w, logicadmin.ErrPasskeyVerification)
		return
	}
	passkey, err := h.logic.FinishRegistration(
		r.Context(), uid, req.ChallengeID, req.Name, []byte(req.Credential),
	)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, passkey)
}

// LoginOptions 处理 POST /api/v1/auth/passkeys/login/options。
func (h *PasskeyHandler) LoginOptions(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
	}
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	options, err := h.logic.BeginLogin(r.Context(), req.Username, h.clientIP.ClientIP(r))
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, options)
}

// Login 处理 POST /api/v1/auth/passkeys/login。
func (h *PasskeyHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req passkeyCredentialRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	if len(req.Credential) == 0 {
		_ = rest.ErrorJSONCtx(r.Context(), w, logicadmin.ErrPasskeyVerification)
		return
	}
	result, err := h.logic.FinishLogin(
		r.Context(), req.ChallengeID, []byte(req.Credential),
		logicadmin.LoginMeta{
			IP:        h.clientIP.ClientIP(r),
			UserAgent: r.UserAgent(),
			RequestID: httpx.RequestID(r),
		},
	)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// List 处理 GET /api/v1/auth/passkeys。
func (h *PasskeyHandler) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := authz.UID(r.Context())
	if !ok {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
		return
	}
	list, err := h.logic.List(r.Context(), uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, list)
}

// Delete 处理 DELETE /api/v1/auth/passkeys/{id}。
func (h *PasskeyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	uid, ok := authz.UID(r.Context())
	if !ok {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(rest.PathParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		_ = rest.ErrorJSONCtx(r.Context(), w, logicadmin.ErrPasskeyNotFound)
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	if err := h.logic.Delete(r.Context(), uid, id, req.Password, h.clientIP.ClientIP(r)); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]bool{"ok": true})
}

// ResetAccount 处理 DELETE /api/v1/accounts/{id}/passkeys。
func (h *PasskeyHandler) ResetAccount(w http.ResponseWriter, r *http.Request) {
	operatorID, ok := authz.UID(r.Context())
	if !ok {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
		return
	}
	id, err := strconv.ParseInt(rest.PathParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		_ = rest.ErrorJSONCtx(r.Context(), w, logicadmin.ErrPasskeyNotFound)
		return
	}
	count, err := h.logic.ResetForAccount(r.Context(), operatorID, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]any{"ok": true, "deleted": count})
}
