package payment_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/repository/asset"
	"chihqiang/ten-admin/core/repository/payment"
	"chihqiang/ten-admin/model"
)

func adminPaymentTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: fmt.Sprintf("file:admin_payment_%d?mode=memory&cache=shared", time.Now().UnixNano())})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.PaymentIntent{}, &model.PaymentToken{}, &model.PaymentTransaction{}, &model.PaymentRefund{}, &model.PaymentEvent{}))
	t.Cleanup(func() { _ = orm.Close(db) })
	return db
}

func adminPaymentTestService(t *testing.T, db *gorm.DB) *payment.Service {
	t.Helper()
	service, err := payment.NewService(db, payment.Config{
		TokenSecret: "test-payment-secret-at-least-32-bytes",
	}, asset.NewLedger(db))
	require.NoError(t, err)
	return service
}

// seedPaidIntent 直接写库准备一笔已完成余额支付的支付单。
func seedPaidIntent(t *testing.T, db *gorm.DB, bizType string, bizID, amount int64) model.PaymentIntent {
	t.Helper()
	intent := model.PaymentIntent{
		IntentNo: fmt.Sprintf("P-%s-%d", bizType, bizID), BizType: bizType, BizID: bizID,
		BizNo: fmt.Sprintf("B-%d", bizID), PayerType: payment.PayerTypeUser, PayerID: 7,
		Amount: amount, Currency: "CNY", Status: model.PaymentIntentPaid, PaidAmount: amount,
	}
	require.NoError(t, db.Create(&intent).Error)
	transaction := model.PaymentTransaction{
		TransactionNo: fmt.Sprintf("T-%s-%d", bizType, bizID), IntentID: intent.ID, Channel: "balance",
		Amount: amount, Currency: "CNY", Status: model.PaymentTransactionPaid,
	}
	require.NoError(t, db.Create(&transaction).Error)
	return intent
}

func TestRecordRefundUpdatesIntent(t *testing.T) {
	db := adminPaymentTestDB(t)
	service := adminPaymentTestService(t, db)
	intent := seedPaidIntent(t, db, "test_biz", 2, 100)

	refund, err := service.RecordRefund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 40, Reason: "部分退款", RequestID: "refund-1",
	})
	require.NoError(t, err)
	assert.Equal(t, model.PaymentRefundSucceeded, refund.Status)

	var updated model.PaymentIntent
	require.NoError(t, db.First(&updated, intent.ID).Error)
	assert.Equal(t, model.PaymentIntentPartiallyRefunded, updated.Status)
	assert.EqualValues(t, 40, updated.RefundedAmount)

	// 相同 requestId 是幂等的。
	again, err := service.RecordRefund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 40, Reason: "部分退款", RequestID: "refund-1",
	})
	require.NoError(t, err)
	assert.Equal(t, refund.ID, again.ID)
}

func TestRefundIsIdempotent(t *testing.T) {
	db := adminPaymentTestDB(t)
	service := adminPaymentTestService(t, db)
	intent := seedPaidIntent(t, db, "test_biz", 6, 100)

	first, err := service.Refund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 40, Reason: "重复退款", RequestID: "refund-repeat",
	})
	require.NoError(t, err)
	second, err := service.Refund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 40, Reason: "重复退款", RequestID: "refund-repeat",
	})
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID)
}

func TestRefundRejectsOverAmount(t *testing.T) {
	db := adminPaymentTestDB(t)
	service := adminPaymentTestService(t, db)
	intent := seedPaidIntent(t, db, "test_biz", 7, 100)

	_, err := service.Refund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 101, Reason: "超额退款", RequestID: "refund-over",
	})
	assert.ErrorIs(t, err, payment.ErrInvalidAmount)

	_, err = service.Refund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 10, Reason: "缺少请求号",
	})
	assert.ErrorIs(t, err, payment.ErrInvalidBiz)
}

// TestRefundConcurrentKeepsAggregateConsistent 验证并发退款不会丢失更新：
// 无论有多少笔成功，退款记录之和必须等于支付意图的累计退款额，且不超过应收金额。
func TestRefundConcurrentKeepsAggregateConsistent(t *testing.T) {
	db := adminPaymentTestDB(t)
	service := adminPaymentTestService(t, db)
	intent := seedPaidIntent(t, db, "race_biz", 21, 100)

	const workers = 10
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			// SQLite 并发写可能返回 busy，这里只关心成功的那些是否保持一致。
			_, _ = service.RecordRefund(context.Background(), payment.PaymentRefundRequest{
				IntentID: intent.ID, Amount: 10, Reason: "并发退款",
				RequestID: fmt.Sprintf("race-%d", index),
			})
		}(i)
	}
	wg.Wait()

	var updated model.PaymentIntent
	require.NoError(t, db.First(&updated, intent.ID).Error)
	assert.LessOrEqual(t, updated.RefundedAmount, updated.Amount, "累计退款不能超过应收金额")

	var sum int64
	require.NoError(t, db.Model(&model.PaymentRefund{}).
		Where("intent_id = ?", intent.ID).
		Select("COALESCE(SUM(amount), 0)").
		Row().Scan(&sum))
	assert.Equal(t, sum, updated.RefundedAmount, "退款记录金额之和必须等于支付意图累计退款额")
}

func TestPaymentAdminQueries(t *testing.T) {
	db := adminPaymentTestDB(t)
	service := adminPaymentTestService(t, db)
	intent := seedPaidIntent(t, db, "query_biz", 11, 100)
	_, err := service.Refund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 10, Reason: "查询退款", RequestID: "refund-query",
	})
	require.NoError(t, err)

	intents, err := service.ListIntents(context.Background(), payment.AdminQuery{BizType: "query_biz"})
	require.NoError(t, err)
	assert.EqualValues(t, 1, intents.Total)

	transactions, err := service.ListTransactions(context.Background(), payment.AdminQuery{BizType: "query_biz"})
	require.NoError(t, err)
	assert.EqualValues(t, 1, transactions.Total)
	require.Len(t, transactions.List, 1)
	assert.Equal(t, "query_biz", transactions.List[0].BizType)

	refunds, err := service.ListRefunds(context.Background(), payment.AdminQuery{BizType: "query_biz"})
	require.NoError(t, err)
	assert.EqualValues(t, 1, refunds.Total)

	detail, err := service.IntentDetail(context.Background(), intent.ID)
	require.NoError(t, err)
	assert.Equal(t, intent.ID, detail.Intent.ID)
	assert.Len(t, detail.Transactions, 1)
	assert.Len(t, detail.Refunds, 1)

	_, err = service.IntentDetail(context.Background(), 999999)
	assert.ErrorIs(t, err, payment.ErrIntentNotFound)
}

// TestRefundIdempotencyRejectsParamChange 验证退款请求号不能改参数复用。
func TestRefundIdempotencyRejectsParamChange(t *testing.T) {
	db := adminPaymentTestDB(t)
	service := adminPaymentTestService(t, db)
	intent := seedPaidIntent(t, db, "test_biz", 8, 100)
	other := seedPaidIntent(t, db, "test_biz", 9, 100)

	_, err := service.RecordRefund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 40, Reason: "首次退款", RequestID: "refund-conflict",
	})
	require.NoError(t, err)

	// 金额变化。
	_, err = service.RecordRefund(context.Background(), payment.PaymentRefundRequest{
		IntentID: intent.ID, Amount: 30, Reason: "首次退款", RequestID: "refund-conflict",
	})
	assert.ErrorIs(t, err, payment.ErrIdempotencyConflict)

	// 挂到其他支付单。
	_, err = service.RecordRefund(context.Background(), payment.PaymentRefundRequest{
		IntentID: other.ID, Amount: 40, Reason: "首次退款", RequestID: "refund-conflict",
	})
	assert.ErrorIs(t, err, payment.ErrIdempotencyConflict)
}
