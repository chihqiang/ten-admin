package model

import "time"

// OperationLog 记录一次后台写操作，供审计与故障排查。
type OperationLog struct {
	ID        int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	AccountID int64  `gorm:"index;comment:账号 ID" json:"accountId"`
	Username  string `gorm:"size:64;index;comment:账号名" json:"username"`
	// Action 是路由模式，例如 "POST /api/v1/accounts/{id}/roles"。
	Action     string `gorm:"size:128;index;comment:操作动作" json:"action"`
	TargetType string `gorm:"size:32;index;comment:目标类型" json:"targetType"`
	TargetID   int64  `gorm:"index;comment:目标 ID" json:"targetId"`
	Method     string `gorm:"size:16;comment:HTTP 方法" json:"method"`
	Path       string `gorm:"size:255;comment:请求路径" json:"path"`
	IP         string `gorm:"size:64;index;comment:客户端 IP" json:"ip"`
	UserAgent  string `gorm:"size:255;comment:客户端 User-Agent" json:"userAgent"`
	RequestID  string `gorm:"size:64;index;comment:请求 ID" json:"requestId"`
	Status     int    `gorm:"index;comment:HTTP 状态码" json:"status"`
	// RequestBody 是请求体（仅 JSON，最大 2KB）。
	RequestBody string `gorm:"size:2048;comment:请求体" json:"requestBody"`
	// Error 是失败响应的 msg，成功时为空。
	Error      string    `gorm:"size:512;comment:错误信息" json:"error"`
	DurationMs int64     `gorm:"comment:耗时（毫秒）" json:"durationMs"`
	CreatedAt  time.Time `gorm:"index;comment:创建时间" json:"createdAt"`
}

// TableName 返回操作日志表名。
func (OperationLog) TableName() string { return TableOperationLogs }
