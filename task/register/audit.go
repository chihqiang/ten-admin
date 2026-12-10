package register

import (
	"context"

	coretask "chihqiang/ten-admin/core/repository/task"
	adminlogic "chihqiang/ten-admin/logic/admin"
	"chihqiang/ten-admin/svc"
)

// AuditCleanup 清理过期审计日志。
type AuditCleanup struct {
	handlers *coretask.Handlers
	audit    *adminlogic.AuditLogic
}

// NewAuditCleanup 创建审计清理任务。
func NewAuditCleanup(core *svc.ServiceContext) *AuditCleanup {
	return &AuditCleanup{handlers: core.TaskHandlers, audit: adminlogic.NewAuditLogic(core)}
}

// Register 注册审计清理任务。
func (r *AuditCleanup) Register() {
	r.handlers.Register("audit.cleanup", "清理过期审计日志", func(ctx context.Context, _ string) (string, error) {
		return r.audit.CleanupNow(ctx)
	})
}
