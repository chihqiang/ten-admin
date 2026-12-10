package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	adminlogic "chihqiang/ten-admin/logic/admin"
	"chihqiang/ten-admin/model"
)

// PaymentHandler 处理后台支付管理与退款接口。
type PaymentHandler struct {
	payments *adminlogic.PaymentLogic
}

// NewPaymentHandler 创建后台 PaymentHandler。
func NewPaymentHandler(payments *adminlogic.PaymentLogic) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

// Intents 处理 GET /api/v1/payments/intents。
func (h *PaymentHandler) Intents(w http.ResponseWriter, r *http.Request) {
	result, err := h.payments.ListIntents(r.Context(), adminlogic.AdminQuery{
		Page: httpx.QueryInt(r, "page"), Size: httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"), Status: rest.QueryParam(r, "status"),
		BizType: rest.QueryParam(r, "bizType"),
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// IntentDetail 处理 GET /api/v1/payments/intents/{id}。
func (h *PaymentHandler) IntentDetail(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	detail, err := h.payments.IntentDetail(r.Context(), id)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, detail)
}

// Refund 处理 POST /api/v1/payments/intents/{id}/refund。
func (h *PaymentHandler) Refund(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	var req struct {
		Amount    int64  `json:"amount"`
		Reason    string `json:"reason"`
		RequestID string `json:"requestId"`
	}
	if err := rest.Bind(r, &req); err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	refund, err := h.payments.Refund(r.Context(), adminlogic.PaymentRefundRequest{
		IntentID: id, Amount: req.Amount, Reason: req.Reason, RequestID: req.RequestID,
		OperatorType: model.OperatorTypeAccount, OperatorID: uid,
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, refund)
}

// Transactions 处理 GET /api/v1/payments/transactions。
func (h *PaymentHandler) Transactions(w http.ResponseWriter, r *http.Request) {
	result, err := h.payments.ListTransactions(r.Context(), adminlogic.AdminQuery{
		Page: httpx.QueryInt(r, "page"), Size: httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"), Status: rest.QueryParam(r, "status"),
		BizType: rest.QueryParam(r, "bizType"),
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// Refunds 处理 GET /api/v1/payments/refunds。
func (h *PaymentHandler) Refunds(w http.ResponseWriter, r *http.Request) {
	result, err := h.payments.ListRefunds(r.Context(), adminlogic.AdminQuery{
		Page: httpx.QueryInt(r, "page"), Size: httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"), Status: rest.QueryParam(r, "status"),
		BizType: rest.QueryParam(r, "bizType"),
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}
