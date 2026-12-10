package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// ChannelHandler 处理全局渠道接口。
type ChannelHandler struct {
	channels *logicadmin.ChannelLogic
}

// NewChannelHandler 创建渠道 Handler。
func NewChannelHandler(channels *logicadmin.ChannelLogic) *ChannelHandler {
	return &ChannelHandler{channels: channels}
}

// List 处理 GET /channels。
func (h *ChannelHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.channels.List(r.Context())
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, rows)
}

// Create 处理 POST /channels。
func (h *ChannelHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req logicadmin.ChannelRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	channel, err := h.channels.Create(r.Context(), &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.WriteJSON(r.Context(), w, http.StatusCreated, channel)
}

// Update 处理 PUT /channels/{id}。
func (h *ChannelHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt(r, "id")
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	var req logicadmin.ChannelRequest
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	channel, err := h.channels.Update(r.Context(), id, &req)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, channel)
}

// Delete 处理 DELETE /channels/{id}。
func (h *ChannelHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt(r, "id")
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	if err := h.channels.Delete(r.Context(), id); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]bool{"ok": true})
}
