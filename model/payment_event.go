package model

import "time"

// 支付审计事件。
const (
	PaymentEventCreated      = "created"
	PaymentEventPaid         = "paid"
	PaymentEventPayFailed    = "pay_failed"
	PaymentEventClosed       = "closed"
	PaymentEventExpired      = "expired"
	PaymentEventRefund       = "refund_created"
	PaymentEventRefundFailed = "refund_failed"
	PaymentEventRefunded     = "refund_succeeded"
)

// TablePaymentEvents 是支付审计事件表名。
const TablePaymentEvents = "ten_payment_events"

// PaymentEvent 记录支付意图的关键操作，便于后台追踪。
type PaymentEvent struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	IntentID  int64     `gorm:"not null;index;comment:支付意图ID" json:"intentId"`
	Event     string    `gorm:"size:32;not null;index;comment:事件类型" json:"event"`
	ActorType int8      `gorm:"not null;default:0;comment:操作者类型" json:"actorType"`
	ActorID   int64     `gorm:"not null;default:0;comment:操作者ID" json:"actorId"`
	Message   string    `gorm:"size:255;comment:事件说明" json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

// TableName 返回支付审计事件表名。
func (PaymentEvent) TableName() string { return TablePaymentEvents }
