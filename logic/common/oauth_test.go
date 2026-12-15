package common

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/repository/oauth"
	"chihqiang/ten-admin/database"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
	"gorm.io/gorm"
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

	account := model.Account{Username: "oauth-subject", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, db.Create(&account).Error)

	logic := NewOAuthLogic(&svc.ServiceContext{DB: db})
	verifier := "correct-verifier"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	request := AuthorizeRequest{
		ClientID: "admin-client", RedirectURI: "https://admin.example.com/callback",
		ResponseType: "code", Scope: "account:profile account:email",
		State: "state-1", CodeChallenge: challenge, CodeChallengeMethod: "S256",
		SubjectType: model.OAuthSubjectAccount, SubjectID: account.ID,
	}

	result, err := logic.Authorize(context.Background(), request)
	require.ErrorIs(t, err, ErrConsentRequired)
	assert.Equal(t, []string{"account:profile", "account:email"}, result.Scopes)

	// 服务端签发确认令牌后，客户端必须原样带回才能完成授权。
	request.ConsentToken = result.ConsentToken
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

	// 修正 PKCE 后可以正常换取令牌；授权码与令牌在同一事务中完成。
	tokens, err := logic.Exchange(context.Background(), TokenRequest{
		GrantType: "authorization_code", ClientID: "admin-client", Code: rawCode,
		RedirectURI: "https://admin.example.com/callback", CodeVerifier: verifier,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, tokens.AccessToken)
	require.NotEmpty(t, tokens.RefreshToken)

	// 授权码已被消费，重复使用返回 invalid_grant。
	_, err = logic.Exchange(context.Background(), TokenRequest{
		GrantType: "authorization_code", ClientID: "admin-client", Code: rawCode,
		RedirectURI: "https://admin.example.com/callback", CodeVerifier: verifier,
	})
	require.ErrorIs(t, err, oauth.ErrCodeInvalid)

	sum = sha256.Sum256([]byte(rawCode))
	var stored model.OAuthAuthorizationCode
	require.NoError(t, db.Where("code_hash = ?", hex.EncodeToString(sum[:])).First(&stored).Error)
	assert.NotNil(t, stored.UsedAt)
	assert.Equal(t, model.OAuthSubjectAccount, stored.SubjectType)
	assert.Equal(t, account.ID, stored.SubjectID)
}

// TestAuthorizePrunesRemovedConsentScopes 验证客户端缩权后授权记录不再保留已移除的 scope。
func TestAuthorizePrunesRemovedConsentScopes(t *testing.T) {
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: fmt.Sprintf("file:logic_oauth_consent_%d?mode=memory&cache=shared", time.Now().UnixNano())})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	ctx := context.Background()
	client := &model.OAuthClient{
		ClientID: "consent-client", Name: "Consent Client", SubjectTypes: "account",
		PKCERequired: true, Status: model.StatusEnabled,
	}
	repository := oauth.NewClientRepository(db)
	redirects := []string{"https://admin.example.com/callback"}
	grants := []string{"authorization_code"}
	require.NoError(t, repository.CreateClient(ctx, client, redirects, grants,
		[]string{"account:profile", "account:email"}))

	logic := NewOAuthLogic(&svc.ServiceContext{DB: db})
	request := AuthorizeRequest{
		ClientID: "consent-client", RedirectURI: redirects[0], ResponseType: "code",
		Scope: "account:profile account:email", SubjectType: model.OAuthSubjectAccount, SubjectID: 1,
		CodeChallenge: "challenge", CodeChallengeMethod: "S256",
	}
	first, err := logic.Authorize(ctx, request)
	require.ErrorIs(t, err, ErrConsentRequired)
	request.Consented = true
	request.ConsentToken = first.ConsentToken
	_, err = logic.Authorize(ctx, request)
	require.NoError(t, err)

	consents := oauth.NewConsentRepository(db)
	consent, err := consents.GetConsent(ctx, model.OAuthSubjectAccount, 1, "consent-client")
	require.NoError(t, err)
	assert.Equal(t, "account:profile account:email", consent.Scope)

	// 客户端移除 account:email 后，已有授权在下次确认时被裁剪。
	require.NoError(t, db.Where("client_id = ? AND scope = ?", client.ClientID, "account:email").
		Delete(&model.OAuthClientScope{}).Error)
	request = AuthorizeRequest{
		ClientID: "consent-client", RedirectURI: redirects[0], ResponseType: "code",
		Scope: "account:profile", SubjectType: model.OAuthSubjectAccount, SubjectID: 1,
		CodeChallenge: "challenge", CodeChallengeMethod: "S256",
	}
	_, err = logic.Authorize(ctx, request)
	require.NoError(t, err)

	consent, err = consents.GetConsent(ctx, model.OAuthSubjectAccount, 1, "consent-client")
	require.NoError(t, err)
	assert.Equal(t, "account:profile", consent.Scope)
}

// seedRefreshClient 创建启用的账号与 public OAuth 客户端，用于刷新令牌用例。
func seedRefreshClient(t *testing.T) (*OAuthLogic, *gorm.DB, int64) {
	t.Helper()
	db, err := orm.New(orm.Config{
		Driver:   orm.DriverSQLite,
		Database: fmt.Sprintf("file:logic_oauth_refresh_%d?mode=memory&cache=shared", time.Now().UnixNano()),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	account := model.Account{Username: "oauth-subject", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, db.Create(&account).Error)

	client := &model.OAuthClient{
		ClientID: "refresh-client", Name: "Refresh Client",
		SubjectTypes: "account", Status: model.StatusEnabled,
	}
	require.NoError(t, oauth.NewClientRepository(db).CreateClient(context.Background(), client,
		[]string{"https://example.com/callback"}, []string{"refresh_token"}, []string{"profile"}))
	return NewOAuthLogic(&svc.ServiceContext{DB: db}), db, account.ID
}

// TestRefreshRejectsExpiredFamily 验证刷新令牌族超过绝对有效期后不能再续期。
func TestRefreshRejectsExpiredFamily(t *testing.T) {
	logic, db, accountID := seedRefreshClient(t)
	now := time.Now()
	raw := "expired-family-token"
	sum := sha256.Sum256([]byte(raw))
	hash := hex.EncodeToString(sum[:])
	require.NoError(t, oauth.NewTokenRepository(db).CreateRefreshToken(context.Background(), &model.OAuthRefreshToken{
		TokenHash: hash, ClientID: "refresh-client", SubjectType: model.OAuthSubjectAccount,
		SubjectID: accountID, FamilyID: hash,
		FamilyExpiresAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
	}, []string{"profile"}))

	_, err := logic.Exchange(context.Background(), TokenRequest{
		GrantType: "refresh_token", ClientID: "refresh-client", RefreshToken: raw,
	})
	require.ErrorIs(t, err, oauth.ErrTokenInvalid)

	var stored model.OAuthRefreshToken
	require.NoError(t, db.Where("token_hash = ?", hash).First(&stored).Error)
	assert.NotNil(t, stored.RevokedAt, "过期令牌族应被撤销")
}

// TestRefreshFiltersScopesAndKeepsFamilyExpiry 验证刷新时按客户端当前 scope 裁剪，
// 且新令牌不会延长令牌族的绝对过期时间。
func TestRefreshFiltersScopesAndKeepsFamilyExpiry(t *testing.T) {
	logic, db, accountID := seedRefreshClient(t)
	now := time.Now()
	familyExpires := now.Add(2 * time.Hour)
	raw := "scope-filter-token"
	sum := sha256.Sum256([]byte(raw))
	hash := hex.EncodeToString(sum[:])
	require.NoError(t, oauth.NewTokenRepository(db).CreateRefreshToken(context.Background(), &model.OAuthRefreshToken{
		TokenHash: hash, ClientID: "refresh-client", SubjectType: model.OAuthSubjectAccount,
		SubjectID: accountID, FamilyID: hash,
		FamilyExpiresAt: familyExpires, ExpiresAt: now.Add(time.Hour),
	}, []string{"profile", "email"}))

	result, err := logic.Exchange(context.Background(), TokenRequest{
		GrantType: "refresh_token", ClientID: "refresh-client", RefreshToken: raw,
	})
	require.NoError(t, err)
	assert.Equal(t, "profile", result.Scope, "客户端已移除 email scope")

	var rotated model.OAuthRefreshToken
	nextSum := sha256.Sum256([]byte(result.RefreshToken))
	require.NoError(t, db.Preload("Scopes").
		Where("token_hash = ?", hex.EncodeToString(nextSum[:])).First(&rotated).Error)
	assert.WithinDuration(t, familyExpires, rotated.FamilyExpiresAt, time.Second)
	assert.False(t, rotated.ExpiresAt.After(familyExpires), "单令牌过期时间不能超过令牌族")
	require.Len(t, rotated.Scopes, 1)
	assert.Equal(t, "profile", rotated.Scopes[0].Scope)
}

// TestAuthorizeRejectsForgedConsent 验证直接伪造 consented 但没有服务端令牌会被拒绝。
func TestAuthorizeRejectsForgedConsent(t *testing.T) {
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: fmt.Sprintf("file:logic_oauth_consent_%d?mode=memory&cache=shared", time.Now().UnixNano())})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	client := &model.OAuthClient{
		ClientID: "consent-client", Name: "Consent Client", SubjectTypes: "account",
		PKCERequired: true, Status: model.StatusEnabled,
	}
	require.NoError(t, oauth.NewClientRepository(db).CreateClient(context.Background(), client,
		[]string{"https://example.com/callback"}, []string{"authorization_code"}, []string{"account:profile"}))
	logic := NewOAuthLogic(&svc.ServiceContext{DB: db, Config: config.Config{JWT: config.JWT{Config: token.Config{Secret: "consent-test-secret"}}}})

	_, err = logic.Authorize(context.Background(), AuthorizeRequest{
		ClientID: "consent-client", RedirectURI: "https://example.com/callback",
		ResponseType: "code", Scope: "account:profile",
		CodeChallenge: "challenge", CodeChallengeMethod: "S256",
		SubjectType: model.OAuthSubjectAccount, SubjectID: 1,
		Consented: true,
	})
	require.ErrorIs(t, err, ErrConsentRequired)
}
