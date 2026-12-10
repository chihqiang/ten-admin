package common

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func TestAssetChangeValidation(t *testing.T) {
	base := AssetChange{
		UserID: 1, AssetType: model.AssetTypePoints, Amount: 10,
		Reason: "测试", OperatorType: model.OperatorTypeUser, OperatorID: 1,
	}

	change := base
	change.UserID = 0
	assert.ErrorIs(t, change.Validate(), ErrInvalidAssetUser)

	change = base
	change.Reason = " "
	assert.ErrorIs(t, change.Validate(), ErrInvalidAssetReason)

	change = base
	change.OperatorType = model.OperatorTypeSystem
	change.OperatorID = 1
	assert.ErrorIs(t, change.Validate(), ErrInvalidOperatorType)

	change = base
	change.Amount = MaxAssetAmount + 1
	assert.ErrorIs(t, change.Validate(), ErrInvalidAssetAmount)

	change = base
	change.Reason = string(make([]rune, maxReasonRunes+1))
	assert.ErrorIs(t, change.Validate(), ErrAssetTextTooLong)

	change = base
	change.OperatorType = 0
	change.OperatorID = 0
	require.NoError(t, change.Validate())
	assert.Equal(t, model.OperatorTypeSystem, change.OperatorType)
}

func TestAssetLedgerTxSupportsBalanceAndPoints(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	ledger := NewUserAssetLedger(&svc.ServiceContext{DB: database})
	user := model.User{Username: "asset-core", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	require.NoError(t, ledger.AddAssetTx(ctx, database, AssetChange{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 500,
		Reason: "测试充值", BizType: "test", BizID: "order-1",
		IdempotencyKey: "asset-balance-1",
	}))
	require.NoError(t, ledger.AddAssetTx(ctx, database, AssetChange{
		UserID: user.ID, AssetType: model.AssetTypePoints, Amount: 20,
		Reason: "测试送积分", BizType: "test", BizID: "order-1",
		IdempotencyKey: "asset-points-1",
	}))

	require.NoError(t, database.First(&user, user.ID).Error)
	assert.EqualValues(t, 500, user.Balance)
	assert.EqualValues(t, 20, user.Points)

	require.NoError(t, ledger.DeductAssetTx(ctx, database, AssetChange{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 200,
		Reason: "测试扣款", BizType: "test", BizID: "order-1",
		IdempotencyKey: "asset-balance-2",
	}))
	require.NoError(t, database.First(&user, user.ID).Error)
	assert.EqualValues(t, 300, user.Balance)

	err := ledger.DeductAssetTx(ctx, database, AssetChange{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 9999,
		Reason: "余额不足",
	})
	assert.ErrorIs(t, err, ErrInsufficientBalance)
}
