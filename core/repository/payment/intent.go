package payment

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"strings"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/model"
)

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

// ListIntents 返回支付意图列表。
func (s *Service) ListIntents(ctx context.Context, query AdminQuery) (*httpx.PageResult[model.PaymentIntent], error) {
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
func (s *Service) ListTransactions(ctx context.Context, query AdminQuery) (*httpx.PageResult[TransactionRow], error) {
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
func (s *Service) ListRefunds(ctx context.Context, query AdminQuery) (*httpx.PageResult[RefundRow], error) {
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
func (s *Service) IntentDetail(ctx context.Context, id int64) (*IntentDetail, error) {
	var intent model.PaymentIntent
	if err := s.db.WithContext(ctx).First(&intent, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrIntentNotFound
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
