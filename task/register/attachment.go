package register

import (
	"context"

	coretask "chihqiang/ten-admin/core/repository/task"
	adminlogic "chihqiang/ten-admin/logic/admin"
	"chihqiang/ten-admin/svc"
)

// AttachmentCleanup 清理已删除附件。
type AttachmentCleanup struct {
	handlers   *coretask.Handlers
	attachment *adminlogic.AttachmentLogic
}

// NewAttachmentCleanup 创建附件清理任务。
func NewAttachmentCleanup(core *svc.ServiceContext) *AttachmentCleanup {
	return &AttachmentCleanup{handlers: core.TaskHandlers, attachment: adminlogic.NewAttachmentLogic(core)}
}

// Register 注册附件清理任务。
func (r *AttachmentCleanup) Register() {
	r.handlers.Register("attachment.cleanup", "清理已删除附件", func(ctx context.Context, _ string) (string, error) {
		return r.attachment.CleanupDeleted(ctx)
	})
}
