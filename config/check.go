package config

import (
	"strings"

	"github.com/chihqiang/ten-go/core/logger"
)

// Check 校验配置并输出启动告警。校验失败时返回错误，调用方只需决定
// 是否继续启动；告警只提示风险，不阻止服务启动。
func (c Config) Check() error {
	if err := c.Validate(); err != nil {
		return err
	}
	if c.JWT.AllowInsecureSecret {
		logger.Warn("正在使用开发密钥，生产环境必须更换 JWT 密钥并关闭该开关",
			logger.String("config", "jwt.allowInsecureSecret"))
	}
	if c.Payment.TokenSecret == DefaultPaymentTokenSecret {
		logger.Warn("payment.tokenSecret 仍为开发默认值，生产环境必须通过 PAYMENT_TOKEN_SECRET 更换",
			logger.String("config", "payment.tokenSecret"))
	}
	if kid := strings.TrimSpace(c.RequestCrypt.CurrentKID); kid == "dev" || kid == "docker" {
		logger.Warn("requestCrypt.currentKid 仍为开发/容器默认版本，生产环境必须使用独立生成的请求加密密钥",
			logger.String("config", "requestCrypt.currentKid"))
	}
	if strings.TrimSpace(c.PublicURL) == "" {
		logger.Warn("publicUrl 未配置：OIDC issuer 与端点将从请求 Host 推导，生产环境请设置 APP_PUBLIC_URL",
			logger.String("config", "publicUrl"))
	}
	if len(c.Security.TrustedProxies) == 0 {
		logger.Warn("security.trustedProxies 为空：若部署在反向代理后，登录限流与审计会把所有请求视为同一 IP",
			logger.String("config", "security.trustedProxies"))
	}
	return nil
}
