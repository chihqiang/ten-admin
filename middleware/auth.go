package middleware

import (
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	resthandler "github.com/chihqiang/ten-go/rest/handler"
	"github.com/chihqiang/ten-go/rest/token"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/svc"
)

// AuthMiddleware 负责 JWT 认证，并在签名校验之后补充 iss/aud 校验。
type AuthMiddleware struct {
	secret     string
	prevSecret string
	parser     *token.Parser
	issuer     string
	// audience 是期望的令牌主体：account / user；为空表示两者皆可。
	audience string
}

// NewAuthMiddleware 创建 JWT 认证中间件。audience 为空时接受后台或 C 端令牌，
// 用于 /oauth、附件等公共认证接口；后台和 C 端路由应传入明确的主体类型。
func NewAuthMiddleware(core *svc.ServiceContext, audience string) *AuthMiddleware {
	return &AuthMiddleware{
		secret:     core.Config.JWT.Secret,
		prevSecret: core.Config.JWT.PrevSecret,
		parser:     core.TokenParser,
		issuer:     core.Config.JWT.Issuer,
		audience:   audience,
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
	audience, ok := claims["aud"]
	if !ok || !m.matchesAudience(audience) {
		return rest.ErrUnauthorized
	}
	// typ 必须与 aud 一致，避免把 C 端令牌当成后台令牌或反过来使用。
	if subjectType, _ := claims["typ"].(string); subjectType != "" && !m.matchesValue(audience, subjectType) {
		return rest.ErrUnauthorized
	}
	return nil
}

// matchesAudience 判断 aud 是否满足当前中间件期望的主体。
func (m *AuthMiddleware) matchesAudience(value any) bool {
	if m.audience == "" {
		return m.matchesValue(value, authz.SubjectTypeAccount) ||
			m.matchesValue(value, authz.SubjectTypeUser)
	}
	return m.matchesValue(value, m.audience)
}

// matchesValue 兼容 aud 为字符串或数组两种 JWT 表示。
func (m *AuthMiddleware) matchesValue(value any, expected string) bool {
	switch typed := value.(type) {
	case string:
		return typed == expected
	case []any:
		for _, item := range typed {
			if audience, ok := item.(string); ok && audience == expected {
				return true
			}
		}
	case []string:
		for _, audience := range typed {
			if audience == expected {
				return true
			}
		}
	}
	return false
}
