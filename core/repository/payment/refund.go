package payment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

var errRefundDuplicate = errors.New("payment: 退款请求号重复")

// PaymentRefundRequest 是记录退款的入参。
type PaymentRefundRequest struct {
	IntentID      int64
	TransactionID int64
	Amount        int64
	Reason        string
	RequestID     string
	Channel       string
	OperatorType  int8
	OperatorID    int64
	Metadata      string
}

// matchesRecorded 判断已有退款记录是否与本次请求参数一致，用于请求号幂等校验。
func (r PaymentRefundRequest) matchesRecorded(existing *model.PaymentRefund, channel string) bool {
	if existing.IntentID != r.IntentID || existing.Amount != r.Amount || existing.Channel != channel {
		return false
	}
	return r.TransactionID <= 0 || existing.TransactionID == r.TransactionID
}

// Refund 记录一笔业务退款；实际退款由调用方完成。
func (s *Service) Refund(ctx context.Context, req PaymentRefundRequest) (*model.PaymentRefund, error) {
	return s.RecordRefund(ctx, req)
}

// RecordRefund 记录已经由业务侧完成的退款，并更新支付意图汇总。
//
// 本方法负责通用支付流水、幂等和汇总状态。
func (s *Service) RecordRefund(ctx context.Context, req PaymentRefundRequest) (*model.PaymentRefund, error) {
	if req.IntentID <= 0 || req.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	req.RequestID = strings.TrimSpace(req.RequestID)
	if req.RequestID == "" {
		return nil, ErrInvalidBiz
	}

	var refund model.PaymentRefund
	var resolvedChannel string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var intent model.PaymentIntent
		if err := tx.First(&intent, req.IntentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrIntentNotFound
			}
			return err
		}

		transactionID := req.TransactionID
		var transaction model.PaymentTransaction
		if transactionID > 0 {
			// 指定了交易时必须校验归属与状态，防止把退款挂到其他支付单上。
			if err := tx.First(&transaction, transactionID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrInvalidBiz
				}
				return err
			}
			if transaction.IntentID != intent.ID || transaction.Status != model.PaymentTransactionPaid {
				return ErrInvalidBiz
			}
		} else if err := tx.Where("intent_id = ? AND status = ?", intent.ID, model.PaymentTransactionPaid).
			Order("id DESC").First(&transaction).Error; err == nil {
			transactionID = transaction.ID
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		channel := strings.TrimSpace(req.Channel)
		if channel == "" {
			// 未显式指定渠道时沿用实际支付渠道。没有已支付流水说明数据不可信，
			// 不能凭空把退款记为 balance 成功。
			if transaction.ID == 0 {
				return ErrInvalidBiz
			}
			channel = transaction.Channel
		} else if transaction.ID != 0 && channel != transaction.Channel {
			return ErrInvalidBiz
		}
		resolvedChannel = channel

		// 幂等：同一请求号必须对应同一组退款参数，否则说明键被复用。
		if err := tx.Where("request_id = ?", req.RequestID).First(&refund).Error; err == nil {
			if !req.matchesRecorded(&refund, channel) {
				return ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if intent.Status != model.PaymentIntentPaid &&
			intent.Status != model.PaymentIntentPartiallyRefunded &&
			intent.Status != model.PaymentIntentRefunded {
			return ErrIntentNotPayable
		}
		if req.Amount > intent.Amount-intent.RefundedAmount {
			return ErrInvalidAmount
		}

		now := s.now()
		var refundSuffix [4]byte
		_, _ = rand.Read(refundSuffix[:])
		refundNo := "R" + time.Now().Format("20060102150405") + hex.EncodeToString(refundSuffix[:])
		refund = model.PaymentRefund{
			RefundNo: refundNo, IntentID: intent.ID, TransactionID: transactionID,
			Channel: channel, Amount: req.Amount, Reason: strings.TrimSpace(req.Reason),
			Status: model.PaymentRefundSucceeded, RequestID: req.RequestID,
			OperatorType: req.OperatorType, OperatorID: req.OperatorID, SucceededAt: &now,
		}
		if err := tx.Create(&refund).Error; err != nil {
			// 并发提交同一请求号时唯一索引会拦住后到的写入；在事务外回查已有记录，
			// 让幂等语义对调用方保持一致。
			if orm.IsDuplicatedKey(err) {
				return errRefundDuplicate
			}
			return err
		}

		// 汇总字段使用带条件的原子自增，避免并发退款读-改-写导致丢失更新或超退。
		// status 赋值放在 refunded_amount 之前：MySQL 单表 UPDATE 从左到右求值，
		// 这样 CASE 读到的是自增前的金额；PostgreSQL/SQLite 两个表达式都读旧值。
		result := tx.Exec(
			"UPDATE "+model.TablePaymentIntents+
				" SET status = CASE WHEN refunded_amount + ? >= amount THEN ? ELSE ? END,"+
				" refunded_amount = refunded_amount + ?, updated_at = ?"+
				" WHERE id = ? AND status IN (?, ?, ?) AND refunded_amount + ? <= amount",
			req.Amount, model.PaymentIntentRefunded, model.PaymentIntentPartiallyRefunded,
			req.Amount, now, intent.ID,
			model.PaymentIntentPaid, model.PaymentIntentPartiallyRefunded, model.PaymentIntentRefunded,
			req.Amount,
		)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			// 行被并发改动：回读一次，区分“已不可退款”和“金额越界”。
			var current model.PaymentIntent
			if err := tx.Select("id", "status").First(&current, req.IntentID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrIntentNotFound
				}
				return err
			}
			switch current.Status {
			case model.PaymentIntentPaid, model.PaymentIntentPartiallyRefunded, model.PaymentIntentRefunded:
				return ErrInvalidAmount
			default:
				return ErrIntentNotPayable
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errRefundDuplicate) {
			var existing model.PaymentRefund
			if findErr := s.db.WithContext(ctx).
				Where("request_id = ?", req.RequestID).First(&existing).Error; findErr == nil {
				// 并发写入同一请求号时仍要再次核对参数，避免不同参数复用
				// 请求号却被当作幂等成功返回。
				if !req.matchesRecorded(&existing, resolvedChannel) {
					return nil, ErrIdempotencyConflict
				}
				return &existing, nil
			}
		}
		return nil, fmt.Errorf("payment: 记录退款失败: %w", err)
	}
	return &refund, nil
}
