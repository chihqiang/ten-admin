package payment_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/crypt"
	"chihqiang/ten-admin/core/repository/asset"
	"chihqiang/ten-admin/core/repository/payment"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func userPaymentTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: fmt.Sprintf("file:payment_%d?mode=memory&cache=shared", time.Now().UnixNano())})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.User{}, &model.UserAssetLog{},
		&model.PaymentIntent{}, &model.PaymentToken{}, &model.PaymentTransaction{},
		&model.PaymentRefund{}, &model.PaymentEvent{},
	))
	t.Cleanup(func() { _ = orm.Close(db) })
	return db
}

func userPaymentTestCore(t *testing.T, db *gorm.DB) *svc.ServiceContext {
	t.Helper()
	return &svc.ServiceContext{DB: db, Config: config.Config{Payment: payment.Config{
		TokenSecret: "test-payment-secret-at-least-32-bytes",
	}}}
}

func userPaymentTestService(t *testing.T, db *gorm.DB) *payment.Service {
	t.Helper()
	core := userPaymentTestCore(t, db)
	service, err := payment.NewService(core.DB, payment.Config{
		TokenSecret: core.Config.Payment.TokenSecret,
	}, userPaymentTestAssets(db))
	require.NoError(t, err)
	require.NoError(t, db.Create(&model.User{
		ID: 7, Username: "payer", Password: "not-used",
		Status: model.StatusEnabled, Balance: 100000,
	}).Error)
	return service
}

func userPaymentTestAssets(db *gorm.DB) *asset.Ledger {
	return asset.NewLedger(db)
}

func TestTokenCodec(t *testing.T) {
	type testClaims struct {
		IntentID int64  `json:"iid"`
		BizType  string `json:"bt"`
		BizID    int64  `json:"bid"`
		PayerID  int64  `json:"pid"`
		Amount   int64  `json:"amt"`
	}
	codec, err := crypt.NewTokenCodec[testClaims]("test-payment-secret-at-least-32-bytes")
	require.NoError(t, err)

	expires := time.Now().Add(10 * time.Minute)
	token, err := codec.Encode(testClaims{
		IntentID: 1, BizType: "order", BizID: 2, PayerID: 3, Amount: 100,
	}, expires)
	require.NoError(t, err)

	claims, err := codec.Decode(token, time.Now())
	require.NoError(t, err)
	assert.EqualValues(t, 1, claims.IntentID)
	assert.EqualValues(t, 100, claims.Amount)

	_, err = codec.Decode(token+"x", time.Now())
	assert.ErrorIs(t, err, crypt.ErrInvalidToken)

	_, err = codec.Decode(token, expires.Add(time.Second))
	assert.ErrorIs(t, err, crypt.ErrTokenExpired)
}

func TestCreateAndReadPublicIntent(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)

	created, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "order", BizID: 10, BizTitle: "业务订单",
		PayerType: 1, PayerID: 20, Amount: 9900,
		Subject: "业务订单支付", ClientToken: "order-10",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, created.Token)
	assert.Equal(t, model.PaymentIntentPending, created.Intent.Status)

	public, err := service.PublicByToken(context.Background(), created.Token)
	require.NoError(t, err)
	assert.Equal(t, "业务订单", public.BizTitle)
	assert.EqualValues(t, 9900, public.Amount)

	// 相同幂等键复用支付意图，但签发新 token。
	again, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "order", BizID: 10, PayerType: 1, PayerID: 20, Amount: 9900, ClientToken: "order-10",
	})
	require.NoError(t, err)
	assert.Equal(t, created.Intent.ID, again.Intent.ID)

	var createdEvents int64
	require.NoError(t, db.Model(&model.PaymentEvent{}).
		Where("intent_id = ? AND event = ?", created.Intent.ID, model.PaymentEventCreated).
		Count(&createdEvents).Error)
	assert.EqualValues(t, 1, createdEvents)
}

func TestPayBalanceMarksIntentPaid(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)

	created, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "test_biz", BizID: 1, BizNo: "B-1",
		PayerType: payment.PayerTypeUser, PayerID: 7, Amount: 100,
	})
	require.NoError(t, err)

	intent, err := service.PayBalance(context.Background(), created.Token, 7)
	require.NoError(t, err)
	assert.Equal(t, model.PaymentIntentPaid, intent.Status)

	// 已支付 token 仍可查看结果，但状态是 paid。
	public, err := service.PublicByToken(context.Background(), created.Token)
	require.NoError(t, err)
	assert.Equal(t, model.PaymentIntentPaid, public.Status)

	// token 只能使用一次。
	_, err = service.PayBalance(context.Background(), created.Token, 7)
	assert.ErrorIs(t, err, payment.ErrInvalidToken)
}

func TestCloseByBizRejectsToken(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)
	created, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "order", BizID: 99, BizNo: "M-99",
		PayerType: payment.PayerTypeUser, PayerID: 7, Amount: 100,
	})
	require.NoError(t, err)
	require.NoError(t, service.CloseByBiz(context.Background(), "order", 99))
	public, err := service.PublicByToken(context.Background(), created.Token)
	require.NoError(t, err)
	assert.Equal(t, model.PaymentIntentClosed, public.Status)
	_, err = service.PayBalance(context.Background(), created.Token, 7)
	assert.ErrorIs(t, err, payment.ErrIntentNotPayable)
}

func TestExpiredTokenShowsExpiredStatus(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)
	created, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "test_biz", BizID: 8, BizNo: "B-8",
		PayerType: payment.PayerTypeUser, PayerID: 7, Amount: 100,
	})
	require.NoError(t, err)

	require.NoError(t, db.Model(&model.PaymentIntent{}).Where("id = ?", created.Intent.ID).
		Update("expires_at", time.Now().Add(-time.Minute)).Error)
	public, err := service.PublicByToken(context.Background(), created.Token)
	require.NoError(t, err)
	assert.Equal(t, model.PaymentIntentExpired, public.Status)

	var event model.PaymentEvent
	require.NoError(t, db.Where("intent_id = ? AND event = ?", created.Intent.ID, model.PaymentEventExpired).First(&event).Error)
}

func TestExpiredIntentIsRecreated(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)
	first, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "test_biz", BizID: 9, BizNo: "B-9", ClientToken: "order-9",
		PayerType: payment.PayerTypeUser, PayerID: 7, Amount: 100,
	})
	require.NoError(t, err)
	require.NoError(t, db.Model(&model.PaymentIntent{}).Where("id = ?", first.Intent.ID).
		Update("expires_at", time.Now().Add(-time.Minute)).Error)

	second, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "test_biz", BizID: 9, BizNo: "B-9", ClientToken: "order-9",
		PayerType: payment.PayerTypeUser, PayerID: 7, Amount: 100,
	})
	require.NoError(t, err)
	assert.NotEqual(t, first.Intent.ID, second.Intent.ID)

	var old model.PaymentIntent
	require.NoError(t, db.First(&old, first.Intent.ID).Error)
	assert.Nil(t, old.ClientToken)
}

// TestPayBalanceWithAssetsNilFails 验证资产服务缺失时拒绝支付且不标记成功。
func TestPayBalanceWithAssetsNilFails(t *testing.T) {
	db := userPaymentTestDB(t)
	core := userPaymentTestCore(t, db)
	service, err := payment.NewService(core.DB, payment.Config{
		TokenSecret: core.Config.Payment.TokenSecret,
	}, nil)
	require.NoError(t, err)

	created, err := service.CreateIntent(context.Background(), payment.PaymentIntentRequest{
		BizType: "test_biz", BizID: 1, PayerType: payment.PayerTypeUser,
		PayerID: 7, Amount: 100,
	})
	require.NoError(t, err)

	_, err = service.PayBalance(context.Background(), created.Token, 7)
	require.ErrorIs(t, err, payment.ErrPaymentServiceUnavailable)

	var intent model.PaymentIntent
	require.NoError(t, db.First(&intent, created.Intent.ID).Error)
	assert.Equal(t, model.PaymentIntentPending, intent.Status, "扣款失败时支付意图必须保持 pending")
}

// TestCreateIntentIdempotencyScopedByPayer 验证不同付款人可使用相同幂等键。
func TestCreateIntentIdempotencyScopedByPayer(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)
	ctx := context.Background()

	first, err := service.CreateIntent(ctx, payment.PaymentIntentRequest{
		BizType: "order", BizID: 1, PayerType: payment.PayerTypeUser,
		PayerID: 7, Amount: 100, ClientToken: "shared-key",
	})
	require.NoError(t, err)

	second, err := service.CreateIntent(ctx, payment.PaymentIntentRequest{
		BizType: "order", BizID: 2, PayerType: payment.PayerTypeUser,
		PayerID: 8, Amount: 100, ClientToken: "shared-key",
	})
	require.NoError(t, err)
	assert.NotEqual(t, first.Intent.ID, second.Intent.ID, "幂等键不能跨付款人复用")
	assert.EqualValues(t, 8, second.Intent.PayerID)
}

// TestCreateIntentRejectsMismatchedReuse 验证复用意图或幂等键时校验参数一致性。
func TestCreateIntentRejectsMismatchedReuse(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)
	ctx := context.Background()

	_, err := service.CreateIntent(ctx, payment.PaymentIntentRequest{
		BizType: "order", BizID: 10, PayerType: payment.PayerTypeUser,
		PayerID: 7, Amount: 100, ClientToken: "key-10",
	})
	require.NoError(t, err)

	// 同一幂等键改了金额。
	_, err = service.CreateIntent(ctx, payment.PaymentIntentRequest{
		BizType: "order", BizID: 10, PayerType: payment.PayerTypeUser,
		PayerID: 7, Amount: 200, ClientToken: "key-10",
	})
	assert.ErrorIs(t, err, payment.ErrIdempotencyConflict)

	// 同一业务单不带幂等键但金额不一致。
	_, err = service.CreateIntent(ctx, payment.PaymentIntentRequest{
		BizType: "order", BizID: 10, PayerType: payment.PayerTypeUser,
		PayerID: 7, Amount: 300,
	})
	assert.ErrorIs(t, err, payment.ErrIntentConflict)

	// 同一业务单但付款人不一致。
	_, err = service.CreateIntent(ctx, payment.PaymentIntentRequest{
		BizType: "order", BizID: 10, PayerType: payment.PayerTypeUser,
		PayerID: 8, Amount: 100,
	})
	assert.ErrorIs(t, err, payment.ErrIntentConflict)
}

// TestPayBalanceRollbackKeepsTokenUsable 验证扣款失败时整个支付事务回滚：
// token 不被占用、不产生交易记录，充值后可用同一 token 重试成功。
func TestPayBalanceRollbackKeepsTokenUsable(t *testing.T) {
	db := userPaymentTestDB(t)
	service := userPaymentTestService(t, db)
	ctx := context.Background()

	// 测试用户余额 100000，意图金额超过余额以触发扣款失败。
	created, err := service.CreateIntent(ctx, payment.PaymentIntentRequest{
		BizType: "test_biz", BizID: 2, BizNo: "B-2",
		PayerType: payment.PayerTypeUser, PayerID: 7, Amount: 200000,
	})
	require.NoError(t, err)

	_, err = service.PayBalance(ctx, created.Token, 7)
	require.ErrorIs(t, err, asset.ErrInsufficientBalance)

	var record model.PaymentToken
	require.NoError(t, db.Where("intent_id = ?", created.Intent.ID).First(&record).Error)
	assert.Nil(t, record.UsedAt, "扣款失败时 token 必须随事务回滚")

	var intent model.PaymentIntent
	require.NoError(t, db.First(&intent, created.Intent.ID).Error)
	assert.Equal(t, model.PaymentIntentPending, intent.Status)

	var transactions int64
	require.NoError(t, db.Model(&model.PaymentTransaction{}).
		Where("intent_id = ?", intent.ID).Count(&transactions).Error)
	assert.Zero(t, transactions, "回滚后不应残留交易记录")

	// 充值后同一 token 可以重试。
	require.NoError(t, db.Model(&model.User{}).Where("id = ?", 7).Update("balance", 300000).Error)
	paid, err := service.PayBalance(ctx, created.Token, 7)
	require.NoError(t, err)
	assert.Equal(t, model.PaymentIntentPaid, paid.Status)
}
