package user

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
	"github.com/chihqiang/ten-go/core/orm"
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
	// ErrUserInvalidCredentials 表示用户账号或密码错误。
	ErrUserInvalidCredentials = rest.NewStatusError(http.StatusUnauthorized, "账号或密码错误")
	// ErrUserDisabled 表示用户已被禁用。
	ErrUserDisabled = rest.NewStatusError(http.StatusForbidden, "用户已被禁用")
	// ErrUserOldPasswordMismatch 表示原密码不正确。
	ErrUserOldPasswordMismatch = rest.NewStatusError(http.StatusBadRequest, "原密码不正确")
	// ErrRegisterRateLimited 表示同一客户端注册请求过于频繁。
	ErrRegisterRateLimited = rest.NewStatusError(http.StatusTooManyRequests, "注册请求过于频繁，请稍后再试")
	// ErrLoginRateLimited 表示同一客户端登录请求过于频繁。
	ErrLoginRateLimited = rest.NewStatusError(http.StatusTooManyRequests, "登录请求过于频繁，请稍后再试")
	// ErrUserLoginLocked 表示连续登录失败已触发临时锁定。
	ErrUserLoginLocked = rest.NewStatusError(http.StatusTooManyRequests, "登录失败次数过多，请稍后再试")
	// ErrInvalidRefreshToken 表示刷新令牌不存在、已轮换或已过期。
	ErrInvalidRefreshToken = rest.NewStatusError(http.StatusUnauthorized, "刷新令牌无效或已过期")
	// ErrRefreshRateLimited 表示同一客户端刷新请求过于频繁。
	ErrRefreshRateLimited = rest.NewStatusError(http.StatusTooManyRequests, "刷新请求过于频繁，请稍后再试")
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

// UserAuthLogic 处理 C 端用户登录、刷新与个人资料。
type UserAuthLogic struct {
	db            *gorm.DB
	parser        *token.Parser
	sessions      session.UserSession
	jwt           config.JWT
	login         config.LoginSecurity
	passwords     *commonlogic.PasswordLogic
	refreshExpire time.Duration
	limiter       *kit.Limiter
	oauth         *commonlogic.OAuthLogic
	// dummyOnce/dummyHash 用于账号不存在时执行等价耗时的 bcrypt 比较，
	// 避免通过响应时间枚举用户名。
	dummyOnce sync.Once
	dummyHash string
	// cleanupMu/lastCleanup 节流清理过期失败记录，避免每次失败都全表 DELETE。
	cleanupMu   sync.Mutex
	lastCleanup time.Time
}

// NewUserAuthLogic 创建 UserAuthLogic。
func NewUserAuthLogic(core *svc.ServiceContext) *UserAuthLogic {
	cfg := core.Config
	refreshExpire := cfg.JWT.RefreshExpire
	if refreshExpire <= 0 {
		refreshExpire = 7 * 24 * time.Hour
	}
	return &UserAuthLogic{
		db:            core.DB,
		parser:        core.TokenParser,
		sessions:      core.UserSession,
		jwt:           cfg.JWT,
		login:         cfg.Security.Login,
		passwords:     commonlogic.NewPasswordLogic(core),
		refreshExpire: refreshExpire,
		limiter:       core.UserLoginLimiter,
		oauth:         commonlogic.NewOAuthLogic(core),
	}
}

// RefreshRequest 是刷新访问 token 的入参。
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// UserLoginRequest 是 C 端用户登录入参。
type UserLoginRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	CaptchaID   string `json:"captchaId"`
	CaptchaCode string `json:"captchaCode"`
}

// Validate 做基础校验。
func (r *UserLoginRequest) Validate() error {
	r.Username = strings.TrimSpace(r.Username)
	if r.Username == "" || r.Password == "" {
		return ErrUserInvalidCredentials
	}
	return nil
}

// UserLoginResult 是 C 端登录结果。
type UserLoginResult struct {
	Token            string     `json:"token"`
	ExpiresAt        time.Time  `json:"expiresAt"`
	RefreshToken     string     `json:"refreshToken"`
	RefreshExpiresAt time.Time  `json:"refreshExpiresAt"`
	User             model.User `json:"user"`
}

// UserLoginMeta 是用户登录请求的客户端信息。
type UserLoginMeta struct {
	IP        string
	UserAgent string
}

// UserRegisterRequest 是 C 端用户注册入参。
type UserRegisterRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	Nickname    string `json:"nickname"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	CaptchaID   string `json:"captchaId"`
	CaptchaCode string `json:"captchaCode"`
}

// Validate 做基础校验；密码策略在 Register 中按配置校验。
func (r *UserRegisterRequest) Validate() error {
	r.Username = strings.TrimSpace(r.Username)
	r.Nickname = strings.TrimSpace(r.Nickname)
	r.Phone = strings.TrimSpace(r.Phone)
	r.Email = strings.TrimSpace(r.Email)
	usernameLength := utf8.RuneCountInString(r.Username)
	if usernameLength < 2 || usernameLength > 64 {
		return ErrUserUsernameInvalid
	}
	if !kit.WithinRunes(r.Nickname, 64) || !kit.WithinRunes(r.Phone, 32) ||
		!kit.WithinRunes(r.Email, 128) {
		return ErrFieldTooLong
	}
	if r.Email != "" && !kit.ValidEmail(r.Email) {
		return ErrInvalidEmail
	}
	return nil
}

// Register 创建 C 端用户账号。注册成功后由客户端调用登录接口获取 token。
func (l *UserAuthLogic) Register(ctx context.Context, req *UserRegisterRequest, meta UserLoginMeta) (*model.User, error) {
	if req == nil {
		return nil, rest.ErrBadRequest
	}
	// 先限流再校验，避免大量非法注册请求绕过限流。
	if !l.limiter.AllowContext(ctx, "user-register:"+meta.IP) {
		return nil, ErrRegisterRateLimited
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := l.passwords.Validate(req.Password); err != nil {
		return nil, err
	}

	encoded, err := hash.BcryptHash(req.Password, commonlogic.PasswordHashCost)
	if err != nil {
		return nil, fmt.Errorf("user-auth: 加密注册密码失败: %w", err)
	}
	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}
	user := model.User{
		Username: req.Username,
		Password: encoded,
		Nickname: nickname,
		Phone:    req.Phone,
		Email:    req.Email,
		Status:   model.StatusEnabled,
	}
	// 用户与初始密码历史原子写入，避免注册成功却没有历史记录。
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return l.passwords.AddUserHistoryTx(tx, user.ID, encoded)
	})
	if err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, ErrUserUsernameExists
		}
		return nil, fmt.Errorf("user-auth: 注册用户失败: %w", err)
	}
	return user.Sanitize(), nil
}

// Login 校验用户密码并签发用户 token。
func (l *UserAuthLogic) Login(ctx context.Context, req *UserLoginRequest, meta UserLoginMeta) (*UserLoginResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if !l.limiter.AllowContext(ctx, "user-login:"+meta.IP) {
		return nil, ErrLoginRateLimited
	}
	if err := l.ensureNotLocked(ctx, req.Username); err != nil {
		return nil, err
	}

	var user model.User
	err := l.db.WithContext(ctx).Where("username = ?", req.Username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 用户不存在时也做一次 bcrypt 比较，避免响应时间泄露账号是否存在。
		l.dummyBcryptMatch(req.Password)
		l.recordLoginFailure(ctx, req.Username)
		return nil, ErrUserInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("user-auth: 查询用户失败: %w", err)
	}
	if !hash.BcryptMatch(user.Password, req.Password) {
		l.recordLoginFailure(ctx, req.Username)
		return nil, ErrUserInvalidCredentials
	}
	// 旧哈希 cost 偏低时，登录成功后静默升级。
	l.passwords.RehashUserIfNeeded(ctx, &user, req.Password)
	if user.Status != model.StatusEnabled {
		return nil, ErrUserDisabled
	}
	l.resetLoginFailures(ctx, req.Username)

	now := time.Now()
	refreshExpiry := now.Add(l.refreshExpire)
	sid, err := l.sessions.Create(ctx, user.ID, refreshExpiry, session.Meta{
		IP: meta.IP, UserAgent: meta.UserAgent,
	})
	if err != nil {
		return nil, err
	}
	refreshToken, err := session.NewRefreshToken()
	if err != nil {
		_ = l.sessions.Revoke(ctx, user.ID, sid)
		return nil, err
	}
	if err := l.sessions.SetRefresh(ctx, sid, session.HashRefreshToken(refreshToken), refreshExpiry); err != nil {
		_ = l.sessions.Revoke(ctx, user.ID, sid)
		return nil, err
	}
	signed, expiresAt, err := l.signAccessToken(&user, sid, now)
	if err != nil {
		_ = l.sessions.Revoke(ctx, user.ID, sid)
		return nil, err
	}
	if err := l.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", user.ID).
		Update("last_login_at", now).Error; err != nil {
		logger.WarnCtx(ctx, "user-auth: 更新登录时间失败", logger.Err(err))
	}

	user.Password = ""
	return &UserLoginResult{
		Token: signed, ExpiresAt: expiresAt,
		RefreshToken: refreshToken, RefreshExpiresAt: refreshExpiry,
		User: user,
	}, nil
}

// signAccessToken 签发用户访问 token；aud=user 便于后续区分。
func (l *UserAuthLogic) signAccessToken(user *model.User, sid string, now time.Time) (string, time.Time, error) {
	expiresAt := now.Add(l.jwt.Expire)
	signed, err := l.parser.Generate(jwtlib.MapClaims{
		authz.ClaimsUID:         user.ID,
		authz.ClaimsUsername:    user.Username,
		authz.ClaimsSubjectType: authz.SubjectTypeUser,
		session.ClaimSID:        sid,
		"aud":                   authz.SubjectTypeUser,
		"sub":                   user.Username,
		"iss":                   l.jwt.Issuer,
		"iat":                   now.Unix(),
		"exp":                   expiresAt.Unix(),
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("user-auth: 签发 token 失败: %w", err)
	}
	return signed, expiresAt, nil
}

// Refresh 轮换刷新令牌并签发新的用户访问 token。
func (l *UserAuthLogic) Refresh(ctx context.Context, refreshToken, clientIP string) (*UserLoginResult, error) {
	if !l.limiter.AllowContext(ctx, "user-refresh:"+clientIP) {
		return nil, ErrRefreshRateLimited
	}
	uid, sid, newRefresh, refreshExpiry, err := l.sessions.RotateRefresh(ctx, refreshToken, l.refreshExpire)
	if err != nil {
		if errors.Is(err, session.ErrInvalidUserRefreshToken) {
			return nil, ErrInvalidRefreshToken
		}
		return nil, err
	}

	var user model.User
	err = l.db.WithContext(ctx).First(&user, uid).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = l.sessions.Revoke(ctx, uid, sid)
		return nil, ErrInvalidRefreshToken
	}
	if err != nil {
		// 轮换已成功，新会话已经存在；后续任何失败都必须撤销它，避免
		// 客户端拿不到 token 却留下一个可用会话。
		_ = l.sessions.Revoke(ctx, uid, sid)
		return nil, fmt.Errorf("user-auth: 查询刷新用户失败: %w", err)
	}
	if user.Status != model.StatusEnabled {
		_ = l.sessions.Revoke(ctx, uid, sid)
		return nil, ErrUserDisabled
	}

	signed, expiresAt, err := l.signAccessToken(&user, sid, time.Now())
	if err != nil {
		_ = l.sessions.Revoke(ctx, uid, sid)
		return nil, err
	}
	user.Password = ""
	return &UserLoginResult{
		Token: signed, ExpiresAt: expiresAt,
		RefreshToken: newRefresh, RefreshExpiresAt: refreshExpiry,
		User: user,
	}, nil
}

// Logout 吊销当前用户会话。
func (l *UserAuthLogic) Logout(ctx context.Context, userID int64, sid string) error {
	return l.sessions.Revoke(ctx, userID, sid)
}

// Sessions 返回当前用户的登录设备列表。
func (l *UserAuthLogic) Sessions(ctx context.Context, userID int64) ([]session.UserItem, error) {
	result, err := l.sessions.List(ctx, session.UserListQuery{Page: 1, Size: 100, UserID: userID})
	if err != nil {
		return nil, err
	}
	return result.List, nil
}

// RevokeSession 下线当前用户的指定设备。
func (l *UserAuthLogic) RevokeSession(ctx context.Context, userID int64, sid string) error {
	return l.sessions.Revoke(ctx, userID, sid)
}

// revokeCredentials 让用户的会话与 OAuth 令牌全部失效。注销、改密等安全事件
// 必须同时撤销两者，避免旧令牌继续访问第三方应用。
func (l *UserAuthLogic) revokeCredentials(ctx context.Context, userID int64) error {
	var sessionErr, tokenErr error
	if l.sessions != nil {
		sessionErr = l.sessions.RevokeAll(ctx, userID)
	}
	if l.oauth != nil {
		tokenErr = l.oauth.RevokeSubjectTokens(ctx, model.OAuthSubjectUser, userID)
	}
	return errors.Join(sessionErr, tokenErr)
}

// DeleteUserAccountRequest 是用户注销账号入参。
type DeleteUserAccountRequest struct {
	Password string `json:"password"`
}

// DeleteAccount 校验密码后注销当前用户账号并吊销全部会话。
func (l *UserAuthLogic) DeleteAccount(ctx context.Context, userID int64, password string) error {
	var user model.User
	err := l.db.WithContext(ctx).First(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("user-auth: 查询注销用户失败: %w", err)
	}
	if !hash.BcryptMatch(user.Password, password) {
		return ErrUserOldPasswordMismatch
	}
	if err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := releaseUsername(tx, userID); err != nil {
			return err
		}
		return tx.Delete(&model.User{}, userID).Error
	}); err != nil {
		return fmt.Errorf("user-auth: 注销用户失败: %w", err)
	}
	return l.revokeCredentials(ctx, userID)
}

// Profile 返回当前用户资料。
func (l *UserAuthLogic) Profile(ctx context.Context, userID int64) (*model.User, error) {
	var user model.User
	err := l.db.WithContext(ctx).First(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("user-auth: 查询用户资料失败: %w", err)
	}
	user.Password = ""
	return &user, nil
}

// UpdateUserProfileRequest 是用户更新个人资料的入参；nil 字段表示不修改。
type UpdateUserProfileRequest struct {
	Nickname *string `json:"nickname"`
	Avatar   *string `json:"avatar"`
	Phone    *string `json:"phone"`
	Email    *string `json:"email"`
}

// UpdateProfile 更新当前用户资料。
func (l *UserAuthLogic) UpdateProfile(ctx context.Context, userID int64, req *UpdateUserProfileRequest) (*model.User, error) {
	user, err := l.Profile(ctx, userID)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": time.Now()}
	if req.Nickname != nil {
		value := strings.TrimSpace(*req.Nickname)
		if len([]rune(value)) > maxNicknameLen {
			return nil, ErrProfileFieldTooLong
		}
		updates["nickname"] = value
	}
	if req.Avatar != nil {
		value := strings.TrimSpace(*req.Avatar)
		if len(value) > maxAvatarLen {
			return nil, ErrProfileFieldTooLong
		}
		updates["avatar"] = value
	}
	if req.Phone != nil {
		value := strings.TrimSpace(*req.Phone)
		if len(value) > maxPhoneLen {
			return nil, ErrProfileFieldTooLong
		}
		updates["phone"] = value
	}
	if req.Email != nil {
		value := strings.TrimSpace(*req.Email)
		if len(value) > maxEmailLen {
			return nil, ErrProfileFieldTooLong
		}
		if value != "" && !kit.ValidEmail(value) {
			return nil, ErrInvalidEmail
		}
		updates["email"] = value
	}
	if err := l.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", user.ID).
		Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("user-auth: 更新资料失败: %w", err)
	}
	return l.Profile(ctx, userID)
}

// ChangeUserPasswordRequest 是用户修改密码入参。
type ChangeUserPasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

// ChangePassword 校验原密码并更新，成功后吊销全部用户会话。
func (l *UserAuthLogic) ChangePassword(ctx context.Context, userID int64, req *ChangeUserPasswordRequest) error {
	if err := l.passwords.Validate(req.NewPassword); err != nil {
		return err
	}
	var user model.User
	err := l.db.WithContext(ctx).First(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("user-auth: 查询用户失败: %w", err)
	}
	if !hash.BcryptMatch(user.Password, req.OldPassword) {
		return ErrUserOldPasswordMismatch
	}
	if err := l.passwords.SetUser(ctx, &user, req.NewPassword); err != nil {
		return err
	}
	return l.revokeCredentials(ctx, userID)
}

// loginAttemptKey 归一化用户名，避免大小写或首尾空格绕过失败计数。
func (l *UserAuthLogic) loginAttemptKey(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

// ensureNotLocked 检查用户是否仍处于失败锁定期内。
func (l *UserAuthLogic) ensureNotLocked(ctx context.Context, username string) error {
	if l.login.MaxFailures <= 0 {
		return nil
	}
	var attempt model.LoginAttempt
	err := l.db.WithContext(ctx).
		First(&attempt, "subject_type = ? AND username = ? AND ip = ?",
			model.LoginSubjectUser, l.loginAttemptKey(username), accountLockIP).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("user-auth: 查询登录失败记录失败: %w", err)
	}
	if attempt.LockedUntil.After(time.Now()) {
		return ErrUserLoginLocked
	}
	return nil
}

// recordLoginFailure 累计失败次数，达到阈值后锁定账号。
func (l *UserAuthLogic) recordLoginFailure(ctx context.Context, username string) {
	if l.login.MaxFailures <= 0 {
		return
	}
	key := l.loginAttemptKey(username)
	now := time.Now()
	lockUntil := now.Add(l.login.LockDuration)

	// 单条原子 UPDATE 完成“自增 + 达阈值加锁 + 锁定期内不重复计数”。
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
		Where("subject_type = ? AND username = ? AND ip = ?", model.LoginSubjectUser, key, accountLockIP).
		Updates(updates)
	if result.Error != nil {
		logger.WarnCtx(ctx, "user-auth: 更新登录失败次数失败", logger.Err(result.Error))
	}
	if result.RowsAffected == 0 {
		attempt := model.LoginAttempt{
			SubjectType: model.LoginSubjectUser,
			Username:    key, IP: accountLockIP, Failures: 1, UpdatedAt: now,
		}
		if attempt.Failures >= l.login.MaxFailures {
			attempt.Failures = 0
			attempt.LockedUntil = lockUntil
		}
		if err := l.db.WithContext(ctx).Create(&attempt).Error; err != nil {
			// 并发首次失败会撞复合主键，重试一次原子更新即可。
			retry := l.db.WithContext(ctx).Model(&model.LoginAttempt{}).
				Where("subject_type = ? AND username = ? AND ip = ?", model.LoginSubjectUser, key, accountLockIP).
				Updates(updates)
			if retry.Error != nil {
				logger.WarnCtx(ctx, "user-auth: 记录登录失败次数失败", logger.Err(retry.Error))
			}
		}
	}

	l.cleanupAttempts(ctx, now)
}

// cleanupAttempts 节流清理过期登录失败记录，每小时最多执行一次。
func (l *UserAuthLogic) cleanupAttempts(ctx context.Context, now time.Time) {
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
		logger.WarnCtx(ctx, "user-auth: 清理登录失败记录失败", logger.Err(err))
	}
}

// resetLoginFailures 在登录成功后清除失败记录。
func (l *UserAuthLogic) resetLoginFailures(ctx context.Context, username string) {
	if l.login.MaxFailures <= 0 {
		return
	}
	if err := l.db.WithContext(ctx).
		Where("subject_type = ? AND username = ? AND ip = ?", model.LoginSubjectUser, l.loginAttemptKey(username), accountLockIP).
		Delete(&model.LoginAttempt{}).Error; err != nil {
		logger.WarnCtx(ctx, "user-auth: 清除登录失败记录失败", logger.Err(err))
	}
}

// dummyBcryptMatch 在用户不存在时执行一次等价耗时的密码比较。
func (l *UserAuthLogic) dummyBcryptMatch(password string) {
	l.dummyOnce.Do(func() {
		l.dummyHash, _ = hash.BcryptHash("ten-admin-dummy-password", commonlogic.PasswordHashCost)
	})
	if l.dummyHash != "" {
		_ = hash.BcryptMatch(l.dummyHash, password)
	}
}
