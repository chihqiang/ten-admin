package session

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
)

// TestUserRefreshReplayRevokesSession 验证用户刷新令牌被重放时吊销会话。
func TestUserRefreshReplayRevokesSession(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	user := model.User{Username: "u1", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	manager := NewUserSession(database)
	sid, err := manager.Create(ctx, user.ID, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	require.NoError(t, manager.SetRefresh(ctx, sid, HashRefreshToken("old-token"), time.Now().Add(time.Hour)))

	_, _, newToken, _, err := manager.RotateRefresh(ctx, "old-token", time.Hour)
	require.NoError(t, err)
	require.NoError(t, manager.Validate(ctx, user.ID, sid))

	_, _, _, _, err = manager.RotateRefresh(ctx, "old-token", time.Hour)
	assert.ErrorIs(t, err, ErrInvalidUserRefreshToken)
	assert.ErrorIs(t, manager.Validate(ctx, user.ID, sid), ErrInvalidUserSession,
		"旧令牌重放应吊销用户会话")

	// 新令牌也随会话一起失效。
	assert.ErrorIs(t, manager.Validate(ctx, user.ID, sid), ErrInvalidUserSession)
	assert.NotEmpty(t, newToken)
}

// TestSessionSubjectIsolation 验证账号会话和用户会话即使 ID 相同也不能串用。
func TestSessionSubjectIsolation(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	seedSessionAccount(t, database, 7)
	user := model.User{Username: "u2", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	accountSessions := NewAccountSession(database)
	userSessions := NewUserSession(database)

	accountSID, err := accountSessions.Create(ctx, 7, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	assert.ErrorIs(t, userSessions.Validate(ctx, 7, accountSID), ErrInvalidUserSession)

	userSID, err := userSessions.Create(ctx, user.ID, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)
	assert.ErrorIs(t, accountSessions.Validate(ctx, user.ID, userSID), ErrInvalidAccountSession)
}

// TestDisabledUserSessionIsRejected 验证用户被禁用后会话立即失效。
func TestDisabledUserSessionIsRejected(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	user := model.User{Username: "u3", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)
	manager := NewUserSession(database)
	sid, err := manager.Create(ctx, user.ID, time.Now().Add(time.Hour), Meta{})
	require.NoError(t, err)

	require.NoError(t, database.Model(&user).Update("status", model.StatusDisabled).Error)
	assert.ErrorIs(t, manager.Validate(ctx, user.ID, sid), ErrInvalidUserSession)
}
