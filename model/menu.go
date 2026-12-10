package model

import (
	"time"

	"gorm.io/gorm"
)

// MenuType 区分导航菜单与按钮级操作。
type MenuType int8

const (
	// MenuTypeMenu 是展示在导航树中的页面。
	MenuTypeMenu MenuType = 1
	// MenuTypeButton 是只承载权限码的操作。
	MenuTypeButton MenuType = 2
)

// Menu 是导航项或一项操作，并持有守卫 API 的权限码。
type Menu struct {
	ID         int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	ParentID   int64  `gorm:"not null;default:0;index;comment:父菜单 ID" json:"parentId"`
	Name       string `gorm:"size:64;not null;comment:菜单名称" json:"name"`
	Permission string `gorm:"size:128;index;comment:权限码" json:"permission"`
	// PermissionKey 是权限码的数据库唯一键。空权限码写 NULL，允许多个
	// 菜单容器；非空权限码由 BeforeSave 同步，保证并发创建也不会重复。
	PermissionKey *string  `gorm:"size:128;uniqueIndex;comment:权限码唯一键" json:"-"`
	Path          string   `gorm:"size:255;comment:路由路径" json:"path"`
	Icon          string   `gorm:"size:64;comment:菜单图标" json:"icon"`
	Component     string   `gorm:"size:255;comment:前端组件" json:"component"`
	Redirect      string   `gorm:"size:255;comment:重定向路径" json:"redirect"`
	Hidden        bool     `gorm:"not null;default:false;comment:是否隐藏" json:"hidden"`
	KeepAlive     bool     `gorm:"not null;default:false;comment:是否缓存页面" json:"keepAlive"`
	Type          MenuType `gorm:"not null;default:1;comment:类型：1 菜单 2 按钮" json:"type"`
	Sort          int      `gorm:"not null;default:0;comment:排序" json:"sort"`
	Status        int8     `gorm:"not null;comment:状态：0 禁用 1 启用" json:"status"`
	// Roles 用于经 GORM 维护 role_menus 中间表，不对外暴露。
	Roles []Role `gorm:"many2many:ten_role_menus;comment:关联角色" json:"-"`
	// Children 仅用于接口返回树形结构，不写入数据库。
	Children  []Menu         `gorm:"-" json:"children,omitempty"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// BeforeSave 同步权限码唯一键：空权限码使用 NULL，避免多个菜单容器冲突。
func (m *Menu) BeforeSave(*gorm.DB) error {
	if m.Permission == "" {
		m.PermissionKey = nil
		return nil
	}
	key := m.Permission
	m.PermissionKey = &key
	return nil
}

// TableName 返回菜单表名。
func (Menu) TableName() string { return TableMenus }
