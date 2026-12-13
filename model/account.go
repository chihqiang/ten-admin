package model

import (
	"time"

	"gorm.io/gorm"
)

// Account 是管理后台账号。
type Account struct {
	ID       int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Username string `gorm:"size:64;uniqueIndex;not null;comment:账号名" json:"username"`
	Password string `gorm:"size:255;not null;comment:密码哈希" json:"-"` // bcrypt 密文，永不下发
	Nickname string `gorm:"size:64;comment:昵称" json:"nickname"`
	Email    string `gorm:"size:128;index;comment:邮箱" json:"email"`
	Phone    string `gorm:"size:32;index;comment:手机号" json:"phone"`
	Avatar   string `gorm:"size:255;comment:头像地址" json:"avatar"`
	Status   int8   `gorm:"not null;index:idx_ten_accounts_status;comment:状态：0 禁用 1 启用" json:"status"`
	// MustChangePassword 为真时，客户端只能访问个人中心，必须先修改密码。
	MustChangePassword bool `gorm:"not null;default:false;comment:是否强制修改密码" json:"mustChangePassword"`
	// PasswordChangedAt 为 nil 表示未记录修改时间，启用密码过期时会强制改密。
	PasswordChangedAt *time.Time     `gorm:"comment:密码修改时间" json:"passwordChangedAt,omitempty"`
	DeptID            int64          `gorm:"not null;default:0;index;comment:部门 ID" json:"deptId"`
	Roles             []Role         `gorm:"many2many:ten_account_roles;comment:角色" json:"roles,omitempty"`
	CreatedAt         time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt         time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt         gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// HasSuperRole 报告账号是否拥有启用中的超级角色。
func (a *Account) HasSuperRole(superRoles []string) bool {
	for i := range a.Roles {
		if a.Roles[i].IsEnabledSuper(superRoles) {
			return true
		}
	}
	return false
}

// PasswordExpired 判断密码是否已超过配置的有效天数；未记录时间的账号视为过期。
func (a *Account) PasswordExpired(days int) bool {
	if days <= 0 {
		return false
	}
	if a.PasswordChangedAt == nil {
		return true
	}
	return time.Now().After(a.PasswordChangedAt.Add(time.Duration(days) * 24 * time.Hour))
}

// Sanitize 清除密码字段，避免密文随业务对象在内部流转。
func (a *Account) Sanitize() *Account {
	if a != nil {
		a.Password = ""
	}
	return a
}

// TableName 返回账号表名。
func (Account) TableName() string { return TableAccounts }
