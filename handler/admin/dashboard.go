package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// DashboardHandler 处理仪表盘与系统监控接口。
type DashboardHandler struct {
	dashboard *logicadmin.DashboardLogic
}

// NewDashboardHandler 创建 DashboardHandler。
func NewDashboardHandler(dashboard *logicadmin.DashboardLogic) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard}
}

// Summary 处理 GET /api/v1/dashboard。
func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	summary, err := h.dashboard.Summary(ctx, uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, summary)
}

// System 处理 GET /api/v1/dashboard/system。
func (h *DashboardHandler) System(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_ = rest.OkJSONCtx(ctx, w, h.dashboard.System(ctx))
}
