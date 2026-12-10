package admin

import (
	"context"
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	adminlogic "chihqiang/ten-admin/logic/admin"
)

// AttachmentHandler 处理后台附件列表与删除。
type AttachmentHandler struct {
	attachments *adminlogic.AttachmentLogic
}

// NewAttachmentHandler 创建后台 AttachmentHandler。
func NewAttachmentHandler(attachments *adminlogic.AttachmentLogic) *AttachmentHandler {
	return &AttachmentHandler{attachments: attachments}
}

// CleanupDeleted 清理已删除附件。
func (h *AttachmentHandler) CleanupDeleted(ctx context.Context) (string, error) {
	return h.attachments.CleanupDeleted(ctx)
}

// List 处理 GET /api/v1/attachments。
func (h *AttachmentHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := adminlogic.ListAttachmentsQuery{
		Page:    httpx.QueryInt(r, "page"),
		Size:    httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"),
		Mime:    rest.QueryParam(r, "mime"),
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	result, err := h.attachments.List(ctx, uid, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Delete 处理 DELETE /api/v1/attachments/{id}。
func (h *AttachmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	operatorID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	if err := h.attachments.Delete(ctx, operatorID, id); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, map[string]bool{"ok": true})
}
