package authz

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// seedPolicyAccount 创建带指定数据范围与菜单的普通账号。
func seedPolicyAccount(t *testing.T, database *gorm.DB, username, scope string, menus ...model.Menu) model.Account {
	t.Helper()
	role := model.Role{
		Code: username + "-role", Name: username,
		Status: model.StatusEnabled, DataScope: scope,
	}
	require.NoError(t, database.Create(&role).Error)
	if len(menus) > 0 {
		require.NoError(t, database.Model(&role).Association("Menus").Replace(menus))
	}
	account := model.Account{Username: username, Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&account).Error)
	require.NoError(t, database.Model(&account).Association("Roles").Replace([]model.Role{role}))
	return account
}

func TestEnsureCanGrantPermissionAndMenus(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	owned := model.Menu{
		Name: "查看订单", Permission: "order:read",
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&owned).Error)
	viewer := seedPolicyAccount(t, database, "viewer", "self", owned)
	authorizer := New(ctx, database, []string{"admin"}, 0)

	require.NoError(t, authorizer.EnsureCanGrantPermission(ctx, viewer.ID, "order:read"))
	require.NoError(t, authorizer.EnsureCanGrantPermission(ctx, viewer.ID, ""))
	assert.ErrorIs(t, authorizer.EnsureCanGrantPermission(ctx, viewer.ID, "order:delete"),
		ErrGrantExceedsOperator)

	other := model.Menu{
		Name: "删除订单", Permission: "order:delete",
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	assert.ErrorIs(t, authorizer.EnsureCanGrantMenus(ctx, viewer.ID, []model.Menu{other}),
		ErrGrantExceedsOperator)
	require.NoError(t, authorizer.EnsureCanGrantMenus(ctx, viewer.ID, []model.Menu{owned}))
}

func TestEnsureCanGrantDataScopeAndDeptScope(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	deptA := model.Dept{Name: "研发部", Status: model.StatusEnabled}
	deptB := model.Dept{Name: "外部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&deptA).Error)
	require.NoError(t, database.Create(&deptB).Error)

	manager := seedPolicyAccount(t, database, "manager", "dept")
	require.NoError(t, database.Model(&manager).
		Updates(map[string]any{"dept_id": deptA.ID, "status": model.StatusEnabled}).Error)

	authorizer := New(ctx, database, []string{"admin"}, 0)
	require.NoError(t, authorizer.EnsureCanGrantDataScope(ctx, manager.ID, "dept"))
	assert.ErrorIs(t, authorizer.EnsureCanGrantDataScope(ctx, manager.ID, "all"),
		ErrGrantExceedsOperator)

	require.NoError(t, authorizer.EnsureDeptInScope(ctx, manager.ID, deptA.ID))
	assert.ErrorIs(t, authorizer.EnsureDeptInScope(ctx, manager.ID, deptB.ID), ErrDeptOutOfScope)
	assert.ErrorIs(t, authorizer.EnsureDeptInScope(ctx, manager.ID, 0), ErrDeptOutOfScope,
		"非受限操作者不能把账号移出部门范围")

	require.NoError(t, authorizer.EnsureCanManageDept(ctx, manager.ID, deptA.ID))
	assert.ErrorIs(t, authorizer.EnsureCanManageDept(ctx, manager.ID, deptB.ID), ErrDeptOutOfScope)
	assert.ErrorIs(t, authorizer.EnsureCanManageDept(ctx, manager.ID, 0), ErrDeptOutOfScope)
}

func TestEnsureCanGrantAndManageRoles(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	adminRole := model.Role{Code: "admin", Name: "超管", Status: model.StatusEnabled, DataScope: "self"}
	allRole := model.Role{Code: "all-role", Name: "全部数据", Status: model.StatusEnabled, DataScope: "all"}
	selfRole := model.Role{Code: "self-role", Name: "仅本人", Status: model.StatusEnabled, DataScope: "self"}
	for _, role := range []*model.Role{&adminRole, &allRole, &selfRole} {
		require.NoError(t, database.Create(role).Error)
	}

	viewer := seedPolicyAccount(t, database, "viewer", "self")
	authorizer := New(ctx, database, []string{"admin"}, 0)
	assert.True(t, authorizer.IsSuperRole("admin"))
	assert.False(t, authorizer.IsSuperRole("self-role"))

	assert.ErrorIs(t, authorizer.EnsureCanGrantRoles(ctx, viewer.ID, []model.Role{adminRole}),
		ErrSuperRoleGrant)
	assert.ErrorIs(t, authorizer.EnsureCanManageRoles(ctx, viewer.ID, []model.Role{adminRole}),
		ErrSuperRoleProtected, "管理超管角色与授予超管角色应返回不同错误")
	assert.ErrorIs(t, authorizer.EnsureCanGrantRoles(ctx, viewer.ID, []model.Role{allRole}),
		ErrGrantExceedsOperator)
	require.NoError(t, authorizer.EnsureCanGrantRoles(ctx, viewer.ID, []model.Role{selfRole}))

	assert.ErrorIs(t, authorizer.EnsureCanUseSuperRoleCode(ctx, viewer.ID, "admin"),
		ErrSuperRoleProtected)
	require.NoError(t, authorizer.EnsureCanUseSuperRoleCode(ctx, viewer.ID, "self-role"))

	root := model.Account{Username: "root", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&root).Error)
	require.NoError(t, database.Model(&root).Association("Roles").Replace([]model.Role{adminRole}))
	require.NoError(t, authorizer.EnsureCanGrantRoles(ctx, root.ID, []model.Role{adminRole, allRole}))
	require.NoError(t, authorizer.EnsureCanUseSuperRoleCode(ctx, root.ID, "admin"))
	require.NoError(t, authorizer.EnsureCanManageDept(ctx, root.ID, 0), "超管可以管理根部门")
}
