package config

import (
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest/token"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/crypt"
	paymentrepo "chihqiang/ten-admin/core/repository/payment"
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
		Payment:      paymentrepo.Config{TokenSecret: "production-payment-secret-at-least-32-bytes"},
		RequestCrypt: crypt.Config{CurrentKID: "2026-01"},
		Security:     Security{TrustedProxies: []string{"127.0.0.1"}},
	}
	require.NoError(t, cfg.Check())
}

// TestCheckRejectsDefaultPaymentSecret 验证生产模式拒绝开发默认的支付密钥。
func TestCheckRejectsDefaultPaymentSecret(t *testing.T) {
	cfg := Config{
		DB: orm.Config{Driver: orm.DriverSQLite},
		JWT: JWT{
			Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"},
			Expire: time.Hour,
		},
		Payment: paymentrepo.Config{TokenSecret: DefaultPaymentTokenSecret},
	}
	require.ErrorIs(t, cfg.Check(), ErrWeakPaymentTokenSecret)

	// 过短的自定义密钥同样拒绝。
	cfg.Payment.TokenSecret = "too-short"
	require.ErrorIs(t, cfg.Check(), ErrWeakPaymentTokenSecret)

	// 开发模式允许示例密钥，仅保留启动告警。
	cfg.Payment.TokenSecret = DefaultPaymentTokenSecret
	cfg.JWT.AllowInsecureSecret = true
	require.NoError(t, cfg.Check())
}
