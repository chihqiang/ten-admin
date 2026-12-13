package model

import (
	"time"

	"gorm.io/gorm"
)

// UserGroup 是用户分组，用户通过 GroupID 归属到一个分组。
type UserGroup struct {
	ID        int64          `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Name      string         `gorm:"size:64;not null;comment:用户组名称" json:"name"`
	Status    int8           `gorm:"not null;comment:状态：0 禁用 1 启用" json:"status"`
	Sort      int            `gorm:"not null;default:0;comment:排序" json:"sort"`
	Remark    string         `gorm:"size:255;comment:备注" json:"remark"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 返回用户组表名。
func (UserGroup) TableName() string { return TableUserGroups }

// User 是 C 端用户账号，和后台 Account 是两套独立身份体系。
type User struct {
	ID       int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	GroupID  int64  `gorm:"not null;default:0;index;comment:用户组 ID" json:"groupId"`
	Username string `gorm:"size:64;not null;uniqueIndex;comment:用户名" json:"username"`
	// Password 只保存 bcrypt 哈希，接口不返回。
	Password string `gorm:"size:128;not null;comment:密码哈希" json:"-"`
	// PasswordChangedAt 是最近一次密码修改时间，供过期策略使用。
	PasswordChangedAt *time.Time `gorm:"comment:密码修改时间" json:"passwordChangedAt,omitempty"`
	Nickname          string     `gorm:"size:64;comment:昵称" json:"nickname"`
	Avatar            string     `gorm:"size:255;comment:头像地址" json:"avatar"`
	Phone             string     `gorm:"size:32;index;comment:手机号" json:"phone"`
	Email             string     `gorm:"size:128;index;comment:邮箱" json:"email"`
	Status            int8       `gorm:"not null;index:idx_ten_users_status;comment:状态：0 禁用 1 启用" json:"status"`
	// Points 是可用于兑换奖励的积分，不能提现。
	Points int64 `gorm:"not null;default:0;comment:积分" json:"points"`
	// Balance 是账户余额，单位：分。展示时再换算成元。
	Balance     int64          `gorm:"not null;default:0;comment:余额（分）" json:"balance"`
	LastLoginAt *time.Time     `gorm:"index:idx_ten_users_last_login_at;comment:最后登录时间" json:"lastLoginAt"`
	CreatedAt   time.Time      `gorm:"index:idx_ten_users_created_at;comment:创建时间" json:"createdAt"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// Sanitize 清除密码字段，避免密文随业务对象在内部流转。
func (u *User) Sanitize() *User {
	if u != nil {
		u.Password = ""
	}
	return u
}

// TableName 返回用户表名。
func (User) TableName() string { return TableUsers }
