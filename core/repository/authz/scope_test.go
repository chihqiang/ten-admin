package authz

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
)

func TestPredicateFilterAccounts(t *testing.T) {
	database := newTestDB(t)

	deptA := model.Dept{Name: "研发部", Status: model.StatusEnabled}
	deptB := model.Dept{Name: "外部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&deptA).Error)
	require.NoError(t, database.Create(&deptB).Error)

	accounts := []model.Account{
		{Username: "alice", Password: "x", Status: model.StatusEnabled, DeptID: deptA.ID},
		{Username: "bob", Password: "x", Status: model.StatusEnabled, DeptID: deptB.ID},
		{Username: "carol", Password: "x", Status: model.StatusEnabled},
	}
	for i := range accounts {
		require.NoError(t, database.Create(&accounts[i]).Error)
	}

	names := func(accounts []model.Account) []string {
		out := make([]string, 0, len(accounts))
		for _, account := range accounts {
			out = append(out, account.Username)
		}
		return out
	}

	// 部门 + 本人：研发部成员与指定的 carol。
	predicate := Predicate{DeptIDs: []int64{deptA.ID}, AccountIDs: []int64{accounts[2].ID}}
	var got []model.Account
	require.NoError(t, predicate.FilterAccounts(database.Model(&model.Account{})).
		Find(&got).Error)
	assert.ElementsMatch(t, []string{"alice", "carol"}, names(got))

	// 空条件匹配不到任何数据。
	var none []model.Account
	require.NoError(t, Predicate{}.FilterAccounts(database.Model(&model.Account{})).Find(&none).Error)
	assert.Empty(t, none)

	// All 不加任何限制。
	var all []model.Account
	require.NoError(t, Predicate{All: true}.FilterAccounts(database.Model(&model.Account{})).
		Find(&all).Error)
	assert.Len(t, all, 3)
}

func TestInvalidateRole(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	menu := model.Menu{
		Name: "查看订单", Permission: "order:read",
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&menu).Error)
	role := model.Role{Code: "viewer", Name: "只读", Status: model.StatusEnabled, DataScope: "self"}
	require.NoError(t, database.Create(&role).Error)
	require.NoError(t, database.Model(&role).Association("Menus").Replace([]model.Menu{menu}))

	account := model.Account{Username: "viewer1", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&account).Error)
	require.NoError(t, database.Model(&account).Association("Roles").Replace([]model.Role{role}))

	authorizer := New(ctx, database, []string{"admin"}, time.Minute)
	grant, err := authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.True(t, grant.Contains("order:read"))

	// 直接改库移除菜单，缓存仍应命中原授权。
	require.NoError(t, database.Model(&role).Association("Menus").Clear())
	grant, err = authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.True(t, grant.Contains("order:read"), "清理前应命中缓存")

	require.NoError(t, authorizer.InvalidateRole(ctx, role.ID))
	grant, err = authorizer.Grant(ctx, account.ID)
	require.NoError(t, err)
	assert.False(t, grant.Contains("order:read"), "清理角色缓存后应重新加载")
}

// TestVisibleAccountIDs 验证按角色数据范围展开可见账号。
func TestVisibleAccountIDs(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	deptA := model.Dept{Name: "研发部", Status: model.StatusEnabled}
	deptB := model.Dept{Name: "外部", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&deptA).Error)
	require.NoError(t, database.Create(&deptB).Error)

	operator := model.Account{Username: "operator", Password: "x", Status: model.StatusEnabled, DeptID: deptA.ID}
	colleague := model.Account{Username: "colleague", Password: "x", Status: model.StatusEnabled, DeptID: deptA.ID}
	outsider := model.Account{Username: "outsider", Password: "x", Status: model.StatusEnabled, DeptID: deptB.ID}
	require.NoError(t, database.Create(&operator).Error)
	require.NoError(t, database.Create(&colleague).Error)
	require.NoError(t, database.Create(&outsider).Error)

	role := model.Role{Code: "dept-role", Name: "部门角色", Status: model.StatusEnabled, DataScope: "dept"}
	require.NoError(t, database.Create(&role).Error)
	require.NoError(t, database.Model(&operator).Association("Roles").Replace([]model.Role{role}))

	authorizer := New(ctx, database, []string{"admin"}, 0)
	ids, all, err := authorizer.VisibleAccountIDs(ctx, operator.ID)
	require.NoError(t, err)
	assert.False(t, all)
	assert.ElementsMatch(t, []int64{operator.ID, colleague.ID}, ids)

	// 本人范围只返回自己。
	role.DataScope = "self"
	require.NoError(t, database.Save(&role).Error)
	ids, all, err = authorizer.VisibleAccountIDs(ctx, operator.ID)
	require.NoError(t, err)
	assert.False(t, all)
	assert.Equal(t, []int64{operator.ID}, ids)
}
