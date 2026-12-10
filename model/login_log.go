package model

import "time"

// LoginLog 记录一次登录尝试，成功与失败都保留。
type LoginLog struct {
	ID int64 `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	// AccountID 为 0 表示账号不存在或尚未识别。
	AccountID int64  `gorm:"index;comment:账号 ID" json:"accountId"`
	Username  string `gorm:"size:64;index;comment:账号名" json:"username"`
	IP        string `gorm:"size:64;index;comment:客户端 IP" json:"ip"`
	UserAgent string `gorm:"size:255;comment:客户端 User-Agent" json:"userAgent"`
	RequestID string `gorm:"size:64;index;comment:请求 ID" json:"requestId"`
	Success   bool   `gorm:"index;comment:是否成功" json:"success"`
	// Reason 是失败原因，如 invalid_credentials / locked / rate_limited / disabled。
	Reason    string    `gorm:"size:64;comment:失败原因" json:"reason"`
	CreatedAt time.Time `gorm:"index;comment:创建时间" json:"createdAt"`
}

// TableName 返回登录日志表名。
func (LoginLog) TableName() string { return TableLoginLogs }
