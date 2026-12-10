package register

import (
	"context"
	"fmt"

	"chihqiang/ten-admin/svc"
)

// SessionCleanup 清理过期会话。
type SessionCleanup struct {
	core *svc.ServiceContext
}

// NewSessionCleanup 创建会话清理任务。
func NewSessionCleanup(core *svc.ServiceContext) *SessionCleanup {
	return &SessionCleanup{core: core}
}

// Register 注册会话清理任务。
func (r *SessionCleanup) Register() {
	r.core.TaskHandlers.Register("session.cleanup", "清理过期会话", func(ctx context.Context, _ string) (string, error) {
		count, err := r.core.AccountSession.CleanupExpired(ctx)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("清理过期会话 %d 条", count), nil
	})
}
