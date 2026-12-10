package tenui

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"
)

// Handler 验证页面协议并返回 JSON。
func Handler(page Page) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := page.Validate(); err != nil {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(http.StatusInternalServerError, "页面协议不合法: "+err.Error()))
			return
		}
		_ = rest.OkJSONCtx(r.Context(), w, page)
	}
}
