package admin

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	adminlogic "chihqiang/ten-admin/logic/admin"
)

// CheckinHandler 处理后台签到接口。
type CheckinHandler struct {
	logic *adminlogic.CheckinLogic
}

// NewCheckinHandler 创建后台签到处理器。
func NewCheckinHandler(checkin *adminlogic.CheckinLogic) *CheckinHandler {
	return &CheckinHandler{logic: checkin}
}

// Overview 处理后台签到概览。
func (h *CheckinHandler) Overview(w http.ResponseWriter, r *http.Request) {
	result, err := h.logic.Overview(r.Context())
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}

// AdminRecords 处理后台签到记录。
func (h *CheckinHandler) AdminRecords(w http.ResponseWriter, r *http.Request) {
	result, err := h.logic.AdminRecords(r.Context(), adminlogic.CheckinRecordsQuery{
		Page: httpx.QueryInt(r, "page"), Size: httpx.QueryInt(r, "size"),
		Keyword: rest.QueryParam(r, "keyword"), UserID: httpx.QueryInt64(r, "userId"),
		StartDate: rest.QueryParam(r, "startDate"), EndDate: rest.QueryParam(r, "endDate"),
	})
	if err != nil {
		_ = rest.ErrorJSONCtx(r.Context(), w, err)
		return
	}
	_ = rest.OkJSONCtx(r.Context(), w, result)
}
