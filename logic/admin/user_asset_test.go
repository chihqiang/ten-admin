package admin

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func TestUserAssetAdjust(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	assets := NewUserAssetLogic(&svc.ServiceContext{DB: database})
	user := model.User{Username: "asset-adjust", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	balanceCredit, err := assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "BALANCE", Amount: 10000, Reason: "后台充值",
	})
	require.NoError(t, err)
	assert.Equal(t, AdjustAssetBalance, balanceCredit.AssetType)
	assert.EqualValues(t, 0, balanceCredit.BeforeAmount)
	assert.EqualValues(t, 10000, balanceCredit.AfterAmount)
	assert.EqualValues(t, 10000, balanceCredit.ChangeAmount)
	assert.NotZero(t, balanceCredit.LogID)

	var entry model.UserAssetLog
	require.NoError(t, database.First(&entry, balanceCredit.LogID).Error)
	assert.Equal(t, model.AssetTypeBalance, entry.AssetType)
	assert.Equal(t, model.OperatorTypeAccount, entry.OperatorType)
	assert.EqualValues(t, 7, entry.OperatorID)
	assert.Equal(t, "admin_adjust", entry.BizType)

	balanceDebit, err := assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "balance", Amount: -2500, Reason: "后台扣减",
	})
	require.NoError(t, err)
	assert.EqualValues(t, 7500, balanceDebit.AfterAmount)
	assert.EqualValues(t, -2500, balanceDebit.ChangeAmount)

	_, err = assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "balance", Amount: -999999, Reason: "余额不足",
	})
	assert.ErrorIs(t, err, commonlogic.ErrInsufficientBalance)

	pointsCredit, err := assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "points", Amount: 50, Reason: "积分补偿",
	})
	require.NoError(t, err)
	assert.Equal(t, AdjustAssetPoints, pointsCredit.AssetType)
	assert.EqualValues(t, 50, pointsCredit.AfterAmount)

	pointsDebit, err := assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "points", Amount: -20, Reason: "积分扣减",
	})
	require.NoError(t, err)
	assert.EqualValues(t, 30, pointsDebit.AfterAmount)
	assert.EqualValues(t, -20, pointsDebit.ChangeAmount)

	_, err = assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "points", Amount: -999, Reason: "积分不足",
	})
	assert.ErrorIs(t, err, commonlogic.ErrInsufficientPoints)

	// 同一个 key 重复调用返回同一条流水，余额只变更一次。
	idempotent := &AssetAdjustRequest{
		AssetType: "balance", Amount: 500, Reason: "幂等调账", IdempotencyKey: "adj-1",
	}
	first, err := assets.AdjustAsset(ctx, user.ID, 7, idempotent)
	require.NoError(t, err)
	second, err := assets.AdjustAsset(ctx, user.ID, 7, idempotent)
	require.NoError(t, err)
	assert.Equal(t, first.LogID, second.LogID)
	assert.EqualValues(t, 8000, second.AfterAmount)

	// 不同用户复用同一个幂等键不会串单。
	other := model.User{Username: "asset-adjust-other", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&other).Error)
	otherResult, err := assets.AdjustAsset(ctx, other.ID, 7, idempotent)
	require.NoError(t, err)
	assert.NotEqual(t, first.LogID, otherResult.LogID)
	assert.EqualValues(t, 500, otherResult.AfterAmount)

	// 同一用户、同一 key、不同资产类型也不会串单。
	pointsIdempotent, err := assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "points", Amount: 10, Reason: "积分幂等", IdempotencyKey: "adj-1",
	})
	require.NoError(t, err)
	assert.NotEqual(t, first.LogID, pointsIdempotent.LogID)
	assert.EqualValues(t, 40, pointsIdempotent.AfterAmount)

	// 参数校验。
	_, err = assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "gold", Amount: 100, Reason: "测试",
	})
	assert.ErrorIs(t, err, ErrInvalidAdjustAssetType)

	_, err = assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "balance", Amount: 0, Reason: "测试",
	})
	assert.ErrorIs(t, err, ErrInvalidAdjustAmount)

	_, err = assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
		AssetType: "balance", Amount: 100,
	})
	assert.ErrorIs(t, err, commonlogic.ErrInvalidAssetReason)

	_, err = assets.AdjustAsset(ctx, 999999, 7, &AssetAdjustRequest{
		AssetType: "balance", Amount: 100, Reason: "测试",
	})
	assert.ErrorIs(t, err, commonlogic.ErrUserNotFound)

	_, err = assets.AdjustAsset(ctx, user.ID, 0, &AssetAdjustRequest{
		AssetType: "balance", Amount: 100, Reason: "测试",
	})
	assert.ErrorIs(t, err, commonlogic.ErrInvalidOperatorType)

	// 幂等键按用户和资产类型命名空间存储。
	var idempotentLog model.UserAssetLog
	require.NoError(t, database.First(&idempotentLog, first.LogID).Error)
	require.NotNil(t, idempotentLog.IdempotencyKey)
	assert.Contains(t, *idempotentLog.IdempotencyKey, fmt.Sprintf("admin-adjust:%d:balance:", user.ID))

	var pointsLog model.UserAssetLog
	require.NoError(t, database.First(&pointsLog, pointsIdempotent.LogID).Error)
	require.NotNil(t, pointsLog.IdempotencyKey)
	assert.Contains(t, *pointsLog.IdempotencyKey, fmt.Sprintf("admin-adjust:%d:points:", user.ID))

	// 最终余额和积分。
	var stored model.User
	require.NoError(t, database.First(&stored, user.ID).Error)
	assert.EqualValues(t, 8000, stored.Balance)
	assert.EqualValues(t, 40, stored.Points)
}

func TestUserAssetListLogs(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	assets := NewUserAssetLogic(&svc.ServiceContext{DB: database})
	user := model.User{Username: "asset-list", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)
	for _, amount := range []int64{100, 200} {
		_, err := assets.AdjustAsset(ctx, user.ID, 7, &AssetAdjustRequest{
			AssetType: "points", Amount: amount, Reason: "流水测试",
		})
		require.NoError(t, err)
	}

	page, err := assets.ListLogs(ctx, ListAssetLogsQuery{UserID: user.ID})
	require.NoError(t, err)
	assert.EqualValues(t, 2, page.Total)

	filtered, err := assets.ListLogs(ctx, ListAssetLogsQuery{UserID: user.ID, AssetType: model.AssetTypePoints})
	require.NoError(t, err)
	assert.EqualValues(t, 2, filtered.Total)

	_, err = assets.ListLogs(ctx, ListAssetLogsQuery{AssetType: 99})
	assert.ErrorIs(t, err, commonlogic.ErrInvalidAssetType)
}
