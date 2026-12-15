package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/core/redisx"
	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest"
	"github.com/chihqiang/ten-go/rest/token"

	"chihqiang/ten-admin/core/crypt"
	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/oidc"
)

var (
	// ErrMissingDriver 表示未配置数据库驱动。
	ErrMissingDriver = errors.New("config: db.driver 必填（mysql / postgres / sqlite）")
	// ErrMissingJWTSecret 表示未配置 JWT 密钥。
	ErrMissingJWTSecret = errors.New("config: jwt.secret 必填")
	// ErrInvalidJWTExpire 表示 token 有效期非正数。
	ErrInvalidJWTExpire = errors.New("config: jwt.expire 必须为正数")
	// ErrInvalidMaxFailures 表示登录失败上限为负数。
	ErrInvalidMaxFailures = errors.New("config: security.login.maxFailures 不能为负数")
	// ErrInvalidLockDuration 表示启用失败锁定时未配置有效时长。
	ErrInvalidLockDuration = errors.New("config: security.login.lockDuration 必须为正数")
	// ErrInvalidRateLimit 表示登录限流阈值为负数。
	ErrInvalidRateLimit = errors.New("config: security.login.rateLimit 不能为负数")
	// ErrInvalidRateWindow 表示启用登录限流时未配置有效窗口。
	ErrInvalidRateWindow = errors.New("config: security.login.rateWindow 必须为正数")
	// ErrInvalidTrustedProxy 表示可信代理地址不是合法的 IP 或 CIDR。
	ErrInvalidTrustedProxy = errors.New("config: security.trustedProxies 必须是合法的 IP 或 CIDR")
	// ErrInvalidPublicURL 表示对外访问地址不是合法的绝对地址。
	ErrInvalidPublicURL = errors.New("config: publicUrl 必须是 http/https 绝对地址，非 localhost 必须使用 https")
	// ErrInvalidAuditRetention 表示审计日志保留期配置非法。
	ErrInvalidAuditRetention = errors.New("config: audit.retention 不能为负数")
	// ErrWeakJWTSecret 表示 JWT 密钥过短或仍为示例值。
	ErrWeakJWTSecret = errors.New("config: jwt.secret 至少 32 位且不能使用示例密钥；生产环境请更换密钥，或显式设置 jwt.allowInsecureSecret=true")
	// ErrWeakPaymentTokenSecret 表示支付 token 密钥过短或仍为示例值。
	ErrWeakPaymentTokenSecret = errors.New("config: payment.tokenSecret 至少 32 位且不能使用示例密钥；生产环境请通过 PAYMENT_TOKEN_SECRET 更换，或显式设置 jwt.allowInsecureSecret=true")
	// ErrInvalidPasswordMinLength 表示密码最小长度低于 8。
	ErrInvalidPasswordMinLength = errors.New("config: security.password.minLength 不能小于 8")
	// ErrInvalidPasswordHistory 表示密码历史数量为负数。
	ErrInvalidPasswordHistory = errors.New("config: security.password.historyCount 不能为负数")
	// ErrInvalidPasswordExpire 表示密码有效期为负数。
	ErrInvalidPasswordExpire = errors.New("config: security.password.expireDays 不能为负数")
	// ErrInvalidCaptchaLength 表示验证码长度不在允许范围。
	ErrInvalidCaptchaLength = errors.New("config: security.captcha.length 必须在 4 到 8 之间")
	// ErrInvalidCaptchaTTL 表示验证码有效期为非正数。
	ErrInvalidCaptchaTTL = errors.New("config: security.captcha.ttl 必须为正数")
	// ErrInvalidPasskey 表示 Passkey 配置不完整或取值非法。
	ErrInvalidPasskey = errors.New("config: security.passkey 配置非法")
	// ErrInvalidPasskeyTTL 表示 Passkey challenge 有效期为非正数。
	ErrInvalidPasskeyTTL = errors.New("config: security.passkey.challengeTTL 必须为正数")
	// ErrInvalidPasskeyUV 表示 Passkey 用户验证策略非法。
	ErrInvalidPasskeyUV = errors.New("config: security.passkey.userVerification 必须是 required、preferred 或 discouraged")
	// ErrWeakAdminPassword 表示生产环境的引导管理员密码过短或仍为示例弱口令。
	ErrWeakAdminPassword = errors.New("config: 生产环境 admin.password 不能使用示例弱口令且至少 8 位，请通过 ADMIN_PASSWORD 设置")
)

// InsecureJWTSecret 是示例配置中的开发密钥，生产环境不得使用。
const InsecureJWTSecret = "dev-only-change-me-please-32bytes"

// DefaultPaymentTokenSecret 是支付 token 的开发默认密钥，生产环境必须更换。
const DefaultPaymentTokenSecret = "dev-payment-token-secret-change-me"

// weakAdminPasswords 是禁止作为引导管理员密码的常见弱口令。
var weakAdminPasswords = map[string]struct{}{
	"admin123":    {},
	"admin@123":   {},
	"password":    {},
	"password123": {},
	"12345678":    {},
	"123456789":   {},
	"changeme":    {},
	"change-me":   {},
	"admin":       {},
}

// Config 是服务配置。内嵌 rest.Config，因此 host、port、logger、middlewares、
// health 等服务器配置直接写在配置文件顶层，可直接传给 NewServer。
type Config struct {
	rest.Config
	// PublicURL 是服务对外访问地址（如 https://admin.example.com）。非空时
	// OIDC Discovery 用它生成 issuer 与各 endpoint，避免受 Host 头影响。
	PublicURL    string       `json:",optional"`
	DB           orm.Config   `json:"db"`
	JWT          JWT          `json:"jwt"`
	Authz        Authz        `json:"authz"`
	Admin        Admin        `json:"admin,optional"`
	CORS         CORS         `json:"cors,optional"`
	Security     Security     `json:"security,optional"`
	Audit        Audit        `json:"audit,optional"`
	Redis        Redis        `json:"redis,optional"`
	Storage      Storage      `json:"storage,optional"`
	Task         Task         `json:"task,optional"`
	Payment      Payment      `json:"payment,optional"`
	Checkin      Checkin      `json:"checkin,optional"`
	RequestCrypt crypt.Config `json:"requestCrypt,optional"`
}

// Payment 配置通用支付。
type Payment struct {
	// TokenSecret 是支付 token 的独立加密密钥。
	TokenSecret string `json:",default=dev-payment-token-secret-change-me"`
	// TokenTTL 是公开支付 token 的有效期。
	TokenTTL time.Duration `json:",default=30m"`
	// IntentTTL 是支付意图的有效期。
	IntentTTL time.Duration `json:",default=30m"`
	// PublicRateLimit 是公开支付查询每分钟每 IP 的请求上限。
	PublicRateLimit int `json:",default=30"`
	// PayRateLimit 是余额支付每分钟每用户的上限。
	PayRateLimit int `json:",default=5"`
	// RateWindow 是支付限流窗口。
	RateWindow time.Duration `json:",default=1m"`
}

// Checkin 配置会员签到。
type Checkin struct {
	// RewardPoints 是每日签到奖励积分，0 表示不发放。
	RewardPoints int `json:",default=1"`
}

// JWT 配置 token 的签发与校验。
type JWT struct {
	// Config 提供 secret 与 prevSecret，可直接传给 token.NewParser。
	token.Config
	// Expire 是访问 token 的有效期，默认 24h。
	Expire time.Duration `json:",default=24h"`
	// RefreshExpire 是刷新令牌的有效期，默认 168h（7 天）。
	RefreshExpire time.Duration `json:",default=168h"`
	// Issuer 写入 iss 声明，默认 ten-admin。
	Issuer string `json:",default=ten-admin"`
	// AllowInsecureSecret 允许使用示例密钥或不足 32 位的短密钥，
	// 仅限本地开发；生产环境必须更换密钥并保持为 false。
	AllowInsecureSecret bool `json:",optional"`
}

// Authz 配置权限校验。
type Authz struct {
	// SuperRoles 中的角色跳过所有权限检查。
	SuperRoles []string `json:",default=[admin]"`
	// CacheTTL 是账号权限码的缓存时长，默认 5m；非正数表示不缓存。
	CacheTTL time.Duration `json:",default=5m"`
}

// Admin 配置首次启动时创建的引导账号。
type Admin struct {
	// Username 是引导账号的账号名，默认 admin。
	Username string `json:",default=admin"`
	// Password 没有默认值：首次启动必须通过 ADMIN_PASSWORD 显式设置，
	// 避免示例口令直接成为超级管理员密码。
	Password string `json:",optional"`
	// MustChangePassword 让引导账号首次登录后必须先修改密码。
	MustChangePassword bool `json:",default=true"`
}

// CORS 配置浏览器跨域访问。默认关闭，开启后由 rest.WithCORS 挂载中间件。
type CORS struct {
	// Enabled 控制是否挂载跨域中间件。
	Enabled bool `json:",optional"`
	// Origins 是允许的来源。留空表示允许任意来源（此时不下发凭证头）；
	// 带协议（如 https://admin.example.com）按完整 origin 精确匹配，
	// 不带协议（如 example.com）还会匹配其子域名。
	Origins []string `json:",optional"`
	// Headers 追加允许的请求头。内置列表已包含 Authorization 等常用头。
	Headers []string `json:",optional"`
}

// ServerOptions 返回由服务配置派生的 HTTP 服务器选项。CORS 需要在创建
// 服务器时注入，因此集中在这里，避免 main 散落条件判断。
func (c Config) ServerOptions() []rest.Option {
	if !c.CORS.Enabled {
		return nil
	}
	opts := []rest.Option{rest.WithCORS(c.CORS.Origins...)}
	if len(c.CORS.Headers) > 0 {
		opts = append(opts, rest.WithCORSHeaders(c.CORS.Headers...))
	}
	return opts
}

// Security 汇总登录安全配置。
type Security struct {
	// TrustedProxies 是可信反向代理的 IP 或 CIDR。只有来自这些地址的请求
	// 才会被信任 X-Forwarded-For / X-Real-IP；为空时一律使用 TCP 对端地址。
	TrustedProxies []string      `json:",optional"`
	Login          LoginSecurity `json:"login,optional"`
	Password       Password      `json:"password,optional"`
	Captcha        Captcha       `json:"captcha,optional"`
	Passkey        Passkey       `json:"passkey,optional"`
	OIDC           oidc.Config   `json:"oidc,optional"`
}

// Passkey 配置 WebAuthn/Passkeys 登录。
type Passkey struct {
	// Enabled 控制是否开放 Passkey 注册与登录。
	Enabled bool `json:",default=false"`
	// RPDisplayName 是浏览器弹窗中展示的服务名称。
	RPDisplayName string `json:",default=ten-admin"`
	// RPID 是 WebAuthn Relying Party ID，通常是不带协议和端口的域名。
	RPID string `json:",default=localhost"`
	// RPOrigins 是允许的页面来源，例如 https://admin.example.com。
	RPOrigins []string `json:",default=[http://localhost:3000]"`
	// ChallengeTTL 是一次性 challenge 的有效期。
	ChallengeTTL time.Duration `json:",default=5m"`
	// UserVerification 取 required / preferred / discouraged；后台账号建议 required。
	UserVerification string `json:",default=required"`
}

// Captcha 配置登录图形验证码。
type Captcha struct {
	Enabled bool          `json:",default=false"`
	TTL     time.Duration `json:",default=5m"`
	Length  int           `json:",default=4"`
	Width   int           `json:",default=120"`
	Height  int           `json:",default=40"`
}

// Password 配置密码复杂度、历史与过期策略。
type Password struct {
	MinLength     int  `json:",default=8"`
	RequireUpper  bool `json:",optional"`
	RequireLower  bool `json:",optional"`
	RequireDigit  bool `json:",optional"`
	RequireSymbol bool `json:",optional"`
	// HistoryCount 是禁止复用的最近密码数量；0 表示不检查历史。
	HistoryCount int `json:",default=5"`
	// ExpireDays 是密码有效天数；0 表示不过期。
	ExpireDays int `json:",default=0"`
}

// Redis 配置可选的多实例共享缓存与登录限流。
type Redis struct {
	// Enabled 为真时启用 Redis；否则使用进程内缓存/限流。
	Enabled bool `json:",optional"`
	redisx.Config
}

// BucketName 返回当前存储配置的桶名；local 驱动没有桶。
func (s Storage) BucketName() string {
	switch s.Driver {
	case tenstorage.DriverOSS:
		if s.OSS != nil {
			return s.OSS.Bucket
		}
	case tenstorage.DriverKODO:
		if s.KODO != nil {
			return s.KODO.Bucket
		}
	case tenstorage.DriverCOS:
		if s.COS != nil {
			if parsed, err := url.Parse(s.COS.BucketURL); err == nil {
				return parsed.Hostname()
			}
			return s.COS.BucketURL
		}
	}
	return ""
}

// Storage 配置文件存储与上传限制。驱动由 ten-go storage 提供。
type Storage struct {
	tenstorage.Config
	// MaxSize 是单个上传附件的最大字节数，默认 5MB。
	MaxSize int64 `json:",default=5242880"`
	// AllowedTypes 是允许的 MIME 类型；留空时默认允许常见图片类型。
	AllowedTypes []string `json:",optional"`
}

// Task 配置定时任务执行历史的保留策略。
type Task struct {
	// RunRetention 是执行记录的保留时长；0 表示不按时间清理。
	RunRetention time.Duration `json:",default=720h"`
	// MaxRunsPerTask 是每个任务保留的最大执行记录数；0 表示不限制。
	MaxRunsPerTask int `json:",default=1000"`
}

// Audit 配置操作日志与登录日志。
type Audit struct {
	// Enabled 控制是否写入审计日志；关闭后查询仍可读取历史数据。
	Enabled bool `json:",default=true"`
	// Retention 是日志保留时长，0 表示永久保留。
	Retention time.Duration `json:",default=2160h"`
}

// LoginSecurity 配置登录失败锁定与按 IP 限流。数值为 0 表示关闭对应能力。
type LoginSecurity struct {
	// MaxFailures 是触发锁定的连续失败次数。
	MaxFailures int `json:",default=5"`
	// LockDuration 是触发锁定后的禁止登录时长。
	LockDuration time.Duration `json:",default=15m"`
	// RateLimit 是单个 IP 在 RateWindow 内允许的登录请求数。
	RateLimit int `json:",default=20"`
	// RateWindow 是限流窗口，默认 1m。
	RateWindow time.Duration `json:",default=1m"`
}

// Validate 校验无法从默认值推断的字段。
func (c Config) Validate() error {
	if err := c.Config.Validate(); err != nil {
		return err
	}
	if c.DB.Driver == "" {
		return ErrMissingDriver
	}
	if err := validatePublicURL(c.PublicURL); err != nil {
		return err
	}
	if c.JWT.Secret == "" {
		return ErrMissingJWTSecret
	}
	if !c.JWT.AllowInsecureSecret {
		if len(c.JWT.Secret) < 32 || c.JWT.Secret == InsecureJWTSecret {
			return ErrWeakJWTSecret
		}
		if c.JWT.PrevSecret != "" &&
			(len(c.JWT.PrevSecret) < 32 || c.JWT.PrevSecret == InsecureJWTSecret) {
			return ErrWeakJWTSecret
		}
	}
	if c.JWT.Expire <= 0 {
		return ErrInvalidJWTExpire
	}
	// 空密码表示库中已有账号、本次启动不会创建引导管理员，交给 seed 判断。
	// 过短口令始终拒绝；示例弱口令只在关闭开发模式（allowInsecureSecret=false）
	// 时拒绝，保证本地 config.yaml 的默认账号开箱可用。
	if c.Admin.Password != "" {
		if len(c.Admin.Password) < 8 {
			return ErrWeakAdminPassword
		}
		if !c.JWT.AllowInsecureSecret {
			if _, weak := weakAdminPasswords[strings.ToLower(strings.TrimSpace(c.Admin.Password))]; weak {
				return ErrWeakAdminPassword
			}
		}
	}
	// 支付 token 与 JWT 使用同一套开发模式开关：生产环境不允许示例密钥。
	// 空值只出现在未经 conf 默认值填充的直接构造场景；正常加载会被补齐为
	// 示例密钥，同样命中校验。
	if !c.JWT.AllowInsecureSecret && c.Payment.TokenSecret != "" {
		if len(c.Payment.TokenSecret) < 32 || c.Payment.TokenSecret == DefaultPaymentTokenSecret {
			return ErrWeakPaymentTokenSecret
		}
	}
	if err := oidc.ValidateConfig(c.Security.OIDC); err != nil {
		return err
	}
	login := c.Security.Login
	if login.MaxFailures < 0 {
		return ErrInvalidMaxFailures
	}
	if login.MaxFailures > 0 && login.LockDuration <= 0 {
		return ErrInvalidLockDuration
	}
	if login.RateLimit < 0 {
		return ErrInvalidRateLimit
	}
	if login.RateLimit > 0 && login.RateWindow <= 0 {
		return ErrInvalidRateWindow
	}
	for _, proxy := range c.Security.TrustedProxies {
		if _, err := httpx.ParseIPNet(proxy); err != nil {
			return fmt.Errorf("%w: %s", ErrInvalidTrustedProxy, proxy)
		}
	}
	if c.Audit.Retention < 0 {
		return ErrInvalidAuditRetention
	}
	// 0 表示未配置，由业务层使用默认值 8。
	if c.Security.Password.MinLength != 0 && c.Security.Password.MinLength < 8 {
		return ErrInvalidPasswordMinLength
	}
	if c.Security.Password.HistoryCount < 0 {
		return ErrInvalidPasswordHistory
	}
	if c.Security.Password.ExpireDays < 0 {
		return ErrInvalidPasswordExpire
	}
	if c.Security.Captcha.Enabled {
		if c.Security.Captcha.Length < 4 || c.Security.Captcha.Length > 8 {
			return ErrInvalidCaptchaLength
		}
		if c.Security.Captcha.TTL <= 0 {
			return ErrInvalidCaptchaTTL
		}
	}
	if c.Security.Passkey.Enabled {
		passkey := c.Security.Passkey
		if passkey.RPID == "" || len(passkey.RPOrigins) == 0 {
			return fmt.Errorf("%w: rpID 与 rpOrigins 必填", ErrInvalidPasskey)
		}
		if passkey.ChallengeTTL <= 0 {
			return ErrInvalidPasskeyTTL
		}
		switch passkey.UserVerification {
		case "required", "preferred", "discouraged":
		default:
			return ErrInvalidPasskeyUV
		}
	}
	return nil
}

// validatePublicURL 校验对外访问地址。空值表示未配置，允许从请求推导。
func validatePublicURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return ErrInvalidPublicURL
	}
	if parsed.Scheme != "https" && !isLocalHostname(parsed.Hostname()) {
		return ErrInvalidPublicURL
	}
	return nil
}

func isLocalHostname(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	default:
		return false
	}
}
