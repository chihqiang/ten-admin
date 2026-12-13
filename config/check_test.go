package config

import (
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest/token"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/crypt"
)

// TestCheckRejectsInvalidConfig 验证非法配置在校验阶段返回错误。
func TestCheckRejectsInvalidConfig(t *testing.T) {
	require.ErrorIs(t, (Config{}).Check(), ErrMissingDriver)
}

// TestCheckAcceptsValidConfig 验证没有开发默认值的配置可以通过检查。
func TestCheckAcceptsValidConfig(t *testing.T) {
	cfg := Config{
		DB: orm.Config{Driver: orm.DriverSQLite},
		JWT: JWT{
			Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"},
			Expire: time.Hour,
		},
		Payment:      Payment{TokenSecret: "a-production-payment-secret"},
		RequestCrypt: crypt.Config{CurrentKID: "2026-01"},
		Security:     Security{TrustedProxies: []string{"127.0.0.1"}},
	}
	require.NoError(t, cfg.Check())
}
