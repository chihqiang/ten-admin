package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// DeptHandler 处理部门管理接口。
type DeptHandler struct {
	depts *logicadmin.DeptLogic
}

// NewDeptHandler 创建 DeptHandler。
func NewDeptHandler(depts *logicadmin.DeptLogic) *DeptHandler {
	return &DeptHandler{depts: depts}
}

// Tree 处理 GET /api/v1/depts。
func (h *DeptHandler) Tree(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	tree, err := h.depts.Tree(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, tree)
}

// Options 处理 GET /api/v1/depts/options，供账号表单与列表筛选下拉使用。
func (h *DeptHandler) Options(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	options, err := h.depts.Options(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, options)
}

// Get 处理 GET /api/v1/depts/{id}。
func (h *DeptHandler) Get(w http.ResponseWriter, r *http.Request) {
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

	dept, err := h.depts.Get(ctx, uid, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, dept)
}

// Create 处理 POST /api/v1/depts。
func (h *DeptHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req logicadmin.CreateDeptRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	dept, err := h.depts.Create(ctx, uid, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, dept)
}

// Update 处理 PUT /api/v1/depts/{id}。
func (h *DeptHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	var req logicadmin.UpdateDeptRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	dept, err := h.depts.Update(ctx, uid, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, dept)
}

// Delete 处理 DELETE /api/v1/depts/{id}。
func (h *DeptHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

	if err := h.depts.Delete(ctx, uid, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
