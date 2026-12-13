package httpx

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/rest"
	resthandler "github.com/chihqiang/ten-go/rest/handler"

	"chihqiang/ten-admin/core/repository/authz"
)

// PathID 解析路径参数 id，要求为正整数。
func PathID(r *http.Request) (int64, error) {
	return PathInt(r, "id")
}

// PathInt 解析指定路径参数，要求为正整数。
func PathInt(r *http.Request, name string) (int64, error) {
	value, err := rest.PathParamValue(r, name).Int64()
	if err != nil || value <= 0 {
		return 0, rest.ErrBadRequest
	}
	return value, nil
}

// QueryInt 读取整型查询参数，缺省或非法时返回 0。
func QueryInt(r *http.Request, name string) int {
	return rest.QueryParamValue(r, name).IntOr(0)
}

// QueryInt64 读取 64 位整型查询参数，缺省或非法时返回 0。
func QueryInt64(r *http.Request, name string) int64 {
	return rest.QueryParamValue(r, name).Int64Or(0)
}

// QueryStatus 解析固定的 status 查询参数，仅接受 0/1。
func QueryStatus(r *http.Request) (int8, bool) {
	return QueryStatusParam(r, "status")
}

// QueryStatusParam 解析指定状态查询参数，仅接受 0/1。
func QueryStatusParam(r *http.Request, name string) (int8, bool) {
	switch rest.QueryParam(r, name) {
	case "0":
		return 0, true
	case "1":
		return 1, true
	default:
		return 0, false
	}
}

// QueryTime 解析 RFC3339、日期时间、日期或 Unix 时间戳。
// 解析规则复用 ten-go 的 cast：无时区的值按 UTC 解析；空值返回零值，
// 表示该筛选条件未传，非法值返回错误。
func QueryTime(r *http.Request, name string) (time.Time, error) {
	value := rest.QueryParamValue(r, name)
	if value.IsEmpty() || strings.TrimSpace(value.String()) == "" {
		return time.Time{}, nil
	}
	parsed, err := value.Time()
	if err != nil {
		return time.Time{}, rest.ErrBadRequest
	}
	return parsed, nil
}

// CurrentUID 读取认证中间件写入上下文的账号 ID。
func CurrentUID(r *http.Request) (int64, error) {
	uid, ok := authz.UID(r.Context())
	if !ok {
		return 0, rest.ErrUnauthorized
	}
	return uid, nil
}

// RequestID 从上下文或请求头读取请求 ID，用于日志关联。
func RequestID(r *http.Request) string {
	if id, ok := resthandler.RequestIDFromContext(r.Context()); ok {
		return id
	}
	return r.Header.Get(resthandler.RequestIDHeader)
}

// IsReadMethod 报告请求是否只读。
func IsReadMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// PathIntAny 依次尝试多个路径参数，返回第一个合法正整数。
func PathIntAny(r *http.Request, names ...string) int64 {
	for _, name := range names {
		if value, err := PathInt(r, name); err == nil {
			return value
		}
	}
	return 0
}

// IsJSONContentType 判断 Content-Type 是否为 JSON。
func IsJSONContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return false
	}
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
}

const maxCapturedBodyBytes = 2048

// CaptureJSONBody 读取并恢复 JSON 请求体；非 JSON、空体或超限返回空字符串。
func CaptureJSONBody(r *http.Request) string {
	if r.Body == nil || !IsJSONContentType(r.Header.Get("Content-Type")) {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxCapturedBodyBytes+1))
	if err != nil {
		return ""
	}
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(raw), r.Body))
	if len(raw) == 0 || len(raw) > maxCapturedBodyBytes {
		return ""
	}
	return string(raw)
}
