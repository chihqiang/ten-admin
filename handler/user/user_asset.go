package user

import (
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	userlogic "chihqiang/ten-admin/logic/user"
)

// UserAssetHandler 处理 C 端用户资产流水接口。
type UserAssetHandler struct {
	assets *userlogic.UserAssetLogic
}

// NewUserAssetHandler 创建用户 UserAssetHandler。
func NewUserAssetHandler(assets *userlogic.UserAssetLogic) *UserAssetHandler {
	return &UserAssetHandler{assets: assets}
}

// MyLogs 处理 GET /api/v1/user/assets/logs，只查询当前登录用户。
func (h *UserAssetHandler) MyLogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	assetType := int8(0)
	if raw := rest.QueryParam(r, "assetType"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 8)
		if err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		assetType = int8(value)
	}
	result, err := h.assets.ListLogs(ctx, userID, userlogic.ListAssetLogsQuery{
		Page: httpx.QueryInt(r, "page"), Size: httpx.QueryInt(r, "size"),
		AssetType: assetType,
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}
