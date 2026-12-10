package session

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:session_%d?mode=memory&cache=shared", time.Now().UnixNano())
	database, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: dsn})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(database) })
	require.NoError(t, database.AutoMigrate(
		&model.Account{}, &model.User{}, &model.Session{}, &model.RefreshTokenHistory{},
	))
	return database
}

// seedSessionAccount 创建指定 ID 的账号，供会话校验使用。
func seedSessionAccount(t *testing.T, database *gorm.DB, id int64) {
	t.Helper()
	account := model.Account{
		ID: id, Username: fmt.Sprintf("user-%d", id), Password: "x",
		Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&account).Error)
}

func TestSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	seedSessionAccount(t, database, 7)
	manager := NewAccountSession(database)

	sid, err := manager.Create(ctx, 7, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	assert.Len(t, sid, 32)

	require.NoError(t, manager.Validate(ctx, 7, sid))
	assert.ErrorIs(t, manager.Validate(ctx, 8, sid), ErrInvalidAccountSession, "会话不属于该账号")
	assert.ErrorIs(t, manager.Validate(ctx, 7, ""), ErrInvalidAccountSession)

	require.NoError(t, manager.Revoke(ctx, 7, sid))
	assert.ErrorIs(t, manager.Validate(ctx, 7, sid), ErrInvalidAccountSession)
	assert.NoError(t, manager.Revoke(ctx, 7, sid), "重复注销应幂等")
}

func TestExpiredSessionIsRejected(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	seedSessionAccount(t, database, 7)
	manager := NewAccountSession(database)

	sid, err := manager.Create(ctx, 7, time.Now().Add(-time.Minute), Meta{})
	require.NoError(t, err)
	assert.ErrorIs(t, manager.Validate(ctx, 7, sid), ErrInvalidAccountSession)

	var count int64
	require.NoError(t, database.Model(&model.Session{SubjectType: model.SessionSubjectAccount}).Where("id = ?", sid).Count(&count).Error)
	assert.Zero(t, count, "过期会话应被清理")
}

func TestRevokeAccount(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	seedSessionAccount(t, database, 7)
	seedSessionAccount(t, database, 8)
	manager := NewAccountSession(database)

	first, err := manager.Create(ctx, 7, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	second, err := manager.Create(ctx, 7, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	other, err := manager.Create(ctx, 8, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)

	require.NoError(t, manager.RevokeAll(ctx, 7))
	assert.ErrorIs(t, manager.Validate(ctx, 7, first), ErrInvalidAccountSession)
	assert.ErrorIs(t, manager.Validate(ctx, 7, second), ErrInvalidAccountSession)
	assert.NoError(t, manager.Validate(ctx, 8, other), "其他账号的会话不受影响")
}

func TestListSessions(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	manager := NewAccountSession(database)

	alice := model.Account{Username: "alice", Password: "x", Status: model.StatusEnabled}
	bob := model.Account{Username: "bob", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&alice).Error)
	require.NoError(t, database.Create(&bob).Error)

	aliceSID, err := manager.Create(ctx, alice.ID, time.Now().Add(time.Hour),
		Meta{IP: "10.0.0.1", UserAgent: "ua-alice"})
	require.NoError(t, err)
	_, err = manager.Create(ctx, bob.ID, time.Now().Add(time.Hour),
		Meta{IP: "10.0.0.2", UserAgent: "ua-bob"})
	require.NoError(t, err)
	_, err = manager.Create(ctx, alice.ID, time.Now().Add(-time.Minute), Meta{IP: "10.0.0.3"})
	require.NoError(t, err)

	result, err := manager.List(ctx, AccountListQuery{Page: 1, Size: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), result.Total, "默认不包含过期会话")
	assert.Len(t, result.List, 2)

	filtered, err := manager.List(ctx, AccountListQuery{Username: "ali"})
	require.NoError(t, err)
	require.Len(t, filtered.List, 1)
	assert.Equal(t, "alice", filtered.List[0].Username)
	assert.Equal(t, "10.0.0.1", filtered.List[0].IP)
	assert.Equal(t, "ua-alice", filtered.List[0].UserAgent)

	all, err := manager.List(ctx, AccountListQuery{IncludeExpired: true})
	require.NoError(t, err)
	assert.Equal(t, int64(3), all.Total)

	require.NoError(t, manager.RevokeByID(ctx, aliceSID))
	assert.ErrorIs(t, manager.Validate(ctx, alice.ID, aliceSID), ErrInvalidAccountSession)
}

// TestValidateRejectsDisabledAccount 验证账号被禁用后，即使会话记录还在，
// token 也不能继续通过校验。
func TestValidateRejectsDisabledAccount(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	account := model.Account{
		Username: "disabled", Password: "x", Status: model.StatusDisabled,
	}
	require.NoError(t, database.Create(&account).Error)
	manager := NewAccountSession(database)

	sid, err := manager.Create(ctx, account.ID, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	assert.ErrorIs(t, manager.Validate(ctx, account.ID, sid), ErrInvalidAccountSession)
}

// TestRotateRefreshIsSingleUse 验证同一个刷新令牌只能成功轮换一次。
func TestRotateRefreshIsSingleUse(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	account := model.Account{
		Username: "refresh", Password: "x", Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&account).Error)
	manager := NewAccountSession(database)

	sid, err := manager.Create(ctx, account.ID, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	require.NoError(t, manager.SetRefresh(ctx, sid, HashRefreshToken("old-token"), time.Now().Add(time.Hour)))

	uid, gotSID, newToken, _, err := manager.RotateRefresh(ctx, "old-token", time.Hour)
	require.NoError(t, err)
	assert.Equal(t, account.ID, uid)
	assert.Equal(t, sid, gotSID)
	assert.NotEmpty(t, newToken)

	require.NoError(t, manager.Validate(ctx, account.ID, sid), "新令牌对应的会话应有效")

	_, _, _, _, err = manager.RotateRefresh(ctx, "old-token", time.Hour)
	assert.ErrorIs(t, err, ErrInvalidAccountRefreshToken, "旧刷新令牌不能再次使用")
	assert.ErrorIs(t, manager.Validate(ctx, account.ID, sid), ErrInvalidAccountSession,
		"旧令牌重放应吊销整个会话")
}

// TestRevokeOtherSessionDoesNotDeleteHistory 验证注销他人 session id 不能删除对方的刷新令牌历史。
func TestRevokeOtherSessionDoesNotDeleteHistory(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	seedSessionAccount(t, database, 7)
	seedSessionAccount(t, database, 8)
	manager := NewAccountSession(database)

	victimSID, err := manager.Create(ctx, 8, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	tokenHash := HashRefreshToken("victim-refresh-token")
	require.NoError(t, manager.SetRefresh(ctx, victimSID, tokenHash, time.Now().Add(time.Hour)))

	// 账号 7 注销账号 8 的会话应视为不存在，不能影响账号 8。
	require.NoError(t, manager.Revoke(ctx, 7, victimSID))
	require.NoError(t, manager.Validate(ctx, 8, victimSID))

	var count int64
	require.NoError(t, database.Model(&model.RefreshTokenHistory{}).
		Where("session_id = ?", victimSID).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}
