package common

import (
	"context"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/cache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/svc"
)

func TestCaptchaLogicDisabled(t *testing.T) {
	logic := NewCaptchaLogic(&svc.ServiceContext{}, nil)
	challenge, err := logic.Generate(context.Background(), "127.0.0.1")
	assert.ErrorIs(t, err, ErrCaptchaDisabled)
	assert.Nil(t, challenge)
	assert.True(t, logic.Verify(context.Background(), "id", "code"))
}

func TestCaptchaLogicRateLimited(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemCache(ctx, time.Minute)
	t.Cleanup(store.Close)
	service := kit.NewCaptcha(store, kit.CaptchaConfig{TTL: time.Minute, Length: 4, Width: 120, Height: 40})
	logic := NewCaptchaLogic(&svc.ServiceContext{
		Captcha: service,
		Config: config.Config{Security: config.Security{
			Captcha: kit.CaptchaConfig{Enabled: true},
		}},
	}, kit.NewLimiter(1, time.Minute))

	challenge, err := logic.Generate(ctx, "127.0.0.1")
	require.NoError(t, err)
	assert.NotEmpty(t, challenge.ID)
	assert.False(t, logic.Verify(ctx, "missing", "1234"))

	_, err = logic.Generate(ctx, "127.0.0.1")
	assert.ErrorIs(t, err, ErrCaptchaRateLimited)
}
