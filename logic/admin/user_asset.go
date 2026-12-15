package admin

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/repository/asset"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrInvalidAdjustAssetType 表示资产调账类型不合法。
	ErrInvalidAdjustAssetType = rest.NewStatusError(http.StatusBadRequest, "资产类型必须是 balance 或 points")
	// ErrInvalidAdjustAmount 表示资产调账金额为 0 或超出范围。
	ErrInvalidAdjustAmount = rest.NewStatusError(http.StatusBadRequest, "调账金额不能为 0 或超出范围")
)

// 资产调账支持的资产类型。
const (
	AdjustAssetBalance = "balance"
	AdjustAssetPoints  = "points"
)

// AssetAdjustRequest 是后台资产调账请求。amount 为带符号数：正数增加、负数扣减；
// balance 单位为分，points 单位为积分。
type AssetAdjustRequest struct {
	AssetType      string `json:"assetType"`
	Amount         int64  `json:"amount"`
	Reason         string `json:"reason"`
	IdempotencyKey string `json:"idempotencyKey"`
}

// Validate 规范化并校验资产类型；金额与原因由 AdjustAsset 兜底。
func (r *AssetAdjustRequest) Validate() error {
	if r == nil {
		return rest.ErrBadRequest
	}
	r.AssetType = strings.ToLower(strings.TrimSpace(r.AssetType))
	switch r.AssetType {
	case AdjustAssetBalance, AdjustAssetPoints:
		return nil
	default:
		return ErrInvalidAdjustAssetType
	}
}

// AssetAdjustResult 是后台资产调账结果。金额单位与请求一致。
type AssetAdjustResult struct {
	UserID         int64  `json:"userId"`
	AssetType      string `json:"assetType"`
	BeforeAmount   int64  `json:"beforeAmount"`
	AfterAmount    int64  `json:"afterAmount"`
	ChangeAmount   int64  `json:"changeAmount"`
	LogID          int64  `json:"logId"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
}

// ListAssetLogsQuery 是后台资产流水查询条件。
type ListAssetLogsQuery struct {
	Page      int
	Size      int
	UserID    int64
	AssetType int8
}

// UserAssetLogic 负责后台用户资产调账与流水查询。
type UserAssetLogic struct {
	db     *gorm.DB
	ledger *asset.Ledger
}

// NewUserAssetLogic 创建后台用户资产逻辑。
func NewUserAssetLogic(core *svc.ServiceContext) *UserAssetLogic {
	ledger := core.AssetLedger
	if ledger == nil {
		ledger = asset.NewLedger(core.DB)
	}
	return &UserAssetLogic{db: core.DB, ledger: ledger}
}

// AdjustAsset 由管理员调整用户余额或积分。amount 正数增加、负数扣减；
// 同一幂等键重复调用返回首次结果，不会再次变更资产。
func (l *UserAssetLogic) AdjustAsset(ctx context.Context, userID, operatorID int64, req *AssetAdjustRequest) (*AssetAdjustResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if req.Amount == 0 || req.Amount > asset.MaxAssetAmount || req.Amount < -asset.MaxAssetAmount {
		return nil, ErrInvalidAdjustAmount
	}

	assetType := model.AssetTypeBalance
	if req.AssetType == AdjustAssetPoints {
		assetType = model.AssetTypePoints
	}
	credit := req.Amount > 0
	amount := req.Amount
	if amount < 0 {
		amount = -amount
	}

	change := asset.Change{
		UserID:       userID,
		AssetType:    assetType,
		Amount:       amount,
		Reason:       req.Reason,
		BizType:      "admin_adjust",
		OperatorType: model.OperatorTypeAccount,
		OperatorID:   operatorID,
	}
	if key := strings.TrimSpace(req.IdempotencyKey); key != "" {
		// 幂等键按用户和资产类型隔离，避免不同用户/资产复用 key 时串单。
		change.IdempotencyKey = fmt.Sprintf("admin-adjust:%d:%s:%s", userID, req.AssetType, key)
	}

	entry, err := l.ledger.Apply(ctx, change, credit)
	if err != nil {
		return nil, err
	}
	return &AssetAdjustResult{
		UserID:         entry.UserID,
		AssetType:      req.AssetType,
		BeforeAmount:   entry.BeforeAmount,
		AfterAmount:    entry.AfterAmount,
		ChangeAmount:   entry.ChangeAmount,
		LogID:          entry.ID,
		IdempotencyKey: strings.TrimSpace(req.IdempotencyKey),
	}, nil
}

// ListLogs 分页查询用户资产流水。
func (l *UserAssetLogic) ListLogs(ctx context.Context, query ListAssetLogsQuery) (*httpx.PageResult[model.UserAssetLog], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	db := l.db.WithContext(ctx).Model(&model.UserAssetLog{})
	if query.UserID > 0 {
		db = db.Where("user_id = ?", query.UserID)
	}
	if query.AssetType != 0 {
		if err := l.ledger.ValidateAssetType(query.AssetType); err != nil {
			return nil, err
		}
		db = db.Where("asset_type = ?", query.AssetType)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("user-asset: 统计资产流水失败: %w", err)
	}
	var logs []model.UserAssetLog
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("user-asset: 查询资产流水失败: %w", err)
	}
	if logs == nil {
		logs = []model.UserAssetLog{}
	}
	return &httpx.PageResult[model.UserAssetLog]{List: logs, Page: page, Size: size, Total: total}, nil
}
