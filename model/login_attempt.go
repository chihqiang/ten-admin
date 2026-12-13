package model

import "time"

// LoginAttempt 记录账号的连续登录失败次数与锁定截止时间。
type LoginAttempt struct {
	Username    string    `gorm:"size:64;primaryKey;comment:账号名" json:"username"`
	IP          string    `gorm:"size:64;primaryKey;comment:客户端 IP" json:"ip"`
	Failures    int       `gorm:"not null;default:0;comment:连续失败次数" json:"failures"`
	LockedUntil time.Time `gorm:"index;comment:锁定截止时间" json:"lockedUntil"`
	UpdatedAt   time.Time `gorm:"index:idx_ten_login_attempts_updated_at;comment:更新时间" json:"updatedAt"`
}

// TableName 返回登录失败记录表名。
func (LoginAttempt) TableName() string { return TableLoginAttempts }
