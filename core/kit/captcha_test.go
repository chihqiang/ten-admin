package kit

import (
	"context"
	"encoding/base64"
	"image/png"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/chihqiang/ten-go/core/cache"
)

func TestGenerateAndVerify(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemCache(ctx, time.Minute)
	t.Cleanup(store.Close)
	service := NewCaptcha(store, CaptchaOptions{TTL: time.Minute, Length: 4, Width: 120, Height: 40})

	challenge, err := service.Generate(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, challenge.ID)
	assert.True(t, strings.HasPrefix(challenge.Image, "data:image/png;base64,"))

	raw := strings.TrimPrefix(challenge.Image, "data:image/png;base64,")
	decoded, err := base64.StdEncoding.DecodeString(raw)
	require.NoError(t, err)
	img, err := png.Decode(strings.NewReader(string(decoded)))
	require.NoError(t, err)
	assert.Equal(t, 120, img.Bounds().Dx())
	assert.Equal(t, 40, img.Bounds().Dy())

	value, err := store.Get(ctx, keyPrefix+challenge.ID)
	require.NoError(t, err)
	code, ok := value.(string)
	require.True(t, ok)

	assert.False(t, service.Verify(ctx, challenge.ID, "wrong"))
	assert.False(t, service.Verify(ctx, challenge.ID, code), "错误尝试后验证码应已作废")
}

func TestVerifyCorrectCodeIsOneTime(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemCache(ctx, time.Minute)
	t.Cleanup(store.Close)
	service := NewCaptcha(store, CaptchaOptions{TTL: time.Minute})

	challenge, err := service.Generate(ctx)
	require.NoError(t, err)
	value, err := store.Get(ctx, keyPrefix+challenge.ID)
	require.NoError(t, err)
	code := value.(string)

	assert.True(t, service.Verify(ctx, challenge.ID, strings.ToLower(code)))
	assert.False(t, service.Verify(ctx, challenge.ID, code))
}

// TestVerifyIsAtomic 验证同一验证码被并发校验时只有一个请求成功。
func TestVerifyIsAtomic(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemCache(ctx, time.Minute)
	t.Cleanup(store.Close)
	service := NewCaptcha(store, CaptchaOptions{TTL: time.Minute})

	challenge, err := service.Generate(ctx)
	require.NoError(t, err)
	value, err := store.Get(ctx, keyPrefix+challenge.ID)
	require.NoError(t, err)
	code := value.(string)

	var success atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if service.Verify(ctx, challenge.ID, code) {
				success.Add(1)
			}
		}()
	}
	wg.Wait()
	assert.EqualValues(t, 1, success.Load(), "并发校验只能有一个请求消费成功")
}
