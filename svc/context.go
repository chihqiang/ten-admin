package svc

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/cache"
	"github.com/chihqiang/ten-go/core/logger"
	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/core/ratelimit"
	"github.com/chihqiang/ten-go/core/redisx"
	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest/token"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/crypt"
	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/oidc"
	"chihqiang/ten-admin/core/repository/asset"
	"chihqiang/ten-admin/core/repository/auditlog"
	"chihqiang/ten-admin/core/repository/authz"
	paymentrepo "chihqiang/ten-admin/core/repository/payment"
	"chihqiang/ten-admin/core/repository/session"
	"chihqiang/ten-admin/core/repository/task"
	"chihqiang/ten-admin/database"
)

// ServiceContext 只持有核心基础设施，不创建业务 Logic 和 Handler。
type ServiceContext struct {
	// Config 是应用配置。
	Config config.Config

	// DB 是主数据库连接。
	DB *gorm.DB
	// Redis 是可选 Redis 客户端。
	Redis *redisx.Client
	// Authz 负责授权快照和数据范围。
	Authz *authz.Authorizer
	// Storage 是文件存储。
	Storage tenstorage.Storage
	// Captcha 是验证码服务。
	Captcha *kit.CaptchaService

	// LoginLimiter 是后台登录/刷新限流器。
	LoginLimiter *kit.Limiter
	// UserLoginLimiter 是 C 端登录/刷新限流器。
	UserLoginLimiter *kit.Limiter
	// OAuthTokenLimiter 是 OAuth token 端点限流器。
	OAuthTokenLimiter *kit.Limiter
	// OIDCSigner 是 OIDC id_token 的 RS256 签名器。
	OIDCSigner *oidc.Signer

	// PaymentPublicLimiter 是公开支付页限流器。
	PaymentPublicLimiter *kit.Limiter
	// PaymentBalanceLimiter 是余额支付限流器。
	PaymentBalanceLimiter *kit.Limiter
	// PaymentService handles payment intents, payment processing, and refunds.
	PaymentService *paymentrepo.Service
	// AssetLedger applies balance and points changes with their asset logs.
	AssetLedger *asset.Ledger

	// RequestCrypt 是请求体解密器。
	RequestCrypt *crypt.Decryptor
	// PasskeyStore 保存 Passkey challenge。
	PasskeyStore cache.Cache

	// IPResolver 解析客户端真实 IP。
	IPResolver *httpx.IPResolver
	// TokenParser 解析访问令牌。
	TokenParser *token.Parser

	// AccountSession 管理后台账号会话。
	AccountSession session.AccountSession
	// UserSession 管理 C 端用户会话。
	UserSession session.UserSession

	// TaskHandlers 是任务处理器注册表。
	TaskHandlers *task.Handlers
	// Scheduler 是任务调度器。
	Scheduler *task.Scheduler
	// AuditWriter 异步写入操作日志。
	AuditWriter *auditlog.Writer
}

// NewServiceContext 初始化数据库、Redis、存储、请求解密、授权、支付、会话、验证码与任务基础设施。
func NewServiceContext(ctx context.Context, cfg config.Config) (*ServiceContext, error) {
	// SQLite 文件库先确保父目录存在，避免首次启动因目录缺失失败。
	if err := ensureSQLiteDir(cfg.DB); err != nil {
		return nil, err
	}
	db, err := orm.New(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("svc: 连接数据库失败: %w", err)
	}
	// 迁移与种子数据在装配业务组件前完成，后续查询可以直接使用表结构。
	if err := database.Migrate(db); err != nil {
		_ = orm.Close(db)
		return nil, err
	}
	if err := database.Seed(ctx, db, cfg); err != nil {
		_ = orm.Close(db)
		return nil, err
	}
	assetLedger := asset.NewLedger(db)
	paymentService, err := paymentrepo.NewService(db, cfg.Payment, assetLedger)
	if err != nil {
		_ = orm.Close(db)
		return nil, fmt.Errorf("svc: 初始化支付服务失败: %w", err)
	}

	objectStore, err := tenstorage.New(cfg.Storage.Config)
	if err != nil {
		_ = orm.Close(db)
		return nil, fmt.Errorf("svc: 初始化文件存储失败: %w", err)
	}
	parser := token.NewParser(cfg.JWT.Config)
	ipResolver, err := httpx.NewIPResolver(cfg.Security.TrustedProxies)
	if err != nil {
		_ = orm.Close(db)
		return nil, fmt.Errorf("svc: 初始化客户端 IP 解析失败: %w", err)
	}

	var redisClient *redisx.Client
	if cfg.Redis.Enabled {
		redisClient, err = redisx.New(cfg.Redis.Config)
		if err != nil {
			_ = orm.Close(db)
			return nil, fmt.Errorf("svc: 连接 Redis 失败: %w", err)
		}
		if err := redisClient.Ping(ctx); err != nil {
			_ = redisClient.Close()
			_ = orm.Close(db)
			return nil, fmt.Errorf("svc: Redis 不可用: %w", err)
		}
	}

	// 请求解密是核心 HTTP 能力；Redis 可用时使用共享 nonce，否则使用进程内 nonce。
	cryptConfig := cfg.RequestCrypt
	if redisClient != nil {
		cryptConfig.Nonces = crypt.NewRedisNonceStore(redisClient.Client())
	} else {
		logger.Info("requestCrypt nonce 使用进程内存储：多实例部署必须启用 Redis 才能跨实例防重放")
	}
	requestCrypt, err := crypt.NewDecryptor(cryptConfig)
	if err != nil {
		if redisClient != nil {
			_ = redisClient.Close()
		}
		_ = orm.Close(db)
		return nil, fmt.Errorf("svc: 初始化请求解密失败: %w", err)
	}

	var authzCache cache.Cache
	if cfg.Authz.CacheTTL > 0 {
		if redisClient != nil {
			authzCache = cache.NewRedisCache(redisClient, cache.WithExpire(cfg.Authz.CacheTTL))
		} else {
			authzCache = cache.NewMemCache(ctx, cfg.Authz.CacheTTL)
		}
	}
	authorizer := authz.NewWithCache(ctx, db, cfg.Authz.SuperRoles, cfg.Authz.CacheTTL, authzCache)

	// 验证码与 Passkey 都是短期数据，Redis 可用时共享，否则使用进程内缓存。
	captchaTTL := cfg.Security.Captcha.TTL
	if captchaTTL <= 0 {
		captchaTTL = 5 * time.Minute
	}
	var captchaStore cache.Cache
	if redisClient != nil {
		captchaStore = cache.NewRedisCache(redisClient)
	} else {
		captchaStore = cache.NewMemCache(ctx, captchaTTL, cache.WithLimit(10000))
	}
	captchaService := kit.NewCaptcha(captchaStore, kit.CaptchaOptions{
		TTL: captchaTTL, Length: cfg.Security.Captcha.Length,
		Width: cfg.Security.Captcha.Width, Height: cfg.Security.Captcha.Height,
	})

	// 登录 / OAuth 限流在 Redis 故障时选择放行（fail-open），避免缓存故障导致
	// 所有人都无法登录；账号锁定仍由数据库兜底。支付限流相反（fail-closed），
	// 见下方：宁可在故障时拒绝支付，也不能失去金额保护。
	loginLimiter := kit.NewLimiter(cfg.Security.Login.RateLimit, cfg.Security.Login.RateWindow)
	userLoginLimiter := kit.NewLimiter(cfg.Security.Login.RateLimit, cfg.Security.Login.RateWindow)
	oauthTokenLimiter := kit.NewLimiter(cfg.Security.Login.RateLimit, cfg.Security.Login.RateWindow)
	if redisClient != nil {
		loginLimiter = kit.NewLimiterWithRedisOptions(redisClient.Client(), "ten-admin:login",
			cfg.Security.Login.RateLimit, cfg.Security.Login.RateWindow, true)
		// C 端登录与后台一致：启用 Redis 后必须共享计数，否则多实例各限各的。
		userLoginLimiter = kit.NewLimiterWithRedisOptions(redisClient.Client(), "ten-admin:user:login",
			cfg.Security.Login.RateLimit, cfg.Security.Login.RateWindow, true)
		oauthTokenLimiter = kit.NewLimiterWithRedisOptions(redisClient.Client(), "ten-admin:oauth:token",
			cfg.Security.Login.RateLimit, cfg.Security.Login.RateWindow, true)
	}

	oidcSigner, err := oidc.NewSigner(cfg.Security.OIDC)
	if err != nil {
		return nil, fmt.Errorf("svc: 初始化 OIDC 签名失败: %w", err)
	}

	var paymentRedis ratelimit.RedisClient
	if redisClient != nil {
		paymentRedis = redisClient.Client()
	}
	paymentPublicLimiter := kit.NewLimiterWithRedis(paymentRedis, "ten-admin:payment:public",
		cfg.Payment.PublicRateLimit, cfg.Payment.RateWindow)
	paymentBalanceLimiter := kit.NewLimiterWithRedis(paymentRedis, "ten-admin:payment:balance",
		cfg.Payment.PayRateLimit, cfg.Payment.RateWindow)

	passkeyTTL := cfg.Security.Passkey.ChallengeTTL
	if passkeyTTL <= 0 {
		passkeyTTL = 5 * time.Minute
	}
	var passkeyStore cache.Cache
	if redisClient != nil {
		passkeyStore = cache.NewRedisCache(redisClient)
	} else {
		passkeyStore = cache.NewMemCache(ctx, passkeyTTL, cache.WithLimit(10000))
	}

	handlers := task.NewHandlers()
	var taskLocker task.Locker
	if redisClient != nil {
		taskLocker = task.NewRedisLocker(redisClient)
	}
	scheduler := task.NewScheduler(db, handlers, task.Config{
		RunRetention:   cfg.Task.RunRetention,
		MaxRunsPerTask: cfg.Task.MaxRunsPerTask,
		Locker:         taskLocker,
		InstanceID:     schedulerInstanceID(cfg),
	})

	sc := &ServiceContext{
		Config:       cfg,
		DB:           db,
		Redis:        redisClient,
		Authz:        authorizer,
		Storage:      objectStore,
		Captcha:      captchaService,
		LoginLimiter: loginLimiter, UserLoginLimiter: userLoginLimiter, OAuthTokenLimiter: oauthTokenLimiter, OIDCSigner: oidcSigner,
		RequestCrypt:         requestCrypt,
		PasskeyStore:         passkeyStore,
		PaymentPublicLimiter: paymentPublicLimiter, PaymentBalanceLimiter: paymentBalanceLimiter,
		PaymentService: paymentService,
		AssetLedger:    assetLedger,
		IPResolver:     ipResolver,
		TokenParser:    parser,
		AccountSession: session.NewAccountSession(db),
		UserSession:    session.NewUserSession(db),
		TaskHandlers:   handlers,
		Scheduler:      scheduler,
		AuditWriter:    auditlog.NewWriter(db),
	}
	logger.Info("svc: 核心组件初始化完成", logger.String("driver", string(cfg.DB.Driver)))
	return sc, nil
}

// ensureSQLiteDir 为 SQLite 的文件型数据库创建父目录。内存库与纯文件名不受影响。
func ensureSQLiteDir(cfg orm.Config) error {
	if cfg.Driver != orm.DriverSQLite {
		return nil
	}
	path := strings.TrimSpace(cfg.Database)
	if path == "" || strings.HasPrefix(path, "file:") ||
		strings.Contains(path, "mode=memory") || strings.Contains(path, ":memory:") {
		return nil
	}
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("svc: 创建 SQLite 目录 %q 失败: %w", dir, err)
	}
	return nil
}

// Close 按依赖顺序释放验证码、Redis 与数据库连接。
func (sc *ServiceContext) Close() {
	if sc.AuditWriter != nil {
		sc.AuditWriter.Close()
	}
	if sc.Captcha != nil {
		sc.Captcha.Close()
	}
	if sc.Redis != nil {
		if err := sc.Redis.Close(); err != nil {
			logger.Error("svc: 关闭 Redis 失败", logger.Err(err))
		}
	}
	if sc.DB != nil {
		if err := orm.Close(sc.DB); err != nil {
			logger.Error("svc: 关闭数据库失败", logger.Err(err))
		}
	}
}

// schedulerInstanceID 生成任务执行记录的实例标识。默认使用 host:port，
// 保证同一进程重启前后标识稳定，同时区分同机多端口的实例。
func schedulerInstanceID(cfg config.Config) string {
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" {
		host = "unknown"
	}
	return fmt.Sprintf("%s:%d", host, cfg.Port)
}
