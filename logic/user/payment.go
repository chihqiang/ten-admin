package user

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/cast"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/crypt"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// ErrPaymentServiceUnavailable 表示支付所需的资产服务未初始化。
var ErrPaymentServiceUnavailable = rest.NewStatusError(http.StatusServiceUnavailable, "支付服务暂不可用")

// PaymentIntentRequest 是创建支付意图的入参。
type PaymentIntentRequest struct {
	BizType     string
	BizID       int64
	BizNo       string
	PayerType   int8
	PayerID     int64
	Amount      int64
	Currency    string
	BizTitle    string
	Subject     string
	Description string
	ClientToken string
	ReturnURL   string
	Metadata    string
	ExpiresIn   time.Duration
}

// CreatedPayment 是创建支付意图后返回的 token。
type CreatedPayment struct {
	Intent *model.PaymentIntent
	Token  string
}

// PublicIntent 是公开支付页可以展示的脱敏信息。
type PublicIntent struct {
	IntentNo       string     `json:"intentNo"`
	BizType        string     `json:"bizType"`
	BizNo          string     `json:"bizNo"`
	BizTitle       string     `json:"bizTitle"`
	Subject        string     `json:"subject"`
	Amount         int64      `json:"amount"`
	Currency       string     `json:"currency"`
	Status         string     `json:"status"`
	ExpiresAt      *time.Time `json:"expiresAt"`
	PaidAt         *time.Time `json:"paidAt"`
	RefundedAmount int64      `json:"refundedAmount"`
	ReturnURL      string     `json:"returnUrl"`
}

// paymentTokenClaims 是支付 token 的业务载荷。
type paymentTokenClaims struct {
	IntentID int64  `json:"iid"`
	BizType  string `json:"bt"`
	BizID    int64  `json:"bid"`
	PayerID  int64  `json:"pid"`
	Amount   int64  `json:"amt"`
}

// PaymentLogic 是 C 端公开支付与余额支付服务。
type PaymentLogic struct {
	db        *gorm.DB
	codec     *crypt.TokenCodec[paymentTokenClaims]
	now       func() time.Time
	tokenTTL  time.Duration
	intentTTL time.Duration
	assets    *UserAssetLogic
}

// NewPaymentLogic 创建用户支付逻辑。
func NewPaymentLogic(core *svc.ServiceContext) (*PaymentLogic, error) {
	cfg := core.Config.Payment
	codec, err := crypt.NewTokenCodec[paymentTokenClaims](cfg.TokenSecret)
	if err != nil {
		return nil, err
	}
	tokenTTL := cfg.TokenTTL
	if tokenTTL <= 0 {
		tokenTTL = 30 * time.Minute
	}
	intentTTL := cfg.IntentTTL
	if intentTTL <= 0 {
		intentTTL = 30 * time.Minute
	}
	return &PaymentLogic{
		db: core.DB, codec: codec, assets: NewUserAssetLogic(core), now: time.Now,
		tokenTTL: tokenTTL, intentTTL: intentTTL,
	}, nil
}

// CreateIntent 创建支付意图并签发一次性支付 token。
func (s *PaymentLogic) CreateIntent(ctx context.Context, req PaymentIntentRequest) (*CreatedPayment, error) {
	if strings.TrimSpace(req.BizType) == "" || req.BizID <= 0 || req.PayerID <= 0 {
		return nil, commonlogic.ErrInvalidBiz
	}
	if req.PayerType != commonlogic.PayerTypeUser && req.PayerType != commonlogic.PayerTypeAccount {
		return nil, commonlogic.ErrInvalidBiz
	}
	if req.Amount <= 0 {
		return nil, commonlogic.ErrInvalidAmount
	}
	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = "CNY"
	}
	title := strings.TrimSpace(req.Subject)
	expiresIn := req.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = s.intentTTL
	}
	now := s.now()

	var created *model.PaymentIntent
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 创建幂等：相同 clientToken 直接复用支付意图。幂等键按付款人隔离，
		// 避免不同用户使用相同键时拿到对方的支付意图。
		if token := strings.TrimSpace(req.ClientToken); token != "" {
			var existing model.PaymentIntent
			err := tx.Where("client_token = ? AND payer_type = ? AND payer_id = ?",
				token, req.PayerType, req.PayerID).First(&existing).Error
			if err == nil {
				// 幂等键必须对应同一组参数；参数变化时不能静默复用旧金额。
				if existing.Amount != req.Amount || existing.Currency != currency {
					return commonlogic.ErrIdempotencyConflict
				}
				// 只有仍可支付的意图才复用；过期/关闭/已支付时释放幂等键，重新创建。
				if (existing.Status == model.PaymentIntentPending || existing.Status == model.PaymentIntentPaying) &&
					(existing.ExpiresAt == nil || existing.ExpiresAt.After(now)) {
					created = &existing
					return nil
				}
				if err := tx.Model(&existing).Update("client_token", nil).Error; err != nil {
					return err
				}
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}

		// 同一业务单已有可支付意图时复用，只换新 token。
		var existing model.PaymentIntent
		err := tx.Where("biz_type = ? AND biz_id = ? AND status IN ? AND (expires_at IS NULL OR expires_at > ?)",
			req.BizType, req.BizID,
			[]string{model.PaymentIntentPending, model.PaymentIntentPaying}, now).
			Order("id DESC").First(&existing).Error
		if err == nil {
			// 复用前必须确认金额、币种和付款人一致，避免改价后仍按旧金额收款。
			if existing.Amount != req.Amount || existing.Currency != currency ||
				existing.PayerType != req.PayerType || existing.PayerID != req.PayerID {
				return commonlogic.ErrIntentConflict
			}
			created = &existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		var intentSuffix [4]byte
		_, _ = rand.Read(intentSuffix[:])
		intentNo := "P" + time.Now().Format("20060102150405") + hex.EncodeToString(intentSuffix[:])
		intent := model.PaymentIntent{
			IntentNo: intentNo, BizType: req.BizType, BizID: req.BizID, BizNo: req.BizNo,
			BizTitle: strings.TrimSpace(req.BizTitle), PayerType: req.PayerType, PayerID: req.PayerID,
			Amount: req.Amount, Currency: currency, Subject: title,
			Description: strings.TrimSpace(req.Description), Status: model.PaymentIntentPending,
			ReturnURL: req.ReturnURL, Metadata: req.Metadata,
			ExpiresAt: cast.Ptr(now.Add(expiresIn)),
		}
		if req.ClientToken != "" {
			token := strings.TrimSpace(req.ClientToken)
			intent.ClientToken = &token
		}
		if err := tx.Create(&intent).Error; err != nil {
			return err
		}
		if err := s.recordEventTx(ctx, tx, intent.ID, model.PaymentEventCreated,
			intent.PayerType, intent.PayerID, "创建支付意图"); err != nil {
			return err
		}
		created = &intent
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("payment: 创建支付意图失败: %w", err)
	}
	tokenTTL := s.tokenTTL
	if created.ExpiresAt != nil {
		if until := created.ExpiresAt.Sub(s.now()); until > 0 && until < tokenTTL {
			tokenTTL = until
		}
	}
	token, err := s.issueToken(ctx, created, tokenTTL)
	if err != nil {
		return nil, err
	}
	return &CreatedPayment{Intent: created, Token: token}, nil
}

// PublicByToken 解密 token 并返回脱敏支付信息。
func (s *PaymentLogic) PublicByToken(ctx context.Context, token string) (*PublicIntent, error) {
	claims, err := s.codec.Decode(strings.TrimSpace(token), s.now())
	expiredToken := errors.Is(err, crypt.ErrTokenExpired)
	if err != nil && !expiredToken {
		return nil, commonlogic.ErrInvalidToken
	}
	intentID, bizType := claims.IntentID, claims.BizType
	bizID, payerID, amount := claims.BizID, claims.PayerID, claims.Amount
	var record model.PaymentToken
	tokenHash := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
	if err := s.db.WithContext(ctx).Where("token_hash = ?", tokenHash).
		First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonlogic.ErrInvalidToken
		}
		return nil, fmt.Errorf("payment: 查询支付 token 失败: %w", err)
	}
	var intent model.PaymentIntent
	if err := s.db.WithContext(ctx).First(&intent, intentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonlogic.ErrIntentNotFound
		}
		return nil, fmt.Errorf("payment: 查询支付意图失败: %w", err)
	}
	if record.IntentID != intent.ID || intent.BizType != bizType || intent.BizID != bizID ||
		intent.PayerID != payerID || intent.Amount != amount {
		return nil, commonlogic.ErrInvalidToken
	}
	// used token 只允许查看已完成的支付结果，不能继续支付。
	if record.UsedAt != nil && (intent.Status == model.PaymentIntentPending || intent.Status == model.PaymentIntentPaying) {
		return nil, commonlogic.ErrInvalidToken
	}
	if expiredToken || (intent.ExpiresAt != nil && s.now().After(*intent.ExpiresAt) &&
		(intent.Status == model.PaymentIntentPending || intent.Status == model.PaymentIntentPaying)) {
		if intent.Status == model.PaymentIntentPending || intent.Status == model.PaymentIntentPaying {
			s.markExpired(ctx, &intent)
			intent.Status = model.PaymentIntentExpired
		}
	}
	return &PublicIntent{
		IntentNo: intent.IntentNo, BizType: intent.BizType, BizNo: intent.BizNo,
		BizTitle: intent.BizTitle, Subject: intent.Subject, Amount: intent.Amount, Currency: intent.Currency,
		Status: intent.Status, ExpiresAt: intent.ExpiresAt, PaidAt: intent.PaidAt,
		RefundedAmount: intent.RefundedAmount, ReturnURL: intent.ReturnURL,
	}, nil
}

// recordEventTx 在事务内写入支付审计事件。
func (s *PaymentLogic) recordEventTx(ctx context.Context, tx *gorm.DB, intentID int64, event string, actorType int8, actorID int64, message string) error {
	if intentID <= 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&model.PaymentEvent{
		IntentID: intentID, Event: event, ActorType: actorType,
		ActorID: actorID, Message: message,
	}).Error
}

// recordEvent 写入支付审计事件，审计失败不影响主流程。
func (s *PaymentLogic) recordEvent(ctx context.Context, intentID int64, event string, actorType int8, actorID int64, message string) {
	_ = s.recordEventTx(ctx, s.db.WithContext(ctx), intentID, event, actorType, actorID, message)
}

// markExpired 在读取到过期支付意图时就地同步状态，不依赖定时任务。
func (s *PaymentLogic) markExpired(ctx context.Context, intent *model.PaymentIntent) {
	if intent == nil || intent.Status != model.PaymentIntentPending && intent.Status != model.PaymentIntentPaying {
		return
	}
	now := s.now()
	_ = s.db.WithContext(ctx).Model(&model.PaymentIntent{}).
		Where("id = ? AND status IN ?", intent.ID, []string{model.PaymentIntentPending, model.PaymentIntentPaying}).
		Updates(map[string]any{"status": model.PaymentIntentExpired, "closed_at": now}).Error
	s.recordEvent(ctx, intent.ID, model.PaymentEventExpired, 0, 0, "支付意图过期")
}

// issueToken 生成加密 token 并保存 hash。
func (s *PaymentLogic) issueToken(ctx context.Context, intent *model.PaymentIntent, ttl time.Duration) (string, error) {
	expires := s.now().Add(ttl)
	token, err := s.codec.Encode(paymentTokenClaims{
		IntentID: intent.ID, BizType: intent.BizType, BizID: intent.BizID,
		PayerID: intent.PayerID, Amount: intent.Amount,
	}, expires)
	if err != nil {
		return "", err
	}
	record := model.PaymentToken{
		IntentID: intent.ID, TokenHash: fmt.Sprintf("%x", sha256.Sum256([]byte(token))), ExpiresAt: expires,
	}
	if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
		return "", fmt.Errorf("payment: 保存支付 token 失败: %w", err)
	}
	return token, nil
}

// CloseByBiz 关闭业务单的待支付意图。
func (s *PaymentLogic) CloseByBiz(ctx context.Context, bizType string, bizID int64) error {
	if bizType == "" || bizID <= 0 {
		return nil
	}
	now := s.now()
	var ids []int64
	if err := s.db.WithContext(ctx).Model(&model.PaymentIntent{}).
		Where("biz_type = ? AND biz_id = ? AND status IN ?", bizType, bizID,
			[]string{model.PaymentIntentPending, model.PaymentIntentPaying}).
		Pluck("id", &ids).Error; err != nil {
		return err
	}
	if err := s.db.WithContext(ctx).Model(&model.PaymentIntent{}).
		Where("id IN ?", ids).
		Updates(map[string]any{"status": model.PaymentIntentClosed, "closed_at": now}).Error; err != nil {
		return err
	}
	for _, id := range ids {
		s.recordEvent(ctx, id, model.PaymentEventClosed, 0, 0, "支付意图关闭")
	}
	return nil
}

// MarkPaidByBiz 把业务单对应的待支付意图标记为已支付。
// 渠道上报金额必须与意图应收金额一致，避免回调金额把汇总写乱。
func (s *PaymentLogic) MarkPaidByBiz(ctx context.Context, bizType string, bizID, amount int64) error {
	if bizType == "" || bizID <= 0 || amount <= 0 {
		return nil
	}
	now := s.now()
	result := s.db.WithContext(ctx).Model(&model.PaymentIntent{}).
		Where("biz_type = ? AND biz_id = ? AND status IN ? AND amount = ?", bizType, bizID,
			[]string{model.PaymentIntentPending, model.PaymentIntentPaying}, amount).
		Updates(map[string]any{
			"status": model.PaymentIntentPaid, "paid_amount": amount, "paid_at": now,
		})
	if result.Error != nil {
		return fmt.Errorf("payment: 标记支付意图失败: %w", result.Error)
	}
	if result.RowsAffected > 0 {
		return nil
	}
	// 没有更新成功：区分“本来就没有待支付意图”（幂等）和“金额不一致”。
	var exists int64
	if err := s.db.WithContext(ctx).Model(&model.PaymentIntent{}).
		Where("biz_type = ? AND biz_id = ? AND status IN ?", bizType, bizID,
			[]string{model.PaymentIntentPending, model.PaymentIntentPaying}).
		Count(&exists).Error; err != nil {
		return fmt.Errorf("payment: 查询支付意图失败: %w", err)
	}
	if exists > 0 {
		return commonlogic.ErrInvalidAmount
	}
	return nil
}

// PayBalance 使用余额支付 token 对应的支付意图。
func (s *PaymentLogic) PayBalance(ctx context.Context, token string, userID int64) (*model.PaymentIntent, error) {
	claims, err := s.codec.Decode(strings.TrimSpace(token), s.now())
	if err != nil {
		if errors.Is(err, crypt.ErrTokenExpired) {
			return nil, commonlogic.ErrTokenExpired
		}
		return nil, commonlogic.ErrInvalidToken
	}
	intentID, bizType := claims.IntentID, claims.BizType
	bizID, payerID, amount := claims.BizID, claims.PayerID, claims.Amount
	var tokenRecord model.PaymentToken
	if err := s.db.WithContext(ctx).Where("token_hash = ? AND used_at IS NULL", fmt.Sprintf("%x", sha256.Sum256([]byte(token)))).First(&tokenRecord).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonlogic.ErrInvalidToken
		}
		return nil, fmt.Errorf("payment: 查询支付 token 失败: %w", err)
	}
	var intent model.PaymentIntent
	if err := s.db.WithContext(ctx).First(&intent, intentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonlogic.ErrIntentNotFound
		}
		return nil, fmt.Errorf("payment: 查询支付意图失败: %w", err)
	}
	if intent.BizType != bizType || intent.BizID != bizID ||
		intent.PayerID != payerID || intent.Amount != amount {
		return nil, commonlogic.ErrInvalidToken
	}
	if intent.PayerID != userID {
		return nil, commonlogic.ErrIntentNotPayable
	}
	if intent.Status != model.PaymentIntentPending && intent.Status != model.PaymentIntentPaying {
		return nil, commonlogic.ErrIntentNotPayable
	}
	if intent.ExpiresAt != nil && s.now().After(*intent.ExpiresAt) {
		s.markExpired(ctx, &intent)
		return nil, commonlogic.ErrTokenExpired
	}
	if s.assets == nil {
		// 资产服务缺失时不能「跳过扣款但仍标记已支付」。
		return nil, ErrPaymentServiceUnavailable
	}
	// 原子占用 token，避免并发请求同时进入业务扣款。
	claimed := s.db.WithContext(ctx).Model(&model.PaymentToken{}).
		Where("id = ? AND used_at IS NULL", tokenRecord.ID).
		Update("used_at", s.now())
	if claimed.Error != nil {
		return nil, fmt.Errorf("payment: 占用支付 token 失败: %w", claimed.Error)
	}
	if claimed.RowsAffected == 0 {
		return nil, commonlogic.ErrInvalidToken
	}

	var transactionSuffix [4]byte
	_, _ = rand.Read(transactionSuffix[:])
	transactionNo := "P" + time.Now().Format("20060102150405") + hex.EncodeToString(transactionSuffix[:])
	transaction := model.PaymentTransaction{
		TransactionNo: transactionNo, IntentID: intent.ID, Channel: "balance",
		Amount: intent.Amount, Currency: intent.Currency, Status: model.PaymentTransactionPending,
	}
	if err := s.db.WithContext(ctx).Create(&transaction).Error; err != nil {
		_ = s.db.WithContext(ctx).Model(&model.PaymentToken{}).Where("id = ?", tokenRecord.ID).Update("used_at", nil).Error
		return nil, fmt.Errorf("payment: 创建支付交易失败: %w", err)
	}

	now := s.now()
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.assets.DeductAssetTx(ctx, tx, commonlogic.AssetChange{
			UserID: userID, AssetType: model.AssetTypeBalance, Amount: intent.Amount,
			Reason: "余额支付", BizType: intent.BizType, BizID: fmt.Sprintf("%d", intent.BizID),
			OperatorType: model.OperatorTypeUser, OperatorID: userID,
			IdempotencyKey: fmt.Sprintf("payment:%d", intent.ID),
		}); err != nil {
			return err
		}
		if err := tx.Model(&model.PaymentTransaction{}).Where("id = ?", transaction.ID).
			Updates(map[string]any{"status": model.PaymentTransactionPaid, "paid_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.PaymentIntent{}).Where("id = ?", intent.ID).
			Updates(map[string]any{"status": model.PaymentIntentPaid, "paid_amount": intent.Amount, "paid_at": now}).Error; err != nil {
			return err
		}
		return tx.Model(&model.PaymentToken{}).Where("id = ? AND used_at IS NULL", tokenRecord.ID).
			Update("used_at", now).Error
	}); err != nil {
		_ = s.db.WithContext(ctx).Model(&model.PaymentToken{}).Where("id = ? AND used_at IS NULL", tokenRecord.ID).Update("used_at", nil).Error
		return nil, fmt.Errorf("payment: 更新支付状态失败: %w", err)
	}
	s.recordEvent(ctx, intent.ID, model.PaymentEventPaid, 1, userID, "余额支付成功")
	intent.Status = model.PaymentIntentPaid
	intent.PaidAmount = intent.Amount
	intent.PaidAt = &now
	return &intent, nil
}

// FindIntentByBiz 返回业务单对应的支付意图，优先返回最近一条。
func (s *PaymentLogic) FindIntentByBiz(ctx context.Context, bizType string, bizID int64) (*model.PaymentIntent, error) {
	var intent model.PaymentIntent
	if err := s.db.WithContext(ctx).Where("biz_type = ? AND biz_id = ?", bizType, bizID).
		Order("id DESC").First(&intent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, commonlogic.ErrIntentNotFound
		}
		return nil, fmt.Errorf("payment: 查询支付意图失败: %w", err)
	}
	return &intent, nil
}
