package model

import "time"

// PasswordHistory 保存账号最近使用过的密码哈希，用于禁止重复使用。
type PasswordHistory struct {
	ID           int64     `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	AccountID    int64     `gorm:"not null;index:idx_password_history_account;comment:账号 ID" json:"accountId"`
	PasswordHash string    `gorm:"size:255;not null;comment:密码哈希" json:"-"`
	CreatedAt    time.Time `gorm:"index;comment:创建时间" json:"createdAt"`
}

// TableName 返回密码历史表名。
func (PasswordHistory) TableName() string { return TablePasswordHistories }
