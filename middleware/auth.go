package middleware

import (
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	resthandler "github.com/chihqiang/ten-go/rest/handler"
	"github.com/chihqiang/ten-go/rest/token"

	"chihqiang/ten-admin/svc"
)

// AuthMiddleware 负责 JWT 认证，并在签名校验之后补充 iss/aud 校验。
type AuthMiddleware struct {
	secret     string
	prevSecret string
	parser     *token.Parser
	issuer     string
}

// NewAuthMiddleware 创建 JWT 认证中间件。
func NewAuthMiddleware(core *svc.ServiceContext) *AuthMiddleware {
	return &AuthMiddleware{
		secret:     core.Config.JWT.Secret,
		prevSecret: core.Config.JWT.PrevSecret,
		parser:     core.TokenParser,
		issuer:     core.Config.JWT.Issuer,
	}
}

// Handle 包装下一个 Handler。
func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return resthandler.NewAuthHandler(resthandler.AuthConfig{
		Secret: m.secret, PrevSecret: m.prevSecret,
	}).Handle(func(w http.ResponseWriter, r *http.Request) {
		if err := m.verifyClaims(r); err != nil {
			_ = rest.ErrorJSONCtx(r.Context(), w, rest.ErrUnauthorized)
			return
		}
		next(w, r)
	})
}

// verifyClaims 在 ten-go 完成签名/过期校验后，再校验 iss/aud。
// ten-go 的 claims 上下文会跳过标准声明，因此这里重新解析一次原始 token。
func (m *AuthMiddleware) verifyClaims(r *http.Request) error {
	header := r.Header.Get("Authorization")
	raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if raw == "" || raw == header {
		return rest.ErrUnauthorized
	}
	if m.parser == nil {
		return rest.ErrServerUnavailable
	}
	claims, err := m.parser.Parse(raw)
	if err != nil {
		return err
	}
	if issuer, _ := claims["iss"].(string); issuer != m.issuer {
		return rest.ErrUnauthorized
	}
	if aud, ok := claims["aud"]; ok && !validAudience(aud) {
		return rest.ErrUnauthorized
	}
	return nil
}

// validAudience 校验 aud 是否为当前两种令牌主体之一。
func validAudience(value any) bool {
	switch typed := value.(type) {
	case string:
		return typed == "account" || typed == "user"
	case []any:
		for _, item := range typed {
			if audience, ok := item.(string); ok && (audience == "account" || audience == "user") {
				return true
			}
		}
	}
	return false
}
