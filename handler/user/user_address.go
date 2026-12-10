package user

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicuser "chihqiang/ten-admin/logic/user"
)

// UserAddressHandler 处理 C 端用户收货地址接口。
type UserAddressHandler struct {
	addresses *logicuser.UserAddressLogic
}

// NewUserAddressHandler 创建 UserAddressHandler。
func NewUserAddressHandler(addresses *logicuser.UserAddressLogic) *UserAddressHandler {
	return &UserAddressHandler{addresses: addresses}
}

// List 处理 GET /api/v1/user/addresses。
func (h *UserAddressHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	rows, err := h.addresses.List(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, rows)
}

// Get 处理 GET /api/v1/user/addresses/{id}。
func (h *UserAddressHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	address, err := h.addresses.Get(ctx, uid, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, address)
}

// Create 处理 POST /api/v1/user/addresses。
func (h *UserAddressHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.CreateUserAddressRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	address, err := h.addresses.Create(ctx, uid, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, address)
}

// Update 处理 PUT /api/v1/user/addresses/{id}。
func (h *UserAddressHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.UpdateUserAddressRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	address, err := h.addresses.Update(ctx, uid, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, address)
}

// Delete 处理 DELETE /api/v1/user/addresses/{id}。
func (h *UserAddressHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.addresses.Delete(ctx, uid, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// SetDefault 处理 PUT /api/v1/user/addresses/{id}/default。
func (h *UserAddressHandler) SetDefault(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.addresses.SetDefault(ctx, uid, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}

// AdminList 处理 GET /api/v1/users/{id}/addresses。
func (h *UserAddressHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := httpx.PathInt(r, "id")
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	rows, err := h.addresses.List(ctx, userID)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, rows)
}

// AdminCreate 处理 POST /api/v1/users/{id}/addresses。
func (h *UserAddressHandler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := httpx.PathInt(r, "id")
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req logicuser.CreateUserAddressRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	address, err := h.addresses.Create(ctx, userID, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, address)
}
