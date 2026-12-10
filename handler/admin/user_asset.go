package admin

import (
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	adminlogic "chihqiang/ten-admin/logic/admin"
)

// UserAssetHandler 处理后台用户资产流水与调账接口。
type UserAssetHandler struct {
	assets *adminlogic.UserAssetLogic
}

// NewUserAssetHandler 创建后台 UserAssetHandler。
func NewUserAssetHandler(assets *adminlogic.UserAssetLogic) *UserAssetHandler {
	return &UserAssetHandler{assets: assets}
}

// Logs 处理 GET /api/v1/users/{id}/asset-logs。
func (h *UserAssetHandler) Logs(w http.ResponseWriter, r *http.Request) {
	userID, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	h.list(w, r, userID)
}

// list 解析通用分页和资产类型参数。
func (h *UserAssetHandler) list(w http.ResponseWriter, r *http.Request, userID int64) {
	ctx := r.Context()
	assetType := int8(0)
	if raw := rest.QueryParam(r, "assetType"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 8)
		if err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		assetType = int8(value)
	}
	result, err := h.assets.ListLogs(ctx, adminlogic.ListAssetLogsQuery{
		Page: httpx.QueryInt(r, "page"), Size: httpx.QueryInt(r, "size"),
		UserID: userID, AssetType: assetType,
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// AdjustAsset 处理 PUT /api/v1/users/{id}/asset。
func (h *UserAssetHandler) AdjustAsset(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	operatorID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	var req adminlogic.AssetAdjustRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	result, err := h.assets.AdjustAsset(ctx, userID, operatorID, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}
