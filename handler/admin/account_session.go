package admin

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
)

// ErrSessionNotFound 表示会话不存在或不在操作者的数据范围内。
var ErrSessionNotFound = rest.NewStatusError(http.StatusNotFound, "会话不存在")

// AccountSessionHandler 处理在线会话查询与强制下线。
type AccountSessionHandler struct {
	sessions session.AccountSession
	authz    *authz.Authorizer
}

// NewAccountSessionHandler 创建 AccountSessionHandler。authorizer 用于按数据范围过滤会话。
func NewAccountSessionHandler(sessions session.AccountSession, authorizer *authz.Authorizer) *AccountSessionHandler {
	return &AccountSessionHandler{sessions: sessions, authz: authorizer}
}

// List 处理 GET /api/v1/sessions。
func (h *AccountSessionHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := session.AccountListQuery{
		Page:      httpx.QueryInt(r, "page"),
		Size:      httpx.QueryInt(r, "size"),
		Username:  rest.QueryParam(r, "username"),
		IP:        rest.QueryParam(r, "ip"),
		UserAgent: rest.QueryParam(r, "userAgent"),
	}
	if raw := rest.QueryParam(r, "accountId"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.AccountID = value
	}
	if raw := rest.QueryParam(r, "includeExpired"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.IncludeExpired = value
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	accountIDs, all, err := h.authz.VisibleAccountIDs(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if !all {
		query.RestrictAccounts = true
		query.AccountIDs = accountIDs
	}

	result, err := h.sessions.List(ctx, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Revoke 处理 DELETE /api/v1/sessions/{id}。
func (h *AccountSessionHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sid := rest.PathParam(r, "id")
	if sid == "" {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	operatorID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	// 会话 ID 本身不可枚举，但仍要先查出归属账号，避免持有 session:delete
	// 的低权账号按 ID 直接操作范围外账号的会话。
	found, err := h.sessions.List(ctx, session.AccountListQuery{
		Page: 1, Size: 1, SID: sid, IncludeExpired: true,
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if len(found.List) == 0 {
		_ = rest.ErrorJSONCtx(ctx, w, ErrSessionNotFound)
		return
	}
	if err := h.ensureAccountInScope(ctx, operatorID, found.List[0].AccountID); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.sessions.RevokeByID(ctx, sid); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// RevokeAccount 处理 DELETE /api/v1/sessions/account/{accountId}。
func (h *AccountSessionHandler) RevokeAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	raw := rest.PathParam(r, "accountId")
	targetID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || targetID <= 0 {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	operatorID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.ensureAccountInScope(ctx, operatorID, targetID); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.sessions.RevokeAll(ctx, targetID); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// ensureAccountInScope 校验目标账号位于操作者的数据范围内。不可见时统一
// 返回 404，避免泄露目标账号是否存在。
func (h *AccountSessionHandler) ensureAccountInScope(ctx context.Context, operatorID, targetID int64) error {
	if h.authz == nil {
		return nil
	}
	ids, all, err := h.authz.VisibleAccountIDs(ctx, operatorID)
	if err != nil {
		return err
	}
	if !all && !slices.Contains(ids, targetID) {
		return ErrSessionNotFound
	}
	// 数据范围之外还要校验角色上限：低权限管理员不能强制下线超级管理员。
	if err := h.authz.EnsureCanManageAccount(ctx, operatorID, targetID); err != nil {
		if errors.Is(err, authz.ErrSuperRoleProtected) || errors.Is(err, authz.ErrGrantExceedsOperator) {
			return ErrSessionNotFound
		}
		return err
	}
	return nil
}
