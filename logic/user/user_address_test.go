package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func newTestAddressLogic(t *testing.T) (*UserAddressLogic, *model.User) {
	t.Helper()
	database := newTestDB(t)
	core := &svc.ServiceContext{DB: database}
	seedRegion(t, database, "110000", "0", model.RegionLevelProvince, "北京市", model.StatusEnabled)
	seedRegion(t, database, "110100", "110000", model.RegionLevelCity, "北京市", model.StatusEnabled)
	seedRegion(t, database, "110101", "110100", model.RegionLevelDistrict, "东城区", model.StatusEnabled)
	user := model.User{Username: "address-user", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)
	return NewUserAddressLogic(core), &user
}

func validAddressRequest() *CreateUserAddressRequest {
	return &CreateUserAddressRequest{
		Receiver: "张三", Phone: "13800000000",
		ProvinceCode: "110000", CityCode: "110100", DistrictCode: "110101",
		Detail: "某街道 1 号", PostalCode: "100000",
	}
}

func TestUserAddressCreateDefaultAndUpdate(t *testing.T) {
	addresses, user := newTestAddressLogic(t)
	ctx := context.Background()

	first, err := addresses.Create(ctx, user.ID, validAddressRequest())
	require.NoError(t, err)
	assert.True(t, first.IsDefault, "第一条地址应自动成为默认地址")
	assert.Equal(t, "北京市", first.Province)
	assert.Equal(t, "东城区", first.District)
	assert.Equal(t, "北京市", first.City)

	second := validAddressRequest()
	second.Receiver = "李四"
	second.IsDefault = true
	created, err := addresses.Create(ctx, user.ID, second)
	require.NoError(t, err)
	assert.True(t, created.IsDefault)

	firstReloaded, err := addresses.Get(ctx, user.ID, first.ID)
	require.NoError(t, err)
	assert.False(t, firstReloaded.IsDefault, "新默认地址应清除旧默认")

	list, err := addresses.List(ctx, user.ID)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.True(t, list[0].IsDefault)

	updatedReq := &UpdateUserAddressRequest{
		Receiver: "王五", Phone: "13900000000",
		ProvinceCode: "110000", CityCode: "110100", DistrictCode: "110101",
		Detail: "新地址 2 号",
	}
	updated, err := addresses.Update(ctx, user.ID, first.ID, updatedReq)
	require.NoError(t, err)
	assert.Equal(t, "王五", updated.Receiver)
	assert.Equal(t, "新地址 2 号", updated.Detail)

	require.NoError(t, addresses.SetDefault(ctx, user.ID, first.ID))
	firstReloaded, err = addresses.Get(ctx, user.ID, first.ID)
	require.NoError(t, err)
	assert.True(t, firstReloaded.IsDefault)
	secondReloaded, err := addresses.Get(ctx, user.ID, created.ID)
	require.NoError(t, err)
	assert.False(t, secondReloaded.IsDefault)
}

func TestUserAddressDeleteFallbackAndOwnership(t *testing.T) {
	addresses, user := newTestAddressLogic(t)
	ctx := context.Background()

	first, err := addresses.Create(ctx, user.ID, validAddressRequest())
	require.NoError(t, err)
	secondReq := validAddressRequest()
	secondReq.Receiver = "李四"
	second, err := addresses.Create(ctx, user.ID, secondReq)
	require.NoError(t, err)
	require.True(t, first.IsDefault)
	require.False(t, second.IsDefault)

	// 删除默认地址后，剩余最早的一条自动成为默认。
	require.NoError(t, addresses.Delete(ctx, user.ID, first.ID))
	secondReloaded, err := addresses.Get(ctx, user.ID, second.ID)
	require.NoError(t, err)
	assert.True(t, secondReloaded.IsDefault)

	// 其他用户不能读取/删除。
	other := model.User{Username: "address-other", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, addresses.db.Create(&other).Error)
	_, err = addresses.Get(ctx, other.ID, second.ID)
	assert.ErrorIs(t, err, ErrUserAddressNotFound)
	assert.ErrorIs(t, addresses.Delete(ctx, other.ID, second.ID), ErrUserAddressNotFound)
}

func TestUserAddressRegionValidationAndLimit(t *testing.T) {
	addresses, user := newTestAddressLogic(t)
	ctx := context.Background()

	invalid := validAddressRequest()
	invalid.CityCode = "110101"
	invalid.DistrictCode = "110100"
	_, err := addresses.Create(ctx, user.ID, invalid)
	assert.ErrorIs(t, err, ErrRegionAddressInvalid)

	// 已被地址引用的行政区划不能删除由后台 Delete 的用例覆盖（logic/admin/region_test.go）。
	address, err := addresses.Create(ctx, user.ID, validAddressRequest())
	require.NoError(t, err)
	assert.NotZero(t, address.ID)

	// 地址数量上限。
	for i := 0; i < maxUserAddresses-1; i++ {
		req := validAddressRequest()
		req.Receiver = "上限测试"
		_, err := addresses.Create(ctx, user.ID, req)
		require.NoError(t, err)
	}
	_, err = addresses.Create(ctx, user.ID, validAddressRequest())
	assert.ErrorIs(t, err, ErrUserAddressLimit)
}
