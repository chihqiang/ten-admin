package admin

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/repository/oauth"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// TestOAuthCleanupRemovesExpiredTokens 验证分批清理会删除过期令牌并保留有效令牌。
func TestOAuthCleanupRemovesExpiredTokens(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	cleanup := NewOAuthCleanupLogic(&svc.ServiceContext{DB: database})
	now := time.Now()

	for i := 0; i < 3; i++ {
		require.NoError(t, database.Create(&model.OAuthAccessToken{
			TokenHash: fmt.Sprintf("expired-access-%d", i), ClientID: "demo",
			SubjectType: model.OAuthSubjectAccount, SubjectID: 1, ExpiresAt: now.Add(-time.Hour),
		}).Error)
	}
	require.NoError(t, database.Create(&model.OAuthAccessToken{
		TokenHash: "active-access", ClientID: "demo",
		SubjectType: model.OAuthSubjectAccount, SubjectID: 1, ExpiresAt: now.Add(time.Hour),
	}).Error)
	require.NoError(t, database.Create(&model.OAuthRefreshToken{
		TokenHash: "expired-refresh", ClientID: "demo",
		SubjectType: model.OAuthSubjectAccount, SubjectID: 1,
		FamilyID: "family-1", ExpiresAt: now.Add(-time.Hour),
	}).Error)

	message, err := cleanup.Cleanup(ctx)
	require.NoError(t, err)
	assert.Contains(t, message, "访问令牌 3 条")
	assert.Contains(t, message, "刷新令牌 1 条")

	var access, refresh int64
	require.NoError(t, database.Model(&model.OAuthAccessToken{}).Count(&access).Error)
	require.NoError(t, database.Model(&model.OAuthRefreshToken{}).Count(&refresh).Error)
	assert.EqualValues(t, 1, access, "有效访问令牌应保留")
	assert.EqualValues(t, 0, refresh)
}

// TestOAuthGrantListBatchesNamesAndScopes 验证令牌列表会批量补齐主体名与 scope。
func TestOAuthGrantListBatchesNamesAndScopes(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "oauth-user", "password123", model.StatusEnabled)

	require.NoError(t, oauth.NewTokenRepository(database).CreateAccessToken(ctx, &model.OAuthAccessToken{
		TokenHash: "access-list", ClientID: "demo",
		SubjectType: model.OAuthSubjectAccount, SubjectID: account.ID,
		ExpiresAt: time.Now().Add(time.Hour),
	}, []string{"profile", "email"}))

	require.NoError(t, database.Create(&model.OAuthClient{
		ClientID: "demo", Name: "Demo Client", SubjectTypes: "account", Status: model.StatusEnabled,
	}).Error)

	logic := NewOAuthGrantLogic(&svc.ServiceContext{DB: database})
	page, err := logic.ListTokens(ctx, 0, 1, 20, "")
	require.NoError(t, err)
	require.Len(t, page.List, 1)
	assert.Equal(t, account.Nickname, page.List[0].SubjectName)
	assert.Equal(t, "email profile", page.List[0].Scopes)

	// 关键词同时匹配客户端 ID、客户端名称和授权主体名。
	for _, keyword := range []string{"demo", "Demo Client", account.Username} {
		page, err = logic.ListTokens(ctx, 0, 1, 20, keyword)
		require.NoError(t, err, keyword)
		require.Len(t, page.List, 1, keyword)
	}
	page, err = logic.ListTokens(ctx, 0, 1, 20, "no-such-keyword")
	require.NoError(t, err)
	assert.Empty(t, page.List)
}

// TestOAuthGrantDataScopeFiltersSubjects 验证受限管理员只能查看与撤销数据范围内
// 后台账号的授权，范围外账号与 C 端用户的授权按不存在处理。
func TestOAuthGrantDataScopeFiltersSubjects(t *testing.T) {
	f := newScopeFixture(t)
	ctx := context.Background()
	f.assignScope(t, "dept")

	var devAccount, salesAccount model.Account
	require.NoError(t, f.db.Where("username = ?", "dev-account").First(&devAccount).Error)
	require.NoError(t, f.db.Where("username = ?", "sales-account").First(&salesAccount).Error)

	visible := model.OAuthConsent{SubjectType: model.OAuthSubjectAccount, SubjectID: devAccount.ID, ClientID: "demo", Scope: "profile"}
	hidden := model.OAuthConsent{SubjectType: model.OAuthSubjectAccount, SubjectID: salesAccount.ID, ClientID: "demo", Scope: "profile"}
	userConsent := model.OAuthConsent{SubjectType: model.OAuthSubjectUser, SubjectID: 1, ClientID: "demo", Scope: "profile"}
	require.NoError(t, f.db.Create(&visible).Error)
	require.NoError(t, f.db.Create(&hidden).Error)
	require.NoError(t, f.db.Create(&userConsent).Error)

	devToken := model.OAuthAccessToken{
		TokenHash: "dev-token", ClientID: "demo", SubjectType: model.OAuthSubjectAccount,
		SubjectID: devAccount.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	salesToken := model.OAuthAccessToken{
		TokenHash: "sales-token", ClientID: "demo", SubjectType: model.OAuthSubjectAccount,
		SubjectID: salesAccount.ID, ExpiresAt: time.Now().Add(time.Hour),
	}
	require.NoError(t, f.db.Create(&devToken).Error)
	require.NoError(t, f.db.Create(&salesToken).Error)

	logic := NewOAuthGrantLogic(&svc.ServiceContext{DB: f.db, Authz: newTestAuthorizer(t, f.db)})
	consents, err := logic.ListConsents(ctx, f.operator.ID, 1, 20, "")
	require.NoError(t, err)
	require.Len(t, consents.List, 1)
	assert.Equal(t, devAccount.ID, consents.List[0].SubjectID)

	tokens, err := logic.ListTokens(ctx, f.operator.ID, 1, 20, "")
	require.NoError(t, err)
	require.Len(t, tokens.List, 1)
	assert.Equal(t, devAccount.ID, tokens.List[0].SubjectID)

	// 范围外撤销按不存在处理，且不产生副作用。
	require.ErrorIs(t, logic.RevokeConsent(ctx, f.operator.ID, hidden.ID), ErrOAuthGrantNotFound)
	var count int64
	require.NoError(t, f.db.Model(&model.OAuthConsent{}).Where("id = ?", hidden.ID).Count(&count).Error)
	assert.EqualValues(t, 1, count)
	require.ErrorIs(t, logic.RevokeToken(ctx, f.operator.ID, salesToken.ID), ErrOAuthGrantNotFound)

	// 范围内可以正常撤销。
	require.NoError(t, logic.RevokeToken(ctx, f.operator.ID, devToken.ID))
	require.NoError(t, logic.RevokeConsent(ctx, f.operator.ID, visible.ID))
}
