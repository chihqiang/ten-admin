package model

import "time"

// 支付意图状态。
const (
	PaymentIntentPending           = "pending"
	PaymentIntentPaying            = "paying"
	PaymentIntentPaid              = "paid"
	PaymentIntentClosed            = "closed"
	PaymentIntentExpired           = "expired"
	PaymentIntentPartiallyRefunded = "partially_refunded"
	PaymentIntentRefunded          = "refunded"
)

// 支付交易状态。
const (
	PaymentTransactionCreated  = "created"
	PaymentTransactionPending  = "pending"
	PaymentTransactionPaid     = "paid"
	PaymentTransactionFailed   = "failed"
	PaymentTransactionClosed   = "closed"
	PaymentTransactionRefunded = "refunded"
)

// 退款状态。
const (
	PaymentRefundCreated   = "created"
	PaymentRefundPending   = "pending"
	PaymentRefundSucceeded = "succeeded"
	PaymentRefundFailed    = "failed"
)

// 回调处理状态。
const (
	PaymentCallbackReceived  = "received"
	PaymentCallbackProcessed = "processed"
	PaymentCallbackFailed    = "failed"
	PaymentCallbackIgnored   = "ignored"
)

// 支付表名。
const (
	TablePaymentIntents      = "ten_payment_intents"
	TablePaymentTransactions = "ten_payment_transactions"
	TablePaymentTokens       = "ten_payment_tokens"
	TablePaymentCallbacks    = "ten_payment_callbacks"
	TablePaymentRefunds      = "ten_payment_refunds"
)

// PaymentIntent 是一笔待收款业务。
type PaymentIntent struct {
	ID             int64      `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	IntentNo       string     `gorm:"size:32;not null;uniqueIndex;comment:支付意图号" json:"intentNo"`
	BizType        string     `gorm:"size:32;not null;index:idx_payment_intent_biz;comment:业务类型" json:"bizType"`
	BizID          int64      `gorm:"not null;index:idx_payment_intent_biz;comment:业务ID" json:"bizId"`
	BizNo          string     `gorm:"size:64;not null;comment:业务单号" json:"bizNo"`
	BizTitle       string     `gorm:"size:128;comment:业务标题" json:"bizTitle"`
	PayerType      int8       `gorm:"not null;uniqueIndex:uidx_payment_intent_payer_client,priority:1;comment:付款人类型" json:"payerType"`
	PayerID        int64      `gorm:"not null;index;uniqueIndex:uidx_payment_intent_payer_client,priority:2;comment:付款人ID" json:"payerId"`
	Amount         int64      `gorm:"not null;comment:应收金额，单位分" json:"amount"`
	Currency       string     `gorm:"size:8;not null;default:CNY;comment:币种" json:"currency"`
	PaidAmount     int64      `gorm:"not null;default:0;comment:已支付金额，单位分" json:"paidAmount"`
	RefundedAmount int64      `gorm:"not null;default:0;comment:已退款金额，单位分" json:"refundedAmount"`
	Subject        string     `gorm:"size:128;comment:支付标题" json:"subject"`
	Description    string     `gorm:"size:255;comment:支付说明" json:"description"`
	Status         string     `gorm:"size:24;not null;index:idx_payment_intent_status;comment:支付状态" json:"status"`
	ClientToken    *string    `gorm:"size:64;uniqueIndex:uidx_payment_intent_payer_client,priority:3;comment:创建幂等键" json:"-"`
	ReturnURL      string     `gorm:"size:255;comment:支付完成返回地址" json:"returnUrl"`
	Metadata       string     `gorm:"type:text;comment:业务扩展 JSON" json:"metadata"`
	ExpiresAt      *time.Time `gorm:"index;comment:过期时间" json:"expiresAt"`
	PaidAt         *time.Time `json:"paidAt"`
	ClosedAt       *time.Time `json:"closedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

// TableName 返回支付意图表名。
func (PaymentIntent) TableName() string { return TablePaymentIntents }

// PaymentTransaction 是一次渠道支付尝试。
type PaymentTransaction struct {
	ID             int64      `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	TransactionNo  string     `gorm:"size:32;not null;uniqueIndex;comment:支付尝试号" json:"transactionNo"`
	IntentID       int64      `gorm:"not null;index;comment:支付意图ID" json:"intentId"`
	Channel        string     `gorm:"size:32;not null;index:idx_payment_transaction_channel;comment:支付渠道" json:"channel"`
	ChannelTradeNo *string    `gorm:"size:96;uniqueIndex;comment:渠道交易号" json:"channelTradeNo,omitempty"`
	Amount         int64      `gorm:"not null;comment:本次支付金额，单位分" json:"amount"`
	Currency       string     `gorm:"size:8;not null;default:CNY;comment:币种" json:"currency"`
	Status         string     `gorm:"size:24;not null;index:idx_payment_transaction_status;comment:交易状态" json:"status"`
	PayAction      string     `gorm:"type:text;comment:支付动作，二维码/链接/表单" json:"payAction"`
	ClientIP       string     `gorm:"size:64;comment:客户端IP" json:"clientIp"`
	ErrorCode      string     `gorm:"size:64;comment:错误码" json:"errorCode"`
	ErrorMessage   string     `gorm:"size:255;comment:错误信息" json:"errorMessage"`
	RawResponse    string     `gorm:"type:text;comment:渠道原始响应" json:"rawResponse"`
	ExpiresAt      *time.Time `gorm:"index;comment:过期时间" json:"expiresAt"`
	PaidAt         *time.Time `json:"paidAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

// TableName 返回支付交易表名。
func (PaymentTransaction) TableName() string { return TablePaymentTransactions }

// PaymentToken 是公开支付页使用的一次性令牌。
type PaymentToken struct {
	ID        int64      `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	IntentID  int64      `gorm:"not null;index;comment:支付意图ID" json:"intentId"`
	TokenHash string     `gorm:"size:64;not null;uniqueIndex;comment:令牌哈希" json:"-"`
	ExpiresAt time.Time  `gorm:"not null;index;comment:过期时间" json:"expiresAt"`
	UsedAt    *time.Time `json:"usedAt"`
	CreatedAt time.Time  `json:"createdAt"`
}

// TableName 返回支付令牌表名。
func (PaymentToken) TableName() string { return TablePaymentTokens }

// PaymentCallback 保存渠道回调和处理结果。
type PaymentCallback struct {
	ID             int64      `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Channel        string     `gorm:"size:32;not null;uniqueIndex:uk_payment_callback_event;comment:支付渠道" json:"channel"`
	EventID        string     `gorm:"size:96;not null;uniqueIndex:uk_payment_callback_event;comment:渠道事件ID" json:"eventId"`
	TransactionID  int64      `gorm:"not null;default:0;index;comment:支付交易ID" json:"transactionId"`
	IntentID       int64      `gorm:"not null;default:0;index;comment:支付意图ID" json:"intentId"`
	EventType      string     `gorm:"size:64;comment:事件类型" json:"eventType"`
	RawBody        string     `gorm:"type:text;comment:原始回调内容" json:"rawBody"`
	SignatureValid bool       `gorm:"not null;default:false;comment:验签结果" json:"signatureValid"`
	Status         string     `gorm:"size:24;not null;index;comment:处理状态" json:"status"`
	ErrorMessage   string     `gorm:"size:255;comment:错误信息" json:"errorMessage"`
	ReceivedAt     time.Time  `json:"receivedAt"`
	ProcessedAt    *time.Time `json:"processedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
}

// TableName 返回支付回调表名。
func (PaymentCallback) TableName() string { return TablePaymentCallbacks }

// PaymentRefund 是一次支付退款。
type PaymentRefund struct {
	ID              int64      `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	RefundNo        string     `gorm:"size:32;not null;uniqueIndex;comment:退款单号" json:"refundNo"`
	IntentID        int64      `gorm:"not null;index;comment:支付意图ID" json:"intentId"`
	TransactionID   int64      `gorm:"not null;default:0;index;comment:支付交易ID" json:"transactionId"`
	Channel         string     `gorm:"size:32;not null;comment:退款渠道" json:"channel"`
	ChannelRefundNo *string    `gorm:"size:96;uniqueIndex;comment:渠道退款号" json:"channelRefundNo,omitempty"`
	Amount          int64      `gorm:"not null;comment:退款金额，单位分" json:"amount"`
	Reason          string     `gorm:"size:255;comment:退款原因" json:"reason"`
	Status          string     `gorm:"size:24;not null;index;comment:退款状态" json:"status"`
	RequestID       string     `gorm:"size:64;uniqueIndex;comment:退款幂等键" json:"requestId"`
	OperatorType    int8       `gorm:"not null;default:0;comment:操作者类型" json:"operatorType"`
	OperatorID      int64      `gorm:"not null;default:0;comment:操作者ID" json:"operatorId"`
	CreatedAt       time.Time  `json:"createdAt"`
	SucceededAt     *time.Time `json:"succeededAt"`
	FailedAt        *time.Time `json:"failedAt"`
}

// TableName 返回支付退款表名。
func (PaymentRefund) TableName() string { return TablePaymentRefunds }
