package admin

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestAuditLogic(t *testing.T, database *gormDB) *AuditLogic {
	t.Helper()
	return NewAuditLogic(newTestServiceContext(t, database, func(core *svc.ServiceContext) {
		core.Config.Audit = config.Audit{Enabled: true, Retention: time.Hour}
	}))
}

func TestLoginWritesLoginLog(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "alice", "alice12345", model.StatusEnabled)
	auth := NewAuthLogic(newTestAuthCore(t, database, func(core *svc.ServiceContext) {
		core.Config.Audit = config.Audit{Enabled: true, Retention: time.Hour}
	}))

	meta := LoginMeta{IP: "203.0.113.5", UserAgent: "ua", RequestID: "req-login"}
	_, err := auth.LoginWithMeta(ctx, &LoginRequest{Username: "alice", Password: "alice12345"}, meta)
	require.NoError(t, err)

	var success model.LoginLog
	require.NoError(t, database.Order("id DESC").First(&success).Error)
	assert.Equal(t, account.ID, success.AccountID)
	assert.Equal(t, "alice", success.Username)
	assert.True(t, success.Success)
	assert.Empty(t, success.Reason)
	assert.Equal(t, meta.IP, success.IP)
	assert.Equal(t, meta.UserAgent, success.UserAgent)
	assert.Equal(t, meta.RequestID, success.RequestID)

	var stored model.Session
	require.NoError(t, database.Where("subject_type = ? AND subject_id = ?", model.SessionSubjectAccount, account.ID).First(&stored).Error)
	assert.Equal(t, meta.IP, stored.IP)
	assert.Equal(t, meta.UserAgent, stored.UserAgent)
	assert.False(t, stored.LastSeenAt.IsZero())

	_, err = auth.LoginWithMeta(ctx, &LoginRequest{Username: "alice", Password: "wrong-pass"}, meta)
	assert.ErrorIs(t, err, ErrInvalidCredentials)

	var failure model.LoginLog
	require.NoError(t, database.Where("success = ?", false).Order("id DESC").First(&failure).Error)
	assert.Equal(t, account.ID, failure.AccountID)
	assert.Equal(t, loginReasonInvalid, failure.Reason)

	disabled := seedAccount(t, database, "disabled", "disabled123", model.StatusDisabled)
	_, err = auth.LoginWithMeta(ctx, &LoginRequest{Username: "disabled", Password: "disabled123"}, meta)
	assert.ErrorIs(t, err, ErrAccountDisabled)
	var disabledLog model.LoginLog
	require.NoError(t, database.Where("account_id = ?", disabled.ID).Order("id DESC").First(&disabledLog).Error)
	assert.False(t, disabledLog.Success)
	assert.Equal(t, loginReasonDisabled, disabledLog.Reason)
}

// TestListLoginLogsFilters 验证登录日志筛选与分页。
func TestListLoginLogsFilters(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	audit := newTestAuditLogic(t, database)

	audit.RecordLogin(ctx, model.LoginLog{Username: "alice", IP: "1.1.1.1", Success: true})
	audit.RecordLogin(ctx, model.LoginLog{Username: "bob", IP: "2.2.2.2", Success: false, Reason: "invalid_credentials"})

	result, err := audit.ListLogins(ctx, 0, ListLoginsQuery{Username: "ali"})
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
	require.Len(t, result.List, 1)
	assert.Equal(t, "alice", result.List[0].Username)

	success := true
	result, err = audit.ListLogins(ctx, 0, ListLoginsQuery{Success: &success})
	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
	assert.True(t, result.List[0].Success)

	result, err = audit.ListLogins(ctx, 0, ListLoginsQuery{IP: "2.2.2.2"})
	require.NoError(t, err)
	require.Len(t, result.List, 1)
	assert.Equal(t, "bob", result.List[0].Username)
}

// TestAuditCleanup 验证超过保留期的日志会被清理。
func TestAuditCleanup(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	old := model.LoginLog{
		Username: "old", Success: true,
		CreatedAt: time.Now().Add(-2 * time.Hour),
	}
	require.NoError(t, database.Create(&old).Error)

	audit := newTestAuditLogic(t, database)
	audit.lastCleanup.Store(0) // 模拟已到清理时间
	audit.RecordLogin(ctx, model.LoginLog{Username: "new", Success: true})

	var count int64
	require.NoError(t, database.Model(&model.LoginLog{}).
		Where("username = ?", "old").Count(&count).Error)
	assert.Zero(t, count, "超过保留期的登录日志应被清理")
}
