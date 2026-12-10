package kit

import (
	"context"
	"sync"
	"time"

	"github.com/chihqiang/ten-go/core/ratelimit"
)

// Limiter 按 key 复用 ten-go 的滑动窗口限流器；配置 Redis 后自动变成分布式限流。
type Limiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	redis     ratelimit.RedisClient
	prefix    string
	failOpen  bool
	buckets   map[string]*ratelimit.SlidingWindow
	lastSweep time.Time
}

// NewLimiter 创建进程内限流器；limit 或 window 非正数表示关闭。
func NewLimiter(limit int, window time.Duration) *Limiter {
	return &Limiter{
		limit: limit, window: window,
		buckets: make(map[string]*ratelimit.SlidingWindow), lastSweep: time.Now(),
	}
}

// NewLimiterWithRedis 创建限流器；Redis 错误时拒绝请求。
func NewLimiterWithRedis(redis ratelimit.RedisClient, prefix string, limit int, window time.Duration) *Limiter {
	return NewLimiterWithRedisOptions(redis, prefix, limit, window, false)
}

// NewLimiterWithRedisOptions 创建限流器；failOpen 控制 Redis 故障时是否放行。
func NewLimiterWithRedisOptions(redis ratelimit.RedisClient, prefix string, limit int, window time.Duration, failOpen bool) *Limiter {
	limiter := NewLimiter(limit, window)
	limiter.redis = redis
	limiter.prefix = prefix
	limiter.failOpen = failOpen
	return limiter
}

// Allow 报告 key 在当前窗口是否还有额度。
func (l *Limiter) Allow(key string) bool {
	return l.AllowContext(context.Background(), key)
}

// AllowContext 报告 key 在当前窗口是否还有额度，支持 Redis 超时/取消。
func (l *Limiter) AllowContext(ctx context.Context, key string) bool {
	if l == nil || l.limit <= 0 || l.window <= 0 {
		return true
	}
	if l.redis != nil {
		ok, err := ratelimit.NewRedisSlidingWindow(l.redis, l.prefix+":"+key, l.limit, l.window).
			AllowContext(ctx)
		if err != nil {
			return l.failOpen
		}
		return ok
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	// 定期清理空闲 key，避免匿名请求无限占用内存。
	if now.Sub(l.lastSweep) >= l.window {
		for k, bucket := range l.buckets {
			if bucket.Count() == 0 {
				delete(l.buckets, k)
			}
		}
		l.lastSweep = now
	}
	bucket, ok := l.buckets[key]
	if !ok {
		bucket = ratelimit.NewSlidingWindow(l.limit, l.window)
		l.buckets[key] = bucket
	}
	return bucket.Allow()
}
