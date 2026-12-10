package model

import "time"

// TableChannels 是全局渠道表。
const TableChannels = "ten_channels"

// Channel 是业务共用的全局渠道。
type Channel struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;comment:主键ID" json:"id"`
	Code      string    `gorm:"size:32;not null;uniqueIndex;comment:渠道编码" json:"code"`
	Name      string    `gorm:"size:64;not null;comment:渠道名称" json:"name"`
	Sort      int       `gorm:"not null;default:0;comment:排序值" json:"sort"`
	Status    int8      `gorm:"not null;comment:状态：0停用 1启用" json:"status"`
	CreatedAt time.Time `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updatedAt"`
}

// TableName 返回渠道表名。
func (Channel) TableName() string { return TableChannels }
