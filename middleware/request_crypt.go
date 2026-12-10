package middleware

import (
	"bytes"
	"io"
	"net/http"

	"github.com/chihqiang/ten-go/core/logger"
	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/crypt"
)

// RequestCryptMiddleware 解密请求信封并把明文写回 r.Body。
type RequestCryptMiddleware struct {
	decryptor *crypt.Decryptor
}

// NewRequestCryptMiddleware 创建解密中间件。
func NewRequestCryptMiddleware(decryptor *crypt.Decryptor) *RequestCryptMiddleware {
	return &RequestCryptMiddleware{decryptor: decryptor}
}

// Handle 包装路由 Handler。
func (m *RequestCryptMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if m == nil || m.decryptor == nil {
			logger.WarnCtx(r.Context(), "request crypt unavailable",
				logger.String("path", r.URL.Path), logger.String("ip", rest.ClientIP(r)))
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(http.StatusServiceUnavailable, "请求解密未配置"))
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, m.decryptor.MaxBody()+1))
		_ = r.Body.Close()
		if err != nil {
			logger.WarnCtx(r.Context(), "request crypt read failed",
				logger.String("path", r.URL.Path), logger.String("ip", rest.ClientIP(r)), logger.Err(err))
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrBadRequest)
			return
		}
		if int64(len(raw)) > m.decryptor.MaxBody() {
			logger.WarnCtx(r.Context(), "request crypt envelope too large",
				logger.String("path", r.URL.Path), logger.String("ip", rest.ClientIP(r)),
				logger.Int("content_length", int(r.ContentLength)))
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(http.StatusRequestEntityTooLarge, "加密请求体过大"))
			return
		}
		plain, err := m.decryptor.Decrypt(r.Context(), raw)
		if err != nil {
			if cryptErr, ok := err.(*crypt.Error); ok {
				status := http.StatusBadRequest
				if cryptErr.Code == crypt.CodeEnvelopeTooLarge {
					status = http.StatusRequestEntityTooLarge
				}
				logger.WarnCtx(r.Context(), "request crypt failed",
					logger.String("path", r.URL.Path), logger.String("ip", rest.ClientIP(r)),
					logger.String("code", cryptErr.Code))
				w.Header().Set("X-Request-Crypt-Code", cryptErr.Code)
				_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(status, cryptErr.Message))
				return
			}
			logger.WarnCtx(r.Context(), "request crypt failed",
				logger.String("path", r.URL.Path), logger.String("ip", rest.ClientIP(r)), logger.Err(err))
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.NewStatusError(http.StatusBadRequest, "请求解密失败"))
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(plain))
		r.ContentLength = int64(len(plain))
		r.Header.Set("Content-Type", "application/json")
		next(w, r)
	}
}
