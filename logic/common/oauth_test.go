package common

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/repository/oauth"
	"chihqiang/ten-admin/database"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func TestAuthorizeAccount(t *testing.T) {
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: fmt.Sprintf("file:logic_oauth_%d?mode=memory&cache=shared", time.Now().UnixNano())})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	client := &model.OAuthClient{
		ClientID: "admin-client", Name: "Admin Client", SubjectTypes: "account",
		PKCERequired: true, Status: model.StatusEnabled,
	}
	repository := oauth.NewClientRepository(db)
	require.NoError(t, repository.CreateClient(context.Background(), client,
		[]string{"https://admin.example.com/callback"},
		[]string{"authorization_code", "refresh_token"},
		[]string{"account:profile", "account:email"},
	))

	logic := NewOAuthLogic(&svc.ServiceContext{DB: db})
	request := AuthorizeRequest{
		ClientID: "admin-client", RedirectURI: "https://admin.example.com/callback",
		ResponseType: "code", Scope: "account:profile account:email",
		State: "state-1", CodeChallenge: "challenge", CodeChallengeMethod: "S256",
		SubjectType: model.OAuthSubjectAccount, SubjectID: 1,
	}

	result, err := logic.Authorize(context.Background(), request)
	require.ErrorIs(t, err, ErrConsentRequired)
	assert.Equal(t, []string{"account:profile", "account:email"}, result.Scopes)

	request.Consented = true
	result, err = logic.Authorize(context.Background(), request)
	require.NoError(t, err)

	// 已有授权覆盖相同 scope 时不再重复确认。
	request.Consented = false
	_, err = logic.Authorize(context.Background(), request)
	require.NoError(t, err)
	redirect, err := url.Parse(result.RedirectURL)
	require.NoError(t, err)
	assert.Equal(t, "state-1", redirect.Query().Get("state"))
	rawCode := redirect.Query().Get("code")
	require.NotEmpty(t, rawCode)

	// 错误的 PKCE 不能消费授权码，客户端可以修正后重试。
	_, err = logic.Exchange(context.Background(), TokenRequest{
		GrantType: "authorization_code", ClientID: "admin-client", Code: rawCode,
		RedirectURI: "https://admin.example.com/callback", CodeVerifier: "wrong-verifier",
	})
	require.ErrorIs(t, err, ErrPKCERequired)

	sum := sha256.Sum256([]byte(rawCode))
	code, err := oauth.NewAuthorizationCodeRepository(db).ConsumeAuthorizationCode(
		context.Background(), hex.EncodeToString(sum[:]), time.Now())
	require.NoError(t, err)
	assert.Equal(t, model.OAuthSubjectAccount, code.SubjectType)
	assert.EqualValues(t, 1, code.SubjectID)
}
