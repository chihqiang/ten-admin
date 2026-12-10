package admin

import (
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// AccountHandler 处理账号管理接口。
type AccountHandler struct {
	accounts *logicadmin.AccountLogic
}

// NewAccountHandler 创建 AccountHandler。
func NewAccountHandler(accounts *logicadmin.AccountLogic) *AccountHandler {
	return &AccountHandler{accounts: accounts}
}

// List 处理 GET /api/v1/accounts。
func (h *AccountHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicadmin.ListAccountsQuery{
		Page:     httpx.QueryInt(r, "page"),
		Size:     httpx.QueryInt(r, "size"),
		Keyword:  rest.QueryParam(r, "keyword"),
		RoleCode: rest.QueryParam(r, "roleCode"),
	}
	if raw := rest.QueryParam(r, "status"); raw != "" {
		// 只接受 0/1，与角色、任务列表保持一致；其他取值直接 400，
		// 避免非法状态被当成有效过滤条件返回空列表。
		status, ok := httpx.QueryStatus(r)
		if !ok {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.Status = &status
	}
	if raw := rest.QueryParam(r, "deptId"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.DeptID = value
	}
	if raw := rest.QueryParam(r, "includeChildDepts"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.IncludeChildDepts = value
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	result, err := h.accounts.List(ctx, uid, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Get 处理 GET /api/v1/accounts/{id}。
func (h *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	account, err := h.accounts.Get(ctx, uid, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, account)
}

// Create 处理 POST /api/v1/accounts。
func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.CreateAccountRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	account, err := h.accounts.Create(ctx, uid, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, account)
}

// Update 处理 PUT /api/v1/accounts/{id}。
func (h *AccountHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req logicadmin.UpdateAccountRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	account, err := h.accounts.Update(ctx, uid, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, account)
}

// Delete 处理 DELETE /api/v1/accounts/{id}。
func (h *AccountHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	if err := h.accounts.Delete(ctx, uid, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// setStatusRequest 是启用/禁用入参。Status 必须是指针：int8 的零值恰好
// 等于 StatusDisabled，空 body 或字段名拼错会被误当成“禁用”。
type setStatusRequest struct {
	Status *int8 `json:"status"`
}

// SetStatus 处理 PUT /api/v1/accounts/{id}/status。
func (h *AccountHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req setStatusRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if req.Status == nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	if err := h.accounts.SetStatus(ctx, uid, id, *req.Status); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// resetPasswordRequest 是重置密码入参。
type resetPasswordRequest struct {
	Password string `json:"password"`
}

// ResetPassword 处理 PUT /api/v1/accounts/{id}/password。
func (h *AccountHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req resetPasswordRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.accounts.ResetPassword(ctx, uid, id, req.Password); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// assignRolesRequest 是分配角色入参。
type assignRolesRequest struct {
	RoleIDs []int64 `json:"roleIds"`
}

// AssignRoles 处理 PUT /api/v1/accounts/{id}/roles。
func (h *AccountHandler) AssignRoles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req assignRolesRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.accounts.AssignRoles(ctx, uid, id, req.RoleIDs); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
