package admin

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

	"chihqiang/ten-admin/core/httpx"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// errRefundDuplicate 表示同一 request_id 的退款已被并发写入，需要在事务外回查。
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

// AdminQuery 是支付后台列表查询。
type AdminQuery struct {
	Page    int
	Size    int
	Keyword string
	Status  string
	BizType string
}

// TransactionRow 是带业务信息的支付交易行。
type TransactionRow struct {
	model.PaymentTransaction
	IntentNo string `json:"intentNo"`
	BizType  string `json:"bizType"`
	BizNo    string `json:"bizNo"`
}

// RefundRow 是带业务信息的退款行。
type RefundRow struct {
	model.PaymentRefund
	IntentNo string `json:"intentNo"`
	BizType  string `json:"bizType"`
	BizNo    string `json:"bizNo"`
}

// IntentDetail 是支付意图详情。
type IntentDetail struct {
	Intent       model.PaymentIntent        `json:"intent"`
	Transactions []model.PaymentTransaction `json:"transactions"`
	Refunds      []model.PaymentRefund      `json:"refunds"`
	Events       []model.PaymentEvent       `json:"events"`
}

// PaymentLogic 负责后台支付流水查询与退款记录。
type PaymentLogic struct {
	db  *gorm.DB
	now func() time.Time
}

// NewPaymentLogic 创建后台支付逻辑。
func NewPaymentLogic(core *svc.ServiceContext) *PaymentLogic {
	return &PaymentLogic{db: core.DB, now: time.Now}
}

// ListIntents 返回支付意图列表。
func (s *PaymentLogic) ListIntents(ctx context.Context, query AdminQuery) (*httpx.PageResult[model.PaymentIntent], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 20)
	db := s.db.WithContext(ctx).Model(&model.PaymentIntent{})
	if status := strings.TrimSpace(query.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	if bizType := strings.TrimSpace(query.BizType); bizType != "" {
		db = db.Where("biz_type = ?", bizType)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("intent_no LIKE ? OR biz_no LIKE ? OR subject LIKE ?", like, like, like)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []model.PaymentIntent
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, err
	}
	return &httpx.PageResult[model.PaymentIntent]{List: rows, Page: page, Size: size, Total: total}, nil
}

// ListTransactions 返回支付交易列表。
func (s *PaymentLogic) ListTransactions(ctx context.Context, query AdminQuery) (*httpx.PageResult[TransactionRow], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 20)
	db := s.db.WithContext(ctx).Table(model.TablePaymentTransactions + " AS t").
		Joins("JOIN " + model.TablePaymentIntents + " AS i ON i.id = t.intent_id")
	if status := strings.TrimSpace(query.Status); status != "" {
		db = db.Where("t.status = ?", status)
	}
	if bizType := strings.TrimSpace(query.BizType); bizType != "" {
		db = db.Where("i.biz_type = ?", bizType)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("t.transaction_no LIKE ? OR i.intent_no LIKE ? OR i.biz_no LIKE ?", like, like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []TransactionRow
	if err := db.Select("t.*, i.intent_no, i.biz_type, i.biz_no").
		Order("t.id DESC").Offset((page - 1) * size).Limit(size).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return &httpx.PageResult[TransactionRow]{List: rows, Page: page, Size: size, Total: total}, nil
}

// ListRefunds 返回退款列表。
func (s *PaymentLogic) ListRefunds(ctx context.Context, query AdminQuery) (*httpx.PageResult[RefundRow], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 20)
	db := s.db.WithContext(ctx).Table(model.TablePaymentRefunds + " AS r").
		Joins("JOIN " + model.TablePaymentIntents + " AS i ON i.id = r.intent_id")
	if status := strings.TrimSpace(query.Status); status != "" {
		db = db.Where("r.status = ?", status)
	}
	if bizType := strings.TrimSpace(query.BizType); bizType != "" {
		db = db.Where("i.biz_type = ?", bizType)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("r.refund_no LIKE ? OR i.intent_no LIKE ? OR i.biz_no LIKE ?", like, like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []RefundRow
	if err := db.Select("r.*, i.intent_no, i.biz_type, i.biz_no").
		Order("r.id DESC").Offset((page - 1) * size).Limit(size).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return &httpx.PageResult[RefundRow]{List: rows, Page: page, Size: size, Total: total}, nil
}

// IntentDetail 返回支付意图及其交易、退款记录。
func (s *PaymentLogic) IntentDetail(ctx context.Context, id int64) (*IntentDetail, error) {
	var intent model.PaymentIntent
	if err := s.db.WithContext(ctx).First(&intent, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonlogic.ErrIntentNotFound
		}
		return nil, err
	}
	var transactions []model.PaymentTransaction
	if err := s.db.WithContext(ctx).Where("intent_id = ?", id).Order("id DESC").Find(&transactions).Error; err != nil {
		return nil, err
	}
	var refunds []model.PaymentRefund
	if err := s.db.WithContext(ctx).Where("intent_id = ?", id).Order("id DESC").Find(&refunds).Error; err != nil {
		return nil, err
	}
	var events []model.PaymentEvent
	if err := s.db.WithContext(ctx).Where("intent_id = ?", id).Order("id ASC").Find(&events).Error; err != nil {
		return nil, err
	}
	return &IntentDetail{Intent: intent, Transactions: transactions, Refunds: refunds, Events: events}, nil
}

// RecordRefund 记录已经由业务侧完成的退款，并更新支付意图汇总。
//
// 本方法负责通用支付流水、幂等和汇总状态。
func (s *PaymentLogic) RecordRefund(ctx context.Context, req PaymentRefundRequest) (*model.PaymentRefund, error) {
	if req.IntentID <= 0 || req.Amount <= 0 {
		return nil, commonlogic.ErrInvalidAmount
	}
	req.RequestID = strings.TrimSpace(req.RequestID)
	if req.RequestID == "" {
		return nil, commonlogic.ErrInvalidBiz
	}
	if req.Channel == "" {
		req.Channel = "balance"
	}

	var refund model.PaymentRefund
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 幂等：同一请求号直接返回已有退款记录。
		if err := tx.Where("request_id = ?", req.RequestID).First(&refund).Error; err == nil {
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		var intent model.PaymentIntent
		if err := tx.First(&intent, req.IntentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return commonlogic.ErrIntentNotFound
			}
			return err
		}
		if intent.Status != model.PaymentIntentPaid &&
			intent.Status != model.PaymentIntentPartiallyRefunded &&
			intent.Status != model.PaymentIntentRefunded {
			return commonlogic.ErrIntentNotPayable
		}
		if req.Amount > intent.Amount-intent.RefundedAmount {
			return commonlogic.ErrInvalidAmount
		}

		transactionID := req.TransactionID
		if transactionID <= 0 {
			var transaction model.PaymentTransaction
			if err := tx.Where("intent_id = ? AND status = ?", intent.ID, model.PaymentTransactionPaid).
				Order("id DESC").First(&transaction).Error; err == nil {
				transactionID = transaction.ID
			}
		}

		now := s.now()
		var refundSuffix [4]byte
		_, _ = rand.Read(refundSuffix[:])
		refundNo := "R" + time.Now().Format("20060102150405") + hex.EncodeToString(refundSuffix[:])
		refund = model.PaymentRefund{
			RefundNo: refundNo, IntentID: intent.ID, TransactionID: transactionID,
			Channel: req.Channel, Amount: req.Amount, Reason: strings.TrimSpace(req.Reason),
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
					return commonlogic.ErrIntentNotFound
				}
				return err
			}
			switch current.Status {
			case model.PaymentIntentPaid, model.PaymentIntentPartiallyRefunded, model.PaymentIntentRefunded:
				return commonlogic.ErrInvalidAmount
			default:
				return commonlogic.ErrIntentNotPayable
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, errRefundDuplicate) {
			var existing model.PaymentRefund
			if findErr := s.db.WithContext(ctx).
				Where("request_id = ?", req.RequestID).First(&existing).Error; findErr == nil {
				return &existing, nil
			}
		}
		return nil, fmt.Errorf("payment: 记录退款失败: %w", err)
	}
	return &refund, nil
}

// Refund 记录一笔业务退款；实际退款由调用方完成。
func (s *PaymentLogic) Refund(ctx context.Context, req PaymentRefundRequest) (*model.PaymentRefund, error) {
	return s.RecordRefund(ctx, req)
}
