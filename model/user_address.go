package model

import (
	"time"

	"gorm.io/gorm"
)

// UserAddress 是 C 端用户的收货地址。省/市/区同时保存代码和名称快照，
// 名称由服务端根据 ten_regions 填充，避免行政区划改名影响历史地址。
type UserAddress struct {
	ID     int64 `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	UserID int64 `gorm:"not null;index;comment:用户 ID" json:"userId"`

	ProvinceCode string `gorm:"size:12;not null;index;comment:省代码" json:"provinceCode"`
	CityCode     string `gorm:"size:12;not null;index;comment:市代码" json:"cityCode"`
	DistrictCode string `gorm:"size:12;not null;index;comment:区县代码" json:"districtCode"`

	Province string `gorm:"size:64;not null;comment:省名称快照" json:"province"`
	City     string `gorm:"size:64;not null;comment:市名称快照" json:"city"`
	District string `gorm:"size:64;not null;comment:区县名称快照" json:"district"`

	Receiver   string `gorm:"size:32;not null;comment:收货人" json:"receiver"`
	Phone      string `gorm:"size:32;not null;comment:联系电话" json:"phone"`
	Detail     string `gorm:"size:255;not null;comment:详细地址" json:"detail"`
	PostalCode string `gorm:"size:16;comment:邮政编码" json:"postalCode"`
	IsDefault  bool   `gorm:"not null;default:false;comment:是否默认地址" json:"isDefault"`

	CreatedAt time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 返回收货地址表名。
func (UserAddress) TableName() string { return TableUserAddresses }
