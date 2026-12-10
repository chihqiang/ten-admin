package user

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// ListAssetLogsQuery 是当前用户资产流水查询条件。
type ListAssetLogsQuery struct {
	Page      int
	Size      int
	AssetType int8
}

// UserAssetLogic 负责 C 端用户资产变更与流水查询。
type UserAssetLogic struct {
	db     *gorm.DB
	ledger *commonlogic.UserAssetLedger
}

// NewUserAssetLogic 创建用户资产逻辑。
func NewUserAssetLogic(core *svc.ServiceContext) *UserAssetLogic {
	return &UserAssetLogic{db: core.DB, ledger: commonlogic.NewUserAssetLedger(core)}
}

// AddAsset 在独立事务内增加用户余额或积分。
func (l *UserAssetLogic) AddAsset(ctx context.Context, change commonlogic.AssetChange) (*model.UserAssetLog, error) {
	return l.ledger.Apply(ctx, change, true)
}

// DeductAsset 在独立事务内扣减用户余额或积分。
func (l *UserAssetLogic) DeductAsset(ctx context.Context, change commonlogic.AssetChange) (*model.UserAssetLog, error) {
	return l.ledger.Apply(ctx, change, false)
}

// AddAssetTx 在业务事务内增加余额或积分。
func (l *UserAssetLogic) AddAssetTx(ctx context.Context, tx *gorm.DB, change commonlogic.AssetChange) error {
	return l.ledger.AddAssetTx(ctx, tx, change)
}

// DeductAssetTx 在业务事务内扣减余额或积分。
func (l *UserAssetLogic) DeductAssetTx(ctx context.Context, tx *gorm.DB, change commonlogic.AssetChange) error {
	return l.ledger.DeductAssetTx(ctx, tx, change)
}

// ListLogs 分页查询指定用户的资产流水。
func (l *UserAssetLogic) ListLogs(ctx context.Context, userID int64, query ListAssetLogsQuery) (*httpx.PageResult[model.UserAssetLog], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	db := l.db.WithContext(ctx).Model(&model.UserAssetLog{}).Where("user_id = ?", userID)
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
