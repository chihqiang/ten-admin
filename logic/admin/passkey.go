package admin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/cache"
	"github.com/chihqiang/ten-go/rest"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

const (
	passkeyChallengePrefix = "passkey:challenge:"
	passkeyKindRegister    = "register"
	passkeyKindLogin       = "login"
	maxPasskeysPerAccount  = 10
)

var (
	// ErrPasskeyDisabled 表示管理员未启用 Passkey。
	ErrPasskeyDisabled = rest.NewStatusError(http.StatusNotFound, "Passkey 未启用")
	// ErrPasskeyUnavailable 表示账号不存在、已禁用或没有可用 Passkey。
	ErrPasskeyUnavailable = rest.NewStatusError(http.StatusUnauthorized, "账号或 Passkey 不可用")
	// ErrPasskeyChallenge 表示 challenge 已过期或已使用。
	ErrPasskeyChallenge = rest.NewStatusError(http.StatusBadRequest, "Passkey 验证已过期，请重试")
	// ErrPasskeyVerification 表示 WebAuthn 验签失败。
	ErrPasskeyVerification = rest.NewStatusError(http.StatusUnauthorized, "Passkey 验证失败")
	// ErrPasskeyLimit 表示绑定数量达到上限。
	ErrPasskeyLimit = rest.NewStatusError(http.StatusBadRequest, "Passkey 数量已达上限")
	// ErrPasskeyNotFound 表示 Passkey 不存在或不属于当前账号。
	ErrPasskeyNotFound = rest.NewStatusError(http.StatusNotFound, "Passkey 不存在")
)

// PasskeyLogic 负责 WebAuthn 注册、登录与凭证管理。
type PasskeyLogic struct {
	db       *gorm.DB
	wa       *webauthn.WebAuthn
	store    cache.Cache
	cfg      config.Passkey
	auth     *AuthLogic
	accounts *AccountLogic
}

// NewPasskeyLogic 创建 PasskeyLogic。未启用时 wa 可以为 nil。
func NewPasskeyLogic(core *svc.ServiceContext) (*PasskeyLogic, error) {
	cfg := core.Config.Security.Passkey
	logic := &PasskeyLogic{
		db: core.DB, store: core.PasskeyStore, cfg: cfg,
		auth: NewAuthLogic(core), accounts: NewAccountLogic(core),
	}
	if !cfg.Enabled {
		return logic, nil
	}
	wa, err := webauthn.New(&webauthn.Config{
		RPDisplayName:         cfg.RPDisplayName,
		RPID:                  cfg.RPID,
		RPOrigins:             cfg.RPOrigins,
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: logic.userVerification(),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("passkey: 初始化 WebAuthn 失败: %w", err)
	}
	logic.wa = wa
	return logic, nil
}

// PasskeyOptions 是注册/登录 challenge 的响应。
type PasskeyOptions struct {
	ChallengeID string `json:"challengeId"`
	PublicKey   any    `json:"publicKey"`
}

// PasskeyView 是 Passkey 的管理视图，不返回公钥与凭证 JSON。
type PasskeyView struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

type passkeyChallenge struct {
	Kind      string               `json:"kind"`
	AccountID int64                `json:"accountId"`
	Session   webauthn.SessionData `json:"session"`
}

type passkeyUser struct {
	account     *model.Account
	credentials []webauthn.Credential
}

func (u *passkeyUser) WebAuthnID() []byte {
	sum := sha256.Sum256([]byte(fmt.Sprintf("ten-admin:account:%d", u.account.ID)))
	return sum[:]
}

func (u *passkeyUser) WebAuthnName() string { return u.account.Username }

func (u *passkeyUser) WebAuthnDisplayName() string {
	if u.account.Nickname != "" {
		return u.account.Nickname
	}
	return u.account.Username
}

func (u *passkeyUser) WebAuthnCredentials() []webauthn.Credential {
	return u.credentials
}

func (l *PasskeyLogic) userVerification() protocol.UserVerificationRequirement {
	switch strings.ToLower(l.cfg.UserVerification) {
	case "preferred":
		return protocol.VerificationPreferred
	case "discouraged":
		return protocol.VerificationDiscouraged
	default:
		return protocol.VerificationRequired
	}
}

func (l *PasskeyLogic) ensureEnabled() error {
	if !l.cfg.Enabled || l.wa == nil {
		return ErrPasskeyDisabled
	}
	return nil
}

func (l *PasskeyLogic) loadAccount(ctx context.Context, uid int64) (*model.Account, error) {
	var account model.Account
	if err := l.db.WithContext(ctx).
		Preload("Roles", "status = ?", model.StatusEnabled).
		First(&account, uid).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (l *PasskeyLogic) loadCredentials(
	ctx context.Context,
	uid int64,
) ([]model.AccountIdentity, []webauthn.Credential, error) {
	var rows []model.AccountIdentity
	if err := l.db.WithContext(ctx).
		Where("account_id = ? AND provider = ?", uid, model.IdentityProviderPasskey).
		Order("created_at ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	credentials := make([]webauthn.Credential, 0, len(rows))
	for i := range rows {
		var credential webauthn.Credential
		if err := json.Unmarshal([]byte(rows[i].CredentialJSON), &credential); err != nil {
			return nil, nil, fmt.Errorf("passkey: 解析凭证 %d 失败: %w", rows[i].ID, err)
		}
		credentials = append(credentials, credential)
	}
	return rows, credentials, nil
}

func (l *PasskeyLogic) newChallengeID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func (l *PasskeyLogic) storeChallenge(
	ctx context.Context,
	kind string,
	accountID int64,
	session *webauthn.SessionData,
) (string, error) {
	id, err := l.newChallengeID()
	if err != nil {
		return "", fmt.Errorf("passkey: 生成 challenge 失败: %w", err)
	}
	payload, err := json.Marshal(passkeyChallenge{
		Kind: kind, AccountID: accountID, Session: *session,
	})
	if err != nil {
		return "", err
	}
	if err := l.store.SetEx(ctx, passkeyChallengePrefix+id, string(payload), l.cfg.ChallengeTTL); err != nil {
		return "", fmt.Errorf("passkey: 保存 challenge 失败: %w", err)
	}
	return id, nil
}

func (l *PasskeyLogic) takeChallenge(
	ctx context.Context,
	kind string,
	id string,
) (*passkeyChallenge, error) {
	value, err := l.store.TakeValue(ctx, passkeyChallengePrefix+id)
	if err != nil {
		if errors.Is(err, cache.ErrNotFound) {
			return nil, ErrPasskeyChallenge
		}
		return nil, fmt.Errorf("passkey: 读取 challenge 失败: %w", err)
	}
	var raw []byte
	switch typed := value.(type) {
	case string:
		raw = []byte(typed)
	case []byte:
		raw = typed
	default:
		return nil, ErrPasskeyChallenge
	}
	var challenge passkeyChallenge
	if err := json.Unmarshal(raw, &challenge); err != nil {
		return nil, ErrPasskeyChallenge
	}
	if challenge.Kind != kind || challenge.AccountID <= 0 || challenge.Session.Challenge == "" {
		return nil, ErrPasskeyChallenge
	}
	return &challenge, nil
}

// BeginRegistration 为当前登录账号生成注册 challenge。
func (l *PasskeyLogic) BeginRegistration(
	ctx context.Context,
	uid int64,
	password string,
	clientIP string,
) (*PasskeyOptions, error) {
	if err := l.ensureEnabled(); err != nil {
		return nil, err
	}
	if !l.auth.AllowPasskeyStepUp(ctx, uid, clientIP) {
		return nil, ErrLoginRateLimited
	}
	if err := l.auth.VerifyPassword(ctx, uid, password); err != nil {
		return nil, err
	}
	account, err := l.loadAccount(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("passkey: 查询账号失败: %w", err)
	}
	if account.Status != model.StatusEnabled {
		return nil, ErrAccountDisabled
	}
	_, credentials, err := l.loadCredentials(ctx, uid)
	if err != nil {
		return nil, err
	}
	if len(credentials) >= maxPasskeysPerAccount {
		return nil, ErrPasskeyLimit
	}
	user := &passkeyUser{account: account, credentials: credentials}
	creation, session, err := l.wa.BeginRegistration(user,
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementPreferred),
		webauthn.WithExclusions(webauthn.Credentials(credentials).CredentialDescriptors()),
	)
	if err != nil {
		return nil, fmt.Errorf("passkey: 生成注册参数失败: %w", err)
	}
	challengeID, err := l.storeChallenge(ctx, passkeyKindRegister, uid, session)
	if err != nil {
		return nil, err
	}
	return &PasskeyOptions{ChallengeID: challengeID, PublicKey: creation.Response}, nil
}

// FinishRegistration 校验注册响应并保存凭证。
func (l *PasskeyLogic) FinishRegistration(
	ctx context.Context,
	uid int64,
	challengeID string,
	name string,
	body []byte,
) (*PasskeyView, error) {
	if err := l.ensureEnabled(); err != nil {
		return nil, err
	}
	challenge, err := l.takeChallenge(ctx, passkeyKindRegister, challengeID)
	if err != nil {
		return nil, err
	}
	if challenge.AccountID != uid {
		return nil, ErrPasskeyChallenge
	}
	account, err := l.loadAccount(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("passkey: 查询账号失败: %w", err)
	}
	_, credentials, err := l.loadCredentials(ctx, uid)
	if err != nil {
		return nil, err
	}
	if len(credentials) >= maxPasskeysPerAccount {
		return nil, ErrPasskeyLimit
	}
	if account.Status != model.StatusEnabled {
		return nil, ErrAccountDisabled
	}
	user := &passkeyUser{account: account, credentials: credentials}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(body)
	if err != nil {
		return nil, ErrPasskeyVerification
	}
	credential, err := l.wa.CreateCredential(user, challenge.Session, parsed)
	if err != nil {
		return nil, ErrPasskeyVerification
	}
	credentialJSON, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("passkey: 序列化凭证失败: %w", err)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Passkey"
	}
	if len([]rune(name)) > 64 {
		return nil, rest.NewStatusError(http.StatusBadRequest, "Passkey 名称不能超过 64 个字符")
	}
	row := model.AccountIdentity{
		AccountID:       uid,
		Provider:        model.IdentityProviderPasskey,
		ProviderSubject: base64.RawURLEncoding.EncodeToString(credential.ID),
		CredentialJSON:  string(credentialJSON),
		Name:            name,
	}
	if err := l.db.WithContext(ctx).Create(&row).Error; err != nil {
		return nil, fmt.Errorf("passkey: 保存凭证失败: %w", err)
	}
	return &PasskeyView{ID: row.ID, Name: row.Name, CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt}, nil
}

// BeginLogin 按账号生成 Passkey 登录 challenge。
func (l *PasskeyLogic) BeginLogin(
	ctx context.Context,
	username string,
	clientIP string,
) (*PasskeyOptions, error) {
	if err := l.ensureEnabled(); err != nil {
		return nil, err
	}
	if !l.auth.AllowPasskey(ctx, clientIP) {
		return nil, ErrLoginRateLimited
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, ErrPasskeyUnavailable
	}
	var account model.Account
	err := l.db.WithContext(ctx).
		Preload("Roles", "status = ?", model.StatusEnabled).
		Where("username = ?", username).
		First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPasskeyUnavailable
	}
	if err != nil {
		return nil, fmt.Errorf("passkey: 查询账号失败: %w", err)
	}
	if account.Status != model.StatusEnabled {
		return nil, ErrPasskeyUnavailable
	}
	_, credentials, err := l.loadCredentials(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	if len(credentials) == 0 {
		return nil, ErrPasskeyUnavailable
	}
	user := &passkeyUser{account: &account, credentials: credentials}
	assertion, session, err := l.wa.BeginLogin(user,
		webauthn.WithUserVerification(l.userVerification()),
	)
	if err != nil {
		return nil, ErrPasskeyUnavailable
	}
	challengeID, err := l.storeChallenge(ctx, passkeyKindLogin, account.ID, session)
	if err != nil {
		return nil, err
	}
	return &PasskeyOptions{ChallengeID: challengeID, PublicKey: assertion.Response}, nil
}

// FinishLogin 校验登录断言并签发与密码登录一致的 token。
func (l *PasskeyLogic) FinishLogin(
	ctx context.Context,
	challengeID string,
	body []byte,
	meta LoginMeta,
) (*LoginResult, error) {
	if err := l.ensureEnabled(); err != nil {
		return nil, err
	}
	if !l.auth.AllowPasskey(ctx, meta.IP) {
		return nil, ErrLoginRateLimited
	}
	challenge, err := l.takeChallenge(ctx, passkeyKindLogin, challengeID)
	if err != nil {
		return nil, err
	}
	account, err := l.loadAccount(ctx, challenge.AccountID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPasskeyVerification
		}
		return nil, fmt.Errorf("passkey: 查询账号失败: %w", err)
	}
	rows, credentials, err := l.loadCredentials(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	user := &passkeyUser{account: account, credentials: credentials}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(body)
	if err != nil {
		l.auth.RecordPasskeyFailure(ctx, account, account.Username, meta)
		return nil, ErrPasskeyVerification
	}
	credential, err := l.wa.ValidateLogin(user, challenge.Session, parsed)
	if err != nil {
		l.auth.RecordPasskeyFailure(ctx, account, account.Username, meta)
		return nil, ErrPasskeyVerification
	}
	credentialID := base64.RawURLEncoding.EncodeToString(credential.ID)
	var matched *model.AccountIdentity
	for i := range rows {
		if rows[i].ProviderSubject == credentialID {
			matched = &rows[i]
			break
		}
	}
	if matched == nil {
		l.auth.RecordPasskeyFailure(ctx, account, account.Username, meta)
		return nil, ErrPasskeyVerification
	}
	credentialJSON, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("passkey: 序列化凭证失败: %w", err)
	}
	now := time.Now()
	if err := l.db.WithContext(ctx).Model(&model.AccountIdentity{}).
		Where("id = ? AND account_id = ? AND provider = ?", matched.ID, account.ID, model.IdentityProviderPasskey).
		Updates(map[string]any{
			"credential_json": string(credentialJSON),
			"last_used_at":    now,
		}).Error; err != nil {
		return nil, fmt.Errorf("passkey: 更新凭证失败: %w", err)
	}
	return l.auth.LoginWithPasskey(ctx, account, meta)
}

// List 返回当前账号的 Passkey 列表。
func (l *PasskeyLogic) List(ctx context.Context, uid int64) ([]PasskeyView, error) {
	if err := l.ensureEnabled(); err != nil {
		return nil, err
	}
	var rows []model.AccountIdentity
	if err := l.db.WithContext(ctx).
		Select("id", "name", "created_at", "last_used_at").
		Where("account_id = ? AND provider = ?", uid, model.IdentityProviderPasskey).
		Order("created_at DESC, id DESC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("passkey: 查询列表失败: %w", err)
	}
	views := make([]PasskeyView, 0, len(rows))
	for i := range rows {
		views = append(views, PasskeyView{
			ID: rows[i].ID, Name: rows[i].Name,
			CreatedAt: rows[i].CreatedAt, LastUsedAt: rows[i].LastUsedAt,
		})
	}
	return views, nil
}

// Delete 删除当前账号的指定 Passkey。
func (l *PasskeyLogic) Delete(
	ctx context.Context,
	uid, id int64,
	password string,
	clientIP string,
) error {
	if err := l.ensureEnabled(); err != nil {
		return err
	}
	if !l.auth.AllowPasskeyStepUp(ctx, uid, clientIP) {
		return ErrLoginRateLimited
	}
	if err := l.auth.VerifyPassword(ctx, uid, password); err != nil {
		return err
	}
	result := l.db.WithContext(ctx).
		Where("id = ? AND account_id = ? AND provider = ?", id, uid, model.IdentityProviderPasskey).
		Delete(&model.AccountIdentity{})
	if result.Error != nil {
		return fmt.Errorf("passkey: 删除失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrPasskeyNotFound
	}
	return nil
}

// ResetForAccount 由管理员清空指定账号的全部 Passkey，并吊销其现有会话。
// 操作者必须能看到目标账号，且不能管理角色权限高于自己的账号，避免绕过
// 账号管理接口越权重置超级管理员的凭证。
func (l *PasskeyLogic) ResetForAccount(ctx context.Context, operatorID, accountID int64) (int64, error) {
	if accountID <= 0 {
		return 0, ErrPasskeyNotFound
	}
	if operatorID != accountID {
		account, err := l.accounts.getScoped(ctx, operatorID, accountID)
		if err != nil {
			return 0, err
		}
		if err := l.accounts.ensureCanManageAccount(ctx, operatorID, account.ID); err != nil {
			return 0, err
		}
	}
	result := l.db.WithContext(ctx).
		Where("account_id = ? AND provider = ?", accountID, model.IdentityProviderPasskey).
		Delete(&model.AccountIdentity{})
	if result.Error != nil {
		return 0, fmt.Errorf("passkey: 重置凭证失败: %w", result.Error)
	}
	if err := l.auth.RevokeAllCredentials(ctx, accountID); err != nil {
		return result.RowsAffected, fmt.Errorf("passkey: 吊销账号会话失败: %w", err)
	}
	return result.RowsAffected, nil
}
