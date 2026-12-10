package admin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestRegionLogic(t *testing.T) *RegionLogic {
	t.Helper()
	return NewRegionLogic(&svc.ServiceContext{DB: newTestDB(t)})
}

func createRegion(t *testing.T, regions *RegionLogic, code, parent, name string, status *int8) *model.Region {
	t.Helper()
	region, err := regions.Create(context.Background(), &CreateRegionRequest{
		Code: code, ParentCode: parent, Name: name, Sort: 0, Status: status,
	})
	require.NoError(t, err)
	return region
}

func TestRegionCreateHierarchy(t *testing.T) {
	regions := newTestRegionLogic(t)
	ctx := context.Background()

	province := createRegion(t, regions, "110000", "0", "北京市", nil)
	city := createRegion(t, regions, "110100", "110000", "北京市", nil)
	district := createRegion(t, regions, "110101", "110100", "东城区", nil)

	assert.Equal(t, model.RegionLevelProvince, province.Level)
	assert.Equal(t, model.RegionLevelCity, city.Level)
	assert.Equal(t, model.RegionLevelDistrict, district.Level)

	_, err := regions.Create(ctx, &CreateRegionRequest{
		Code: "110000", ParentCode: "0", Name: "重复",
	})
	assert.ErrorIs(t, err, ErrRegionCodeExists)

	_, err = regions.Create(ctx, &CreateRegionRequest{
		Code: "110102", ParentCode: "999999", Name: "不存在",
	})
	assert.ErrorIs(t, err, ErrRegionParentInvalid)

	_, err = regions.Create(ctx, &CreateRegionRequest{
		Code: "110102", ParentCode: "110101", Name: "层级过深",
	})
	assert.ErrorIs(t, err, ErrRegionLevelInvalid)

	_, err = regions.Create(ctx, &CreateRegionRequest{
		Code: "123", ParentCode: "0", Name: "非法代码",
	})
	require.Error(t, err)
}

func TestRegionTree(t *testing.T) {
	regions := newTestRegionLogic(t)
	ctx := context.Background()
	createRegion(t, regions, "110000", "0", "北京市", nil)
	createRegion(t, regions, "110100", "110000", "北京市", nil)
	createRegion(t, regions, "110101", "110100", "东城区", nil)
	disabled := int8(model.StatusDisabled)
	createRegion(t, regions, "110102", "110100", "西城区", &disabled)

	tree, err := regions.Tree(ctx)
	require.NoError(t, err)
	require.Len(t, tree, 1)
	require.Len(t, tree[0].Children, 1)
	require.Len(t, tree[0].Children[0].Children, 2)
}

func TestRegionUpdateAndDelete(t *testing.T) {
	regions := newTestRegionLogic(t)
	ctx := context.Background()
	province := createRegion(t, regions, "110000", "0", "北京市", nil)
	city := createRegion(t, regions, "110100", "110000", "北京市", nil)
	district := createRegion(t, regions, "110101", "110100", "东城区", nil)

	name := "北京市（新）"
	sort := 2
	status := int8(model.StatusDisabled)
	updated, err := regions.Update(ctx, city.ID, &UpdateRegionRequest{
		Name: &name, Sort: &sort, Status: &status,
	})
	require.NoError(t, err)
	assert.Equal(t, name, updated.Name)
	assert.Equal(t, 2, updated.Sort)
	assert.Equal(t, model.StatusDisabled, updated.Status)

	// 有下级的城市不能移动。
	otherProvince := createRegion(t, regions, "120000", "0", "天津市", nil)
	_, err = regions.Update(ctx, city.ID, &UpdateRegionRequest{ParentCode: &otherProvince.Code})
	assert.ErrorIs(t, err, ErrRegionHasChildren)

	// 有下级的城市不能删除。
	assert.ErrorIs(t, regions.Delete(ctx, city.ID), ErrRegionHasChildren)

	// 区县可以移动，但必须保持三级。
	otherCity := createRegion(t, regions, "110200", "110000", "其他市", nil)
	_, err = regions.Update(ctx, district.ID, &UpdateRegionRequest{ParentCode: &otherCity.Code})
	require.NoError(t, err)

	require.NoError(t, regions.Delete(ctx, district.ID))
	_, err = regions.Get(ctx, district.ID)
	assert.ErrorIs(t, err, ErrRegionNotFound)

	// 省级保持根节点。
	root := "0"
	_, err = regions.Update(ctx, province.ID, &UpdateRegionRequest{ParentCode: &root})
	require.NoError(t, err)
}

// TestRegionDeleteRejectsAddressReference 验证被收货地址引用的行政区划不能删除。
func TestRegionDeleteRejectsAddressReference(t *testing.T) {
	regions := newTestRegionLogic(t)
	ctx := context.Background()
	createRegion(t, regions, "110000", "0", "北京市", nil)
	createRegion(t, regions, "110100", "110000", "北京市", nil)
	district := createRegion(t, regions, "110101", "110100", "东城区", nil)

	address := model.UserAddress{
		UserID: 1, ProvinceCode: "110000", CityCode: "110100", DistrictCode: "110101",
		Province: "北京市", City: "北京市", District: "东城区",
		Receiver: "张三", Phone: "13800000000", Detail: "某街道 1 号",
	}
	require.NoError(t, regions.db.Create(&address).Error)
	assert.ErrorIs(t, regions.Delete(ctx, district.ID), ErrRegionInUse)
}
