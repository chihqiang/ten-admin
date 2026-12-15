package admin

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// seedOperator 创建拥有超级角色的操作者，数据范围不受限。
func seedOperator(t *testing.T, database *gormDB) model.Account {
	t.Helper()
	return seedAccount(t, database, "root", "root12345", model.StatusEnabled,
		model.Role{Code: "admin", Name: "超级管理员", Status: model.StatusEnabled})
}

// newTestAccountLogic 组装 AccountLogic。
func newTestAccountLogic(t *testing.T, database *gormDB) *AccountLogic {
	t.Helper()
	return NewAccountLogic(newTestServiceContext(t, database, func(core *svc.ServiceContext) {
		core.Config.Security.Password = config.Password{MinLength: 8}
		core.Authz = newTestAuthorizer(t, database)
		core.AccountSession = session.NewAccountSession(database)
	}))
}

func TestCreateAccount(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	status := model.StatusEnabled
	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "  alice  ",
		Password: "alice12345",
		Nickname: "Alice",
		Email:    "a@example.com",
		Status:   &status,
	})
	require.NoError(t, err)
	assert.NotZero(t, account.ID)
	assert.Equal(t, "alice", account.Username, "账号名应去除首尾空格")
	assert.Empty(t, account.Password, "不应返回密码")
	assert.Equal(t, int8(model.StatusEnabled), account.Status)
}

func TestCreateAccountValidation(t *testing.T) {
	database := newTestDB(t)
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)
	ctx := context.Background()

	_, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "", Password: "12345678"})
	assert.ErrorIs(t, err, rest.ErrBadRequest)

	_, err = accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "bob", Password: "123"})
	assert.ErrorIs(t, err, commonlogic.ErrPasswordTooShort)
}

func TestCreateAccountDuplicateUsername(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	_, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "dup", Password: "dup123456"})
	require.NoError(t, err)

	_, err = accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "dup", Password: "dup123456"})
	require.Error(t, err)
	assert.Equal(t, 409, rest.StatusOf(err), "重复账号名应映射为 409")
}

// TestDeleteAccountAllowsUsernameReuse 验证软删除账号后可以重建同名账号。
func TestDeleteAccountAllowsUsernameReuse(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	created, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "reuse", Password: "reuse12345"})
	require.NoError(t, err)
	require.NoError(t, accounts.Delete(ctx, operator.ID, created.ID))

	recreated, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "reuse", Password: "reuse12345"})
	require.NoError(t, err, "软删除后应允许重新创建同名账号")
	assert.NotEqual(t, created.ID, recreated.ID)
}

func TestCreateAccountWithUnknownRole(t *testing.T) {
	database := newTestDB(t)
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	_, err := accounts.Create(context.Background(), operator.ID, &CreateAccountRequest{
		Username: "carol", Password: "carol12345", RoleIDs: []int64{999},
	})
	assert.ErrorIs(t, err, ErrRoleNotFound)
}

// TestCreateAccountRejectsSuperRole 验证普通管理员不能通过创建账号授予超管角色。
func TestCreateAccountRejectsSuperRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	seedOperator(t, database)

	var adminRole model.Role
	require.NoError(t, database.Where("code = ?", "admin").First(&adminRole).Error)
	manager := seedAccount(t, database, "manager", "manager12345", model.StatusEnabled)

	_, err := accounts.Create(ctx, manager.ID, &CreateAccountRequest{
		Username: "eve", Password: "eve1234567", RoleIDs: []int64{adminRole.ID},
	})
	assert.ErrorIs(t, err, ErrSuperRoleGrant)
}

// TestCreateAccountRejectsDeptOutOfScope 验证操作者不能把账号建在自己数据范围外的部门。
func TestCreateAccountRejectsDeptOutOfScope(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)

	deptA := model.Dept{Name: "研发部", Status: model.StatusEnabled}
	deptB := model.Dept{Name: "外部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&deptA).Error)
	require.NoError(t, database.Create(&deptB).Error)

	manager, _ := seedRoleAccount(t, database, "manager", "dept")
	require.NoError(t, database.Model(&manager).Update("dept_id", deptA.ID).Error)

	_, err := accounts.Create(ctx, manager.ID, &CreateAccountRequest{
		Username: "outsider", Password: "outsider123", DeptID: deptB.ID,
	})
	assert.ErrorIs(t, err, ErrDeptOutOfScope)

	_, err = accounts.Create(ctx, manager.ID, &CreateAccountRequest{
		Username: "insider", Password: "insider123", DeptID: deptA.ID,
	})
	require.NoError(t, err)
}

func TestListAccounts(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	for _, name := range []string{"alice", "bob", "carol"} {
		_, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: name, Password: name + "12345"})
		require.NoError(t, err)
	}

	page, err := accounts.List(ctx, operator.ID, ListAccountsQuery{Page: 1, Size: 2})
	require.NoError(t, err)
	assert.Equal(t, int64(4), page.Total, "3 个新账号 + 1 个操作者")
	assert.Len(t, page.List, 2)
	assert.Equal(t, 1, page.Page)
	assert.Equal(t, 2, page.Size)

	filtered, err := accounts.List(ctx, operator.ID, ListAccountsQuery{Keyword: "bo"})
	require.NoError(t, err)
	require.Len(t, filtered.List, 1)
	assert.Equal(t, "bob", filtered.List[0].Username)
}

func TestListAccountsStatusFilter(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	disabled := model.StatusDisabled
	_, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "off", Password: "off1234567", Status: &disabled,
	})
	require.NoError(t, err)
	_, err = accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "on", Password: "on12345678"})
	require.NoError(t, err)

	status := model.StatusDisabled
	result, err := accounts.List(ctx, operator.ID, ListAccountsQuery{Status: &status})
	require.NoError(t, err)
	require.Len(t, result.List, 1)
	assert.Equal(t, "off", result.List[0].Username)
}

// TestListAccountsDeptFilter 验证按部门筛选与「包含下级部门」。
func TestListAccountsDeptFilter(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	root := model.Dept{Name: "总部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&root).Error)
	child := model.Dept{ParentID: root.ID, Name: "研发部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&child).Error)
	other := model.Dept{Name: "外部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&other).Error)

	for _, seed := range []struct {
		name   string
		deptID int64
	}{
		{"in-root", root.ID}, {"in-child", child.ID}, {"in-other", other.ID},
	} {
		_, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
			Username: seed.name, Password: "someone12345", DeptID: seed.deptID,
		})
		require.NoError(t, err)
	}

	names := func(query ListAccountsQuery) []string {
		page, err := accounts.List(ctx, operator.ID, query)
		require.NoError(t, err)
		out := make([]string, 0, len(page.List))
		for _, account := range page.List {
			out = append(out, account.Username)
		}
		return out
	}

	assert.ElementsMatch(t, []string{"in-root"}, names(ListAccountsQuery{DeptID: root.ID}))
	assert.ElementsMatch(t, []string{"in-root", "in-child"},
		names(ListAccountsQuery{DeptID: root.ID, IncludeChildDepts: true}))
	assert.ElementsMatch(t, []string{"in-child"}, names(ListAccountsQuery{DeptID: child.ID}))
}

func TestUpdateAccount(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "dave", Password: "dave12345"})
	require.NoError(t, err)

	nickname := "Dave"
	email := "d@example.com"
	updated, err := accounts.Update(ctx, operator.ID, account.ID, &UpdateAccountRequest{Nickname: &nickname, Email: &email})
	require.NoError(t, err)
	assert.Equal(t, "Dave", updated.Nickname)
	assert.Equal(t, "d@example.com", updated.Email)

	// 空更新不改动任何字段。
	same, err := accounts.Update(ctx, operator.ID, account.ID, &UpdateAccountRequest{})
	require.NoError(t, err)
	assert.Equal(t, updated.UpdatedAt, same.UpdatedAt)

	// 非法状态应被拒绝。
	bad := int8(9)
	_, err = accounts.Update(ctx, operator.ID, account.ID, &UpdateAccountRequest{Status: &bad})
	assert.ErrorIs(t, err, rest.ErrBadRequest)
}

func TestUpdateUnknownAccount(t *testing.T) {
	database := newTestDB(t)
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	_, err := accounts.Update(context.Background(), operator.ID, 999, &UpdateAccountRequest{})
	assert.ErrorIs(t, err, ErrAccountNotFound)
}

func TestDeleteAccount(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "erin", Password: "erin12345"})
	require.NoError(t, err)

	require.NoError(t, accounts.Delete(ctx, operator.ID, account.ID))
	_, err = accounts.Get(ctx, operator.ID, account.ID)
	assert.ErrorIs(t, err, ErrAccountNotFound)

	assert.ErrorIs(t, accounts.Delete(ctx, operator.ID, 999), ErrAccountNotFound)
}

func TestDeleteSelfIsRejected(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "frank", Password: "frank1234"})
	require.NoError(t, err)

	err = accounts.Delete(ctx, account.ID, account.ID)
	assert.ErrorIs(t, err, ErrCannotDeleteSelf)
}

func TestSetStatus(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "gina", Password: "gina12345"})
	require.NoError(t, err)

	require.NoError(t, accounts.SetStatus(ctx, operator.ID, account.ID, model.StatusDisabled))
	updated, err := accounts.Get(ctx, operator.ID, account.ID)
	require.NoError(t, err)
	assert.Equal(t, int8(model.StatusDisabled), updated.Status, "禁用状态必须真实写入")

	require.NoError(t, accounts.SetStatus(ctx, operator.ID, account.ID, model.StatusEnabled))
	assert.Error(t, accounts.SetStatus(ctx, operator.ID, account.ID, 9), "非法状态应被拒绝")
	assert.ErrorIs(t, accounts.SetStatus(ctx, operator.ID, 999, model.StatusEnabled), ErrAccountNotFound)
}

func TestResetPassword(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	auth := newTestAuthLogic(t, database)
	operator := ensureOperator(t, database)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "hank", Password: "hank12345"})
	require.NoError(t, err)

	assert.ErrorIs(t, accounts.ResetPassword(ctx, operator.ID, account.ID, "short"), commonlogic.ErrPasswordTooShort)
	require.NoError(t, accounts.ResetPassword(ctx, operator.ID, account.ID, "newpass123"))

	_, err = auth.Login(ctx, &LoginRequest{Username: "hank", Password: "newpass123"}, "127.0.0.1")
	require.NoError(t, err)
}

func TestAssignRoles(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	role := model.Role{Code: "viewer", Name: "只读", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&role).Error)

	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "ivy", Password: "ivy123456"})
	require.NoError(t, err)

	require.NoError(t, accounts.AssignRoles(ctx, operator.ID, account.ID, []int64{role.ID}))
	updated, err := accounts.Get(ctx, operator.ID, account.ID)
	require.NoError(t, err)
	require.Len(t, updated.Roles, 1)
	assert.Equal(t, "viewer", updated.Roles[0].Code)

	// 重复 ID 不应误判为「角色不存在」。
	require.NoError(t, accounts.AssignRoles(ctx, operator.ID, account.ID, []int64{role.ID, role.ID}))

	// 空集合清空角色。
	require.NoError(t, accounts.AssignRoles(ctx, operator.ID, account.ID, nil))
	updated, err = accounts.Get(ctx, operator.ID, account.ID)
	require.NoError(t, err)
	assert.Empty(t, updated.Roles)
}

// TestNonSuperCannotManageSuperAccount 验证普通管理员无法接管超管账号。
func TestNonSuperCannotManageSuperAccount(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	root := seedOperator(t, database)
	manager, _ := seedRoleAccount(t, database, "manager", "all") // 数据范围足够，正好能触达超管

	nickname := "hacked"
	_, err := accounts.Update(ctx, manager.ID, root.ID, &UpdateAccountRequest{Nickname: &nickname})
	assert.ErrorIs(t, err, ErrSuperRoleProtected)

	assert.ErrorIs(t, accounts.SetStatus(ctx, manager.ID, root.ID, model.StatusDisabled), ErrSuperRoleProtected)
	assert.ErrorIs(t, accounts.ResetPassword(ctx, manager.ID, root.ID, "newpass123"), ErrSuperRoleProtected)
	assert.ErrorIs(t, accounts.AssignRoles(ctx, manager.ID, root.ID, nil), ErrSuperRoleProtected)
	assert.ErrorIs(t, accounts.Delete(ctx, manager.ID, root.ID), ErrSuperRoleProtected)
}

// TestLastSuperAdminProtection 验证不能禁用或降级最后一个启用的超管。
func TestLastSuperAdminProtection(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	root := seedOperator(t, database)

	var adminRole model.Role
	require.NoError(t, database.Where("code = ?", "admin").First(&adminRole).Error)
	second := seedAccount(t, database, "root2", "root12345", model.StatusEnabled, adminRole)

	// 还有其他超管时允许降级另一个超管。
	require.NoError(t, accounts.AssignRoles(ctx, root.ID, second.ID, nil), "还有其他超管时允许降级")
	assert.ErrorIs(t, accounts.AssignRoles(ctx, root.ID, root.ID, nil), ErrLastSuperAdmin,
		"最后一个超管不能自我降级")

	// 自我禁用由更早的规则拦截，不再走到“最后一个超管”判断。
	assert.ErrorIs(t, accounts.SetStatus(ctx, root.ID, root.ID, model.StatusDisabled), ErrCannotDisableSelf)
}

// TestAccountDeptChangeInvalidatesGrantCache 验证改部门后授权缓存立即失效。
func TestAccountDeptChangeInvalidatesGrantCache(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	authorizer := authz.New(ctx, database, []string{"admin"}, time.Minute)
	accounts := NewAccountLogic(newTestServiceContext(t, database, func(core *svc.ServiceContext) {
		core.Authz = authorizer
		core.AccountSession = session.NewAccountSession(database)
	}))

	operator := seedOperator(t, database)
	deptA := model.Dept{Name: "研发部", Status: model.StatusEnabled}
	deptB := model.Dept{Name: "销售部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&deptA).Error)
	require.NoError(t, database.Create(&deptB).Error)

	scoped, _ := seedRoleAccount(t, database, "scoped", "dept")
	require.NoError(t, database.Model(&scoped).Update("dept_id", deptA.ID).Error)
	seedAccountInDept(t, database, "other", "other12345", deptB.ID)

	names := func() []string {
		page, err := accounts.List(ctx, scoped.ID, ListAccountsQuery{Page: 1, Size: 100})
		require.NoError(t, err)
		out := make([]string, 0, len(page.List))
		for _, account := range page.List {
			out = append(out, account.Username)
		}
		return out
	}

	assert.ElementsMatch(t, []string{"scoped"}, names(), "首次查询后数据范围已进入缓存")

	_, err := accounts.Update(ctx, operator.ID, scoped.ID, &UpdateAccountRequest{DeptID: &deptB.ID})
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{"scoped", "other"}, names(),
		"改部门后应立刻看到新部门的账号")
}

// TestUpdateProfile 验证个人资料编辑只影响资料字段。
func TestUpdateProfile(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "profile", "profile12345", model.StatusEnabled)
	auth := newTestAuthLogic(t, database)

	nickname := "新昵称"
	email := "new@example.com"
	phone := "13800000000"
	avatar := "https://cdn.example.com/avatar.png"
	updated, err := auth.UpdateProfile(ctx, account.ID, &UpdateProfileRequest{
		Nickname: &nickname, Email: &email, Phone: &phone, Avatar: &avatar,
	})
	require.NoError(t, err)
	assert.Equal(t, nickname, updated.Nickname)
	assert.Equal(t, email, updated.Email)
	assert.Equal(t, phone, updated.Phone)
	assert.Equal(t, avatar, updated.Avatar)
	assert.Empty(t, updated.Password, "不应返回密码")

	// 清空字段。
	empty := ""
	cleared, err := auth.UpdateProfile(ctx, account.ID, &UpdateProfileRequest{Phone: &empty})
	require.NoError(t, err)
	assert.Empty(t, cleared.Phone)
	assert.Equal(t, email, cleared.Email, "未提供的字段保持不变")

	badEmail := "not-an-email"
	_, err = auth.UpdateProfile(ctx, account.ID, &UpdateProfileRequest{Email: &badEmail})
	assert.ErrorIs(t, err, ErrInvalidEmail)

	displayEmail := "Name <a@example.com>"
	_, err = auth.UpdateProfile(ctx, account.ID, &UpdateProfileRequest{Email: &displayEmail})
	assert.ErrorIs(t, err, ErrInvalidEmail, "不接受带显示名的邮箱")

	longName := strings.Repeat("a", maxNicknameLen+1)
	_, err = auth.UpdateProfile(ctx, account.ID, &UpdateProfileRequest{Nickname: &longName})
	assert.ErrorIs(t, err, ErrProfileFieldTooLong)
}

// TestPasswordPolicy 验证可配置的密码长度与复杂度要求。
func TestPasswordPolicy(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	policy := config.Password{MinLength: 10, RequireUpper: true, RequireDigit: true}
	accounts := NewAccountLogic(newTestServiceContext(t, database, func(core *svc.ServiceContext) {
		core.Config.Security.Password = policy
		core.Authz = newTestAuthorizer(t, database)
		core.AccountSession = session.NewAccountSession(database)
	}))
	operator := ensureOperator(t, database)

	_, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "short", Password: "Ab1",
	})
	assert.ErrorIs(t, err, commonlogic.ErrPasswordTooShort)

	_, err = accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "lower", Password: "abcdefghij",
	})
	assert.ErrorIs(t, err, commonlogic.ErrPasswordTooWeak)

	created, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "strong", Password: "Abcdefgh12",
	})
	require.NoError(t, err)
	assert.True(t, created.MustChangePassword, "新账号默认需要改密")

	auth := NewAuthLogic(newTestAuthCore(t, database, func(core *svc.ServiceContext) {
		core.Config.Security.Password = policy
	}))
	err = auth.ChangePassword(ctx, created.ID, &ChangePasswordRequest{
		OldPassword: "Abcdefgh12", NewPassword: "abcdefghij",
	})
	assert.ErrorIs(t, err, commonlogic.ErrPasswordTooWeak)
}

// TestCannotDisableOrResetOwnPassword 验证管理员不能把自己禁用，也不能
// 绕过原密码通过账号管理接口重置自己的密码。
func TestCannotDisableOrResetOwnPassword(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	assert.ErrorIs(t,
		accounts.SetStatus(ctx, operator.ID, operator.ID, model.StatusDisabled),
		ErrCannotDisableSelf)
	assert.ErrorIs(t,
		accounts.ResetPassword(ctx, operator.ID, operator.ID, "newpass12345"),
		ErrSelfPasswordReset)
}
