package register

import (
	"context"

	coretask "chihqiang/ten-admin/core/repository/task"
	adminlogic "chihqiang/ten-admin/logic/admin"
	"chihqiang/ten-admin/svc"
)

// OAuthCleanup 清理过期 OAuth 授权码和令牌。
type OAuthCleanup struct {
	handlers *coretask.Handlers
	logic    *adminlogic.OAuthCleanupLogic
}

// NewOAuthCleanup 创建 OAuth 清理任务。
func NewOAuthCleanup(core *svc.ServiceContext) *OAuthCleanup {
	return &OAuthCleanup{handlers: core.TaskHandlers, logic: adminlogic.NewOAuthCleanupLogic(core)}
}

// Register 注册 OAuth 清理任务。
func (r *OAuthCleanup) Register() {
	r.handlers.Register("oauth.cleanup", "清理过期 OAuth 授权码和令牌", func(ctx context.Context, _ string) (string, error) {
		return r.logic.Cleanup(ctx)
	})
}
