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
	page, err := logic.ListTokens(ctx, 1, 20, "")
	require.NoError(t, err)
	require.Len(t, page.List, 1)
	assert.Equal(t, account.Nickname, page.List[0].SubjectName)
	assert.Equal(t, "email profile", page.List[0].Scopes)

	// 关键词同时匹配客户端 ID、客户端名称和授权主体名。
	for _, keyword := range []string{"demo", "Demo Client", account.Username} {
		page, err = logic.ListTokens(ctx, 1, 20, keyword)
		require.NoError(t, err, keyword)
		require.Len(t, page.List, 1, keyword)
	}
	page, err = logic.ListTokens(ctx, 1, 20, "no-such-keyword")
	require.NoError(t, err)
	assert.Empty(t, page.List)
}
