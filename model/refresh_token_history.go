package model

import "time"

// 刷新令牌历史的主体类型。
const (
	RefreshSubjectAccount = "account"
	RefreshSubjectUser    = "user"
)

// RefreshTokenHistory 记录某个会话签发过的刷新令牌摘要。当前令牌只存在
// 会话表里；历史令牌用于识别“已轮换令牌重放”，命中后吊销整个会话。
type RefreshTokenHistory struct {
	ID          int64     `gorm:"primaryKey;autoIncrement;comment:主键" json:"-"`
	SubjectType string    `gorm:"size:16;not null;index:idx_refresh_subject_session,priority:1;comment:主体类型：account/user" json:"-"`
	SessionID   string    `gorm:"size:64;not null;index:idx_refresh_subject_session,priority:2;comment:会话 ID" json:"-"`
	TokenHash   string    `gorm:"size:64;not null;uniqueIndex;comment:刷新令牌哈希" json:"-"`
	ExpiresAt   time.Time `gorm:"not null;index;comment:过期时间" json:"-"`
	CreatedAt   time.Time `gorm:"comment:创建时间" json:"-"`
}

// TableName 返回刷新令牌历史表名。
func (RefreshTokenHistory) TableName() string { return TableRefreshTokenHistories }
