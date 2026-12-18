package payment

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"chihqiang/ten-admin/model"
)

func TestPaymentRefundRequestMatchesRecorded(t *testing.T) {
	existing := &model.PaymentRefund{
		IntentID: 10, TransactionID: 20, Amount: 30, Channel: "balance",
	}
	req := PaymentRefundRequest{IntentID: 10, Amount: 30, Channel: "balance"}

	assert.True(t, req.matchesRecorded(existing, "balance"), "未指定交易号时忽略交易差异")
	assert.False(t, req.matchesRecorded(existing, "wechat"), "渠道不一致应视为参数冲突")

	req.Amount = 31
	assert.False(t, req.matchesRecorded(existing, "balance"), "金额不一致")
	req.Amount = 30
	req.IntentID = 11
	assert.False(t, req.matchesRecorded(existing, "balance"), "支付单不一致")
	req.IntentID = 10
	req.TransactionID = 21
	assert.False(t, req.matchesRecorded(existing, "balance"), "指定交易不一致")
	req.TransactionID = 20
	assert.True(t, req.matchesRecorded(existing, "balance"))
}
