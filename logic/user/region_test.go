package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestRegionLogic(t *testing.T) *RegionLogic {
	t.Helper()
	return NewRegionLogic(&svc.ServiceContext{DB: newTestDB(t)})
}

// seedRegion 直接写库创建行政区划，避免 C 端测试依赖后台管理逻辑。
func seedRegion(t *testing.T, database *gorm.DB, code, parent string, level int8, name string, status int8) *model.Region {
	t.Helper()
	region := model.Region{Code: code, ParentCode: parent, Level: level, Name: name, Status: status}
	require.NoError(t, database.Create(&region).Error)
	return &region
}

func TestRegionChildren(t *testing.T) {
	regions := newTestRegionLogic(t)
	ctx := context.Background()
	seedRegion(t, regions.db, "110000", "0", model.RegionLevelProvince, "北京市", model.StatusEnabled)
	seedRegion(t, regions.db, "110100", "110000", model.RegionLevelCity, "北京市", model.StatusEnabled)
	seedRegion(t, regions.db, "110101", "110100", model.RegionLevelDistrict, "东城区", model.StatusEnabled)
	seedRegion(t, regions.db, "110102", "110100", model.RegionLevelDistrict, "西城区", model.StatusDisabled)

	children, err := regions.Children(ctx, "110100")
	require.NoError(t, err)
	require.Len(t, children, 1, "C 端只返回启用的区县")
	assert.Equal(t, "东城区", children[0].Name)
	assert.False(t, children[0].HasChildren)

	cities, err := regions.Children(ctx, "110000")
	require.NoError(t, err)
	require.Len(t, cities, 1)
	assert.True(t, cities[0].HasChildren)
}

func TestRegionResolveAddressCodes(t *testing.T) {
	regions := newTestRegionLogic(t)
	ctx := context.Background()
	seedRegion(t, regions.db, "110000", "0", model.RegionLevelProvince, "北京市", model.StatusEnabled)
	seedRegion(t, regions.db, "110100", "110000", model.RegionLevelCity, "北京市", model.StatusEnabled)
	seedRegion(t, regions.db, "110101", "110100", model.RegionLevelDistrict, "东城区", model.StatusEnabled)

	province, city, district, err := regions.ResolveAddressCodes(ctx, "110000", "110100", "110101")
	require.NoError(t, err)
	assert.Equal(t, "110000", province.Code)
	assert.Equal(t, "110100", city.Code)
	assert.Equal(t, "110101", district.Code)

	_, _, _, err = regions.ResolveAddressCodes(ctx, "110000", "110101", "110100")
	assert.ErrorIs(t, err, ErrRegionAddressInvalid)

	_, _, _, err = regions.ResolveAddressCodes(ctx, "", "110100", "110101")
	assert.ErrorIs(t, err, ErrRegionAddressInvalid)

	// 停用的行政区划不能再用于新增或修改收货地址。
	seedRegion(t, regions.db, "110102", "110100", model.RegionLevelDistrict, "西城区", model.StatusDisabled)
	_, _, _, err = regions.ResolveAddressCodes(ctx, "110000", "110100", "110102")
	assert.ErrorIs(t, err, ErrRegionAddressInvalid)
}
