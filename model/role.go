package model

import (
	"slices"
	"time"

	"gorm.io/gorm"
)

// Role 聚合权限，并可分配给账号。
type Role struct {
	ID     int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Code   string `gorm:"size:64;uniqueIndex;not null;comment:角色编码" json:"code"`
	Name   string `gorm:"size:64;not null;comment:角色名称" json:"name"`
	Remark string `gorm:"size:255;comment:备注" json:"remark"`
	Status int8   `gorm:"not null;comment:状态：0 禁用 1 启用" json:"status"`
	// DataScope 是该角色的数据范围：all / dept / self / none。
	DataScope string         `gorm:"size:32;not null;comment:数据范围" json:"dataScope"`
	Menus     []Menu         `gorm:"many2many:ten_role_menus;comment:关联菜单" json:"menus,omitempty"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// IsEnabledSuper 报告角色是否是启用中的超级角色。
func (r *Role) IsEnabledSuper(superRoles []string) bool {
	return r.Status == StatusEnabled && slices.Contains(superRoles, r.Code)
}

// ClearMenus 清空预加载的菜单，避免把完整菜单树写入响应或关联。
func (r *Role) ClearMenus() { r.Menus = nil }

// TableName 返回角色表名。
func (Role) TableName() string { return TableRoles }
