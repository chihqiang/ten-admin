package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func TestUserAssetCreditAndDebit(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	assets := NewUserAssetLogic(&svc.ServiceContext{DB: database})
	user := model.User{Username: "asset-user", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	credit, err := assets.AddAsset(ctx, commonlogic.AssetChange{
		UserID: user.ID, AssetType: model.AssetTypePoints, Amount: 100,
		Reason: "签到奖励", BizType: "checkin", BizID: "2026-11-25",
		OperatorType: model.OperatorTypeUser, OperatorID: user.ID,
	})
	require.NoError(t, err)
	assert.EqualValues(t, 100, credit.AfterAmount)
	assert.EqualValues(t, 0, credit.BeforeAmount)
	assert.EqualValues(t, 100, credit.ChangeAmount)
	assert.Equal(t, model.OperatorTypeUser, credit.OperatorType)

	require.NoError(t, database.First(&user, user.ID).Error)
	assert.EqualValues(t, 100, user.Points)

	debit, err := assets.DeductAsset(ctx, commonlogic.AssetChange{
		UserID: user.ID, AssetType: model.AssetTypePoints, Amount: 30,
		Reason:       "兑换",
		OperatorType: model.OperatorTypeAccount, OperatorID: 1,
	})
	require.NoError(t, err)
	assert.EqualValues(t, 70, debit.AfterAmount)
	assert.EqualValues(t, -30, debit.ChangeAmount)

	_, err = assets.DeductAsset(ctx, commonlogic.AssetChange{
		UserID: user.ID, AssetType: model.AssetTypePoints, Amount: 1000,
		Reason: "测试积分不足",
	})
	assert.ErrorIs(t, err, commonlogic.ErrInsufficientPoints)

	balance, err := assets.AddAsset(ctx, commonlogic.AssetChange{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 1000,
		Reason: "充值",
	})
	require.NoError(t, err)
	assert.EqualValues(t, 1000, balance.AfterAmount)

	_, err = assets.DeductAsset(ctx, commonlogic.AssetChange{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 1200,
		Reason: "测试余额不足",
	})
	assert.ErrorIs(t, err, commonlogic.ErrInsufficientBalance)

	page, err := assets.ListLogs(ctx, user.ID, ListAssetLogsQuery{})
	require.NoError(t, err)
	assert.EqualValues(t, 3, page.Total)

	filtered, err := assets.ListLogs(ctx, user.ID, ListAssetLogsQuery{AssetType: model.AssetTypePoints})
	require.NoError(t, err)
	assert.EqualValues(t, 2, filtered.Total)
}

func TestUserAssetIdempotency(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	assets := NewUserAssetLogic(&svc.ServiceContext{DB: database})
	user := model.User{Username: "asset-idem", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	change := commonlogic.AssetChange{
		UserID: user.ID, AssetType: model.AssetTypePoints, Amount: 50,
		Reason: "签到奖励", IdempotencyKey: "checkin-2026-11-25",
	}
	first, err := assets.AddAsset(ctx, change)
	require.NoError(t, err)
	second, err := assets.AddAsset(ctx, change)
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID)

	require.NoError(t, database.First(&user, user.ID).Error)
	assert.EqualValues(t, 50, user.Points)

	_, err = assets.AddAsset(ctx, commonlogic.AssetChange{
		UserID: user.ID, AssetType: model.AssetTypePoints, Amount: 1,
		Reason: "测试", OperatorType: model.OperatorTypeAccount,
	})
	assert.ErrorIs(t, err, commonlogic.ErrInvalidOperatorType)
}
