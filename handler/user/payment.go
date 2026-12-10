package user

import (
	"fmt"
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	userlogic "chihqiang/ten-admin/logic/user"
	"chihqiang/ten-admin/svc"
)

// PaymentHandler 处理公开支付页和余额支付接口。
type PaymentHandler struct {
	payments      *userlogic.PaymentLogic
	ip            *httpx.IPResolver
	publicLimiter *kit.Limiter
	payLimiter    *kit.Limiter
}

// NewPaymentHandler 创建用户 PaymentHandler。
func NewPaymentHandler(payments *userlogic.PaymentLogic, core *svc.ServiceContext) *PaymentHandler {
	return &PaymentHandler{
		payments: payments, ip: core.IPResolver,
		publicLimiter: core.PaymentPublicLimiter,
		payLimiter:    core.PaymentBalanceLimiter,
	}
}

// Balance 处理 POST /api/v1/user/pay/{token}/balance。
func (h *PaymentHandler) Balance(w http.ResponseWriter, r *http.Request) {
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	if !h.payLimiter.Allow(fmt.Sprintf("balance:%d:%s", uid, rest.PathParam(r, "token"))) {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(http.StatusTooManyRequests, "支付请求过于频繁，请稍后再试"))
		return
	}
	intent, err := h.payments.PayBalance(r.Context(), rest.PathParam(r, "token"), uid)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, intent)
}

// Public 处理 GET /api/v1/pay/{token}。
func (h *PaymentHandler) Public(w http.ResponseWriter, r *http.Request) {
	if !h.publicLimiter.Allow("public:" + h.ip.ClientIP(r)) {
		_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(http.StatusTooManyRequests, "请求过于频繁，请稍后再试"))
		return
	}
	intent, err := h.payments.PublicByToken(r.Context(), rest.PathParam(r, "token"))
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, intent)
}
