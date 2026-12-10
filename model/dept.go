package model

import (
	"time"

	"gorm.io/gorm"
)

// Dept 是组织架构节点，用于数据权限的部门维度。
type Dept struct {
	ID       int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	ParentID int64  `gorm:"not null;default:0;index;comment:父部门 ID" json:"parentId"`
	Name     string `gorm:"size:64;not null;comment:部门名称" json:"name"`
	Leader   string `gorm:"size:64;comment:负责人" json:"leader"`
	Sort     int    `gorm:"not null;default:0;comment:排序" json:"sort"`
	Status   int8   `gorm:"not null;comment:状态：0 禁用 1 启用" json:"status"`
	// Children 仅用于接口返回树形结构，不写入数据库。
	Children  []Dept         `gorm:"-" json:"children,omitempty"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 返回部门表名。
func (Dept) TableName() string { return TableDepts }
