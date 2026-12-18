package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/chihqiang/ten-go/core/hash"
	"github.com/chihqiang/ten-go/core/logger"
	"github.com/chihqiang/ten-go/rest"
	"github.com/chihqiang/ten-go/rest/token"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrInvalidCredentials 表示账号名或密码错误（不区分两者，避免枚举账号）。
	ErrInvalidCredentials = rest.NewStatusError(http.StatusUnauthorized, "账号名或密码错误")
	// ErrAccountDisabled 表示账号已被禁用。
	ErrAccountDisabled = rest.NewStatusError(http.StatusForbidden, "账号已禁用")
	// ErrOldPasswordMismatch 表示原密码不正确。
	ErrOldPasswordMismatch = rest.NewStatusError(http.StatusBadRequest, "原密码不正确")
	// ErrLoginLocked 表示连续登录失败已触发临时锁定。
	ErrLoginLocked = rest.NewStatusError(http.StatusTooManyRequests, "登录失败次数过多，请稍后再试")
	// ErrLoginRateLimited 表示同一客户端登录请求过于频繁。
	ErrLoginRateLimited = rest.NewStatusError(http.StatusTooManyRequests, "登录请求过于频繁，请稍后再试")
	// ErrInvalidRefreshToken 表示刷新令牌不存在、已轮换或已过期。
	ErrInvalidRefreshToken = rest.NewStatusError(http.StatusUnauthorized, "刷新令牌无效或已过期")
	// ErrRefreshRateLimited 表示同一客户端刷新请求过于频繁。
	ErrRefreshRateLimited = rest.NewStatusError(http.StatusTooManyRequests, "刷新请求过于频繁，请稍后再试")
	// ErrInvalidEmail 表示邮箱格式不正确。
	ErrInvalidEmail = rest.NewStatusError(http.StatusBadRequest, "邮箱格式不正确")
	// ErrProfileFieldTooLong 表示资料字段超出长度限制。
	ErrProfileFieldTooLong = rest.NewStatusError(http.StatusBadRequest, "资料字段长度超出限制")
)

// 个人资料各字段的长度上限，与数据库列宽保持一致。
const (
	maxNicknameLen = 64
	maxEmailLen    = 128
	maxPhoneLen    = 32
	maxAvatarLen   = 255
)

// accountLockIP 是登录失败记录使用的合成 IP。登录锁定按账号聚合，否则
// 攻击者只要轮换 IP 就能无限重试；真实 IP 维度由登录限流器负责。
const accountLockIP = "account"

// AuthLogic 处理登录、当前账号信息与改密。
type AuthLogic struct {
	db            *gorm.DB
	parser        *token.Parser
	authz         *authz.Authorizer
	jwt           config.JWT
	sessions      session.AccountSession
	login         config.LoginSecurity
	passwords     *commonlogic.PasswordLogic
	refreshExpire time.Duration
	limiter       *kit.Limiter
	audit         *AuditLogic
	oauth         *commonlogic.OAuthLogic
	dummyOnce     sync.Once
	dummyHash     string
	// cleanupMu/lastCleanup 用于节流清理过期登录失败记录，避免每次失败都全表 DELETE。
	cleanupMu   sync.Mutex
	lastCleanup time.Time
}

// NewAuthLogic 创建 AuthLogic。core.Audit 控制登录日志；Redis 可用时使用共享限流，
// 否则使用进程内限流。
func NewAuthLogic(core *svc.ServiceContext) *AuthLogic {
	cfg := core.Config
	refreshExpire := cfg.JWT.RefreshExpire
	if refreshExpire <= 0 {
		refreshExpire = 7 * 24 * time.Hour
	}
	return &AuthLogic{
		db:            core.DB,
		parser:        core.TokenParser,
		authz:         core.Authz,
		jwt:           cfg.JWT,
		sessions:      core.AccountSession,
		login:         cfg.Security.Login,
		passwords:     commonlogic.NewPasswordLogic(core),
		refreshExpire: refreshExpire,
		limiter:       core.LoginLimiter,
		audit:         NewAuditLogic(core),
		oauth:         commonlogic.NewOAuthLogic(core),
	}
}

// LoginRequest 是登录入参。
type LoginRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	CaptchaID   string `json:"captchaId"`
	CaptchaCode string `json:"captchaCode"`
}

// Validate 做基础校验。
func (r *LoginRequest) Validate() error {
	r.Username = strings.TrimSpace(r.Username)
	if r.Username == "" || r.Password == "" {
		return ErrInvalidCredentials
	}
	return nil
}

// LoginResult 是登录结果。
// LoginResult 只包含会话与账号快照；权限、菜单与超级标记由 Profile 返回。
type LoginResult struct {
	Token            string        `json:"token"`
	ExpiresAt        time.Time     `json:"expiresAt"`
	RefreshToken     string        `json:"refreshToken"`
	RefreshExpiresAt time.Time     `json:"refreshExpiresAt"`
	Account          model.Account `json:"account"`
}

// LoginMeta 是登录请求的审计元数据。
type LoginMeta struct {
	IP        string
	UserAgent string
	RequestID string
}

// 登录失败原因，写入登录日志。
const (
	loginReasonInvalid     = "invalid_credentials"
	loginReasonLocked      = "locked"
	loginReasonRateLimited = "rate_limited"
	loginReasonDisabled    = "disabled"
	loginReasonInternal    = "internal_error"
)

// Login 校验密码并签发访问 token。clientIP 用于登录限流；需要记录 UA 与
// 请求 ID 时使用 LoginWithMeta。
func (l *AuthLogic) Login(ctx context.Context, req *LoginRequest, clientIP string) (*LoginResult, error) {
	return l.LoginWithMeta(ctx, req, LoginMeta{IP: clientIP})
}

// LoginWithMeta 在 Login 的基础上记录登录日志。
func (l *AuthLogic) LoginWithMeta(ctx context.Context, req *LoginRequest, meta LoginMeta) (*LoginResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if !l.limiter.AllowContext(ctx, meta.IP) {
		l.recordLogin(ctx, 0, req.Username, meta, false, loginReasonRateLimited)
		return nil, ErrLoginRateLimited
	}
	if err := l.ensureNotLocked(ctx, req.Username); err != nil {
		reason := loginReasonInternal
		if errors.Is(err, ErrLoginLocked) {
			reason = loginReasonLocked
		}
		l.recordLogin(ctx, 0, req.Username, meta, false, reason)
		return nil, err
	}

	var account model.Account
	err := l.db.WithContext(ctx).
		Preload("Roles", "status = ?", model.StatusEnabled).
		Where("username = ?", req.Username).
		First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 账号不存在时也做一次 bcrypt 比较，避免响应时间泄露账号是否存在。
		l.dummyBcryptMatch(req.Password)
		l.recordLoginFailure(ctx, req.Username)
		l.recordLogin(ctx, 0, req.Username, meta, false, loginReasonInvalid)
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		l.recordLogin(ctx, 0, req.Username, meta, false, loginReasonInternal)
		return nil, fmt.Errorf("auth: 查询账号失败: %w", err)
	}
	if !hash.BcryptMatch(account.Password, req.Password) {
		l.recordLoginFailure(ctx, req.Username)
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonInvalid)
		return nil, ErrInvalidCredentials
	}
	// 旧哈希 cost 偏低时，登录成功后静默升级。
	l.passwords.RehashIfNeeded(ctx, &account, req.Password)
	if account.Status != model.StatusEnabled {
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonDisabled)
		return nil, ErrAccountDisabled
	}
	l.enforcePasswordExpiry(ctx, &account)
	l.resetLoginFailures(ctx, req.Username)
	return l.issueLogin(ctx, &account, meta)
}

// LoginWithPasskey 在 WebAuthn 验签通过后签发与密码登录相同的会话和 token。
func (l *AuthLogic) LoginWithPasskey(
	ctx context.Context,
	account *model.Account,
	meta LoginMeta,
) (*LoginResult, error) {
	if account.Status != model.StatusEnabled {
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonDisabled)
		return nil, ErrAccountDisabled
	}
	l.enforcePasswordExpiry(ctx, account)
	return l.issueLogin(ctx, account, meta)
}

// AllowPasskey 按 IP 限制 Passkey 挑战与验签接口的请求频率。
func (l *AuthLogic) AllowPasskey(ctx context.Context, clientIP string) bool {
	return l.limiter.AllowContext(ctx, "passkey:"+clientIP)
}

// AllowPasskeyStepUp 限制 Passkey 管理操作的密码验证频率。
func (l *AuthLogic) AllowPasskeyStepUp(ctx context.Context, uid int64, clientIP string) bool {
	return l.limiter.AllowContext(ctx, fmt.Sprintf("passkey:stepup:%d:%s", uid, clientIP))
}

// VerifyPassword 校验当前账号密码，用于 Passkey 管理等敏感操作。
// 失败次数与密码登录共用锁定策略：达到阈值后即使密码正确也会被临时锁定，
// 防止攻击者切换 IP 暴力猜测。
func (l *AuthLogic) VerifyPassword(ctx context.Context, uid int64, password string) error {
	if strings.TrimSpace(password) == "" {
		return ErrOldPasswordMismatch
	}
	var account model.Account
	if err := l.db.WithContext(ctx).
		Select("id", "username", "password").
		First(&account, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("auth: 查询账号密码失败: %w", err)
	}
	if err := l.ensureNotLocked(ctx, account.Username); err != nil {
		return err
	}
	if !hash.BcryptMatch(account.Password, password) {
		l.recordLoginFailure(ctx, account.Username)
		return ErrOldPasswordMismatch
	}
	l.resetLoginFailures(ctx, account.Username)
	return nil
}

// RecordPasskeyFailure 把 Passkey 验签失败计入登录失败记录。
func (l *AuthLogic) RecordPasskeyFailure(
	ctx context.Context,
	account *model.Account,
	username string,
	meta LoginMeta,
) {
	accountID := int64(0)
	if account != nil {
		accountID = account.ID
		username = account.Username
	}
	l.recordLoginFailure(ctx, username)
	l.recordLogin(ctx, accountID, username, meta, false, loginReasonInvalid)
}

// issueLogin 在身份验证通过后创建会话、刷新令牌并签发访问 token。
func (l *AuthLogic) issueLogin(
	ctx context.Context,
	account *model.Account,
	meta LoginMeta,
) (*LoginResult, error) {
	now := time.Now()
	refreshExpiry := now.Add(l.refreshExpire)
	sid, err := l.sessions.Create(ctx, account.ID, refreshExpiry, session.Meta{
		IP: meta.IP, UserAgent: meta.UserAgent,
	})
	if err != nil {
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonInternal)
		return nil, err
	}
	// 登录过程中账号可能被禁用或重置密码。建会话后回读一次状态与密码版本，
	// 避免 RevokeAll 发生在 Create 之前而留下一个本不该存在的会话。
	snapshot, err := l.authSnapshot(ctx, account.ID)
	if err != nil {
		_ = l.sessions.Revoke(ctx, account.ID, sid)
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonInternal)
		return nil, err
	}
	if snapshot.Status != model.StatusEnabled {
		_ = l.sessions.Revoke(ctx, account.ID, sid)
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonDisabled)
		return nil, ErrAccountDisabled
	}
	if !kit.SameUnixSecond(account.PasswordChangedAt, snapshot.PasswordChangedAt) {
		_ = l.sessions.Revoke(ctx, account.ID, sid)
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonInvalid)
		return nil, ErrInvalidCredentials
	}
	refreshToken, err := session.NewRefreshToken()
	if err != nil {
		_ = l.sessions.Revoke(ctx, account.ID, sid)
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonInternal)
		return nil, err
	}
	if err := l.sessions.SetRefresh(ctx, sid, session.HashRefreshToken(refreshToken), refreshExpiry); err != nil {
		_ = l.sessions.Revoke(ctx, account.ID, sid)
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonInternal)
		return nil, err
	}
	signed, expireAt, err := l.signAccessToken(account, sid, now)
	if err != nil {
		_ = l.sessions.Revoke(ctx, account.ID, sid)
		l.recordLogin(ctx, account.ID, account.Username, meta, false, loginReasonInternal)
		return nil, fmt.Errorf("auth: 签发 token 失败: %w", err)
	}

	l.recordLogin(ctx, account.ID, account.Username, meta, true, "")
	account.Password = ""
	return &LoginResult{
		Token: signed, ExpiresAt: expireAt,
		RefreshToken: refreshToken, RefreshExpiresAt: refreshExpiry,
		Account: *account,
	}, nil
}

// signAccessToken 按当前账号快照签发访问 token。
func (l *AuthLogic) signAccessToken(account *model.Account, sid string, now time.Time) (string, time.Time, error) {
	roles := make([]string, 0, len(account.Roles))
	for _, role := range account.Roles {
		roles = append(roles, role.Code)
	}
	expireAt := now.Add(l.jwt.Expire)
	passwordExpiresAt := int64(0)
	if l.passwords.ExpireDays() > 0 {
		if account.PasswordChangedAt == nil {
			passwordExpiresAt = 1
		} else {
			passwordExpiresAt = account.PasswordChangedAt.
				Add(time.Duration(l.passwords.ExpireDays()) * 24 * time.Hour).Unix()
		}
	}
	signed, err := l.parser.Generate(jwtlib.MapClaims{
		authz.ClaimsUID:                account.ID,
		authz.ClaimsUsername:           account.Username,
		authz.ClaimsSubjectType:        authz.SubjectTypeAccount,
		authz.ClaimsRoles:              roles,
		authz.ClaimsMustChangePassword: account.MustChangePassword,
		authz.ClaimsPasswordExpiresAt:  passwordExpiresAt,
		session.ClaimSID:               sid,
		"aud":                          authz.SubjectTypeAccount,
		"sub":                          account.Username,
		"iss":                          l.jwt.Issuer,
		"iat":                          now.Unix(),
		"exp":                          expireAt.Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expireAt, nil
}

// dummyBcryptMatch 在账号不存在时执行一次等价耗时的密码比较。
func (l *AuthLogic) dummyBcryptMatch(password string) {
	l.dummyOnce.Do(func() {
		l.dummyHash, _ = hash.BcryptHash("ten-admin-dummy-password", commonlogic.PasswordHashCost)
	})
	if l.dummyHash != "" {
		_ = hash.BcryptMatch(l.dummyHash, password)
	}
}

// authSnapshot 是登录后回读的账号安全状态。
type authSnapshot struct {
	Status            int8
	PasswordChangedAt *time.Time
}

// authSnapshot 读取账号当前状态与密码修改时间。
func (l *AuthLogic) authSnapshot(ctx context.Context, uid int64) (authSnapshot, error) {
	var snapshot authSnapshot
	if err := l.db.WithContext(ctx).Model(&model.Account{}).
		Select("status", "password_changed_at").
		Where("id = ?", uid).Take(&snapshot).Error; err != nil {
		return authSnapshot{}, fmt.Errorf("auth: 回读账号状态失败: %w", err)
	}
	return snapshot, nil
}

// RefreshRequest 是刷新访问 token 的入参。
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// Refresh 轮换刷新令牌并签发新的访问 token。每次刷新都会更换刷新令牌，
// 上一枚刷新令牌立即失效。
func (l *AuthLogic) Refresh(ctx context.Context, refreshToken string, clientIP string) (*LoginResult, error) {
	if !l.limiter.AllowContext(ctx, "refresh:"+clientIP) {
		return nil, ErrRefreshRateLimited
	}
	uid, sid, newRefresh, refreshExpiry, err := l.sessions.RotateRefresh(ctx, refreshToken, l.refreshExpire)
	if err != nil {
		if errors.Is(err, session.ErrInvalidAccountRefreshToken) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, err
	}

	var account model.Account
	err = l.db.WithContext(ctx).
		Preload("Roles", "status = ?", model.StatusEnabled).
		First(&account, uid).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = l.sessions.RevokeByID(ctx, sid)
		return nil, ErrInvalidRefreshToken
	}
	if err != nil {
		// 轮换已成功，新会话已经存在；后续任何失败都必须撤销它，避免
		// 客户端拿不到 token 却留下一个可用会话。
		_ = l.sessions.RevokeByID(ctx, sid)
		return nil, fmt.Errorf("auth: 查询刷新账号失败: %w", err)
	}
	if account.Status != model.StatusEnabled {
		_ = l.sessions.RevokeByID(ctx, sid)
		return nil, ErrAccountDisabled
	}
	l.enforcePasswordExpiry(ctx, &account)

	signed, expireAt, err := l.signAccessToken(&account, sid, time.Now())
	if err != nil {
		_ = l.sessions.RevokeByID(ctx, sid)
		return nil, fmt.Errorf("auth: 刷新 token 失败: %w", err)
	}
	account.Password = ""
	return &LoginResult{
		Token: signed, ExpiresAt: expireAt,
		RefreshToken: newRefresh, RefreshExpiresAt: refreshExpiry,
		Account: account,
	}, nil
}

// recordLogin 写入登录日志；审计未启用或写入失败都不影响登录流程。
func (l *AuthLogic) recordLogin(ctx context.Context, userID int64, username string, meta LoginMeta, success bool, reason string) {
	if l.audit == nil {
		return
	}
	l.audit.RecordLogin(ctx, model.LoginLog{
		AccountID: userID, Username: username,
		IP: meta.IP, UserAgent: meta.UserAgent, RequestID: meta.RequestID,
		Success: success, Reason: reason,
	})
}

// Logout 吊销当前会话，使该 token 立即失效。
func (l *AuthLogic) Logout(ctx context.Context, uid int64, sid string) error {
	return l.sessions.Revoke(ctx, uid, sid)
}

// LogoutAll 吊销该账号的全部会话。
func (l *AuthLogic) LogoutAll(ctx context.Context, uid int64) error {
	return l.sessions.RevokeAll(ctx, uid)
}

// RevokeAllCredentials 吊销账号的全部会话与 OAuth 令牌。改密、重置 Passkey
// 等安全事件必须同时撤销两者，避免旧令牌继续访问第三方应用。
func (l *AuthLogic) RevokeAllCredentials(ctx context.Context, uid int64) error {
	var sessionErr, tokenErr error
	if l.sessions != nil {
		sessionErr = l.sessions.RevokeAll(ctx, uid)
	}
	if l.oauth != nil {
		tokenErr = l.oauth.RevokeSubjectTokens(ctx, model.OAuthSubjectAccount, uid)
	}
	return errors.Join(sessionErr, tokenErr)
}

// loginAttemptKey 归一化账号，避免大小写或首尾空格绕过失败计数。
func (l *AuthLogic) loginAttemptKey(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// ensureNotLocked 检查账号是否仍在失败锁定期内。
func (l *AuthLogic) ensureNotLocked(ctx context.Context, username string) error {
	if l.login.MaxFailures <= 0 {
		return nil
	}
	var attempt model.LoginAttempt
	err := l.db.WithContext(ctx).
		First(&attempt, "subject_type = ? AND username = ? AND ip = ?",
			model.LoginSubjectAccount, l.loginAttemptKey(username), accountLockIP).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("auth: 查询登录失败记录失败: %w", err)
	}
	if attempt.LockedUntil.After(time.Now()) {
		return ErrLoginLocked
	}
	return nil
}

// recordLoginFailure 累计失败次数，达到阈值后锁定账号。
func (l *AuthLogic) recordLoginFailure(ctx context.Context, username string) {
	if l.login.MaxFailures <= 0 {
		return
	}
	key := l.loginAttemptKey(username)
	now := time.Now()
	lockUntil := now.Add(l.login.LockDuration)

	// 单条原子 UPDATE 完成“自增 + 达阈值加锁 + 锁定期内不重复计数”，避免
	// 读-改-写丢更新；并发的多个失败请求不会把计数覆盖回较小值。
	updates := map[string]any{
		"failures": gorm.Expr(
			"CASE WHEN locked_until > ? THEN failures "+
				"WHEN failures + 1 >= ? THEN 0 ELSE failures + 1 END",
			now, l.login.MaxFailures,
		),
		"locked_until": gorm.Expr(
			"CASE WHEN locked_until > ? THEN locked_until "+
				"WHEN failures + 1 >= ? THEN ? ELSE locked_until END",
			now, l.login.MaxFailures, lockUntil,
		),
		"updated_at": now,
	}
	result := l.db.WithContext(ctx).Model(&model.LoginAttempt{}).
		Where("subject_type = ? AND username = ? AND ip = ?", model.LoginSubjectAccount, key, accountLockIP).
		Updates(updates)
	if result.Error != nil {
		logger.WarnCtx(ctx, "auth: 更新登录失败次数失败", logger.Err(result.Error))
	}
	if result.RowsAffected == 0 {
		attempt := model.LoginAttempt{
			SubjectType: model.LoginSubjectAccount,
			Username:    key, IP: accountLockIP, Failures: 1, UpdatedAt: now,
		}
		if attempt.Failures >= l.login.MaxFailures {
			attempt.Failures = 0
			attempt.LockedUntil = lockUntil
		}
		if err := l.db.WithContext(ctx).Create(&attempt).Error; err != nil {
			// 并发首次失败会撞复合主键，重试一次原子更新即可。
			retry := l.db.WithContext(ctx).Model(&model.LoginAttempt{}).
				Where("subject_type = ? AND username = ? AND ip = ?", model.LoginSubjectAccount, key, accountLockIP).
				Updates(updates)
			if retry.Error != nil {
				logger.WarnCtx(ctx, "auth: 记录登录失败次数失败", logger.Err(retry.Error))
			}
		}
	}

	l.cleanupAttempts(ctx, now)
}

// cleanupAttempts 节流清理过期登录失败记录。登录失败是攻击者可以高频触发的
// 路径，不能每次失败都做全表 DELETE；这里每小时最多执行一次。
func (l *AuthLogic) cleanupAttempts(ctx context.Context, now time.Time) {
	l.cleanupMu.Lock()
	if now.Sub(l.lastCleanup) < time.Hour {
		l.cleanupMu.Unlock()
		return
	}
	l.lastCleanup = now
	l.cleanupMu.Unlock()

	if err := l.db.WithContext(ctx).
		Where("updated_at < ? AND locked_until < ?", now.Add(-24*time.Hour), now).
		Delete(&model.LoginAttempt{}).Error; err != nil {
		logger.WarnCtx(ctx, "auth: 清理登录失败记录失败", logger.Err(err))
	}
}

// resetLoginFailures 在登录成功后清除失败记录。
func (l *AuthLogic) resetLoginFailures(ctx context.Context, username string) {
	if l.login.MaxFailures <= 0 {
		return
	}
	if err := l.db.WithContext(ctx).
		Where("subject_type = ? AND username = ? AND ip = ?", model.LoginSubjectAccount, l.loginAttemptKey(username), accountLockIP).
		Delete(&model.LoginAttempt{}).Error; err != nil {
		logger.WarnCtx(ctx, "auth: 清除登录失败记录失败", logger.Err(err))
	}
}

// ProfileResult 是当前账号的完整快照。
type ProfileResult struct {
	Account     model.Account `json:"account"`
	Roles       []string      `json:"roles"`
	Permissions []string      `json:"permissions"`
	Menus       []model.Menu  `json:"menus"`
	// Super 表示账号是否拥有超级角色；前端据此与后端一致地放行按钮。
	Super bool `json:"super"`
}

// Profile 返回当前账号、角色、权限码与菜单树。
func (l *AuthLogic) Profile(ctx context.Context, uid int64) (*ProfileResult, error) {
	var account model.Account
	if err := l.db.WithContext(ctx).First(&account, uid).Error; err != nil {
		return nil, fmt.Errorf("auth: 查询当前账号失败: %w", err)
	}

	grant, err := l.authz.Grant(ctx, uid)
	if err != nil {
		return nil, err
	}

	menus, err := l.menus(ctx, uid, grant)
	if err != nil {
		return nil, err
	}
	account.Password = ""
	if account.PasswordExpired(l.passwords.ExpireDays()) {
		account.MustChangePassword = true
	}
	return &ProfileResult{
		Account:     account,
		Roles:       grant.Roles,
		Permissions: grant.Perms,
		Menus:       menus,
		Super:       grant.HasRole(l.superRoles()),
	}, nil
}

// menus 返回账号的菜单树。超级角色可见全部菜单，其余账号只看到其角色关联的菜单。
func (l *AuthLogic) menus(ctx context.Context, uid int64, grant authz.Grant) ([]model.Menu, error) {
	var rows []model.Menu
	query := l.db.WithContext(ctx).
		Where("status = ? AND type = ?", model.StatusEnabled, model.MenuTypeMenu).
		Order("sort ASC, id ASC")
	if !grant.HasRole(l.superRoles()) {
		query = query.Where("id IN (?)",
			l.db.Model(&model.Menu{}).
				Joins(fmt.Sprintf("JOIN %s ON %s.menu_id = %s.id", model.TableRoleMenus, model.TableRoleMenus, model.TableMenus)).
				Joins(fmt.Sprintf("JOIN %s ON %s.role_id = %s.role_id", model.TableAccountRoles, model.TableAccountRoles, model.TableRoleMenus)).
				Joins(fmt.Sprintf("JOIN %s ON %s.id = %s.role_id AND %s.status = ? AND %s.deleted_at IS NULL",
					model.TableRoles, model.TableRoles, model.TableRoleMenus, model.TableRoles, model.TableRoles),
					model.StatusEnabled).
				Where(model.TableAccountRoles+".account_id = ?", uid).
				Select(model.TableMenus+".id"))
	}
	if err := query.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("auth: 查询菜单失败: %w", err)
	}
	return kit.BuildTree(rows,
		func(m model.Menu) int64 { return m.ID },
		func(m model.Menu) int64 { return m.ParentID },
		func(m *model.Menu, children []model.Menu) { m.Children = children },
	), nil
}

// superRoles 暴露给菜单查询使用的超级角色列表。
func (l *AuthLogic) superRoles() []string { return l.authz.SuperRoles() }

// enforcePasswordExpiry 在登录/刷新时把过期密码标记为必须修改。
func (l *AuthLogic) enforcePasswordExpiry(ctx context.Context, account *model.Account) {
	if !account.PasswordExpired(l.passwords.ExpireDays()) || account.MustChangePassword {
		return
	}
	account.MustChangePassword = true
	if err := l.db.WithContext(ctx).Model(account).
		Update("must_change_password", true).Error; err != nil {
		logger.WarnCtx(ctx, "auth: 标记密码过期失败", logger.Err(err))
	}
}

// ChangePasswordRequest 是修改自己密码的入参。
type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

// Validate 做基础校验。
func (r *ChangePasswordRequest) Validate() error {
	if r.OldPassword == "" {
		return ErrOldPasswordMismatch
	}
	if len(r.NewPassword) < commonlogic.MinPasswordLength {
		return commonlogic.ErrPasswordTooShort
	}
	return nil
}

// ChangePassword 修改当前账号自己的密码。
func (l *AuthLogic) ChangePassword(ctx context.Context, uid int64, req *ChangePasswordRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}

	var account model.Account
	if err := l.db.WithContext(ctx).First(&account, uid).Error; err != nil {
		return fmt.Errorf("auth: 查询当前账号失败: %w", err)
	}
	if !hash.BcryptMatch(account.Password, req.OldPassword) {
		return ErrOldPasswordMismatch
	}
	if err := l.passwords.Validate(req.NewPassword); err != nil {
		return err
	}
	if err := l.passwords.Set(ctx, &account, req.NewPassword, false); err != nil {
		return err
	}
	// 改密后让所有已签发 token 与 OAuth 令牌失效，客户端需要重新登录。
	return l.RevokeAllCredentials(ctx, uid)
}

// UpdateProfileRequest 是修改本人资料的入参。状态、部门与角色不在此开放，
// 必须通过账号管理接口修改，避免个人中心绕过权限。
type UpdateProfileRequest struct {
	Nickname *string `json:"nickname"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Avatar   *string `json:"avatar"`
}

// Validate 校验资料字段的长度与邮箱格式。
func (r *UpdateProfileRequest) Validate() error {
	if r.Nickname != nil && utf8.RuneCountInString(*r.Nickname) > maxNicknameLen {
		return ErrProfileFieldTooLong
	}
	if r.Email != nil {
		email := strings.TrimSpace(*r.Email)
		if email != "" {
			if len(email) > maxEmailLen || !kit.ValidEmail(email) {
				return ErrInvalidEmail
			}
		}
	}
	if r.Phone != nil && utf8.RuneCountInString(*r.Phone) > maxPhoneLen {
		return ErrProfileFieldTooLong
	}
	if r.Avatar != nil && len(*r.Avatar) > maxAvatarLen {
		return ErrProfileFieldTooLong
	}
	return nil
}

// UpdateProfile 修改当前账号的昵称、邮箱、手机号与头像。
func (l *AuthLogic) UpdateProfile(ctx context.Context, uid int64, req *UpdateProfileRequest) (*model.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.Nickname != nil {
		updates["nickname"] = strings.TrimSpace(*req.Nickname)
	}
	if req.Email != nil {
		updates["email"] = strings.TrimSpace(*req.Email)
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.Avatar != nil {
		updates["avatar"] = strings.TrimSpace(*req.Avatar)
	}
	if len(updates) > 0 {
		if err := l.db.WithContext(ctx).Model(&model.Account{}).Where("id = ?", uid).
			Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("auth: 更新个人资料失败: %w", err)
		}
	}

	var account model.Account
	if err := l.db.WithContext(ctx).Preload("Roles").First(&account, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, fmt.Errorf("auth: 查询当前账号失败: %w", err)
	}
	account.Password = ""
	return &account, nil
}
