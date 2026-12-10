package common

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/svc"
)

// SiteHandler 处理无需登录的公开接口。
type SiteHandler struct {
	core *svc.ServiceContext
}

// NewSiteHandler 创建 SiteHandler。
func NewSiteHandler(core *svc.ServiceContext) *SiteHandler {
	return &SiteHandler{core: core}
}

// Config 处理 GET /api/v1/site/config，返回站点公开配置。
func (h *SiteHandler) Config(w http.ResponseWriter, r *http.Request) {
	_ = rest.OkJSONCtx(r.Context(), w, map[string]any{
		"captchaEnabled": h.core.Config.Security.Captcha.Enabled,
		"passkeyEnabled": h.core.Config.Security.Passkey.Enabled,
	})
}

// RequestCryptKeys 处理 GET /api/v1/security/keys，返回请求加密公钥。
func (h *SiteHandler) RequestCryptKeys(w http.ResponseWriter, r *http.Request) {
	_ = rest.OkJSONCtx(r.Context(), w, h.core.RequestCrypt.PublicKeys())
}
