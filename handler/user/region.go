package user

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	userlogic "chihqiang/ten-admin/logic/user"
)

// RegionHandler 处理 C 端行政区划查询。
type RegionHandler struct {
	regions *userlogic.RegionLogic
}

// NewRegionHandler 创建 C 端 RegionHandler。
func NewRegionHandler(regions *userlogic.RegionLogic) *RegionHandler {
	return &RegionHandler{regions: regions}
}

// Children 处理 GET /api/v1/regions?parentCode=0。
func (h *RegionHandler) Children(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := h.regions.Children(ctx, r.URL.Query().Get("parentCode"))
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, rows)
}
