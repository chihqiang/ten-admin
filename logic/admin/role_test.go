package admin

import (
	"context"
	"testing"

	"github.com/chihqiang/ten-go/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// newTestRoleLogic 组装 RoleLogic。
func newTestRoleLogic(t *testing.T, database *gormDB) *RoleLogic {
	t.Helper()
	return NewRoleLogic(&svc.ServiceContext{DB: database, Authz: newTestAuthorizer(t, database)})
}

// seedPermission 创建一条启用权限（权限码）。
func seedPermission(t *testing.T, database *gormDB, code string) model.Permission {
	t.Helper()
	item := model.Permission{
		Name: code, Code: code, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&item).Error)
	return item
}

func TestCreateRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	perm := seedPermission(t, database, "order:read")
	role, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{
		Code: "  sales  ", Name: "销售", Remark: "只能看订单", PermissionIDs: []int64{perm.ID},
	})
	require.NoError(t, err)
	assert.Equal(t, "sales", role.Code, "编码应去除首尾空格")
	assert.Equal(t, int8(model.StatusEnabled), role.Status)
	require.Len(t, role.Permissions, 1)
	assert.Equal(t, "order:read", role.Permissions[0].Code)
}

func TestCreateRoleValidation(t *testing.T) {
	database := newTestDB(t)
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)
	ctx := context.Background()

	_, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "", Name: "x"})
	assert.ErrorIs(t, err, rest.ErrBadRequest)
	_, err = roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "x", Name: ""})
	assert.ErrorIs(t, err, rest.ErrBadRequest)
	_, err = roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "x", Name: "x", PermissionIDs: []int64{999}})
	assert.ErrorIs(t, err, ErrPermissionNotFound)
}

func TestCreateRoleDuplicateCode(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	_, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "dup", Name: "一"})
	require.NoError(t, err)

	_, err = roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "dup", Name: "二"})
	require.Error(t, err)
	assert.Equal(t, 409, rest.StatusOf(err))
}

func TestUpdateRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	role, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "ops", Name: "运维"})
	require.NoError(t, err)

	name := "运维中心"
	disabled := model.StatusDisabled
	perm := seedPermission(t, database, "server:restart")
	updated, err := roles.Update(ctx, operator.ID, role.ID, &UpdateRoleRequest{
		Name: &name, Status: &disabled, PermissionIDs: []int64{perm.ID},
	})
	require.NoError(t, err)
	assert.Equal(t, "运维中心", updated.Name)
	assert.Equal(t, int8(model.StatusDisabled), updated.Status)
	require.Len(t, updated.Permissions, 1)

	// 非法状态被拒绝
	bad := int8(9)
	_, err = roles.Update(ctx, operator.ID, role.ID, &UpdateRoleRequest{Status: &bad})
	assert.ErrorIs(t, err, rest.ErrBadRequest)
}

func TestDeleteRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	role, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "temp", Name: "临时"})
	require.NoError(t, err)
	require.NoError(t, roles.Delete(ctx, operator.ID, role.ID))

	_, err = roles.Get(ctx, operator.ID, role.ID)
	assert.ErrorIs(t, err, ErrRoleNotFound)
}

func TestDeleteBuiltInRoleRejected(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	var admin model.Role
	require.NoError(t, database.Where("code = ?", "admin").First(&admin).Error)

	err := roles.Delete(ctx, operator.ID, admin.ID)
	assert.ErrorIs(t, err, ErrRoleBuiltIn)
}

func TestDeleteRoleInUseRejected(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	role, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "used", Name: "使用中"})
	require.NoError(t, err)
	account, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{Username: "someone", Password: "someone123"})
	require.NoError(t, err)
	require.NoError(t, accounts.AssignRoles(ctx, operator.ID, account.ID, []int64{role.ID}))

	err = roles.Delete(ctx, operator.ID, role.ID)
	assert.ErrorIs(t, err, ErrRoleInUse)
}

func TestAssignPermissionsToRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	role, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "viewer", Name: "只读"})
	require.NoError(t, err)

	first := seedPermission(t, database, "a:read")
	second := seedPermission(t, database, "b:read")

	require.NoError(t, roles.AssignPermissions(ctx, operator.ID, role.ID, []int64{first.ID, second.ID}))
	updated, err := roles.Get(ctx, operator.ID, role.ID)
	require.NoError(t, err)
	assert.Len(t, updated.Permissions, 2)

	// 覆盖为单个
	require.NoError(t, roles.AssignPermissions(ctx, operator.ID, role.ID, []int64{first.ID}))
	updated, err = roles.Get(ctx, operator.ID, role.ID)
	require.NoError(t, err)
	require.Len(t, updated.Permissions, 1)
	assert.Equal(t, "a:read", updated.Permissions[0].Code)

	assert.ErrorIs(t, roles.AssignPermissions(ctx, operator.ID, role.ID, []int64{999}), ErrPermissionNotFound)
}

func TestListRoles(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	for _, code := range []string{"alpha", "beta", "gamma"} {
		_, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: code, Name: code})
		require.NoError(t, err)
	}

	// 4 个角色：内置 admin + 新建的 3 个。
	page, err := roles.List(ctx, operator.ID, ListRolesQuery{Page: 1, Size: 2})
	require.NoError(t, err)
	assert.Equal(t, int64(4), page.Total)
	assert.Len(t, page.List, 2)

	filtered, err := roles.List(ctx, operator.ID, ListRolesQuery{Keyword: "et"})
	require.NoError(t, err)
	require.Len(t, filtered.List, 1)
	assert.Equal(t, "beta", filtered.List[0].Code)
}

// TestRoleOptions 验证下拉只返回启用角色。
func TestRoleOptions(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	_, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "enabled", Name: "启用"})
	require.NoError(t, err)
	disabled := model.StatusDisabled
	_, err = roles.Create(ctx, operator.ID, &CreateRoleRequest{
		Code: "disabled", Name: "禁用", Status: &disabled,
	})
	require.NoError(t, err)

	options, err := roles.Options(ctx, operator.ID)
	require.NoError(t, err)
	codes := make([]string, 0, len(options))
	for _, option := range options {
		codes = append(codes, option.Code)
	}
	assert.Contains(t, codes, "admin")
	assert.Contains(t, codes, "enabled")
	assert.NotContains(t, codes, "disabled")
}

// TestNonSuperCannotGrantPermissionBeyondOwn 验证不能把没有的权限码分配给角色。
func TestNonSuperCannotGrantPermissionBeyondOwn(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)

	owned := seedPermission(t, database, "order:read")
	manager, managerRole := seedRoleAccount(t, database, "manager", "dept", owned)
	other := seedPermission(t, database, "order:delete")

	err := roles.AssignPermissions(ctx, manager.ID, managerRole.ID, []int64{other.ID})
	assert.ErrorIs(t, err, ErrGrantExceedsOperator)

	// 自己拥有的权限仍可分配。
	require.NoError(t, roles.AssignPermissions(ctx, manager.ID, managerRole.ID, []int64{owned.ID}))

	// 不能把没有的权限放进新角色。
	_, err = roles.Create(ctx, manager.ID, &CreateRoleRequest{
		Code: "sneaky", Name: "越权", PermissionIDs: []int64{other.ID},
	})
	assert.ErrorIs(t, err, ErrGrantExceedsOperator)

	// 落在自身权限与范围内的角色可以创建。
	_, err = roles.Create(ctx, manager.ID, &CreateRoleRequest{
		Code: "delegated", Name: "授权", DataScope: "dept", PermissionIDs: []int64{owned.ID},
	})
	require.NoError(t, err)
}

// TestNonSuperCannotGrantBroaderDataScope 验证不能创建数据范围高于自己的角色。
func TestNonSuperCannotGrantBroaderDataScope(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	manager, _ := seedRoleAccount(t, database, "manager", "dept")

	_, err := roles.Create(ctx, manager.ID, &CreateRoleRequest{
		Code: "all-scope", Name: "全部数据", DataScope: "all",
	})
	assert.ErrorIs(t, err, ErrGrantExceedsOperator)

	_, err = roles.Create(ctx, manager.ID, &CreateRoleRequest{
		Code: "self-scope", Name: "仅本人", DataScope: "self",
	})
	require.NoError(t, err)
}

// TestNonSuperCannotTouchSuperRole 验证内置超管角色受保护。
func TestNonSuperCannotTouchSuperRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	root := seedOperator(t, database)
	manager, _ := seedRoleAccount(t, database, "manager", "all")

	var admin model.Role
	require.NoError(t, database.Where("code = ?", "admin").First(&admin).Error)

	name := "被改名的超管"
	_, err := roles.Update(ctx, manager.ID, admin.ID, &UpdateRoleRequest{Name: &name})
	assert.ErrorIs(t, err, ErrSuperRoleProtected)
	assert.ErrorIs(t, roles.AssignPermissions(ctx, manager.ID, admin.ID, nil), ErrSuperRoleProtected)
	assert.ErrorIs(t, roles.Delete(ctx, manager.ID, admin.ID), ErrRoleBuiltIn)

	// 超级管理员也不能禁用超管角色，避免全员失去超管身份。
	disabled := model.StatusDisabled
	_, err = roles.Update(ctx, root.ID, admin.ID, &UpdateRoleRequest{Status: &disabled})
	assert.ErrorIs(t, err, ErrSuperRoleDisabled)
}

// TestNonSuperCannotManageBroaderRole 验证不能修改数据范围或权限更高的角色。
func TestNonSuperCannotManageBroaderRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	root := seedOperator(t, database)
	manager, _ := seedRoleAccount(t, database, "manager", "dept")

	high, err := roles.Create(ctx, root.ID, &CreateRoleRequest{
		Code: "high", Name: "高权限", DataScope: "all",
	})
	require.NoError(t, err)

	name := "篡改"
	_, err = roles.Update(ctx, manager.ID, high.ID, &UpdateRoleRequest{Name: &name})
	assert.ErrorIs(t, err, ErrGrantExceedsOperator)
	assert.ErrorIs(t, roles.Delete(ctx, manager.ID, high.ID), ErrGrantExceedsOperator)
}

// TestRoleOptionsFiltersByGrant 验证非超管只看到自己能授予的角色。
func TestRoleOptionsFiltersByGrant(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	root := ensureOperator(t, database)
	manager, _ := seedRoleAccount(t, database, "manager", "dept")

	_, err := roles.Create(ctx, root.ID, &CreateRoleRequest{
		Code: "all-scope", Name: "全部数据", DataScope: "all",
	})
	require.NoError(t, err)

	options, err := roles.Options(ctx, manager.ID)
	require.NoError(t, err)
	codes := make([]string, 0, len(options))
	for _, option := range options {
		codes = append(codes, option.Code)
	}
	assert.Contains(t, codes, "manager-role")
	assert.NotContains(t, codes, "admin")
	assert.NotContains(t, codes, "all-scope")
}

// TestRoleListAndGetFilterByGrant 验证角色列表与详情受操作者可管理范围限制。
func TestRoleListAndGetFilterByGrant(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	root := ensureOperator(t, database)
	manager, _ := seedRoleAccount(t, database, "manager", "dept")

	allScope, err := roles.Create(ctx, root.ID, &CreateRoleRequest{
		Code: "all-scope", Name: "全部数据", DataScope: "all",
	})
	require.NoError(t, err)

	page, err := roles.List(ctx, manager.ID, ListRolesQuery{Page: 1, Size: 100})
	require.NoError(t, err)
	codes := make([]string, 0, len(page.List))
	for _, role := range page.List {
		codes = append(codes, role.Code)
	}
	assert.Contains(t, codes, "manager-role")
	assert.NotContains(t, codes, "admin")
	assert.NotContains(t, codes, "all-scope")

	_, err = roles.Get(ctx, manager.ID, allScope.ID)
	assert.ErrorIs(t, err, ErrRoleNotFound)
}

// TestDeletedRoleCodeCanBeReused 验证软删除的角色不会永久占用编码。
func TestDeletedRoleCodeCanBeReused(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	roles := newTestRoleLogic(t, database)
	operator := ensureOperator(t, database)

	role, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "reusable", Name: "可复用"})
	require.NoError(t, err)
	require.NoError(t, roles.Delete(ctx, operator.ID, role.ID))

	recreated, err := roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: "reusable", Name: "重新创建"})
	require.NoError(t, err)
	assert.NotEqual(t, role.ID, recreated.ID)
}
