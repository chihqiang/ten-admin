package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
)

// TestSeedBuiltinPermissions 验证内置权限目录写入完整且幂等。
func TestSeedBuiltinPermissions(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var count int64
	require.NoError(t, database.Model(&model.Permission{}).Count(&count).Error)
	assert.Greater(t, count, int64(50))

	for _, code := range []string{
		"system:account:list", "system:role:assign-permission", "system:user:asset-adjust", "checkin:overview",
	} {
		var item model.Permission
		require.NoError(t, database.Where("code = ?", code).First(&item).Error, code)
		assert.True(t, item.BuiltIn, code)
		assert.Equal(t, int8(model.StatusEnabled), item.Status, code)
	}

	var accountPerm model.Permission
	require.NoError(t, database.Preload("Group").
		Where("code = ?", "system:account:list").First(&accountPerm).Error)
	require.NotNil(t, accountPerm.Group)
	assert.Equal(t, "账号管理", accountPerm.Group.Name)

	var groupCount int64
	require.NoError(t, database.Model(&model.PermissionGroup{}).Count(&groupCount).Error)
	assert.GreaterOrEqual(t, groupCount, int64(10))

	// 重复 Seed 不产生重复数据。
	require.NoError(t, Seed(ctx, database, testSeedConfig()))
	var after int64
	require.NoError(t, database.Model(&model.Permission{}).Count(&after).Error)
	assert.Equal(t, count, after)
}

// TestSeedPreservesExistingPermissions 验证重复 Seed 不会覆盖已有权限的名称与状态。
func TestSeedPreservesExistingPermissions(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var item model.Permission
	require.NoError(t, database.Where("code = ?", "system:account:list").First(&item).Error)
	require.NoError(t, database.Model(&item).Updates(map[string]any{
		"status": model.StatusDisabled,
		"name":   "自定义名称",
	}).Error)

	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var after model.Permission
	require.NoError(t, database.Where("code = ?", "system:account:list").First(&after).Error)
	assert.Equal(t, model.StatusDisabled, after.Status)
	assert.Equal(t, "自定义名称", after.Name)
}

// TestSeedInsertsMissingBuiltins 验证已有数据时只补齐缺失的内置分组与权限。
func TestSeedInsertsMissingBuiltins(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	// 模拟新版本新增内置权限：删掉一条内置权限及只包含它的分组，再执行 Seed 补齐。
	var target model.Permission
	require.NoError(t, database.Where("code = ?", "system:dashboard:view").First(&target).Error)
	require.NoError(t, database.Model(&target).Association("Roles").Clear())
	require.NoError(t, database.Unscoped().Delete(&model.Permission{}, target.ID).Error)
	require.NoError(t, database.Where("name = ?", "概览").Delete(&model.PermissionGroup{}).Error)

	// 自定义权限与已有内置权限的修改都应保留。
	custom := model.Permission{Code: "custom:keep", Name: "保留权限", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&custom).Error)
	var accountPerm model.Permission
	require.NoError(t, database.Where("code = ?", "system:account:list").First(&accountPerm).Error)
	require.NoError(t, database.Model(&accountPerm).Update("name", "自定义名称").Error)

	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var restored model.Permission
	require.NoError(t, database.Preload("Group").
		Where("code = ?", "system:dashboard:view").First(&restored).Error)
	require.NotNil(t, restored.Group)
	assert.Equal(t, "概览", restored.Group.Name)
	assert.True(t, restored.BuiltIn)

	var preserved model.Permission
	require.NoError(t, database.Where("code = ?", "system:account:list").First(&preserved).Error)
	assert.Equal(t, "自定义名称", preserved.Name)
	require.NoError(t, database.Where("code = ?", "custom:keep").First(&custom).Error)
}

func testSeedConfig() config.Config {
	return config.Config{Admin: config.Admin{Username: "admin", Password: "admin123"}}
}

// TestSeedReclassifiesLegacyPermissionGroups 验证已有数据会把内置权限同步到新分组并清理空旧分组。
func TestSeedReclassifiesLegacyPermissionGroups(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	legacyRoleGroup := model.PermissionGroup{Name: "角色管理", Sort: 200}
	require.NoError(t, database.Create(&legacyRoleGroup).Error)
	require.NoError(t, database.Model(&model.Permission{}).
		Where("code = ?", "system:role:list").Update("group_id", legacyRoleGroup.ID).Error)

	legacyTaskGroup := model.PermissionGroup{Name: "定时任务", Sort: 1000}
	require.NoError(t, database.Create(&legacyTaskGroup).Error)
	require.NoError(t, database.Model(&model.Permission{}).
		Where("code = ?", "system:task:list").Update("group_id", legacyTaskGroup.ID).Error)
	custom := model.Permission{
		Code: "custom:keep", Name: "保留权限", GroupID: legacyTaskGroup.ID, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&custom).Error)

	require.NoError(t, Seed(ctx, database, testSeedConfig()))

	var rolePerm model.Permission
	require.NoError(t, database.Preload("Group").
		Where("code = ?", "system:role:list").First(&rolePerm).Error)
	require.NotNil(t, rolePerm.Group)
	assert.Equal(t, "权限管理", rolePerm.Group.Name)

	var taskPerm model.Permission
	require.NoError(t, database.Preload("Group").
		Where("code = ?", "system:task:list").First(&taskPerm).Error)
	require.NotNil(t, taskPerm.Group)
	assert.Equal(t, "系统工具", taskPerm.Group.Name)

	var roleGroupCount int64
	require.NoError(t, database.Model(&model.PermissionGroup{}).
		Where("name = ?", "角色管理").Count(&roleGroupCount).Error)
	assert.Zero(t, roleGroupCount, "已空的旧内置分组应被清理")

	// 旧分组里仍有自定义权限时保留分组与权限。
	var keptGroup model.PermissionGroup
	require.NoError(t, database.First(&keptGroup, legacyTaskGroup.ID).Error)
	var keptCustom model.Permission
	require.NoError(t, database.Where("code = ?", "custom:keep").First(&keptCustom).Error)
	assert.Equal(t, legacyTaskGroup.ID, keptCustom.GroupID)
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
