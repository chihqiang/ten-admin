package admin

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/repository/session"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// newTestAuthLogicWith 使用指定登录安全配置组装 AuthLogic。
func newTestAuthLogicWith(t *testing.T, database *gormDB, loginCfg config.LoginSecurity) (*AuthLogic, session.AccountSession) {
	t.Helper()
	core := newTestAuthCore(t, database, func(core *svc.ServiceContext) {
		core.Config.Security.Login = loginCfg
	})
	return NewAuthLogic(core), core.AccountSession
}

// loginSID 登录并返回 token 中的会话 ID。
func loginSID(t *testing.T, auth *AuthLogic, username, password, clientIP string) string {
	t.Helper()
	result, err := auth.Login(context.Background(), &LoginRequest{Username: username, Password: password}, clientIP)
	require.NoError(t, err)

	claims, err := newTestParser(t).Parse(result.Token)
	require.NoError(t, err)
	sid, ok := claims[session.ClaimSID].(string)
	require.True(t, ok, "token 应包含会话 ID")
	require.NotEmpty(t, sid)
	return sid
}

func TestLoginCreatesSessionAndLogoutRevokesIt(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth, sessions := newTestAuthLogicWith(t, database, config.LoginSecurity{})

	sid := loginSID(t, auth, "admin", "admin123", "127.0.0.1")
	require.NoError(t, sessions.Validate(ctx, account.ID, sid))

	require.NoError(t, auth.Logout(ctx, account.ID, sid))
	assert.ErrorIs(t, sessions.Validate(ctx, account.ID, sid), session.ErrInvalidAccountSession, "登出后 token 应立即失效")
}

func TestPasswordChangeRevokesSessions(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth, sessions := newTestAuthLogicWith(t, database, config.LoginSecurity{})

	sid := loginSID(t, auth, "admin", "admin123", "127.0.0.1")
	require.NoError(t, sessions.Validate(ctx, account.ID, sid))

	err := auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "admin123", NewPassword: "newpassword1",
	})
	require.NoError(t, err)
	assert.ErrorIs(t, sessions.Validate(ctx, account.ID, sid), session.ErrInvalidAccountSession)
}

func TestSecurityEventsRevokeSessions(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	operator := seedOperator(t, database)
	account := seedAccount(t, database, "victim", "victim12345", model.StatusEnabled)
	auth, sessions := newTestAuthLogicWith(t, database, config.LoginSecurity{})
	accounts := newTestAccountLogic(t, database)

	// 禁用账号
	sid := loginSID(t, auth, "victim", "victim12345", "127.0.0.1")
	require.NoError(t, accounts.SetStatus(ctx, operator.ID, account.ID, model.StatusDisabled))
	assert.ErrorIs(t, sessions.Validate(ctx, account.ID, sid), session.ErrInvalidAccountSession)

	// 重新启用并登录，验证重置密码也会清理会话
	require.NoError(t, accounts.SetStatus(ctx, operator.ID, account.ID, model.StatusEnabled))
	sid = loginSID(t, auth, "victim", "victim12345", "127.0.0.1")
	require.NoError(t, accounts.ResetPassword(ctx, operator.ID, account.ID, "newpass12345"))
	assert.ErrorIs(t, sessions.Validate(ctx, account.ID, sid), session.ErrInvalidAccountSession)

	// 删除账号
	sid = loginSID(t, auth, "victim", "newpass12345", "127.0.0.1")
	require.NoError(t, accounts.Delete(ctx, operator.ID, account.ID))
	assert.ErrorIs(t, sessions.Validate(ctx, account.ID, sid), session.ErrInvalidAccountSession)
}

func TestLoginLockout(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth, _ := newTestAuthLogicWith(t, database, config.LoginSecurity{
		MaxFailures:  2,
		LockDuration: time.Minute,
	})

	wrong := &LoginRequest{Username: "admin", Password: "nope"}
	for i := 0; i < 2; i++ {
		_, err := auth.Login(ctx, wrong, "10.0.0.1")
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	}

	// 锁定期内同一 IP 拒绝，其他 IP 不受影响，避免定向锁号。
	_, err := auth.Login(ctx, &LoginRequest{Username: "admin", Password: "admin123"}, "10.0.0.1")
	assert.ErrorIs(t, err, ErrLoginLocked)
	_, err = auth.Login(ctx, &LoginRequest{Username: "admin", Password: "admin123"}, "10.0.0.2")
	require.NoError(t, err, "其他 IP 不应被同一账号的失败次数锁定")

	// 锁定到期后恢复登录，并清除失败记录。
	require.NoError(t, database.Model(&model.LoginAttempt{}).
		Where("username = ? AND ip = ?", "admin", "10.0.0.1").
		Update("locked_until", time.Now().Add(-time.Second)).Error)
	_, err = auth.Login(ctx, &LoginRequest{Username: "admin", Password: "admin123"}, "10.0.0.1")
	require.NoError(t, err)

	var count int64
	require.NoError(t, database.Model(&model.LoginAttempt{}).Count(&count).Error)
	assert.Zero(t, count)
}

func TestLoginLockoutAlsoAppliesToUnknownAccount(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	auth, _ := newTestAuthLogicWith(t, database, config.LoginSecurity{
		MaxFailures:  1,
		LockDuration: time.Minute,
	})

	_, err := auth.Login(ctx, &LoginRequest{Username: "ghost", Password: "nope"}, "10.0.0.1")
	assert.ErrorIs(t, err, ErrInvalidCredentials)
	_, err = auth.Login(ctx, &LoginRequest{Username: "ghost", Password: "nope"}, "10.0.0.1")
	assert.ErrorIs(t, err, ErrLoginLocked, "未知账号同样计数，避免枚举")
}

func TestLoginRateLimitByIP(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth, _ := newTestAuthLogicWith(t, database, config.LoginSecurity{
		RateLimit:  2,
		RateWindow: time.Minute,
	})
	credentials := &LoginRequest{Username: "admin", Password: "admin123"}

	for i := 0; i < 2; i++ {
		_, err := auth.Login(ctx, credentials, "10.0.0.1")
		require.NoError(t, err)
	}
	_, err := auth.Login(ctx, credentials, "10.0.0.1")
	assert.ErrorIs(t, err, ErrLoginRateLimited)

	_, err = auth.Login(ctx, credentials, "10.0.0.2")
	require.NoError(t, err, "其他 IP 不受影响")
}

func TestRefreshTokenLifecycle(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth := newTestAuthLogic(t, database)

	result, err := auth.Login(ctx, &LoginRequest{Username: "admin", Password: "admin123"}, "127.0.0.1")
	require.NoError(t, err)
	require.NotEmpty(t, result.RefreshToken)
	assert.True(t, result.RefreshExpiresAt.After(time.Now()))

	refreshed, err := auth.Refresh(ctx, result.RefreshToken, "10.0.0.1")
	require.NoError(t, err)
	assert.NotEmpty(t, refreshed.Token)
	assert.NotEqual(t, result.RefreshToken, refreshed.RefreshToken, "刷新令牌应轮换")

	_, err = auth.Refresh(ctx, result.RefreshToken, "10.0.0.1")
	assert.ErrorIs(t, err, ErrInvalidRefreshToken, "旧刷新令牌应立即失效")

	claims, err := newTestParser(t).Parse(refreshed.Token)
	require.NoError(t, err)
	sid, ok := claims[session.ClaimSID].(string)
	require.True(t, ok)
	require.NoError(t, auth.Logout(ctx, account.ID, sid))

	_, err = auth.Refresh(ctx, refreshed.RefreshToken, "10.0.0.1")
	assert.ErrorIs(t, err, ErrInvalidRefreshToken, "登出后刷新令牌应失效")
}

func TestRefreshRateLimitByIP(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth, _ := newTestAuthLogicWith(t, database, config.LoginSecurity{
		RateLimit:  1,
		RateWindow: time.Minute,
	})

	result, err := auth.Login(ctx, &LoginRequest{Username: "admin", Password: "admin123"}, "10.0.0.1")
	require.NoError(t, err)

	refreshed, err := auth.Refresh(ctx, result.RefreshToken, "10.0.0.1")
	require.NoError(t, err)
	_, err = auth.Refresh(ctx, refreshed.RefreshToken, "10.0.0.1")
	assert.ErrorIs(t, err, ErrRefreshRateLimited)

	// 其他 IP 的刷新额度独立。
	_, err = auth.Refresh(ctx, refreshed.RefreshToken, "10.0.0.2")
	require.NoError(t, err)
}
