package admin

import (
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicuser "chihqiang/ten-admin/logic/user"
)

// UserHandler 处理用户与用户组管理接口。
type UserHandler struct {
	users *logicuser.UserLogic
}

// NewUserHandler 创建 UserHandler。
func NewUserHandler(users *logicuser.UserLogic) *UserHandler {
	return &UserHandler{users: users}
}

// List 处理 GET /api/v1/users。
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicuser.ListUsersQuery{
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
		query.GroupID = value
	}
	result, err := h.users.List(ctx, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Get 处理 GET /api/v1/users/{id}。
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	user, err := h.users.Get(ctx, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, user)
}

// Create 处理 POST /api/v1/users。
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicuser.CreateUserRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	user, err := h.users.Create(ctx, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, user)
}

// Update 处理 PUT /api/v1/users/{id}。
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.UpdateUserRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	user, err := h.users.Update(ctx, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, user)
}

// Delete 处理 DELETE /api/v1/users/{id}。
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.users.Delete(ctx, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// SetStatus 处理 PUT /api/v1/users/{id}/status。
func (h *UserHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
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
	if err := h.users.SetStatus(ctx, id, *req.Status); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// ResetPassword 处理 PUT /api/v1/users/{id}/password。
func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req resetPasswordRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.users.ResetPassword(ctx, id, req.Password); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// ListGroups 处理 GET /api/v1/user-groups。
func (h *UserHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicuser.ListUserGroupsQuery{
		Page:    httpx.QueryInt(r, "page"),
		Size:    httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"),
	}
	if status, ok := httpx.QueryStatus(r); ok {
		query.Status = &status
	}
	result, err := h.users.ListGroups(ctx, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// GroupOptions 处理 GET /api/v1/user-groups/options。
func (h *UserHandler) GroupOptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	groups, err := h.users.GroupOptions(ctx)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, groups)
}

// GetGroup 处理 GET /api/v1/user-groups/{id}。
func (h *UserHandler) GetGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	group, err := h.users.GetGroup(ctx, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, group)
}

// CreateGroup 处理 POST /api/v1/user-groups。
func (h *UserHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicuser.CreateUserGroupRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	group, err := h.users.CreateGroup(ctx, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, group)
}

// UpdateGroup 处理 PUT /api/v1/user-groups/{id}。
func (h *UserHandler) UpdateGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.UpdateUserGroupRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	group, err := h.users.UpdateGroup(ctx, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, group)
}

// DeleteGroup 处理 DELETE /api/v1/user-groups/{id}。
func (h *UserHandler) DeleteGroup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.users.DeleteGroup(ctx, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
