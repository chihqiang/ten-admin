package common

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	commonlogic "chihqiang/ten-admin/logic/common"
)

// CaptchaHandler 提供后台和 C 端共用的验证码生成接口。
type CaptchaHandler struct {
	captcha  *commonlogic.CaptchaLogic
	clientIP *httpx.IPResolver
}

// NewCaptchaHandler 创建验证码 Handler。
func NewCaptchaHandler(captcha *commonlogic.CaptchaLogic, resolver *httpx.IPResolver) *CaptchaHandler {
	return &CaptchaHandler{captcha: captcha, clientIP: resolver}
}

// Generate 处理 GET /api/v1/auth/captcha 与 /api/v1/user/auth/captcha。
func (h *CaptchaHandler) Generate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	challenge, err := h.captcha.Generate(ctx, h.clientIP.ClientIP(r))
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, challenge)
}
