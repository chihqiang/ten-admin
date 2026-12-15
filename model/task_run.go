package model

import "time"

// TaskRun 是一次任务执行记录。
type TaskRun struct {
	ID       int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	TaskID   int64  `gorm:"not null;index:idx_ten_task_runs_task_started,priority:1;comment:任务 ID" json:"taskId"`
	TaskName string `gorm:"size:64;comment:任务名称" json:"taskName"`
	Trigger  string `gorm:"size:16;index;comment:触发方式：cron/manual" json:"trigger"`   // cron / manual
	Status   string `gorm:"size:16;index;comment:执行状态：success/failed" json:"status"` // success / failed
	// InstanceID 标识执行该记录的进程实例，用于重启后回收本实例遗留的 running 记录。
	InstanceID string    `gorm:"size:128;index;comment:执行实例" json:"instanceId"`
	Message    string    `gorm:"size:1024;comment:执行信息" json:"message"`
	StartedAt  time.Time `gorm:"index:idx_ten_task_runs_task_started,priority:2;comment:开始时间" json:"startedAt"`
	FinishedAt time.Time `gorm:"comment:结束时间" json:"finishedAt"`
	DurationMs int64     `gorm:"comment:耗时（毫秒）" json:"durationMs"`
}

// TableName 返回任务执行记录表名。
func (TaskRun) TableName() string { return TableTaskRuns }
