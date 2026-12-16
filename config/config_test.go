package config

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/conf"
	"github.com/chihqiang/ten-go/core/orm"
	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest"
	"github.com/chihqiang/ten-go/rest/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/core/kit"
	paymentrepo "chihqiang/ten-admin/core/repository/payment"
)

// newCORSServer 按配置创建带一个 GET 路由的服务器。
func newCORSServer(t *testing.T, cfg Config) *rest.Server {
	t.Helper()
	server, err := rest.NewServer(rest.Config{}, cfg.ServerOptions()...)
	require.NoError(t, err)
	server.HandleFunc(http.MethodGet, "/api/v1/accounts", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return server
}

// preflight 发送 CORS 预检请求。
func preflight(t *testing.T, server *rest.Server, origin string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/accounts", nil)
	request.Header.Set("Origin", origin)
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	return recorder
}

func TestCORSPreflightForConfiguredOrigin(t *testing.T) {
	server := newCORSServer(t, Config{CORS: CORS{
		Enabled: true,
		Origins: []string{"https://admin.example.com"},
		Headers: []string{"X-Token"},
	}})

	recorder := preflight(t, server, "https://admin.example.com")
	require.Equal(t, http.StatusNoContent, recorder.Code)

	headers := recorder.Header()
	assert.Equal(t, "https://admin.example.com", headers.Get("Access-Control-Allow-Origin"))
	assert.Contains(t, headers.Get("Access-Control-Allow-Methods"), http.MethodGet)
	assert.Contains(t, headers.Get("Access-Control-Allow-Headers"), "Authorization")
	assert.Contains(t, headers.Get("Access-Control-Allow-Headers"), "X-Token")
	assert.Equal(t, "true", headers.Get("Access-Control-Allow-Credentials"))
}

func TestCORSRejectsUnconfiguredOrigin(t *testing.T) {
	server := newCORSServer(t, Config{CORS: CORS{
		Enabled: true,
		Origins: []string{"https://admin.example.com"},
	}})

	// 预检仍会短路返回 204，但不带允许来源头，浏览器会拒绝该跨域请求。
	recorder := preflight(t, server, "https://evil.example.com")
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))

	request := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.Header.Set("Origin", "https://evil.example.com")
	recorder = httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORSActualRequestGetsOriginHeader(t *testing.T) {
	server := newCORSServer(t, Config{CORS: CORS{
		Enabled: true,
		Origins: []string{"https://admin.example.com"},
	}})

	request := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.Header.Set("Origin", "https://admin.example.com")
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "https://admin.example.com", recorder.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Methods"), "普通请求不应携带预检头")
}

func TestCORSWildcardAllowsAnyOriginWithoutCredentials(t *testing.T) {
	server := newCORSServer(t, Config{CORS: CORS{Enabled: true}})

	recorder := preflight(t, server, "https://any.example.com")
	require.Equal(t, http.StatusNoContent, recorder.Code)
	assert.Equal(t, "*", recorder.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Credentials"))
}

func TestCORSDisabledWritesNoHeaders(t *testing.T) {
	server := newCORSServer(t, Config{})

	recorder := preflight(t, server, "https://admin.example.com")
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Methods"))
}

func TestValidateLoginSecurity(t *testing.T) {
	base := Config{
		DB:       orm.Config{Driver: orm.DriverSQLite},
		JWT:      JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour},
		Payment:  paymentrepo.Config{TokenSecret: "test-payment-secret-at-least-32-bytes"},
		Security: Security{Password: Password{MinLength: 8}},
	}
	require.NoError(t, base.Validate(), "空安全配置表示关闭相关能力")

	cfg := base
	cfg.Security.Login.MaxFailures = -1
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidMaxFailures)

	cfg = base
	cfg.Security.Login.MaxFailures = 3
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidLockDuration)

	cfg = base
	cfg.Security.Login.MaxFailures = 3
	cfg.Security.Login.LockDuration = time.Minute
	assert.NoError(t, cfg.Validate())

	cfg = base
	cfg.Security.Login.RateLimit = -1
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidRateLimit)

	cfg = base
	cfg.Security.Login.RateLimit = 10
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidRateWindow)

	cfg.Security.Login.RateWindow = time.Minute
	assert.NoError(t, cfg.Validate())
}

func TestValidateTrustedProxies(t *testing.T) {
	base := Config{
		DB:       orm.Config{Driver: orm.DriverSQLite},
		JWT:      JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour},
		Payment:  paymentrepo.Config{TokenSecret: "test-payment-secret-at-least-32-bytes"},
		Security: Security{Password: Password{MinLength: 8}},
	}

	base.Security.TrustedProxies = []string{"127.0.0.1", "10.0.0.0/8", "2001:db8::/32"}
	require.NoError(t, base.Validate())

	base.Security.TrustedProxies = []string{"not-a-proxy"}
	assert.ErrorIs(t, base.Validate(), ErrInvalidTrustedProxy)
}

func TestValidateAuditRetention(t *testing.T) {
	base := Config{
		DB:       orm.Config{Driver: orm.DriverSQLite},
		JWT:      JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour},
		Payment:  paymentrepo.Config{TokenSecret: "test-payment-secret-at-least-32-bytes"},
		Security: Security{Password: Password{MinLength: 8}},
	}

	base.Audit.Retention = time.Hour
	require.NoError(t, base.Validate())

	base.Audit.Retention = -time.Hour
	assert.ErrorIs(t, base.Validate(), ErrInvalidAuditRetention)
}

func TestValidateWeakJWTSecret(t *testing.T) {
	base := Config{
		DB:       orm.Config{Driver: orm.DriverSQLite},
		JWT:      JWT{Config: token.Config{Secret: "short"}, Expire: time.Hour},
		Security: Security{Password: Password{MinLength: 8}},
	}
	assert.ErrorIs(t, base.Validate(), ErrWeakJWTSecret)

	base.JWT.AllowInsecureSecret = true
	require.NoError(t, base.Validate(), "显式允许时可用于本地开发")

	base.JWT.AllowInsecureSecret = false
	base.JWT.Config.Secret = InsecureJWTSecret
	assert.ErrorIs(t, base.Validate(), ErrWeakJWTSecret, "示例密钥必须被拒绝")
}

func TestLoadJWTEmbeddedTokenConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `
db:
  driver: sqlite
  database: ":memory:"
authz: {}
jwt:
  secret: "01234567890123456789012345678901"
  prevSecret: "old-secret-0123456789012345678901"
  expire: 2h
  issuer: custom
payment:
  tokenSecret: "test-payment-secret-at-least-32-bytes"
redis:
  enabled: true
  addr: "10.0.0.1:6379"
  keyPrefix: "admin:"
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	var cfg Config
	require.NoError(t, conf.Load(path, &cfg))
	assert.Equal(t, "01234567890123456789012345678901", cfg.JWT.Secret)
	assert.Equal(t, "old-secret-0123456789012345678901", cfg.JWT.PrevSecret)
	assert.Equal(t, 2*time.Hour, cfg.JWT.Expire)
	assert.Equal(t, "custom", cfg.JWT.Issuer)
	assert.True(t, cfg.Redis.Enabled)
	assert.Equal(t, "10.0.0.1:6379", cfg.Redis.Addr)
	assert.Equal(t, "admin:", cfg.Redis.KeyPrefix)
}

func TestFillDefaultSecurityAndRefresh(t *testing.T) {
	var cfg Config
	require.NoError(t, conf.FillDefault(&cfg))
	assert.True(t, cfg.Admin.MustChangePassword)
	assert.Equal(t, 8, cfg.Security.Password.MinLength)
	assert.Equal(t, 168*time.Hour, cfg.JWT.RefreshExpire)
	assert.False(t, cfg.Redis.Enabled)
}

func TestLoadStorageConfig(t *testing.T) {
	content := []byte(`
storage:
  driver: local
  local:
    root_dir: ./data/uploads
    url: /uploads
  maxSize: 12345
  allowedTypes:
    - image/png
    - image/jpeg
`)
	var cfg struct {
		Storage Storage `json:"storage"`
	}
	require.NoError(t, conf.LoadFromYAMLBytes(content, &cfg))
	assert.Equal(t, tenstorage.DriverLocal, cfg.Storage.Driver)
	require.NotNil(t, cfg.Storage.Local)
	assert.Equal(t, "./data/uploads", cfg.Storage.Local.RootDir)
	assert.Equal(t, "/uploads", cfg.Storage.Local.URL)
	assert.Equal(t, int64(12345), cfg.Storage.MaxSize)
	assert.Equal(t, []string{"image/png", "image/jpeg"}, cfg.Storage.AllowedTypes)
}

func TestFillDefaultTaskRetention(t *testing.T) {
	var cfg Config
	require.NoError(t, conf.FillDefault(&cfg))
	assert.Equal(t, 720*time.Hour, cfg.Task.RunRetention)
	assert.Equal(t, 1000, cfg.Task.MaxRunsPerTask)
	assert.Equal(t, 5, cfg.Security.Password.HistoryCount)
	assert.Equal(t, 0, cfg.Security.Password.ExpireDays)
	assert.False(t, cfg.Security.Captcha.Enabled)
	assert.Equal(t, 5*time.Minute, cfg.Security.Captcha.TTL)
	assert.Equal(t, 4, cfg.Security.Captcha.Length)
}

func TestValidatePasswordHistoryConfig(t *testing.T) {
	cfg := Config{
		DB:       orm.Config{Driver: orm.DriverSQLite},
		JWT:      JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour, AllowInsecureSecret: true},
		Security: Security{Password: Password{MinLength: 8, HistoryCount: -1}},
	}
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidPasswordHistory)

	cfg.Security.Password.HistoryCount = 0
	cfg.Security.Password.ExpireDays = -1
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidPasswordExpire)
}

func TestValidateCaptchaConfig(t *testing.T) {
	cfg := Config{
		DB:  orm.Config{Driver: orm.DriverSQLite},
		JWT: JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour, AllowInsecureSecret: true},
		Security: Security{Captcha: kit.CaptchaConfig{
			Enabled: true, TTL: time.Minute, Length: 3,
		}},
	}
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidCaptchaLength)

	cfg.Security.Captcha.Length = 4
	cfg.Security.Captcha.TTL = 0
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidCaptchaTTL)
}

func TestValidatePasskeyConfig(t *testing.T) {
	cfg := Config{
		DB:  orm.Config{Driver: orm.DriverSQLite},
		JWT: JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour, AllowInsecureSecret: true},
		Security: Security{Passkey: Passkey{
			Enabled: true, RPID: "", RPOrigins: []string{"https://admin.example.com"},
			ChallengeTTL: time.Minute, UserVerification: "required",
		}},
	}
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidPasskey)

	cfg.Security.Passkey.RPID = "admin.example.com"
	cfg.Security.Passkey.ChallengeTTL = 0
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidPasskeyTTL)

	cfg.Security.Passkey.ChallengeTTL = time.Minute
	cfg.Security.Passkey.UserVerification = "sometimes"
	assert.ErrorIs(t, cfg.Validate(), ErrInvalidPasskeyUV)

	cfg.Security.Passkey.UserVerification = "required"
	assert.NoError(t, cfg.Validate())
}

func TestValidateRejectsWeakAdminPassword(t *testing.T) {
	cfg := Config{
		DB:      orm.Config{Driver: orm.DriverSQLite},
		JWT:     JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour},
		Payment: paymentrepo.Config{TokenSecret: "test-payment-secret-at-least-32-bytes"},
	}
	// 空密码表示库中已有账号、本次不会创建引导管理员，由 seed 决定是否失败。
	assert.NoError(t, cfg.Validate())

	// 生产模式（allowInsecureSecret=false）拒绝示例弱口令。
	cfg.Admin.Password = "admin123"
	assert.ErrorIs(t, cfg.Validate(), ErrWeakAdminPassword)

	// 本地开发模式允许默认口令，但仍拒绝过短口令。
	cfg.JWT.AllowInsecureSecret = true
	assert.NoError(t, cfg.Validate())
	cfg.Admin.Password = "short"
	assert.ErrorIs(t, cfg.Validate(), ErrWeakAdminPassword)

	// 生产模式接受足够强的口令。
	cfg.JWT.AllowInsecureSecret = false
	cfg.Admin.Password = "a-strong-passphrase"
	assert.NoError(t, cfg.Validate())
}

// TestRootConfigRunsWithoutEnv 确认根配置是自包含的本地开发配置：
// 不设置任何环境变量也能通过校验，并使用文档中的默认账号。
func TestRootConfigRunsWithoutEnv(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	t.Setenv("ADMIN_PASSWORD", "")

	var cfg Config
	require.NoError(t, conf.Load("../config.yaml", &cfg, conf.UseEnv()))
	require.NoError(t, cfg.Validate())
	assert.Equal(t, "admin", cfg.Admin.Username)
	assert.Equal(t, "admin123", cfg.Admin.Password)
	assert.True(t, cfg.JWT.AllowInsecureSecret)
}

// TestDeployConfigRequiresStrongEnv 确认准上线配置没有可用的默认密钥：
// 缺少 JWT_SECRET 时必须拒绝启动，注入强密钥后才通过校验。
func TestDeployConfigRequiresStrongEnv(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	t.Setenv("ADMIN_PASSWORD", "")
	t.Setenv("ALLOW_INSECURE_SECRET", "false")

	var insecure Config
	// conf.Load 会在解析后调用 Config.Validate，因此缺密钥会在加载阶段失败。
	err := conf.Load("../deploy/conf/config.yaml", &insecure, conf.UseEnv())
	require.Error(t, err, "缺少强 JWT 密钥时部署配置必须拒绝启动")
	assert.ErrorIs(t, err, ErrWeakJWTSecret)

	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("ADMIN_PASSWORD", "a-strong-passphrase")

	// 支付密钥同样没有可用默认值，缺省时必须拒绝启动。
	var weakPayment Config
	err = conf.Load("../deploy/conf/config.yaml", &weakPayment, conf.UseEnv())
	require.Error(t, err, "缺少支付密钥时部署配置必须拒绝启动")
	assert.ErrorIs(t, err, ErrWeakPaymentTokenSecret)

	t.Setenv("PAYMENT_TOKEN_SECRET", "01234567890123456789012345678901")

	var secure Config
	require.NoError(t, conf.Load("../deploy/conf/config.yaml", &secure, conf.UseEnv()))
	assert.True(t, secure.Admin.MustChangePassword)
	assert.NotEmpty(t, secure.Security.TrustedProxies)
}

func TestValidatePublicURL(t *testing.T) {
	base := Config{
		DB:       orm.Config{Driver: orm.DriverSQLite},
		JWT:      JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour},
		Payment:  paymentrepo.Config{TokenSecret: "test-payment-secret-at-least-32-bytes"},
		Security: Security{Password: Password{MinLength: 8}},
	}
	for _, value := range []string{
		"", "https://admin.example.com", "http://localhost:3000", "http://127.0.0.1:8080",
	} {
		cfg := base
		cfg.PublicURL = value
		assert.NoError(t, cfg.Validate(), value)
	}
	for _, value := range []string{
		"admin.example.com", "ftp://admin.example.com", "http://admin.example.com",
	} {
		cfg := base
		cfg.PublicURL = value
		assert.ErrorIs(t, cfg.Validate(), ErrInvalidPublicURL, value)
	}
}
