package common

import (
	"bytes"
	"mime"
	"net/http"
	"path/filepath"
	"time"

	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/config"
	commonlogic "chihqiang/ten-admin/logic/common"
)

// AttachmentHandler 提供后台和 C 端共用的附件静态访问。
type AttachmentHandler struct {
	attachments *commonlogic.AttachmentLogic
	store       tenstorage.Storage
	driver      string
}

// NewAttachmentHandler 创建附件静态访问 Handler。
func NewAttachmentHandler(attachments *commonlogic.AttachmentLogic, store tenstorage.Storage, storageConfig config.Storage) *AttachmentHandler {
	return &AttachmentHandler{
		attachments: attachments,
		store:       store,
		driver:      string(storageConfig.Driver),
	}
}

// Serve 返回附件存储的静态访问。
func (h *AttachmentHandler) Serve(w http.ResponseWriter, r *http.Request) {
	if h.store == nil || h.attachments == nil {
		http.NotFound(w, r)
		return
	}
	objectPath := rest.PathParam(r, "path")
	if objectPath == "" {
		http.NotFound(w, r)
		return
	}
	ok, err := h.attachments.ExistsByPath(r.Context(), objectPath, h.driver)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrServerUnavailable)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	data, err := h.store.Read(r.Context(), objectPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	contentType := mime.TypeByExtension(filepath.Ext(objectPath))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeContent(w, r, filepath.Base(objectPath), time.Time{}, bytes.NewReader(data))
}
