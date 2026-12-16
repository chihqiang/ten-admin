package oauth

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/database"
	"chihqiang/ten-admin/model"
)

// TestRevokeSubjectTokens 验证按主体撤销会覆盖访问令牌与刷新令牌，
// 且不会误伤其他主体或其他主体类型。
func TestRevokeSubjectTokens(t *testing.T) {
	db, err := orm.New(orm.Config{
		Driver:   orm.DriverSQLite,
		Database: fmt.Sprintf("file:oauth_token_%d?mode=memory&cache=shared", time.Now().UnixNano()),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	ctx := context.Background()
	repo := NewTokenRepository(db)
	now := time.Now()
	expires := now.Add(time.Hour)

	seed := func(id int64, subjectType string) {
		require.NoError(t, repo.CreateAccessToken(ctx, &model.OAuthAccessToken{
			TokenHash: fmt.Sprintf("access-%s-%d", subjectType, id), ClientID: "demo",
			SubjectType: subjectType, SubjectID: id, ExpiresAt: expires,
		}, []string{"profile"}))
		require.NoError(t, repo.CreateRefreshToken(ctx, &model.OAuthRefreshToken{
			TokenHash: fmt.Sprintf("refresh-%s-%d", subjectType, id), ClientID: "demo",
			SubjectType: subjectType, SubjectID: id,
			FamilyID: fmt.Sprintf("family-%s-%d", subjectType, id), ExpiresAt: expires,
		}, []string{"profile"}))
	}
	seed(1, model.OAuthSubjectAccount)
	seed(2, model.OAuthSubjectAccount)
	seed(3, model.OAuthSubjectUser)

	require.NoError(t, repo.RevokeSubjectTokens(ctx, model.OAuthSubjectAccount, 1, now))

	var access model.OAuthAccessToken
	require.NoError(t, db.Where("token_hash = ?", "access-account-1").First(&access).Error)
	require.NotNil(t, access.RevokedAt)

	var refresh model.OAuthRefreshToken
	require.NoError(t, db.Where("token_hash = ?", "refresh-account-1").First(&refresh).Error)
	require.NotNil(t, refresh.RevokedAt)

	var otherAccount model.OAuthAccessToken
	require.NoError(t, db.Where("token_hash = ?", "access-account-2").First(&otherAccount).Error)
	assert.Nil(t, otherAccount.RevokedAt, "其他账号的令牌不应被撤销")

	var otherType model.OAuthRefreshToken
	require.NoError(t, db.Where("token_hash = ?", "refresh-user-3").First(&otherType).Error)
	assert.Nil(t, otherType.RevokedAt, "同 ID 的 C 端用户令牌不应被撤销")
}

// TestRotateRefreshTokenReplayRevokesFamily 验证旧刷新令牌重放时整族被撤销，
// 且撤销在事务提交后仍然生效（不会随错误返回一起回滚）。
func TestRotateRefreshTokenReplayRevokesFamily(t *testing.T) {
	db, err := orm.New(orm.Config{
		Driver:   orm.DriverSQLite,
		Database: fmt.Sprintf("file:oauth_replay_%d?mode=memory&cache=shared", time.Now().UnixNano()),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))

	ctx := context.Background()
	repo := NewTokenRepository(db)
	now := time.Now()
	old := &model.OAuthRefreshToken{
		TokenHash: "old", ClientID: "demo", SubjectType: model.OAuthSubjectAccount, SubjectID: 1,
		FamilyID: "family-1", ExpiresAt: now.Add(time.Hour),
	}
	require.NoError(t, repo.CreateRefreshToken(ctx, old, []string{"profile"}))
	next := &model.OAuthRefreshToken{TokenHash: "next", ExpiresAt: now.Add(time.Hour)}
	_, err = repo.RotateRefreshToken(ctx, "old", next, []string{"profile"}, now)
	require.NoError(t, err)

	// 已轮换的令牌再次出现：必须返回重放错误并撤销整族。
	_, err = repo.RotateRefreshToken(ctx, "old",
		&model.OAuthRefreshToken{TokenHash: "next2", ExpiresAt: now.Add(time.Hour)},
		[]string{"profile"}, now.Add(time.Minute))
	require.ErrorIs(t, err, ErrTokenReplay)

	var tokens []model.OAuthRefreshToken
	require.NoError(t, db.Where("family_id = ?", "family-1").Find(&tokens).Error)
	require.Len(t, tokens, 2)
	for _, token := range tokens {
		assert.NotNil(t, token.RevokedAt, "重放后令牌族内所有令牌都应被撤销")
	}
}
