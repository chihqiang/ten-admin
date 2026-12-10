package user

import (
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/repository/authz"
	userlogic "chihqiang/ten-admin/logic/user"
)

// CheckinHandler 处理 C 端签到接口。
type CheckinHandler struct {
	logic *userlogic.CheckinLogic
}

// NewCheckinHandler 创建用户签到处理器。
func NewCheckinHandler(checkin *userlogic.CheckinLogic) *CheckinHandler {
	return &CheckinHandler{logic: checkin}
}

// CheckIn 处理用户签到。
func (h *CheckinHandler) CheckIn(w http.ResponseWriter, r *http.Request) {
	userID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	username, _ := authz.Username(r.Context())
	result, err := h.logic.CheckIn(r.Context(), userID, username)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// Status 处理用户签到状态。
func (h *CheckinHandler) Status(w http.ResponseWriter, r *http.Request) {
	userID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	result, err := h.logic.Status(r.Context(), userID)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// Records 处理用户签到记录。
func (h *CheckinHandler) Records(w http.ResponseWriter, r *http.Request) {
	userID, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	month := strings.TrimSpace(rest.QueryParam(r, "month"))
	if month == "" {
		month = h.logic.Today()[:7]
	}
	records, err := h.logic.Records(r.Context(), userID, month)
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, map[string]any{"month": month, "list": records})
}
