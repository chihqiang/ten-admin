package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	adminlogic "chihqiang/ten-admin/logic/admin"
)

// RegionHandler 处理后台行政区划管理接口。
type RegionHandler struct {
	regions *adminlogic.RegionLogic
}

// NewRegionHandler 创建后台 RegionHandler。
func NewRegionHandler(regions *adminlogic.RegionLogic) *RegionHandler {
	return &RegionHandler{regions: regions}
}

// Tree 处理 GET /api/v1/system/regions。
func (h *RegionHandler) Tree(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tree, err := h.regions.Tree(ctx)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, tree)
}

// Get 处理 GET /api/v1/system/regions/{id}。
func (h *RegionHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	region, err := h.regions.Get(ctx, id)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, region)
}

// Create 处理 POST /api/v1/system/regions。
func (h *RegionHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req adminlogic.CreateRegionRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	region, err := h.regions.Create(ctx, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, region)
}

// Update 处理 PUT /api/v1/system/regions/{id}。
func (h *RegionHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req adminlogic.UpdateRegionRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	region, err := h.regions.Update(ctx, id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, region)
}

// Delete 处理 DELETE /api/v1/system/regions/{id}。
func (h *RegionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.regions.Delete(ctx, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
