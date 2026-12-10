package admin

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newPasswordAccountLogic(t *testing.T, database *gormDB, policy config.Password) *AccountLogic {
	t.Helper()
	return NewAccountLogic(newTestServiceContext(t, database, func(core *svc.ServiceContext) {
		core.Config.Security.Password = policy
		core.Authz = authz.New(context.Background(), database, []string{"admin"}, 0)
		core.AccountSession = session.NewAccountSession(database)
	}))
}

func newPasswordAuthLogic(t *testing.T, database *gormDB, policy config.Password) *AuthLogic {
	t.Helper()
	return NewAuthLogic(newTestAuthCore(t, database, func(core *svc.ServiceContext) {
		core.Config.Security.Password = policy
	}))
}

// newTestPasswordLogic 使用指定策略组装 PasswordLogic。
func newTestPasswordLogic(policy config.Password) *commonlogic.PasswordLogic {
	return commonlogic.NewPasswordLogic(&svc.ServiceContext{
		Config: config.Config{Security: config.Security{Password: policy}},
	})
}

func TestPasswordHistoryRejectsReuse(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	policy := config.Password{MinLength: 8, HistoryCount: 3}
	accounts := newPasswordAccountLogic(t, database, policy)
	operator := ensureOperator(t, database)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "history", Password: "oldpass123",
	})
	require.NoError(t, err)

	auth := newPasswordAuthLogic(t, database, policy)
	require.NoError(t, auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "oldpass123", NewPassword: "newpass123",
	}))

	err = auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "newpass123", NewPassword: "oldpass123",
	})
	assert.ErrorIs(t, err, commonlogic.ErrPasswordReused)

	require.NoError(t, auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "newpass123", NewPassword: "thirdpass123",
	}))
}

func TestPasswordHistoryIsPruned(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	policy := config.Password{MinLength: 8, HistoryCount: 2}
	accounts := newPasswordAccountLogic(t, database, policy)
	auth := newPasswordAuthLogic(t, database, policy)
	operator := ensureOperator(t, database)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "prune", Password: "firstpass123",
	})
	require.NoError(t, err)
	require.NoError(t, auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "firstpass123", NewPassword: "secondpass123",
	}))
	require.NoError(t, auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "secondpass123", NewPassword: "thirdpass123",
	}))

	var count int64
	require.NoError(t, database.Model(&model.PasswordHistory{}).
		Where("account_id = ?", account.ID).Count(&count).Error)
	assert.LessOrEqual(t, count, int64(2), "只应保留最近 historyCount 条密码")
}

func TestPasswordExpiryForcesChange(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "expired", "admin12345", model.StatusEnabled)
	policy := config.Password{MinLength: 8, ExpireDays: 90}
	auth := newPasswordAuthLogic(t, database, policy)

	result, err := auth.Login(ctx, &LoginRequest{Username: "expired", Password: "admin12345"}, "127.0.0.1")
	require.NoError(t, err)
	assert.True(t, result.Account.MustChangePassword, "未记录改密时间的存量账号应被要求改密")

	require.NoError(t, auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "admin12345", NewPassword: "newpass12345",
	}))
	result, err = auth.Login(ctx, &LoginRequest{Username: "expired", Password: "newpass12345"}, "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, result.Account.MustChangePassword)
}

func TestPasswordExpiryDisabled(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	seedAccount(t, database, "normal", "admin12345", model.StatusEnabled)
	auth := newPasswordAuthLogic(t, database, config.Password{MinLength: 8})

	result, err := auth.Login(ctx, &LoginRequest{Username: "normal", Password: "admin12345"}, "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, result.Account.MustChangePassword)
}

// TestPasswordLengthLimit 验证超过 bcrypt 72 字节上限的密码返回参数错误，
// 而不是在加密阶段变成 500。
func TestPasswordLengthLimit(t *testing.T) {
	err := newTestPasswordLogic(config.Password{MinLength: 8}).Validate(strings.Repeat("a", 73))
	assert.ErrorIs(t, err, commonlogic.ErrPasswordTooLong)
	require.NoError(t, newTestPasswordLogic(config.Password{MinLength: 8}).Validate(strings.Repeat("a", 72)))
}
