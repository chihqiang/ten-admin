package admin

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// newTestPasskeyLogic 组装 PasskeyLogic；测试只覆盖管理操作，不需要启用 WebAuthn。
func newTestPasskeyLogic(t *testing.T, database *gorm.DB) *PasskeyLogic {
	t.Helper()
	logic, err := NewPasskeyLogic(newTestAuthCore(t, database, nil))
	require.NoError(t, err)
	return logic
}

// seedPasskeyIdentity 为账号写入一条 Passkey 凭证。
func seedPasskeyIdentity(t *testing.T, database *gorm.DB, accountID int64) {
	t.Helper()
	require.NoError(t, database.Create(&model.AccountIdentity{
		AccountID:       accountID,
		Provider:        model.IdentityProviderPasskey,
		ProviderSubject: fmt.Sprintf("cred-%d", accountID),
		Name:            "test-passkey",
	}).Error)
}

// TestResetPasskeyRejectsSuperAdminByNonSuper 验证普通管理员不能重置超级管理员的 Passkey。
func TestResetPasskeyRejectsSuperAdminByNonSuper(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	passkeys := newTestPasskeyLogic(t, database)

	super := ensureOperator(t, database)
	// 数据范围给到 all，确保拦截发生在角色上限校验而不是数据范围过滤。
	operator, _ := seedRoleAccount(t, database, "ops", "all")
	seedPasskeyIdentity(t, database, super.ID)

	_, err := passkeys.ResetForAccount(ctx, operator.ID, super.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, authz.ErrSuperRoleProtected)

	var count int64
	require.NoError(t, database.Model(&model.AccountIdentity{}).
		Where("account_id = ?", super.ID).Count(&count).Error)
	assert.EqualValues(t, 1, count, "越权重置不应删除任何凭证")
}

// TestResetPasskeyAllowsSuperOperator 验证超级管理员可以重置自己或普通账号的 Passkey。
func TestResetPasskeyAllowsSuperOperator(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	passkeys := newTestPasskeyLogic(t, database)

	super := ensureOperator(t, database)
	target, _ := seedRoleAccount(t, database, "member", "self")
	seedPasskeyIdentity(t, database, super.ID)
	seedPasskeyIdentity(t, database, target.ID)

	count, err := passkeys.ResetForAccount(ctx, super.ID, super.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)

	count, err = passkeys.ResetForAccount(ctx, super.ID, target.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 1, count)
}

// TestResetPasskeyRejectsOutOfScopeAccount 验证操作者不能重置数据范围外账号的 Passkey。
func TestResetPasskeyRejectsOutOfScopeAccount(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	passkeys := newTestPasskeyLogic(t, database)

	headquarters := seedDept(t, database, 0, "总部")
	branch := seedDept(t, database, 0, "分部")
	operator, _ := seedRoleAccount(t, database, "dept-ops", "dept")
	require.NoError(t, database.Model(&operator).Update("dept_id", headquarters.ID).Error)
	target := seedAccountInDept(t, database, "outsider", "outsider12345", branch.ID)
	seedPasskeyIdentity(t, database, target.ID)

	_, err := passkeys.ResetForAccount(ctx, operator.ID, target.ID)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAccountNotFound)

	var count int64
	require.NoError(t, database.Model(&model.AccountIdentity{}).
		Where("account_id = ?", target.ID).Count(&count).Error)
	assert.EqualValues(t, 1, count, "数据范围外的凭证不应被删除")
}

// TestPasskeyStepUpLocksAfterFailures 验证敏感操作的密码校验失败会累计并锁定，
// 即使随后输入正确密码也不能继续。
func TestPasskeyStepUpLocksAfterFailures(t *testing.T) {
	database := newTestDB(t)
	account := seedAccount(t, database, "vault", "correct-password", model.StatusEnabled)
	auth := NewAuthLogic(newTestAuthCore(t, database, func(core *svc.ServiceContext) {
		core.Config.Security.Login = config.LoginSecurity{MaxFailures: 3, LockDuration: time.Minute}
	}))

	ctx := context.Background()
	for i := 0; i < 3; i++ {
		require.ErrorIs(t, auth.VerifyPassword(ctx, account.ID, "wrong-password"), ErrOldPasswordMismatch)
	}
	require.ErrorIs(t, auth.VerifyPassword(ctx, account.ID, "correct-password"), ErrLoginLocked)
}
