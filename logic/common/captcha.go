package common

import (
	"context"
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrCaptchaInvalid 表示验证码错误或已过期。
	ErrCaptchaInvalid = rest.NewStatusError(http.StatusBadRequest, "验证码错误或已过期")
	// ErrCaptchaDisabled 表示验证码未启用。
	ErrCaptchaDisabled = rest.NewStatusError(http.StatusNotFound, "验证码未启用")
	// ErrCaptchaRateLimited 表示验证码生成请求过于频繁。
	ErrCaptchaRateLimited = rest.NewStatusError(http.StatusTooManyRequests, "验证码请求过于频繁，请稍后再试")
)

// CaptchaLogic 提供后台与 C 端共用的验证码生成、校验和按 IP 限流。
type CaptchaLogic struct {
	service *kit.CaptchaService
	limiter *kit.Limiter
	enabled bool
}

// NewCaptchaLogic 创建验证码逻辑；limiter 由调用方按端传入（后台/C 端各自限流）。
func NewCaptchaLogic(core *svc.ServiceContext, limiter *kit.Limiter) *CaptchaLogic {
	return &CaptchaLogic{
		service: core.Captcha,
		limiter: limiter,
		enabled: core.Config.Security.Captcha.Enabled,
	}
}

// Generate 在按 IP 限流后生成验证码。
func (l *CaptchaLogic) Generate(ctx context.Context, clientIP string) (*kit.CaptchaChallenge, error) {
	if l == nil || !l.enabled || l.service == nil {
		return nil, ErrCaptchaDisabled
	}
	if l.limiter != nil && !l.limiter.AllowContext(ctx, "captcha:"+clientIP) {
		return nil, ErrCaptchaRateLimited
	}
	return l.service.Generate(ctx)
}

// Verify 校验验证码；未启用时视为通过，启用但服务缺失时拒绝。
func (l *CaptchaLogic) Verify(ctx context.Context, id, code string) bool {
	if l == nil || !l.enabled {
		return true
	}
	if l.service == nil {
		return false
	}
	return l.service.Verify(ctx, id, code)
}
