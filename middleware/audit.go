package middleware

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/logger"
	resthandler "github.com/chihqiang/ten-go/rest/handler"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

const auditErrorBodyLimit = 512

// AuditMiddleware 记录写操作。中间件本身无状态，审计日志通过
// ServiceContext.AuditWriter 统一异步写入，可在多条中间件链中重复创建。
type AuditMiddleware struct {
	core *svc.ServiceContext
}

// NewAuditMiddleware 创建审计中间件。
func NewAuditMiddleware(core *svc.ServiceContext) *AuditMiddleware {
	return &AuditMiddleware{core: core}
}

// Handle 包装下一个 Handler。
func (m *AuditMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	if !m.core.Config.Audit.Enabled {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if httpx.IsReadMethod(r.Method) {
			next(w, r)
			return
		}
		start := time.Now()
		body := kit.RedactSensitiveJSON(httpx.CaptureJSONBody(r))
		recorder := &operationRecorder{ResponseWriter: w}
		completed := false
		defer func() {
			status := recorder.Status()
			if !completed {
				status = http.StatusInternalServerError
			}
			m.record(r, recorder, status, time.Since(start), body)
		}()
		next(recorder, r)
		completed = true
	}
}

func (m *AuditMiddleware) record(r *http.Request, recorder *operationRecorder, status int, elapsed time.Duration, requestBody string) {
	uid, _ := authz.UID(r.Context())
	username, _ := authz.Username(r.Context())
	pattern := resthandler.PatternFromContext(r.Context())
	if pattern == "" {
		pattern = r.Method + " " + r.URL.Path
	}
	// 从路由模式提取资源类型，例如 "POST /api/v1/accounts/{id}" → account。
	fields := strings.Fields(pattern)
	target := ""
	if len(fields) >= 2 {
		target = strings.SplitN(strings.TrimPrefix(fields[1], "/api/v1/"), "/", 2)[0]
		switch target {
		case "accounts":
			target = "account"
		case "roles":
			target = "role"
		case "depts":
			target = "dept"
		case "permissions":
			target = "permission"
		case "sessions":
			target = "session"
		}
	}
	entry := model.OperationLog{
		AccountID: uid, Username: kit.TruncateString(username, 64),
		Action: kit.TruncateString(pattern, 128), TargetType: kit.TruncateString(target, 32),
		TargetID: httpx.PathIntAny(r, "id", "accountId", "roleId", "deptId", "permissionId"),
		Method:   r.Method, Path: kit.TruncateString(r.URL.Path, 255),
		IP:        kit.TruncateString(m.core.IPResolver.ClientIP(r), 64),
		UserAgent: kit.TruncateString(r.UserAgent(), 255),
		RequestID: kit.TruncateString(httpx.RequestID(r), 64),
		Status:    status, RequestBody: kit.TruncateString(requestBody, 2048),
		Error: recorder.errorMessage(status), DurationMs: elapsed.Milliseconds(),
	}
	if m.core.AuditWriter != nil {
		m.core.AuditWriter.Write(entry)
		return
	}
	// 手工装配的 ServiceContext（如部分测试）可能没有异步写入器，回退到同步写入。
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
	defer cancel()
	if err := m.core.DB.WithContext(ctx).Create(&entry).Error; err != nil {
		logger.WarnCtx(ctx, "audit: 写入操作日志失败", logger.Err(err))
	}
}

// operationRecorder 记录响应状态与失败响应体。
type operationRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	errBody     bytes.Buffer
}

func (w *operationRecorder) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.status, w.wroteHeader = status, true
	w.ResponseWriter.WriteHeader(status)
}

func (w *operationRecorder) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if w.status >= http.StatusBadRequest && w.errBody.Len() < auditErrorBodyLimit {
		remaining := auditErrorBodyLimit - w.errBody.Len()
		if len(p) > remaining {
			p = p[:remaining]
		}
		_, _ = w.errBody.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

// Flush 透传流式响应的 Flush 能力，避免 SSE 等接口被包装后失效。
func (w *operationRecorder) Flush() {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack 透传连接劫持能力，供 WebSocket 等协议升级使用。
func (w *operationRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	return hijacker.Hijack()
}

// ReadFrom 透传零拷贝发送能力，避免文件下载多一次中转。
func (w *operationRecorder) ReadFrom(src io.Reader) (int64, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	if readerFrom, ok := w.ResponseWriter.(io.ReaderFrom); ok {
		return readerFrom.ReadFrom(src)
	}
	return io.Copy(w.ResponseWriter, src)
}

func (w *operationRecorder) Status() int {
	if w.status == 0 {
		return http.StatusOK
	}
	return w.status
}

func (w *operationRecorder) errorMessage(status int) string {
	if status < http.StatusBadRequest || w.errBody.Len() == 0 {
		return ""
	}
	return kit.TruncateString(strings.TrimSpace(w.errBody.String()), auditErrorBodyLimit)
}
