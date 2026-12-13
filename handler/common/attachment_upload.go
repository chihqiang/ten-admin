package common

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
)

// AttachmentUploadHandler 处理后台账号与 C 端用户共用的附件上传。
type AttachmentUploadHandler struct {
	attachments *commonlogic.AttachmentUploadLogic
}

// NewAttachmentUploadHandler 创建附件上传 Handler。
func NewAttachmentUploadHandler(attachments *commonlogic.AttachmentUploadLogic) *AttachmentUploadHandler {
	return &AttachmentUploadHandler{attachments: attachments}
}

// Upload 处理 POST /api/v1/attachments/upload。登录账号按后台账号记录，
// C 端用户按用户记录，底层上传能力共享 logic/common。
func (h *AttachmentUploadHandler) Upload(w http.ResponseWriter, r *http.Request) {
	uploaderType := model.UploaderTypeAccount
	if authz.IsUser(r.Context()) {
		uploaderType = model.UploaderTypeUser
	}
	h.upload(w, r, uploaderType)
}

// upload 按上传人类型保存附件。
func (h *AttachmentUploadHandler) upload(w http.ResponseWriter, r *http.Request, uploaderType int8) {
	ctx := r.Context()
	if h.attachments == nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrServerUnavailable)
		return
	}
	maxSize := h.attachments.MaxSize()

	r.Body = http.MaxBytesReader(w, r.Body, maxSize+(1<<20))
	if err := r.ParseMultipartForm(maxSize); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			_ = rest.ErrorJSONCtx(ctx, w, commonlogic.ErrAttachmentTooLarge)
			return
		}
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("file")
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, commonlogic.ErrAttachmentTooLarge)
		return
	}
	if int64(len(data)) > maxSize {
		_ = rest.ErrorJSONCtx(ctx, w, commonlogic.ErrAttachmentTooLarge)
		return
	}
	if len(data) == 0 {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
		return
	}

	uploaderID, _ := authz.UID(ctx)
	uploaderName, _ := authz.Username(ctx)
	record, err := h.attachments.Upload(ctx, data, header.Filename, uploaderType, uploaderID, uploaderName)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, record)
}

// ImportImageFromRemote 处理 POST /api/v1/attachments/remote，从远程地址导入图片。
func (h *AttachmentUploadHandler) ImportImageFromRemote(w http.ResponseWriter, r *http.Request) {
	uploaderType := model.UploaderTypeAccount
	if authz.IsUser(r.Context()) {
		uploaderType = model.UploaderTypeUser
	}
	h.importImageFromRemoteData(w, r, uploaderType)
}

// importImageFromRemoteData 只允许 http/https 公网图片，禁止内网地址和 localhost。
func (h *AttachmentUploadHandler) importImageFromRemoteData(w http.ResponseWriter, r *http.Request, uploaderType int8) {
	ctx := r.Context()
	if h.attachments == nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.ErrServerUnavailable)
		return
	}
	maxSize := h.attachments.MaxSize()
	var req struct {
		URL string `json:"url"`
	}
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	target, err := url.Parse(strings.TrimSpace(req.URL))
	if err != nil || target.Scheme == "" || target.Host == "" ||
		(target.Scheme != "http" && target.Scheme != "https") {
		_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadRequest, "图片地址不合法"))
		return
	}
	if err := kit.CheckPublicHost(target.Hostname()); err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}

	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			if err := kit.CheckPublicHost(next.URL.Hostname()); err != nil {
				return err
			}
			return nil
		},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadRequest, "图片地址不合法"))
		return
	}
	request.Header.Set("User-Agent", "ten-admin-image-import/1.0")
	response, err := client.Do(request)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadGateway, "远程图片下载失败"))
		return
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadGateway, "远程图片返回异常状态"))
		return
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadGateway, "远程图片读取失败"))
		return
	}
	if int64(len(data)) > maxSize {
		_ = rest.ErrorJSONCtx(ctx, w, commonlogic.ErrAttachmentTooLarge)
		return
	}
	if len(data) == 0 {
		_ = rest.ErrorJSONCtx(ctx, w, rest.NewStatusError(http.StatusBadRequest, "远程图片为空"))
		return
	}

	filename := path.Base(target.Path)
	if filename == "." || filename == "/" || filename == "" {
		filename = "remote-image"
	}
	uploaderID, _ := authz.UID(ctx)
	uploaderName, _ := authz.Username(ctx)
	record, err := h.attachments.Upload(ctx, data, filename, uploaderType, uploaderID, uploaderName)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.WriteJSON(ctx, w, http.StatusCreated, record)
}
