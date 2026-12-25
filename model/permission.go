package model

import (
	"time"

	"gorm.io/gorm"
)

// Permission 是后台权限目录项，可分配给角色。
type Permission struct {
	ID   int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Code string `gorm:"size:128;not null;comment:权限码" json:"code"`
	// CodeKey 是权限码的数据库唯一键。空值在软删除后为 NULL，允许复用
	// 已删除权限的权限码；非空权限码由 BeforeSave 同步，保证并发创建也不会重复。
	CodeKey *string          `gorm:"size:128;uniqueIndex;comment:权限码唯一键" json:"-"`
	Name    string           `gorm:"size:64;not null;comment:权限名称" json:"name"`
	GroupID int64            `gorm:"not null;default:0;index;comment:权限分组 ID" json:"groupId"`
	Group   *PermissionGroup `gorm:"foreignKey:GroupID;comment:权限分组" json:"group,omitempty"`
	Sort    int              `gorm:"not null;default:0;comment:排序" json:"sort"`
	Status  int8             `gorm:"not null;default:1;comment:状态：0 禁用 1 启用" json:"status"`
	// BuiltIn 为真时权限由代码内置：任何人不可编辑、不可删除，只能启停。
	BuiltIn bool   `gorm:"not null;default:false;comment:是否内置" json:"builtIn"`
	Remark  string `gorm:"size:255;comment:备注" json:"remark"`
	// Roles 用于经 GORM 维护 role_permissions 中间表，不对外暴露。
	Roles     []Role         `gorm:"many2many:ten_role_permissions;comment:关联角色" json:"-"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// BeforeSave 同步权限码唯一键：空权限码使用 NULL，避免冲突。
func (p *Permission) BeforeSave(*gorm.DB) error {
	if p.Code == "" {
		p.CodeKey = nil
		return nil
	}
	key := p.Code
	p.CodeKey = &key
	return nil
}

// TableName 返回权限表名。
func (Permission) TableName() string { return TablePermissions }

// PermissionGroup 是权限分组。
type PermissionGroup struct {
	ID          int64        `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Name        string       `gorm:"size:64;not null;uniqueIndex;comment:分组名称" json:"name"`
	Sort        int          `gorm:"not null;default:0;comment:排序" json:"sort"`
	Permissions []Permission `gorm:"foreignKey:GroupID;comment:分组权限" json:"permissions,omitempty"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
}

// TableName 返回权限分组表名。
func (PermissionGroup) TableName() string { return TablePermissionGroups }
