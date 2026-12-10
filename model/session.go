package model

import "time"

// 会话主体类型。
const (
	// SessionSubjectAccount 是后台账号会话。
	SessionSubjectAccount = "account"
	// SessionSubjectUser 是 C 端用户会话。
	SessionSubjectUser = "user"
)

// Session 是账号和用户共用的登录会话。JWT 中的 sid 指向该记录。
type Session struct {
	ID string `gorm:"size:64;primaryKey;comment:会话 ID" json:"-"`
	// SubjectType 是会话主体类型：account / user。
	SubjectType string `gorm:"size:16;not null;index:idx_sessions_subject,priority:1;comment:主体类型" json:"-"`
	// SubjectID 是账号 ID 或用户 ID。
	SubjectID  int64     `gorm:"not null;index:idx_sessions_subject,priority:2;comment:主体 ID" json:"-"`
	IP         string    `gorm:"size:64;index;comment:客户端 IP" json:"ip"`
	UserAgent  string    `gorm:"size:255;comment:客户端 User-Agent" json:"userAgent"`
	ExpiresAt  time.Time `gorm:"not null;index;comment:过期时间" json:"expiresAt"`
	LastSeenAt time.Time `gorm:"index;comment:最后活跃时间" json:"lastSeenAt"`
	// RefreshHash 是刷新令牌的 SHA-256 摘要，明文只返回给客户端一次。
	RefreshHash      string    `gorm:"size:64;index;comment:刷新令牌哈希" json:"-"`
	RefreshExpiresAt time.Time `gorm:"index;comment:刷新令牌过期时间" json:"-"`
	CreatedAt        time.Time `gorm:"comment:创建时间" json:"createdAt"`
}

// TableName 返回会话表名。
func (Session) TableName() string { return TableSessions }
