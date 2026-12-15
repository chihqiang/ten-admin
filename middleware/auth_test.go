package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/rest/token"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/svc"
)

const authTestSecret = "test-secret-0123456789abcdef0123456789"

func newTestAuthMiddleware(t *testing.T, audience string) (*token.Parser, *AuthMiddleware) {
	t.Helper()
	parser := token.NewParser(token.Config{Secret: authTestSecret})
	core := &svc.ServiceContext{
		TokenParser: parser,
		Config: config.Config{JWT: config.JWT{
			Config: token.Config{Secret: authTestSecret},
			Issuer: "ten-admin",
		}},
	}
	return parser, NewAuthMiddleware(core, audience)
}

func signTestToken(t *testing.T, parser *token.Parser, audience, subjectType, issuer string) string {
	t.Helper()
	claims := jwtlib.MapClaims{
		authz.ClaimsUID:         1,
		authz.ClaimsUsername:    "alice",
		authz.ClaimsSubjectType: subjectType,
		"sub":                   "alice",
		"iss":                   issuer,
		"iat":                   time.Now().Unix(),
		"exp":                   time.Now().Add(time.Hour).Unix(),
	}
	if audience != "" {
		claims["aud"] = audience
	}
	signed, err := parser.Generate(claims)
	require.NoError(t, err)
	return signed
}

func requestStatus(t *testing.T, middleware *AuthMiddleware, rawToken string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	rec := httptest.NewRecorder()
	middleware.Handle(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})(rec, req)
	return rec.Code
}

func TestAuthMiddlewareAudience(t *testing.T) {
	cases := []struct {
		name         string
		expected     string
		tokenAud     string
		tokenSubject string
		want         int
	}{
		{"account accepts account token", authz.SubjectTypeAccount, authz.SubjectTypeAccount, authz.SubjectTypeAccount, http.StatusNoContent},
		{"account rejects user token", authz.SubjectTypeAccount, authz.SubjectTypeUser, authz.SubjectTypeUser, http.StatusUnauthorized},
		{"user accepts user token", authz.SubjectTypeUser, authz.SubjectTypeUser, authz.SubjectTypeUser, http.StatusNoContent},
		{"user rejects account token", authz.SubjectTypeUser, authz.SubjectTypeAccount, authz.SubjectTypeAccount, http.StatusUnauthorized},
		{"principal accepts account token", "", authz.SubjectTypeAccount, authz.SubjectTypeAccount, http.StatusNoContent},
		{"principal accepts user token", "", authz.SubjectTypeUser, authz.SubjectTypeUser, http.StatusNoContent},
		{"missing aud rejected", authz.SubjectTypeAccount, "", authz.SubjectTypeAccount, http.StatusUnauthorized},
		{"typ and aud mismatch rejected", authz.SubjectTypeAccount, authz.SubjectTypeAccount, authz.SubjectTypeUser, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parser, middleware := newTestAuthMiddleware(t, tc.expected)
			raw := signTestToken(t, parser, tc.tokenAud, tc.tokenSubject, "ten-admin")
			assert.Equal(t, tc.want, requestStatus(t, middleware, raw))
		})
	}
}

func TestAuthMiddlewareRejectsWrongIssuer(t *testing.T) {
	parser, middleware := newTestAuthMiddleware(t, authz.SubjectTypeAccount)
	raw := signTestToken(t, parser, authz.SubjectTypeAccount, authz.SubjectTypeAccount, "another-service")
	assert.Equal(t, http.StatusUnauthorized, requestStatus(t, middleware, raw))
}
