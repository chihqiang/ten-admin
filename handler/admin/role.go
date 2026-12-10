package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// RoleHandler 处理角色管理接口。
type RoleHandler struct {
	roles *logicadmin.RoleLogic
}

// NewRoleHandler 创建 RoleHandler。
func NewRoleHandler(roles *logicadmin.RoleLogic) *RoleHandler {
	return &RoleHandler{roles: roles}
}

// List 处理 GET /api/v1/roles。
func (h *RoleHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicadmin.ListRolesQuery{
		Page:    httpx.QueryInt(r, "page"),
		Size:    httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"),
	}
	if status, ok := httpx.QueryStatus(r); ok {
		query.Status = &status
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	result, err := h.roles.List(ctx, uid, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Get 处理 GET /api/v1/roles/{id}。
func (h *RoleHandler) Get(w http.ResponseWriter, r *http.Request) {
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
	role, err := h.roles.Get(ctx, uid, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, role)
}

// Create 处理 POST /api/v1/roles。
func (h *RoleHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.CreateRoleRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	role, err := h.roles.Create(ctx, uid, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, role)
}

// Update 处理 PUT /api/v1/roles/{id}。
func (h *RoleHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req logicadmin.UpdateRoleRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	role, err := h.roles.Update(ctx, uid, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, role)
}

// Delete 处理 DELETE /api/v1/roles/{id}。
func (h *RoleHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

	if err := h.roles.Delete(ctx, uid, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// assignMenusRequest 是分配菜单入参。
type assignMenusRequest struct {
	MenuIDs []int64 `json:"menuIds"`
}

// AssignMenus 处理 PUT /api/v1/roles/{id}/menus。
func (h *RoleHandler) AssignMenus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req assignMenusRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.roles.AssignMenus(ctx, uid, id, req.MenuIDs); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// Options 处理 GET /api/v1/roles/options，供账号表单与筛选下拉使用。
func (h *RoleHandler) Options(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	options, err := h.roles.Options(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, options)
}
