package asset

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

var (
	// ErrUserNotFound 表示用户不存在。
	ErrUserNotFound = rest.NewStatusError(http.StatusNotFound, "用户不存在")
	// ErrInvalidAssetType 表示资产类型不支持。
	ErrInvalidAssetType = rest.NewStatusError(http.StatusBadRequest, "资产类型不支持")
	// ErrInvalidAssetAmount 表示变动金额必须为正数。
	ErrInvalidAssetAmount = rest.NewStatusError(http.StatusBadRequest, "变动金额必须大于 0")
	// ErrInsufficientPoints 表示积分不足。
	ErrInsufficientPoints = rest.NewStatusError(http.StatusConflict, "积分不足")
	// ErrInsufficientBalance 表示余额不足。
	ErrInsufficientBalance = rest.NewStatusError(http.StatusConflict, "余额不足")
	// ErrInvalidOperatorType 表示资产操作者类型不合法。
	ErrInvalidOperatorType = rest.NewStatusError(http.StatusBadRequest, "资产操作者类型不合法")
	// ErrInvalidAssetUser 表示用户 ID 不合法。
	ErrInvalidAssetUser = rest.NewStatusError(http.StatusBadRequest, "用户 ID 不合法")
	// ErrInvalidAssetReason 表示资产变动原因不能为空。
	ErrInvalidAssetReason = rest.NewStatusError(http.StatusBadRequest, "资产变动原因不能为空")
	// ErrAssetTextTooLong 表示资产流水文本超过字段长度。
	ErrAssetTextTooLong = rest.NewStatusError(http.StatusBadRequest, "资产变动文本过长")
	// ErrAssetIdempotencyConflict 表示幂等键已用于另一组资产变动参数。
	ErrAssetIdempotencyConflict = rest.NewStatusError(http.StatusConflict, "幂等键已用于其他资产变动")
)

const (
	// MaxAssetAmount 是单次资产变动允许的最大金额。
	MaxAssetAmount      int64 = 1_000_000_000_000
	maxReasonRunes            = 255
	maxBizRunes               = 64
	maxIdempotencyRunes       = 128
)

var errAssetIdempotent = errors.New("user-asset: 幂等请求已处理")

// Change describes a balance or points adjustment.
type Change struct {
	UserID         int64
	AssetType      int8
	Amount         int64
	Reason         string
	BizType        string
	BizID          string
	OperatorType   int8
	OperatorID     int64
	IdempotencyKey string
}

// Validate 校验并规范化一次资产变动。
func (c *Change) Validate() error {
	if c.UserID <= 0 {
		return ErrInvalidAssetUser
	}
	if c.Amount <= 0 || c.Amount > MaxAssetAmount {
		return ErrInvalidAssetAmount
	}
	c.Reason = strings.TrimSpace(c.Reason)
	c.BizType = strings.TrimSpace(c.BizType)
	c.BizID = strings.TrimSpace(c.BizID)
	c.IdempotencyKey = strings.TrimSpace(c.IdempotencyKey)
	if c.Reason == "" {
		return ErrInvalidAssetReason
	}
	if len([]rune(c.Reason)) > maxReasonRunes ||
		len([]rune(c.BizType)) > maxBizRunes ||
		len([]rune(c.BizID)) > maxBizRunes ||
		len([]rune(c.IdempotencyKey)) > maxIdempotencyRunes {
		return ErrAssetTextTooLong
	}
	if _, _, err := c.assetColumn(); err != nil {
		return err
	}
	switch c.OperatorType {
	case model.OperatorTypeSystem:
		if c.OperatorID != 0 {
			return ErrInvalidOperatorType
		}
	case model.OperatorTypeAccount, model.OperatorTypeUser:
		if c.OperatorID <= 0 {
			return ErrInvalidOperatorType
		}
	case 0:
		if c.OperatorID != 0 {
			return ErrInvalidOperatorType
		}
		c.OperatorType = model.OperatorTypeSystem
	default:
		return ErrInvalidOperatorType
	}
	return nil
}

// ValidateAssetType 校验资产类型是否可查询。
func (l *Ledger) ValidateAssetType(assetType int8) error {
	switch assetType {
	case model.AssetTypePoints, model.AssetTypeBalance:
		return nil
	default:
		return ErrInvalidAssetType
	}
}

// Ledger provides transactional balance and points updates with an audit trail.
//
// 它只承载事务内的资产增减、幂等和流水落库；后台调账逻辑在 logic/admin，
// C 端资产变更与查询在 logic/user。
type Ledger struct {
	db *gorm.DB
}

// NewLedger creates a user asset ledger.
func NewLedger(db *gorm.DB) *Ledger {
	return &Ledger{db: db}
}

// AddAssetTx 在业务事务内增加余额或积分。
func (l *Ledger) AddAssetTx(ctx context.Context, tx *gorm.DB, change Change) error {
	_, err := l.apply(tx.WithContext(ctx), change, true)
	return err
}

// DeductAssetTx 在业务事务内扣减余额或积分。
func (l *Ledger) DeductAssetTx(ctx context.Context, tx *gorm.DB, change Change) error {
	_, err := l.apply(tx.WithContext(ctx), change, false)
	return err
}

// Apply 在独立事务内执行一次资产变动，并处理幂等键重复。
func (l *Ledger) Apply(ctx context.Context, change Change, credit bool) (*model.UserAssetLog, error) {
	// 先规范化，幂等冲突比对才能和落库时保存的值一致。
	if err := change.Validate(); err != nil {
		return nil, err
	}
	var result *model.UserAssetLog
	err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = l.apply(tx, change, credit)
		return err
	})
	if err != nil {
		if errors.Is(err, errAssetIdempotent) {
			entry, findErr := l.findByIdempotencyKey(ctx, change.IdempotencyKey)
			if findErr != nil {
				return nil, findErr
			}
			if matchErr := change.matchIdempotent(entry, credit); matchErr != nil {
				return nil, matchErr
			}
			return entry, nil
		}
		return nil, err
	}
	return result, nil
}

// matchIdempotent 校验幂等键命中的流水是否与本次变动完全一致，避免把同一
// 幂等键复用到其他用户、金额或业务单上静默返回旧结果。
func (c Change) matchIdempotent(entry *model.UserAssetLog, credit bool) error {
	delta := c.Amount
	if !credit {
		delta = -delta
	}
	if entry.UserID != c.UserID ||
		entry.AssetType != c.AssetType ||
		entry.ChangeAmount != delta ||
		entry.Reason != c.Reason ||
		entry.BizType != c.BizType ||
		entry.BizID != c.BizID ||
		entry.OperatorType != c.OperatorType ||
		entry.OperatorID != c.OperatorID {
		return ErrAssetIdempotencyConflict
	}
	return nil
}

func (l *Ledger) apply(tx *gorm.DB, change Change, credit bool) (*model.UserAssetLog, error) {
	column, insufficient, err := change.assetColumn()
	if err != nil {
		return nil, err
	}
	if err := change.Validate(); err != nil {
		return nil, err
	}

	if change.IdempotencyKey != "" {
		var existing model.UserAssetLog
		err := tx.Where("idempotency_key = ?", change.IdempotencyKey).First(&existing).Error
		if err == nil {
			if err := change.matchIdempotent(&existing, credit); err != nil {
				return nil, err
			}
			return &existing, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user-asset: 查询幂等记录失败: %w", err)
		}
	}

	updates := map[string]any{"updated_at": time.Now()}
	if credit {
		updates[column] = gorm.Expr(column+" + ?", change.Amount)
	} else {
		updates[column] = gorm.Expr(column+" - ?", change.Amount)
	}
	query := tx.Model(&model.User{}).Where("id = ?", change.UserID)
	if !credit {
		query = query.Where(column+" >= ?", change.Amount)
	}
	update := query.Updates(updates)
	if update.Error != nil {
		return nil, fmt.Errorf("user-asset: 更新资产失败: %w", update.Error)
	}
	if update.RowsAffected == 0 {
		var count int64
		if err := tx.Model(&model.User{}).Where("id = ?", change.UserID).Count(&count).Error; err != nil {
			return nil, fmt.Errorf("user-asset: 查询用户失败: %w", err)
		}
		if count == 0 {
			return nil, ErrUserNotFound
		}
		return nil, insufficient
	}

	var after int64
	if err := tx.Model(&model.User{}).Where("id = ?", change.UserID).
		Pluck(column, &after).Error; err != nil {
		return nil, fmt.Errorf("user-asset: 查询变更后资产失败: %w", err)
	}
	delta := change.Amount
	if !credit {
		delta = -delta
	}
	entry := model.UserAssetLog{
		UserID:       change.UserID,
		AssetType:    change.AssetType,
		ChangeAmount: delta,
		BeforeAmount: after - delta,
		AfterAmount:  after,
		Reason:       change.Reason,
		BizType:      change.BizType,
		BizID:        change.BizID,
		OperatorType: change.OperatorType,
		OperatorID:   change.OperatorID,
	}
	if change.IdempotencyKey != "" {
		key := change.IdempotencyKey
		entry.IdempotencyKey = &key
	}
	if err := tx.Create(&entry).Error; err != nil {
		if change.IdempotencyKey != "" && orm.IsDuplicatedKey(err) {
			return nil, errAssetIdempotent
		}
		return nil, fmt.Errorf("user-asset: 写入资产流水失败: %w", err)
	}
	return &entry, nil
}

func (l *Ledger) findByIdempotencyKey(ctx context.Context, key string) (*model.UserAssetLog, error) {
	var entry model.UserAssetLog
	err := l.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&entry).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("user-asset: 幂等请求已处理但流水不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("user-asset: 查询幂等流水失败: %w", err)
	}
	return &entry, nil
}

func (c Change) assetColumn() (column string, insufficient error, err error) {
	switch c.AssetType {
	case model.AssetTypePoints:
		return "points", ErrInsufficientPoints, nil
	case model.AssetTypeBalance:
		return "balance", ErrInsufficientBalance, nil
	default:
		return "", nil, ErrInvalidAssetType
	}
}
