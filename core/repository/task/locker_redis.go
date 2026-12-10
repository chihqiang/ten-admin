package task

import (
	"context"
	"fmt"
	"time"

	"github.com/chihqiang/ten-go/core/redisx"
)

// redisLocker 使用 Redis 分布式锁保证多实例同一任务只执行一次。
type redisLocker struct {
	client *redisx.Client
}

// NewRedisLocker 创建基于 Redis 的任务锁。
func NewRedisLocker(client *redisx.Client) Locker {
	return &redisLocker{client: client}
}

// TryLock 尝试获取任务锁；锁已被其他实例持有时返回 ErrRunning。
func (l *redisLocker) TryLock(ctx context.Context, key string, ttl time.Duration) (func(), error) {
	lock, err := l.client.Locker(key, ttl, redisx.WithAutoRenew()).TryLock(ctx)
	if err != nil {
		if redisx.IsLockNotAcquired(err) {
			return nil, ErrRunning
		}
		return nil, fmt.Errorf("task: 获取分布式锁失败: %w", err)
	}
	return func() {
		_ = lock.Unlock(context.Background())
	}, nil
}
