package model

import "time"

// UserPasswordHistory 保存用户最近使用过的密码哈希，用于禁止复用。
type UserPasswordHistory struct {
	ID           int64     `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	UserID       int64     `gorm:"not null;index:idx_ten_user_password_histories_user;comment:用户 ID" json:"userId"`
	PasswordHash string    `gorm:"size:128;not null;comment:密码哈希" json:"-"`
	CreatedAt    time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回用户密码历史表名。
func (UserPasswordHistory) TableName() string { return TableUserPasswordHistories }
