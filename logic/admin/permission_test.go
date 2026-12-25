package admin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestPermissionLogic(t *testing.T, database *gormDB) *PermissionLogic {
	t.Helper()
	return NewPermissionLogic(&svc.ServiceContext{
		DB:    database,
		Authz: newTestAuthorizer(t, database),
	})
}

func TestPermissionCRUD(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	logic := newTestPermissionLogic(t, database)

	created, err := logic.Create(ctx, &CreatePermissionRequest{
		Code: "order:read", Name: "查看订单", Sort: 10, Remark: "备注",
	})
	require.NoError(t, err)
	assert.False(t, created.BuiltIn)

	_, err = logic.Create(ctx, &CreatePermissionRequest{Code: "order:read", Name: "重复"})
	assert.ErrorIs(t, err, ErrPermissionCodeExists)

	name := "订单查看"
	updated, err := logic.Update(ctx, created.ID, &UpdatePermissionRequest{Name: &name})
	require.NoError(t, err)
	assert.Equal(t, name, updated.Name)

	disabled, err := logic.SetStatus(ctx, created.ID, model.StatusDisabled)
	require.NoError(t, err)
	assert.Equal(t, int8(model.StatusDisabled), disabled.Status)

	// 删除权限时应清理角色关联。
	role := model.Role{Code: "assigned", Name: "已分配", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&role).Error)
	require.NoError(t, database.Model(&role).Association("Permissions").Replace([]model.Permission{*created}))
	require.NoError(t, logic.Delete(ctx, created.ID))

	var reloaded model.Role
	require.NoError(t, database.Preload("Permissions").First(&reloaded, role.ID).Error)
	assert.Empty(t, reloaded.Permissions)

	// 软删除后可复用同一权限码。
	_, err = logic.Create(ctx, &CreatePermissionRequest{Code: "order:read", Name: "重建"})
	require.NoError(t, err)
}

func TestPermissionGroupRelation(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	logic := newTestPermissionLogic(t, database)

	group := model.PermissionGroup{Name: "订单管理", Sort: 10}
	require.NoError(t, database.Create(&group).Error)

	created, err := logic.Create(ctx, &CreatePermissionRequest{
		Code: "order:read", Name: "查看订单", GroupID: group.ID,
	})
	require.NoError(t, err)
	require.NotNil(t, created.Group)
	assert.Equal(t, "订单管理", created.Group.Name)

	groups, err := logic.Groups(ctx)
	require.NoError(t, err)
	require.Len(t, groups, 1)
	assert.Equal(t, int64(group.ID), groups[0].ID)

	options, err := logic.Options(ctx, ensureOperator(t, database).ID)
	require.NoError(t, err)
	var matched *PermissionOption
	for i := range options {
		if options[i].ID == created.ID {
			matched = &options[i]
		}
	}
	require.NotNil(t, matched)
	assert.Equal(t, group.ID, matched.GroupID)
	assert.Equal(t, "订单管理", matched.GroupName)

	_, err = logic.Create(ctx, &CreatePermissionRequest{
		Code: "order:delete", Name: "删除订单", GroupID: 999,
	})
	assert.ErrorIs(t, err, ErrPermissionGroupNotFound)

	noGroup := int64(0)
	updated, err := logic.Update(ctx, created.ID, &UpdatePermissionRequest{GroupID: &noGroup})
	require.NoError(t, err)
	assert.Nil(t, updated.Group)
	assert.Equal(t, int64(0), updated.GroupID)

	// 按分组筛选：0 匹配未分组，指定 ID 匹配该分组。
	page, err := logic.List(ctx, ListPermissionsQuery{GroupID: &noGroup})
	require.NoError(t, err)
	assert.EqualValues(t, 1, page.Total)
	assert.Equal(t, created.ID, page.List[0].ID)

	groupID := group.ID
	_, err = logic.Update(ctx, created.ID, &UpdatePermissionRequest{GroupID: &groupID})
	require.NoError(t, err)
	page, err = logic.List(ctx, ListPermissionsQuery{GroupID: &groupID})
	require.NoError(t, err)
	assert.EqualValues(t, 1, page.Total)
	assert.Equal(t, created.ID, page.List[0].ID)
}

func TestPermissionGroupCRUD(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	logic := newTestPermissionLogic(t, database)

	group, err := logic.CreateGroup(ctx, &SaveGroupRequest{Name: " 订单管理 ", Sort: 10})
	require.NoError(t, err)
	assert.Equal(t, "订单管理", group.Name)
	assert.Equal(t, 10, group.Sort)

	_, err = logic.CreateGroup(ctx, &SaveGroupRequest{Name: "订单管理"})
	assert.ErrorIs(t, err, ErrPermissionGroupExists)

	updated, err := logic.UpdateGroup(ctx, group.ID, &SaveGroupRequest{Name: "订单组", Sort: 20})
	require.NoError(t, err)
	assert.Equal(t, "订单组", updated.Name)
	assert.Equal(t, 20, updated.Sort)

	perm, err := logic.Create(ctx, &CreatePermissionRequest{
		Code: "order:read", Name: "查看订单", GroupID: group.ID,
	})
	require.NoError(t, err)
	assert.ErrorIs(t, logic.DeleteGroup(ctx, group.ID), ErrPermissionGroupInUse)

	zero := int64(0)
	_, err = logic.Update(ctx, perm.ID, &UpdatePermissionRequest{GroupID: &zero})
	require.NoError(t, err)
	require.NoError(t, logic.DeleteGroup(ctx, group.ID))
	assert.ErrorIs(t, logic.DeleteGroup(ctx, group.ID), ErrPermissionGroupNotFound)
}

func TestBuiltinPermissionCannotBeEditedOrDeleted(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	logic := newTestPermissionLogic(t, database)

	builtin := model.Permission{
		Code: "system:account:list", Name: "账号管理", Status: model.StatusEnabled, BuiltIn: true,
	}
	require.NoError(t, database.Create(&builtin).Error)

	name := "篡改"
	_, err := logic.Update(ctx, builtin.ID, &UpdatePermissionRequest{Name: &name})
	assert.ErrorIs(t, err, ErrPermissionBuiltIn)
	assert.ErrorIs(t, logic.Delete(ctx, builtin.ID), ErrPermissionBuiltIn)

	// 内置权限允许启停。
	disabled, err := logic.SetStatus(ctx, builtin.ID, model.StatusDisabled)
	require.NoError(t, err)
	assert.Equal(t, int8(model.StatusDisabled), disabled.Status)
}

func TestPermissionOptionsFilterByGrant(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	logic := newTestPermissionLogic(t, database)

	owned := seedPermission(t, database, "order:read")
	other := seedPermission(t, database, "order:delete")
	manager, _ := seedRoleAccount(t, database, "manager", "self", owned)
	super := ensureOperator(t, database)

	options, err := logic.Options(ctx, manager.ID)
	require.NoError(t, err)
	codes := make([]string, 0, len(options))
	for _, item := range options {
		codes = append(codes, item.Code)
	}
	assert.Equal(t, []string{"order:read"}, codes)
	assert.NotContains(t, codes, other.Code)

	options, err = logic.Options(ctx, super.ID)
	require.NoError(t, err)
	assert.Len(t, options, 2)
}
