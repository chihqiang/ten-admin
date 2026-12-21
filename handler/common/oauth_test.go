package common

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest/token"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/oauth"
	"chihqiang/ten-admin/database"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newOAuthTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := orm.New(orm.Config{
		Driver:   orm.DriverSQLite,
		Database: fmt.Sprintf("file:handler_oauth_%d?mode=memory&cache=shared", time.Now().UnixNano()),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))
	return db
}

func seedOAuthTestClient(t *testing.T, db *gorm.DB) {
	t.Helper()
	repo := oauth.NewClientRepository(db)
	require.NoError(t, repo.CreateClient(context.Background(), &model.OAuthClient{
		ClientID: "demo", Name: "Demo", SubjectTypes: "account",
		PKCERequired: true, Status: model.StatusEnabled,
	}, []string{"https://example.com/callback"},
		[]string{"authorization_code"},
		[]string{"account:profile"}))
}

func authenticatedOAuthRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	ctx := token.WithClaims(req.Context(), jwtlib.MapClaims{
		authz.ClaimsUID:         int64(1),
		authz.ClaimsUsername:    "tester",
		authz.ClaimsSubjectType: authz.SubjectTypeAccount,
	})
	return req.WithContext(ctx)
}

func newOAuthTestHandler(db *gorm.DB) *OAuthHandler {
	return &OAuthHandler{logic: commonlogic.NewOAuthLogic(&svc.ServiceContext{DB: db})}
}

func TestAuthorizeHidesInternalErrors(t *testing.T) {
	db := newOAuthTestDB(t)
	seedOAuthTestClient(t, db)

	failErr := errors.New("secret-db-error")
	require.NoError(t, db.Callback().Query().Before("gorm:query").
		Register("test:fail_redirect_query", func(tx *gorm.DB) {
			if tx.Statement.Table == model.TableOAuthClientRedirectURIs {
				_ = tx.AddError(failErr)
			}
		}))

	handler := newOAuthTestHandler(db)
	body := `{"clientId":"demo","redirectUri":"https://example.com/callback","responseType":"code",` +
		`"scope":"account:profile","codeChallenge":"abc","codeChallengeMethod":"S256","state":"s"}`
	req := authenticatedOAuthRequest(http.MethodPost, "/api/v1/oauth/authorize", body)
	recorder := httptest.NewRecorder()
	handler.Authorize(recorder, req)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "server_error")
	assert.NotContains(t, recorder.Body.String(), "secret-db-error")
}

func TestAuthorizeUsesFixedErrorDescription(t *testing.T) {
	db := newOAuthTestDB(t)
	seedOAuthTestClient(t, db)
	handler := newOAuthTestHandler(db)

	body := `{"clientId":"demo","redirectUri":"https://evil.example/callback","responseType":"code",` +
		`"scope":"account:profile","codeChallenge":"abc","codeChallengeMethod":"S256"}`
	req := authenticatedOAuthRequest(http.MethodPost, "/api/v1/oauth/authorize", body)
	recorder := httptest.NewRecorder()
	handler.Authorize(recorder, req)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	var payload map[string]string
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	assert.Equal(t, "invalid_request", payload["error"])
	assert.Equal(t, "回调地址无效", payload["error_description"])
}

func TestValidateLogoutHidesInternalErrors(t *testing.T) {
	db := newOAuthTestDB(t)
	seedOAuthTestClient(t, db)

	failErr := errors.New("secret-db-error")
	require.NoError(t, db.Callback().Query().Before("gorm:query").
		Register("test:fail_redirect_query", func(tx *gorm.DB) {
			if tx.Statement.Table == model.TableOAuthClientRedirectURIs {
				_ = tx.AddError(failErr)
			}
		}))

	handler := newOAuthTestHandler(db)
	body := `{"clientId":"demo","postLogoutRedirectUri":"https://example.com/callback"}`
	req := authenticatedOAuthRequest(http.MethodPost, "/api/v1/oauth/logout/validate", body)
	recorder := httptest.NewRecorder()
	handler.ValidateLogout(recorder, req)

	assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "server_error")
	assert.NotContains(t, recorder.Body.String(), "secret-db-error")
}

func TestAuthorizeOpenIDRequiresOIDC(t *testing.T) {
	db := newOAuthTestDB(t)
	require.NoError(t, oauth.NewClientRepository(db).CreateClient(context.Background(), &model.OAuthClient{
		ClientID: "oidc", Name: "OIDC", SubjectTypes: "account",
		PKCERequired: true, Status: model.StatusEnabled,
	}, []string{"https://example.com/callback"},
		[]string{"authorization_code"}, []string{"openid"}))

	handler := newOAuthTestHandler(db)
	body := `{"clientId":"oidc","redirectUri":"https://example.com/callback","responseType":"code",` +
		`"scope":"openid","codeChallenge":"abc","codeChallengeMethod":"S256","state":"s"}`
	req := authenticatedOAuthRequest(http.MethodPost, "/api/v1/oauth/authorize", body)
	recorder := httptest.NewRecorder()
	handler.Authorize(recorder, req)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	var payload map[string]string
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	assert.Equal(t, "invalid_scope", payload["error"])
	assert.Equal(t, "OIDC 未启用", payload["error_description"])
}

func TestTokenErrorMapsOIDCUnavailable(t *testing.T) {
	handler := &OAuthHandler{}
	recorder := httptest.NewRecorder()
	handler.writeTokenError(recorder, commonlogic.ErrOIDCUnavailable)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	var payload map[string]string
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	assert.Equal(t, "invalid_scope", payload["error"])
	assert.Equal(t, "OIDC 未启用", payload["error_description"])
}

func TestValidateLogoutUsesFixedErrorDescription(t *testing.T) {
	db := newOAuthTestDB(t)
	seedOAuthTestClient(t, db)
	handler := newOAuthTestHandler(db)

	body := `{"clientId":"demo","postLogoutRedirectUri":"https://evil.example/callback"}`
	req := authenticatedOAuthRequest(http.MethodPost, "/api/v1/oauth/logout/validate", body)
	recorder := httptest.NewRecorder()
	handler.ValidateLogout(recorder, req)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	var payload map[string]string
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	assert.Equal(t, "invalid_request", payload["error"])
	assert.Equal(t, "回调地址无效", payload["error_description"])
}
