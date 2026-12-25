package authz

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/cache"
	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

var dbSeq atomic.Int64

// newTestDB 创建独立的内存 SQLite 库并完成迁移。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:authz_%d_%d?mode=memory&cache=shared", time.Now().UnixNano(), dbSeq.Add(1))
	database, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: dsn})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(database) })
	require.NoError(t, database.AutoMigrate(
		&model.Account{}, &model.Role{}, &model.Permission{}, &model.Dept{},
	))
	return database
}

// seedPermission 创建一条启用的权限。
func seedPermission(t *testing.T, database *gorm.DB, code string) model.Permission {
	t.Helper()
	item := model.Permission{Code: code, Name: code, Status: model.StatusEnabled}
	require.NoError(t, database.Create(&item).Error)
	return item
}

// seedAccount 创建账号、角色与带权限码的权限，并建立关联。
func seedAccount(t *testing.T, database *gorm.DB, username, roleCode string, permissions ...string) model.Account {
	t.Helper()
	ctx := context.Background()

	role := model.Role{Code: roleCode, Name: roleCode, Status: model.StatusEnabled}
	require.NoError(t, database.WithContext(ctx).Create(&role).Error)

	var items []model.Permission
	for _, perm := range permissions {
		items = append(items, seedPermission(t, database, perm))
	}
	if len(items) > 0 {
		require.NoError(t, database.WithContext(ctx).Model(&role).Association("Permissions").Replace(items))
	}

	account := model.Account{Username: username, Password: "x", Status: model.StatusEnabled, Roles: []model.Role{role}}
	require.NoError(t, database.WithContext(ctx).Create(&account).Error)
	return account
}

func TestGrantContainsAndHasRole(t *testing.T) {
	grant := Grant{Roles: []string{"sales", "auditor"}, Perms: []string{"order:read"}}

	assert.True(t, grant.Contains("order:read"))
	assert.False(t, grant.Contains("order:write"))
	assert.False(t, grant.Contains(""))
	assert.True(t, grant.HasRole([]string{"auditor"}))
	assert.False(t, grant.HasRole([]string{"admin"}))
	assert.False(t, Grant{}.HasRole([]string{"admin"}))
}

func TestCan(t *testing.T) {
	database := newTestDB(t)
	account := seedAccount(t, database, "alice", "viewer", "system:account:list")

	authorizer := New(context.Background(), database, []string{"admin"}, time.Minute)
	ctx := context.Background()

	allowed, err := authorizer.Can(ctx, account.ID, "system:account:list")
	require.NoError(t, err)
	assert.True(t, allowed)

	allowed, err = authorizer.Can(ctx, account.ID, "system:account:delete")
	require.NoError(t, err)
	assert.False(t, allowed)
}

func TestCanSuperRoleBypassesPermissions(t *testing.T) {
	database := newTestDB(t)
	// 超级角色不需要显式权限码。
	account := seedAccount(t, database, "root", "admin")

	authorizer := New(context.Background(), database, []string{"admin"}, time.Minute)
	allowed, err := authorizer.Can(context.Background(), account.ID, "anything:at:all")
	require.NoError(t, err)
	assert.True(t, allowed)
}

func TestDisabledRoleAndPermissionAreIgnored(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	role := model.Role{Code: "temp", Name: "临时", Status: model.StatusDisabled}
	require.NoError(t, database.Create(&role).Error)
	perm := model.Permission{Code: "system:account:delete", Name: "删除账号", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&perm).Error)
	require.NoError(t, database.Model(&role).Association("Permissions").Replace([]model.Permission{perm}))

	account := model.Account{Username: "bob", Password: "x", Status: model.StatusEnabled, Roles: []model.Role{role}}
	require.NoError(t, database.Create(&account).Error)

	authorizer := New(ctx, database, []string{"admin"}, time.Minute)
	grant, err := authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.Empty(t, grant.Roles, "禁用的角色不应计入")
	assert.Empty(t, grant.Perms)

	// 角色启用但权限禁用时，权限码不生效。
	require.NoError(t, database.Model(&role).Update("status", model.StatusEnabled).Error)
	require.NoError(t, database.Model(&perm).Update("status", model.StatusDisabled).Error)
	authorizer.InvalidateAll(ctx)
	grant, err = authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"temp"}, grant.Roles)
	assert.Empty(t, grant.Perms)
}

func TestGrantCacheAndInvalidate(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "carol", "viewer", "system:account:list")

	authorizer := New(ctx, database, []string{"admin"}, time.Minute)

	// 首次加载后角色被删除，若命中缓存仍应返回旧的授权。
	_, err := authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)

	require.NoError(t, database.Delete(&model.Role{}, "code = ?", "viewer").Error)
	// 解除关联，模拟角色变更。
	require.NoError(t, database.Exec("DELETE FROM ten_account_roles").Error)

	grant, err := authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"viewer"}, grant.Roles, "应命中缓存")

	require.NoError(t, authorizer.Invalidate(ctx, account.ID))
	grant, err = authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.Empty(t, grant.Roles, "失效后应重新加载")
}

func TestGrantWithoutCache(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "dave", "viewer", "system:account:list")

	authorizer := New(ctx, database, nil, 0) // 关闭缓存
	grant, err := authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"viewer"}, grant.Roles)

	require.NoError(t, authorizer.Invalidate(ctx, account.ID)) // 无缓存时安全
}

func TestGrantUnknownAccount(t *testing.T) {
	database := newTestDB(t)
	authorizer := New(context.Background(), database, nil, 0)

	_, err := authorizer.Grant(context.Background(), 999)
	assert.Error(t, err)
}

func TestUIDFromContext(t *testing.T) {
	if _, ok := UID(context.Background()); ok {
		t.Fatal("空上下文不应包含 uid")
	}
}

func TestDataScopeRank(t *testing.T) {
	assert.Less(t, ScopeNone.Rank(), ScopeSelf.Rank())
	assert.Less(t, ScopeSelf.Rank(), ScopeDept.Rank())
	assert.Less(t, ScopeDept.Rank(), ScopeAll.Rank())
	assert.Equal(t, 0, DataScope("").Rank())
}

// TestGrantAllScopeKeepsLaterRoles 验证 all 范围不会再提前返回而丢掉后续角色。
func TestGrantAllScopeKeepsLaterRoles(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	wide := model.Role{Code: "wide", Name: "全部数据", Status: model.StatusEnabled, DataScope: "all"}
	require.NoError(t, database.Create(&wide).Error)
	perm := model.Permission{Code: "order:read", Name: "查看订单", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&perm).Error)
	require.NoError(t, database.Model(&wide).Association("Permissions").Replace([]model.Permission{perm}))

	admin := model.Role{Code: "admin", Name: "超管", Status: model.StatusEnabled, DataScope: "self"}
	require.NoError(t, database.Create(&admin).Error)

	account := model.Account{
		Username: "both", Password: "x", Status: model.StatusEnabled,
		Roles: []model.Role{wide, admin},
	}
	require.NoError(t, database.Create(&account).Error)

	authorizer := New(ctx, database, []string{"admin"}, 0)
	grant, err := authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.True(t, grant.Predicate.All)
	assert.Equal(t, ScopeAll, grant.MaxScope)
	assert.True(t, grant.HasRole([]string{"admin"}), "all 范围角色之后的超管角色不应丢失")
	assert.True(t, grant.Contains("order:read"))
}

// TestInvalidateAllSharedCache 验证共享缓存下 InvalidateAll 能影响其他实例。
func TestInvalidateAllSharedCache(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "cache-account", "cache-role", "order:read")

	shared := cache.NewMemCache(ctx, time.Minute)
	first := NewWithCache(ctx, database, []string{"admin"}, time.Minute, shared)
	second := NewWithCache(ctx, database, []string{"admin"}, time.Minute, shared)

	grant, err := first.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.True(t, grant.Contains("order:read"))
	grant, err = second.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.True(t, grant.Contains("order:read"))

	var role model.Role
	require.NoError(t, database.Where("code = ?", "cache-role").First(&role).Error)
	require.NoError(t, database.Model(&role).Association("Permissions").Clear())

	// 未失效前，第二个实例仍命中旧缓存。
	grant, err = second.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.True(t, grant.Contains("order:read"))

	first.InvalidateAll(ctx)
	grant, err = second.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.False(t, grant.Contains("order:read"), "共享代际应让其他实例立即失效")
}
