package crypt

import (
	"context"
	"sync"

	"github.com/redis/go-redis/v9"
	"time"

	"github.com/chihqiang/ten-go/core/cache"
)

// NonceStore 负责登记一次性 nonce。
type NonceStore interface {
	// Use 登记 nonce；首次登记返回 true，重复登记返回 false。
	Use(ctx context.Context, nonce string, ttl time.Duration) (bool, error)
}

// MemoryNonceStore 是单实例使用的进程内 nonce 存储。
type MemoryNonceStore struct {
	mu    sync.Mutex
	store cache.Cache
}

// NewMemoryNonceStore 创建进程内 nonce 存储。
func NewMemoryNonceStore(ctx context.Context, ttl time.Duration) *MemoryNonceStore {
	return &MemoryNonceStore{store: cache.NewMemCache(ctx, ttl, cache.WithLimit(100000))}
}

// Use 原子登记 nonce。
func (s *MemoryNonceStore) Use(ctx context.Context, nonce string, ttl time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := "request-crypt:nonce:" + nonce
	if _, err := s.store.Get(ctx, key); err == nil {
		return false, nil
	}
	if err := s.store.SetEx(ctx, key, "1", ttl); err != nil {
		return false, err
	}
	return true, nil
}

// RedisNonceStore 使用 Redis SET NX 实现跨实例原子 nonce 登记。
type RedisNonceStore struct {
	client redis.UniversalClient
}

// NewRedisNonceStore 创建 Redis nonce 存储。
func NewRedisNonceStore(client redis.UniversalClient) *RedisNonceStore {
	return &RedisNonceStore{client: client}
}

// Use 使用 SET NX EX 原子登记 nonce。
func (s *RedisNonceStore) Use(ctx context.Context, nonce string, ttl time.Duration) (bool, error) {
	return s.client.SetNX(ctx, "request-crypt:nonce:"+nonce, "1", ttl).Result()
}
