package admin

import (
	"context"
	"testing"
	"time"

	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/permission"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// newTestDashboardLogic 使用测试依赖组装 DashboardLogic。
func newTestDashboardLogic(t *testing.T, database *gormDB, authorizer *authz.Authorizer) *DashboardLogic {
	t.Helper()
	return NewDashboardLogic(&svc.ServiceContext{
		DB:     database,
		Authz:  authorizer,
		Config: config.Config{Storage: config.Storage{Config: tenstorage.Config{Driver: "local"}}},
	})
}

func TestDashboardSummaryAndSystem(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	enabled := seedAccount(t, database, "enabled", "enabled123", model.StatusEnabled)
	_ = seedAccount(t, database, "disabled", "disabled123", model.StatusDisabled)
	require.NoError(t, database.Create(&model.Role{Code: "viewer", Name: "只读", Status: model.StatusEnabled}).Error)
	require.NoError(t, database.Create(&model.Dept{Name: "总部", Status: model.StatusEnabled}).Error)
	require.NoError(t, database.Create(&model.Menu{
		Name: "仪表盘", Permission: "dashboard:test", Type: model.MenuTypeMenu, Status: model.StatusEnabled,
	}).Error)
	require.NoError(t, database.Create(&model.Attachment{
		Name: "a.png", Path: "a.png", URL: "/uploads/a.png", Driver: "local",
		Mime: "image/png", Size: 1, Hash: "hash",
	}).Error)
	require.NoError(t, database.Create(&model.ScheduledTask{
		Name: "任务", CronExpr: "@every 1h", Handler: "test", Status: model.StatusEnabled,
	}).Error)
	require.NoError(t, database.Create(&model.Session{
		ID: "session-1", SubjectType: model.SessionSubjectAccount, SubjectID: enabled.ID, ExpiresAt: time.Now().Add(time.Hour),
	}).Error)
	userOnline := model.User{Username: "online-user", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&userOnline).Error)
	require.NoError(t, database.Create(&model.User{Username: "disabled-user", Status: model.StatusDisabled}).Error)
	now := time.Now()
	require.NoError(t, database.Model(&userOnline).Update("last_login_at", now).Error)
	require.NoError(t, database.Create(&model.Session{
		ID: "user-session-1", SubjectType: model.SessionSubjectUser, SubjectID: userOnline.ID, ExpiresAt: now.Add(time.Hour),
	}).Error)

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	require.NoError(t, database.Create(&model.LoginLog{
		AccountID: enabled.ID, Username: enabled.Username, Success: true, CreatedAt: today.Add(time.Hour),
	}).Error)
	require.NoError(t, database.Create(&model.LoginLog{
		AccountID: enabled.ID, Username: enabled.Username, Success: false, CreatedAt: today.Add(2 * time.Hour),
	}).Error)
	require.NoError(t, database.Create(&model.LoginLog{
		AccountID: enabled.ID, Username: enabled.Username, Success: true, CreatedAt: today.AddDate(0, 0, -1).Add(time.Hour),
	}).Error)
	require.NoError(t, database.Create(&model.OperationLog{
		AccountID: enabled.ID, Username: enabled.Username, Action: "POST /api/v1/accounts",
	}).Error)

	dashboard := newTestDashboardLogic(t, database, nil)
	summary, err := dashboard.Summary(ctx, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(2), summary.Accounts.Total)
	assert.Equal(t, int64(1), summary.Accounts.Enabled)
	assert.Equal(t, int64(1), summary.Accounts.Disabled)
	assert.Equal(t, int64(1), summary.Roles)
	assert.Equal(t, int64(1), summary.Depts)
	assert.Equal(t, int64(1), summary.Menus)
	assert.Equal(t, int64(1), summary.Attachments)
	assert.Equal(t, int64(1), summary.Tasks.Total)
	assert.Equal(t, int64(1), summary.Tasks.Enabled)
	assert.Equal(t, int64(1), summary.OnlineSessions)
	assert.Equal(t, int64(2), summary.Users.Total)
	assert.Equal(t, int64(1), summary.Users.Enabled)
	assert.Equal(t, int64(1), summary.Users.Disabled)
	assert.Equal(t, int64(2), summary.Users.TodayNew)
	assert.Equal(t, int64(1), summary.UserOnlineSessions)
	assert.Equal(t, int64(1), summary.UserTodayLogins)
	assert.Equal(t, int64(1), summary.Today.Success)
	assert.Equal(t, int64(1), summary.Today.Failed)
	require.Len(t, summary.LoginTrend, 7)
	assert.Equal(t, int64(1), summary.LoginTrend[5].Success, "昨天的成功登录应进入趋势")
	assert.Len(t, summary.RecentOperations, 1)
	assert.Len(t, summary.RecentLogins, 3)

	system := dashboard.System(ctx)
	assert.NotEmpty(t, system.GoVersion)
	assert.GreaterOrEqual(t, system.UptimeSeconds, int64(0))
	assert.Equal(t, "local", system.Storage)
	assert.False(t, system.Redis.Enabled)
	assert.Empty(t, system.DB.Error)
}

// TestDashboardSummaryRespectsDataScope 验证仪表盘统计与最近日志按操作者
// 的数据范围过滤，并受审计权限码约束。
func TestDashboardSummaryRespectsDataScope(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	opMenu := model.Menu{
		Name: "操作日志", Permission: permission.AuditOperationList,
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	loginMenu := model.Menu{
		Name: "登录日志", Permission: permission.AuditLoginList,
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&opMenu).Error)
	require.NoError(t, database.Create(&loginMenu).Error)

	operator, _ := seedRoleAccount(t, database, "operator", "dept", opMenu, loginMenu)
	deptA := seedDept(t, database, 0, "研发部")
	deptB := seedDept(t, database, 0, "销售部")
	require.NoError(t, database.Model(&operator).Update("dept_id", deptA.ID).Error)
	inA := seedAccountInDept(t, database, "in-a", "someone12345", deptA.ID)
	inB := seedAccountInDept(t, database, "in-b", "someone12345", deptB.ID)

	now := time.Now()
	require.NoError(t, database.Create(&model.Session{
		ID: "s-a", SubjectType: model.SessionSubjectAccount, SubjectID: inA.ID, ExpiresAt: now.Add(time.Hour),
	}).Error)
	require.NoError(t, database.Create(&model.Session{
		ID: "s-b", SubjectType: model.SessionSubjectAccount, SubjectID: inB.ID, ExpiresAt: now.Add(time.Hour),
	}).Error)
	require.NoError(t, database.Create(&model.OperationLog{
		AccountID: inA.ID, Username: inA.Username, Action: "POST /a",
	}).Error)
	require.NoError(t, database.Create(&model.OperationLog{
		AccountID: inB.ID, Username: inB.Username, Action: "POST /b",
	}).Error)
	require.NoError(t, database.Create(&model.LoginLog{
		AccountID: inA.ID, Username: inA.Username, Success: true,
	}).Error)
	require.NoError(t, database.Create(&model.LoginLog{
		AccountID: inB.ID, Username: inB.Username, Success: true,
	}).Error)
	require.NoError(t, database.Create(&model.Attachment{
		Name: "a.png", Path: "a.png", Driver: "local", UploaderType: model.UploaderTypeAccount, UploaderID: inA.ID,
	}).Error)
	require.NoError(t, database.Create(&model.Attachment{
		Name: "b.png", Path: "b.png", Driver: "local", UploaderType: model.UploaderTypeAccount, UploaderID: inB.ID,
	}).Error)

	dashboard := newTestDashboardLogic(t, database, newTestAuthorizer(t, database))
	summary, err := dashboard.Summary(ctx, operator.ID)
	require.NoError(t, err)

	assert.EqualValues(t, 2, summary.Accounts.Total, "只统计研发部账号")
	assert.EqualValues(t, 1, summary.OnlineSessions, "只统计范围内账号的会话")
	assert.EqualValues(t, 1, summary.Attachments, "只统计范围内账号的附件")
	assert.EqualValues(t, 1, summary.Depts, "部门数按数据范围过滤")
	require.Len(t, summary.RecentOperations, 1)
	assert.Equal(t, inA.Username, summary.RecentOperations[0].Username)
	require.Len(t, summary.RecentLogins, 1)
	assert.Equal(t, inA.Username, summary.RecentLogins[0].Username)
}
