package admin

import (
	"context"
	"net/http"
	"strconv"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/httpx"
	logicadmin "chihqiang/ten-admin/logic/admin"
)

// AuditHandler 处理操作日志与登录日志查询。
type AuditHandler struct {
	audit *logicadmin.AuditLogic
}

// NewAuditHandler 创建 AuditHandler。
func NewAuditHandler(audit *logicadmin.AuditLogic) *AuditHandler {
	return &AuditHandler{audit: audit}
}

// CleanupNow 清理超过保留期的审计日志。
func (h *AuditHandler) CleanupNow(ctx context.Context) (string, error) {
	return h.audit.CleanupNow(ctx)
}

// Operations 处理 GET /api/v1/audit/operations。
func (h *AuditHandler) Operations(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicadmin.ListOperationsQuery{
		Page:       httpx.QueryInt(r, "page"),
		Size:       httpx.QueryInt(r, "size"),
		Username:   rest.QueryParam(r, "username"),
		Action:     rest.QueryParam(r, "action"),
		TargetType: rest.QueryParam(r, "targetType"),
	}
	if raw := rest.QueryParam(r, "accountId"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value <= 0 {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.AccountID = value
	}
	if raw := rest.QueryParam(r, "status"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.Status = &value
	}
	start, err := httpx.QueryTime(r, "startTime")
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	end, err := httpx.QueryTime(r, "endTime")
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	query.StartTime, query.EndTime = start, end

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	result, err := h.audit.ListOperations(ctx, uid, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}

// Logins 处理 GET /api/v1/audit/logins。
func (h *AuditHandler) Logins(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := logicadmin.ListLoginsQuery{
		Page:     httpx.QueryInt(r, "page"),
		Size:     httpx.QueryInt(r, "size"),
		Username: rest.QueryParam(r, "username"),
		IP:       rest.QueryParam(r, "ip"),
	}
	if raw := rest.QueryParam(r, "success"); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			_ = rest.ErrorJSONCtx(ctx, w, rest.ErrBadRequest)
			return
		}
		query.Success = &value
	}
	start, err := httpx.QueryTime(r, "startTime")
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	end, err := httpx.QueryTime(r, "endTime")
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	query.StartTime, query.EndTime = start, end

	uid, err := httpx.CurrentUID(r)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	result, err := h.audit.ListLogins(ctx, uid, query)
	if err != nil {
		_ = rest.ErrorJSONCtx(ctx, w, err)
		return
	}
	_ = rest.OkJSONCtx(ctx, w, result)
}
