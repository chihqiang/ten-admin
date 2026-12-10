package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
)

// TestSeedDoesNotResetAdminMenus 验证重复执行 Seed 不会恢复运营移除的菜单。
func TestSeedDoesNotResetAdminMenus(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var role model.Role
	require.NoError(t, database.Where("code = ?", AdminRoleCode).First(&role).Error)
	var before []model.Menu
	require.NoError(t, database.Model(&role).Association("Menus").Find(&before))
	require.NotEmpty(t, before)

	// 模拟运营从管理员角色移除一个菜单。
	removed := before[0]
	require.NoError(t, database.Model(&role).Association("Menus").Delete(&removed))

	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var after []model.Menu
	require.NoError(t, database.Model(&role).Association("Menus").Find(&after))
	assert.Len(t, after, len(before)-1, "重复 Seed 不应恢复被移除的菜单")
	for _, menu := range after {
		assert.NotEqual(t, removed.ID, menu.ID)
	}
}

// TestSeedCleansLegacyBalanceMenu 验证重命名后的旧“余额调账”菜单会被清理。
func TestSeedCleansLegacyBalanceMenu(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	legacy := model.Menu{
		Name: "余额调账", Permission: "system:user:balance",
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&legacy).Error)

	var role model.Role
	require.NoError(t, database.Where("code = ?", AdminRoleCode).First(&role).Error)
	require.NoError(t, database.Model(&role).Association("Menus").Append(&legacy))

	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var menuCount int64
	require.NoError(t, database.Unscoped().Model(&model.Menu{}).
		Where("permission = ?", "system:user:balance").Count(&menuCount).Error)
	assert.Zero(t, menuCount, "旧权限码菜单应被清理")

	var linkCount int64
	require.NoError(t, database.Table("ten_role_menus").
		Where("menu_id = ?", legacy.ID).Count(&linkCount).Error)
	assert.Zero(t, linkCount, "旧菜单的角色关联应被清理")
}

func testSeedConfig() config.Config {
	return config.Config{Admin: config.Admin{Username: "admin", Password: "admin123"}}
}

// TestSeedMenuPaths 验证种子菜单的 URL 与菜单分组保持一致。
func TestSeedMenuPaths(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	for permission, want := range map[string]string{
		"system:audit:operation:list": "/security/operation",
		"system:audit:login:list":     "/security/login",
		"system:session:list":         "/security/online",
		"system:task:list":            "/ops/task",
		"system:attachment:list":      "/ops/attachment",
		"system:user:list":            "/user/list",
		"system:user-group:list":      "/user/group",
		"system:region:list":          "/settings/region",
		"system:user-session:list":    "/user/session",
	} {
		var menu model.Menu
		require.NoError(t, database.First(&menu, "permission = ?", permission).Error)
		assert.Equal(t, want, menu.Path, permission)
	}
}

// TestSeedAfterMovingMenu 验证运营移动内置菜单后重复 Seed 不会创建重复
// 权限码导致启动失败。
func TestSeedAfterMovingMenu(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var menu model.Menu
	require.NoError(t, database.First(&menu, "permission = ?", "system:account:list").Error)
	require.NoError(t, database.Model(&model.Menu{}).
		Where("id = ?", menu.ID).Update("parent_id", 0).Error)

	require.NoError(t, Seed(ctx, database, testSeedConfig()),
		"移动内置菜单后重复 Seed 不应失败")

	var count int64
	require.NoError(t, database.Model(&model.Menu{}).
		Where("permission = ?", "system:account:list").Count(&count).Error)
	assert.EqualValues(t, 1, count, "同一权限码不应重复创建")
}

// TestSeedRegions 验证内嵌的 2024 省市区数据会写入并按 code 幂等。
func TestSeedRegions(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var count int64
	require.NoError(t, database.Model(&model.Region{}).Count(&count).Error)
	assert.Greater(t, count, int64(3000), "应导入完整的省市区数据")

	var province model.Region
	require.NoError(t, database.First(&province, "code = ?", "110000").Error)
	assert.Equal(t, "北京市", province.Name)
	assert.Equal(t, "0", province.ParentCode)
	assert.EqualValues(t, model.RegionLevelProvince, province.Level)

	var city model.Region
	require.NoError(t, database.First(&city, "code = ?", "110100").Error)
	assert.Equal(t, "北京市", city.Name)
	assert.Equal(t, "110000", city.ParentCode)
	assert.EqualValues(t, model.RegionLevelCity, city.Level)

	var district model.Region
	require.NoError(t, database.First(&district, "code = ?", "110101").Error)
	assert.Equal(t, "东城区", district.Name)
	assert.Equal(t, "110100", district.ParentCode)
	assert.EqualValues(t, model.RegionLevelDistrict, district.Level)

	var hk model.Region
	require.NoError(t, database.First(&hk, "code = ?", "810000").Error)
	assert.Equal(t, model.StatusDisabled, hk.Status, "暂不适用的地区默认停用")

	require.NoError(t, Seed(ctx, database, testSeedConfig()))
	var after int64
	require.NoError(t, database.Model(&model.Region{}).Count(&after).Error)
	assert.Equal(t, count, after, "重复 Seed 不应重复插入")
}
