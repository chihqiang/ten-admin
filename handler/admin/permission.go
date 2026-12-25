package admin

import (
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// PermissionHandler 处理权限目录管理接口。
type PermissionHandler struct {
	permissions *logicadmin.PermissionLogic
}

// NewPermissionHandler 创建 PermissionHandler。
func NewPermissionHandler(permissions *logicadmin.PermissionLogic) *PermissionHandler {
	return &PermissionHandler{permissions: permissions}
}

// List 处理 GET /api/v1/permissions。
func (h *PermissionHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicadmin.ListPermissionsQuery{
		Page:    httpx.QueryInt(r, "page"),
		Size:    httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"),
	}
	if status, ok := httpx.QueryStatus(r); ok {
		query.Status = &status
	}
	if raw := rest.QueryParam(r, "groupId"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value < 0 {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.GroupID = &value
	}
	result, err := h.permissions.List(ctx, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Options 处理 GET /api/v1/permissions/options，供角色配置页选择权限。
func (h *PermissionHandler) Options(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	options, err := h.permissions.Options(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, options)
}

// Groups 处理 GET /api/v1/permissions/groups，返回权限分组列表。
func (h *PermissionHandler) Groups(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	groups, err := h.permissions.Groups(ctx)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, groups)
}

// CreateGroup 处理 POST /api/v1/permissions/groups。
func (h *PermissionHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.SaveGroupRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	group, err := h.permissions.CreateGroup(ctx, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, group)
}

// UpdateGroup 处理 PUT /api/v1/permissions/groups/{id}。
func (h *PermissionHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicadmin.SaveGroupRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	group, err := h.permissions.UpdateGroup(ctx, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, group)
}

// DeleteGroup 处理 DELETE /api/v1/permissions/groups/{id}。
func (h *PermissionHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.permissions.DeleteGroup(ctx, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// Create 处理 POST /api/v1/permissions。
func (h *PermissionHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.CreatePermissionRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	item, err := h.permissions.Create(ctx, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, item)
}

// Update 处理 PUT /api/v1/permissions/{id}。
func (h *PermissionHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicadmin.UpdatePermissionRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	item, err := h.permissions.Update(ctx, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, item)
}

type permissionStatusRequest struct {
	Status *int8 `json:"status"`
}

// SetStatus 处理 PUT /api/v1/permissions/{id}/status。
func (h *PermissionHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req permissionStatusRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if req.Status == nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	item, err := h.permissions.SetStatus(ctx, id, *req.Status)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, item)
}

// Delete 处理 DELETE /api/v1/permissions/{id}。
func (h *PermissionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.permissions.Delete(ctx, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
