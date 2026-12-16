package asset

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

func newAssetTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := orm.New(orm.Config{
		Driver:   orm.DriverSQLite,
		Database: fmt.Sprintf("file:asset_%d?mode=memory&cache=shared", time.Now().UnixNano()),
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.UserAssetLog{}))
	t.Cleanup(func() { _ = orm.Close(db) })
	return db
}

func TestAssetChangeValidation(t *testing.T) {
	base := Change{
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
	database := newAssetTestDB(t)
	ctx := context.Background()
	ledger := NewLedger(database)
	user := model.User{Username: "asset-core", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	require.NoError(t, ledger.AddAssetTx(ctx, database, Change{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 500,
		Reason: "测试充值", BizType: "test", BizID: "order-1",
		IdempotencyKey: "asset-balance-1",
	}))
	require.NoError(t, ledger.AddAssetTx(ctx, database, Change{
		UserID: user.ID, AssetType: model.AssetTypePoints, Amount: 20,
		Reason: "测试送积分", BizType: "test", BizID: "order-1",
		IdempotencyKey: "asset-points-1",
	}))

	require.NoError(t, database.First(&user, user.ID).Error)
	assert.EqualValues(t, 500, user.Balance)
	assert.EqualValues(t, 20, user.Points)

	require.NoError(t, ledger.DeductAssetTx(ctx, database, Change{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 200,
		Reason: "测试扣款", BizType: "test", BizID: "order-1",
		IdempotencyKey: "asset-balance-2",
	}))
	require.NoError(t, database.First(&user, user.ID).Error)
	assert.EqualValues(t, 300, user.Balance)

	err := ledger.DeductAssetTx(ctx, database, Change{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 9999,
		Reason: "余额不足",
	})
	assert.ErrorIs(t, err, ErrInsufficientBalance)
}

// TestAssetLedgerRejectsIdempotencyKeyReuse 验证同一幂等键不能改参数复用。
func TestAssetLedgerRejectsIdempotencyKeyReuse(t *testing.T) {
	database := newAssetTestDB(t)
	ctx := context.Background()
	ledger := NewLedger(database)
	user := model.User{Username: "asset-idem", Password: "x", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&user).Error)

	change := Change{
		UserID: user.ID, AssetType: model.AssetTypeBalance, Amount: 100,
		Reason: "幂等充值", IdempotencyKey: "idem-1",
	}
	entry, err := ledger.Apply(ctx, change, true)
	require.NoError(t, err)
	assert.EqualValues(t, 100, entry.ChangeAmount)

	// 相同参数重试返回原流水。
	again, err := ledger.Apply(ctx, change, true)
	require.NoError(t, err)
	assert.Equal(t, entry.ID, again.ID)

	// 参数变化必须拒绝，而不能静默返回旧结果。
	reused := change
	reused.Amount = 200
	_, err = ledger.Apply(ctx, reused, true)
	assert.ErrorIs(t, err, ErrAssetIdempotencyConflict)

	require.NoError(t, database.First(&user, user.ID).Error)
	assert.EqualValues(t, 100, user.Balance)
}
