package model

import (
	"time"

	"gorm.io/gorm"
)

// ScheduledTask 是可由 cron 或手动触发的后台任务。
type ScheduledTask struct {
	ID       int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Name     string `gorm:"size:64;not null;comment:任务名称" json:"name"`
	CronExpr string `gorm:"size:64;not null;comment:cron 表达式" json:"cronExpr"`
	// Handler 是注册在任务注册表中的处理器键，例如 session.cleanup。
	Handler string `gorm:"size:64;not null;index;comment:任务处理器" json:"handler"`
	// Params 是传给处理器的 JSON 参数，可为空。
	Params string `gorm:"size:1024;comment:执行参数" json:"params"`
	Status int8   `gorm:"not null;comment:状态：0 禁用 1 启用" json:"status"`
	Remark string `gorm:"size:255;comment:备注" json:"remark"`
	// 最近一次执行结果，便于列表页直接展示。
	LastRunAt   *time.Time     `gorm:"comment:最后执行时间" json:"lastRunAt"`
	LastStatus  string         `gorm:"size:16;comment:最后执行状态" json:"lastStatus"`
	LastMessage string         `gorm:"size:512;comment:最后执行信息" json:"lastMessage"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 返回定时任务表名。
func (ScheduledTask) TableName() string { return TableScheduledTasks }
