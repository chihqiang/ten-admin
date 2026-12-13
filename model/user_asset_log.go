package model

import "time"

// 用户资产类型。用整数存库，比字符串更省空间、索引更稳定。
const (
	AssetTypePoints  int8 = 1
	AssetTypeBalance int8 = 2
)

// 资产变动操作者类型。
const (
	OperatorTypeSystem  int8 = 1
	OperatorTypeAccount int8 = 2
	OperatorTypeUser    int8 = 3
)

// UserAssetLog 是用户积分/余额的不可变流水记录。
type UserAssetLog struct {
	ID           int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	UserID       int64  `gorm:"not null;index:idx_ten_user_asset_logs_user_type,priority:1;comment:用户 ID" json:"userId"`
	AssetType    int8   `gorm:"not null;index:idx_ten_user_asset_logs_user_type,priority:2;comment:资产类型：1 积分 2 余额" json:"assetType"`
	ChangeAmount int64  `gorm:"not null;comment:变动数量" json:"changeAmount"`
	BeforeAmount int64  `gorm:"not null;comment:变动前数量" json:"beforeAmount"`
	AfterAmount  int64  `gorm:"not null;comment:变动后数量" json:"afterAmount"`
	Reason       string `gorm:"size:255;comment:变动原因" json:"reason"`
	BizType      string `gorm:"size:64;index;comment:业务类型" json:"bizType"`
	BizID        string `gorm:"size:64;index;comment:业务 ID" json:"bizId"`
	OperatorType int8   `gorm:"not null;default:1;index;comment:操作者类型：1 系统 2 管理员 3 用户" json:"operatorType"`
	OperatorID   int64  `gorm:"not null;default:0;index;comment:操作者 ID" json:"operatorId"`
	// IdempotencyKey 非空时用于业务幂等，重复请求不会再变更资产。
	IdempotencyKey *string   `gorm:"size:128;uniqueIndex;comment:幂等键" json:"-"`
	CreatedAt      time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回用户资产流水表名。
func (UserAssetLog) TableName() string { return TableUserAssetLogs }
