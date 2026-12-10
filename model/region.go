package model

import "time"

// 行政区划层级。
const (
	RegionLevelProvince int8 = 1
	RegionLevelCity     int8 = 2
	RegionLevelDistrict int8 = 3
)

// Region 是省/市/区县三级行政区划。
type Region struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Code       string `gorm:"size:12;not null;uniqueIndex;comment:行政区划代码" json:"code"`
	ParentCode string `gorm:"size:12;not null;default:'0';index;comment:父级代码，根为 0" json:"parentCode"`
	Name       string `gorm:"size:64;not null;comment:名称" json:"name"`
	Level      int8   `gorm:"not null;index;comment:层级：1 省 2 市 3 区县" json:"level"`
	Sort       int    `gorm:"not null;default:0;comment:排序" json:"sort"`
	Status     int8   `gorm:"not null;comment:状态：0 停用 1 启用" json:"status"`

	// Children 仅用于树形接口，不写入数据库。
	Children []Region `gorm:"-" json:"children,omitempty"`
	// HasChildren 仅用于下拉接口，表示是否还有下一级。
	HasChildren bool `gorm:"-" json:"hasChildren,omitempty"`

	CreatedAt time.Time `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updatedAt"`
}

// TableName 返回行政区划表名。
func (Region) TableName() string { return TableRegions }
