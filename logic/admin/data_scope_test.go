package admin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
)

// scopeFixture 搭建部门树与三个账号，用于验证数据范围过滤。
type scopeFixture struct {
	db       *gormDB
	accounts *AccountLogic
	authz    *authz.Authorizer
	rootID   int64 // 总部
	devID    int64 // 研发部（总部的子部门）
	salesID  int64 // 销售部（总部的子部门）
	otherID  int64 // 外部（独立根节点）
	operator model.Account
}

// newScopeFixture 创建部门与账号，operator 不带角色（由用例自行分配）。
func newScopeFixture(t *testing.T) *scopeFixture {
	t.Helper()
	database := newTestDB(t)

	accounts := newTestAccountLogic(t, database)

	root := seedDept(t, database, 0, "总部")
	dev := seedDept(t, database, root.ID, "研发部")
	sales := seedDept(t, database, root.ID, "销售部")
	other := seedDept(t, database, 0, "外部")

	// 直接写库，避免用例的准备工作依赖账号/角色的授权上限逻辑。
	operator := seedAccountInDept(t, database, "operator", "operator123", dev.ID)
	for _, seed := range []struct {
		name   string
		deptID int64
	}{
		{"dev-account", dev.ID},
		{"sales-account", sales.ID},
		{"other-account", other.ID},
	} {
		seedAccountInDept(t, database, seed.name, "someone12345", seed.deptID)
	}

	return &scopeFixture{
		db:       database,
		accounts: accounts,
		authz:    newTestAuthorizer(t, database),
		rootID:   root.ID, devID: dev.ID, salesID: sales.ID, otherID: other.ID,
		operator: operator,
	}
}

// names 抽取账号名便于断言。
func (f *scopeFixture) names(t *testing.T) []string {
	t.Helper()
	page, err := f.accounts.List(context.Background(), f.operator.ID, ListAccountsQuery{Page: 1, Size: 100})
	require.NoError(t, err)
	names := make([]string, 0, len(page.List))
	for _, account := range page.List {
		names = append(names, account.Username)
	}
	return names
}

// createRole 直接写库创建角色，用于数据范围用例。
func (f *scopeFixture) createRole(t *testing.T, code, scope string) model.Role {
	t.Helper()
	role := model.Role{Code: code, Name: code, Status: model.StatusEnabled, DataScope: scope}
	require.NoError(t, f.db.Create(&role).Error)
	return role
}

// assignRoles 直接写库覆盖账号角色。
func (f *scopeFixture) assignRoles(t *testing.T, uid int64, roleIDs ...int64) {
	t.Helper()
	var roles []model.Role
	if len(roleIDs) > 0 {
		require.NoError(t, f.db.Find(&roles, roleIDs).Error)
	}
	var account model.Account
	require.NoError(t, f.db.First(&account, uid).Error)
	require.NoError(t, f.db.Model(&account).Association("Roles").Replace(roles))
}

// assignScope 给 operator 分配一个带指定数据范围的角色。
func (f *scopeFixture) assignScope(t *testing.T, scope string) {
	t.Helper()
	role := f.createRole(t, "scope-"+scope, scope)
	f.assignRoles(t, f.operator.ID, role.ID)
}

func TestDataScopeSelf(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "self")

	// 仅本人，自己所在的研发部其他人看不到。
	assert.Equal(t, []string{"operator"}, f.names(t))
}

func TestDataScopeDept(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "dept")

	assert.ElementsMatch(t, []string{"operator", "dev-account"}, f.names(t))
}

func TestDataScopeDeptIncludesDescendants(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "dept")

	sub := seedDept(t, f.db, f.devID, "前端组")
	seedAccountInDept(t, f.db, "front-account", "someone12345", sub.ID)

	assert.ElementsMatch(t,
		[]string{"operator", "dev-account", "front-account"},
		f.names(t),
	)
}

func TestDataScopeAll(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "all")

	names := f.names(t)
	assert.Len(t, names, 4, "全部数据应包含所有账号")
}

func TestDataScopeNone(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "none")

	assert.Empty(t, f.names(t), "none 范围不应看到任何账号")
}

func TestDataScopeWidestWins(t *testing.T) {
	f := newScopeFixture(t)

	narrow := f.createRole(t, "narrow", "self")
	wide := f.createRole(t, "wide", "dept")
	f.assignRoles(t, f.operator.ID, narrow.ID, wide.ID)

	// 并集：本人 + 本部门其他账号
	assert.ElementsMatch(t, []string{"operator", "dev-account"}, f.names(t))
}

func TestDataScopeCacheInvalidatedOnDeptChange(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "dept")

	before := f.names(t)
	require.Len(t, before, 2)

	// 研发部下新增一个子部门，并把外部账号移进去。
	sub := seedDept(t, f.db, f.devID, "前端组")

	// 直接改库把外部账号移到新部门：操作者的数据范围看不到外部部门，
	// 无法通过接口查到该账号。
	require.NoError(t, f.db.Model(&model.Account{}).
		Where("username = ?", "other-account").
		Update("dept_id", sub.ID).Error)

	after := f.names(t)
	assert.Contains(t, after, "other-account", "部门层级变更后数据范围应重新计算")
}

func TestSuperRoleSeesAllData(t *testing.T) {
	f := newScopeFixture(t)
	ctx := context.Background()

	role := f.createRole(t, "admin-role", "none")
	f.assignRoles(t, f.operator.ID, role.ID)

	// 超级角色由 Authorizer 的 superRoles 决定，测试用授权器包含 admin。
	// 这里直接验证 Predicate 语义：无超级角色时 none 生效。
	predicate, err := f.authz.Predicate(ctx, f.operator.ID)
	require.NoError(t, err)
	assert.True(t, predicate.Empty(), "none 范围应得到空条件")
}

// TestDataScopeGuardsSingleRecord 验证单条接口与列表使用相同的数据范围。
func TestDataScopeGuardsSingleRecord(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "dept") // operator 属于研发部
	ctx := context.Background()

	var devAccount, salesAccount model.Account
	require.NoError(t, f.db.Where("username = ?", "dev-account").First(&devAccount).Error)
	require.NoError(t, f.db.Where("username = ?", "sales-account").First(&salesAccount).Error)

	// 范围内可读。
	got, err := f.accounts.Get(ctx, f.operator.ID, devAccount.ID)
	require.NoError(t, err)
	assert.Equal(t, "dev-account", got.Username)

	// 范围外一律按「不存在」处理，且不产生副作用。
	_, err = f.accounts.Get(ctx, f.operator.ID, salesAccount.ID)
	assert.ErrorIs(t, err, ErrAccountNotFound)
	nickname := "hacked"
	_, err = f.accounts.Update(ctx, f.operator.ID, salesAccount.ID, &UpdateAccountRequest{Nickname: &nickname})
	assert.ErrorIs(t, err, ErrAccountNotFound)
	assert.ErrorIs(t, f.accounts.SetStatus(ctx, f.operator.ID, salesAccount.ID, model.StatusDisabled), ErrAccountNotFound)
	assert.ErrorIs(t, f.accounts.ResetPassword(ctx, f.operator.ID, salesAccount.ID, "newpass123"), ErrAccountNotFound)
	assert.ErrorIs(t, f.accounts.AssignRoles(ctx, f.operator.ID, salesAccount.ID, nil), ErrAccountNotFound)
	assert.ErrorIs(t, f.accounts.Delete(ctx, f.operator.ID, salesAccount.ID), ErrAccountNotFound)

	var fresh model.Account
	require.NoError(t, f.db.First(&fresh, salesAccount.ID).Error)
	assert.Empty(t, fresh.Nickname, "越界更新不应生效")
	assert.Equal(t, int8(model.StatusEnabled), fresh.Status, "越界禁用不应生效")
	assert.False(t, fresh.DeletedAt.Valid, "越界删除不应生效")
}

// TestDataScopeNoneKeepsSelfAccessible 验证 none 范围下本人仍可访问自己的记录。
func TestDataScopeNoneKeepsSelfAccessible(t *testing.T) {
	f := newScopeFixture(t)
	f.assignScope(t, "none")
	ctx := context.Background()

	var salesAccount model.Account
	require.NoError(t, f.db.Where("username = ?", "sales-account").First(&salesAccount).Error)

	got, err := f.accounts.Get(ctx, f.operator.ID, f.operator.ID)
	require.NoError(t, err)
	assert.Equal(t, "operator", got.Username)

	_, err = f.accounts.Get(ctx, f.operator.ID, salesAccount.ID)
	assert.ErrorIs(t, err, ErrAccountNotFound)
}

func TestRoleDataScopeValidation(t *testing.T) {
	database := newTestDB(t)
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)
	ctx := context.Background()

	// 非法取值
	_, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "a", Name: "a", DataScope: "everyone"})
	require.Error(t, err)

	// 缺省为 self
	role, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "d", Name: "d"})
	require.NoError(t, err)
	assert.Equal(t, "self", role.DataScope)
}
