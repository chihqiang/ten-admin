package kit

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestLimiter(t *testing.T) {
	limiter := NewLimiter(2, 20*time.Millisecond)
	assert.True(t, limiter.Allow("ip"))
	assert.True(t, limiter.Allow("ip"))
	assert.False(t, limiter.Allow("ip"))
	time.Sleep(25 * time.Millisecond)
	assert.True(t, limiter.Allow("ip"))
}

// TestLimiterRedisFailurePolicy 验证 Redis 故障时的放行/拒绝策略：
// 登录类限流 fail-open，支付类限流 fail-closed。
func TestLimiterRedisFailurePolicy(t *testing.T) {
	// 指向无服务监听的端口，模拟 Redis 不可用。
	client := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:1", DialTimeout: 50 * time.Millisecond, MaxRetries: -1,
	})
	t.Cleanup(func() { _ = client.Close() })
	ctx := context.Background()

	failOpen := NewLimiterWithRedisOptions(client, "test:open", 1, time.Minute, true)
	assert.True(t, failOpen.AllowContext(ctx, "key"), "fail-open：Redis 故障时放行")

	failClosed := NewLimiterWithRedis(client, "test:closed", 1, time.Minute)
	assert.False(t, failClosed.AllowContext(ctx, "key"), "fail-closed：Redis 故障时拒绝")
}
