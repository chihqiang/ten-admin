package common

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/oidc"
	"chihqiang/ten-admin/core/permission"
	"chihqiang/ten-admin/core/repository/oauth"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrInvalidClient 表示客户端不存在、禁用或参数不匹配。
	ErrInvalidClient = errors.New("oauth: 客户端无效")
	// ErrInvalidRedirectURI 表示回调地址未登记。
	ErrInvalidRedirectURI = errors.New("oauth: 回调地址无效")
	// ErrInvalidScope 表示 scope 不在客户端允许范围内。
	ErrInvalidScope = errors.New("oauth: scope 无效")
	// ErrConsentRequired 表示需要用户确认授权。
	ErrConsentRequired = errors.New("oauth: 需要用户授权")
	// ErrInvalidGrantType 表示客户端不允许当前 grant_type。
	ErrInvalidGrantType = errors.New("oauth: grant_type 无效")
	// ErrPKCERequired 表示缺少或使用了不支持的 PKCE 参数。
	ErrPKCERequired = errors.New("oauth: 必须使用 PKCE S256")
	// ErrInvalidSubject 表示主体类型或主体 ID 不合法。
	ErrInvalidSubject = errors.New("oauth: 授权主体无效")
	// ErrOIDCUnavailable 表示未配置 OIDC 签名器。
	ErrOIDCUnavailable = errors.New("oauth: OIDC 未启用")
)

// oauthRefreshTTL 是刷新令牌族的绝对有效期。轮换只延长单个令牌的过期时间，
// 不会延长整个令牌族，避免被盗的 refresh token 被无限续期。
const oauthRefreshTTL = 30 * 24 * time.Hour

// consentTokenIssuer 标识服务端签发的授权确认令牌。
const consentTokenIssuer = "ten-admin-consent"

// consentTokenTTL 是授权确认令牌的有效期。
const consentTokenTTL = 5 * time.Minute

// Account 可申请的 OAuth scope。
// OAuthLogic 处理 OAuth2 授权码签发和授权同意。
type OAuthLogic struct {
	db            *gorm.DB
	clients       *oauth.ClientRepository
	codes         *oauth.AuthorizationCodeRepository
	consents      *oauth.ConsentRepository
	tokens        *oauth.TokenRepository
	signer        *oidc.Signer
	consentSecret string
	now           func() time.Time
}

// NewOAuthLogic 创建 OAuth2 授权逻辑。
func NewOAuthLogic(core *svc.ServiceContext) *OAuthLogic {
	// 授权确认令牌使用从 JWT 主密钥派生的独立密钥，避免两类令牌共用同一把
	// HMAC 密钥；派生是确定性的，多实例之间保持一致。
	consentKey := sha256.Sum256([]byte("ten-admin/oauth-consent:" + core.Config.JWT.Secret))
	return &OAuthLogic{
		db:            core.DB,
		clients:       oauth.NewClientRepository(core.DB),
		codes:         oauth.NewAuthorizationCodeRepository(core.DB),
		consents:      oauth.NewConsentRepository(core.DB),
		tokens:        oauth.NewTokenRepository(core.DB),
		signer:        core.OIDCSigner,
		consentSecret: base64.RawURLEncoding.EncodeToString(consentKey[:]),
		now:           time.Now,
	}
}

// AuthorizeRequest 是 /oauth/authorize 的校验后的请求。
type AuthorizeRequest struct {
	ClientID            string
	RedirectURI         string
	ResponseType        string
	Scope               string
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
	Nonce               string
	SessionID           string
	SubjectType         string
	SubjectID           int64
	Consented           bool
	// ConsentToken 是服务端签发的短时授权确认令牌，防止客户端直接伪造
	// consented；令牌在有效期内可用于同一组授权参数的确认。
	ConsentToken string
}

// AuthorizeResult 是授权结果。
type AuthorizeResult struct {
	RedirectURL string
	Client      *model.OAuthClient
	Scopes      []string
	// ConsentToken 仅在需要用户确认时返回，客户端确认后必须原样带回。
	ConsentToken string
}

// Authorize 校验授权请求，签发授权码并返回回调地址。
func (l *OAuthLogic) Authorize(ctx context.Context, req AuthorizeRequest) (*AuthorizeResult, error) {
	client, err := l.clients.GetClient(ctx, req.ClientID)
	if err != nil || client.Status != model.StatusEnabled {
		return nil, ErrInvalidClient
	}
	redirects, err := l.clients.GetClientRedirectURIs(ctx, req.ClientID)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(redirects, req.RedirectURI) {
		return nil, ErrInvalidRedirectURI
	}
	if req.ResponseType != "code" {
		return nil, ErrInvalidGrantType
	}
	grants, err := l.clients.GetClientGrantTypes(ctx, req.ClientID)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(grants, "authorization_code") {
		return nil, ErrInvalidGrantType
	}
	if req.SubjectType != model.OAuthSubjectAccount && req.SubjectType != model.OAuthSubjectUser {
		return nil, ErrInvalidSubject
	}
	if req.SubjectID <= 0 || !slices.Contains(strings.Fields(client.SubjectTypes), req.SubjectType) {
		return nil, ErrInvalidSubject
	}
	// 公共客户端（没有 secret）必须使用 PKCE；否则授权码一旦泄露即可直接
	// 兑换令牌。历史数据或特殊配置把 pkceRequired 关掉也不能绕过该约束。
	if client.PKCERequired || client.SecretHash == "" || req.CodeChallenge != "" {
		if req.CodeChallengeMethod != "S256" || req.CodeChallenge == "" {
			return nil, ErrPKCERequired
		}
	}
	allowed, err := l.clients.GetClientScopes(ctx, req.ClientID)
	if err != nil {
		return nil, err
	}
	scopes := l.normalizeScopes(req.Scope)
	if len(scopes) == 0 {
		return nil, ErrInvalidScope
	}
	if scopes, err = l.filterScopes(scopes, allowed); err != nil {
		return nil, err
	}
	var existingConsent *model.OAuthConsent
	consent, consentErr := l.consents.GetConsent(ctx, req.SubjectType, req.SubjectID, req.ClientID)
	switch {
	case consentErr == nil:
		existingConsent = consent
		if !req.Consented && l.scopesCovered(consent.Scope, scopes) {
			req.Consented = true
		}
	case !errors.Is(consentErr, oauth.ErrConsentNotFound):
		return nil, consentErr
	}
	if l.signer == nil && slices.Contains(scopes, permission.OAuthScopeOpenID) {
		return nil, ErrOIDCUnavailable
	}
	if !req.Consented {
		consentToken, err := l.issueConsentToken(req, scopes)
		if err != nil {
			return nil, err
		}
		return &AuthorizeResult{Client: client, Scopes: scopes, ConsentToken: consentToken}, ErrConsentRequired
	}
	// 客户端声称已确认时，必须持有服务端签发的确认令牌；已有授权覆盖
	// 当前 scope 的请求不会走到这里。
	if existingConsent == nil || !l.scopesCovered(existingConsent.Scope, scopes) {
		if !l.verifyConsentToken(req.ConsentToken, req, scopes) {
			consentToken, tokenErr := l.issueConsentToken(req, scopes)
			if tokenErr != nil {
				return nil, tokenErr
			}
			return &AuthorizeResult{Client: client, Scopes: scopes, ConsentToken: consentToken}, ErrConsentRequired
		}
	}

	rawCode, codeHash, err := l.newToken()
	if err != nil {
		return nil, err
	}
	code := &model.OAuthAuthorizationCode{
		CodeHash: codeHash, ClientID: req.ClientID, SubjectType: req.SubjectType,
		SubjectID: req.SubjectID, RedirectURI: req.RedirectURI, Scope: l.joinScopes(scopes),
		CodeChallenge: req.CodeChallenge, CodeChallengeMethod: req.CodeChallengeMethod,
		Nonce: req.Nonce, SessionID: req.SessionID, ExpiresAt: l.now().Add(time.Minute),
	}
	if err := l.codes.CreateAuthorizationCode(ctx, code); err != nil {
		return nil, err
	}
	consentScopes := scopes
	if existingConsent != nil {
		// 客户端可能已缩权：先把已有授权裁剪到当前允许范围，再合并本次 scope，
		// 避免已移除的 scope 永久留在授权记录里。
		previous := l.filterAllowedScopes(l.normalizeScopes(existingConsent.Scope), allowed)
		consentScopes = l.mergeScopes(l.joinScopes(previous), scopes)
	}
	if err := l.consents.UpsertConsent(ctx, &model.OAuthConsent{
		SubjectType: req.SubjectType, SubjectID: req.SubjectID, ClientID: req.ClientID,
		Scope: l.joinScopes(consentScopes),
	}); err != nil {
		return nil, err
	}
	target, err := url.Parse(req.RedirectURI)
	if err != nil {
		return nil, ErrInvalidRedirectURI
	}
	query := target.Query()
	query.Set("code", rawCode)
	if req.State != "" {
		query.Set("state", req.State)
	}
	target.RawQuery = query.Encode()
	return &AuthorizeResult{RedirectURL: target.String(), Client: client, Scopes: scopes}, nil
}

// issueConsentToken 签发短时授权确认令牌，绑定客户端、主体、scope、回调和
// state；令牌在有效期内可重复确认同一组参数。
func (l *OAuthLogic) issueConsentToken(req AuthorizeRequest, scopes []string) (string, error) {
	claims := jwtlib.MapClaims{
		"iss":      consentTokenIssuer,
		"sub":      "consent",
		"aud":      req.ClientID,
		"iat":      l.now().Unix(),
		"exp":      l.now().Add(consentTokenTTL).Unix(),
		"cid":      req.ClientID,
		"typ":      req.SubjectType,
		"uid":      fmt.Sprint(req.SubjectID),
		"scope":    l.joinScopes(scopes),
		"redirect": req.RedirectURI,
		"state":    req.State,
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).
		SignedString([]byte(l.consentSecret))
}

// verifyConsentToken 校验授权确认令牌与服务端记录完全一致。
func (l *OAuthLogic) verifyConsentToken(raw string, req AuthorizeRequest, scopes []string) bool {
	if raw == "" {
		return false
	}
	parsed, err := jwtlib.Parse(raw, func(*jwtlib.Token) (any, error) {
		return []byte(l.consentSecret), nil
	}, jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}),
		jwtlib.WithExpirationRequired())
	if err != nil {
		return false
	}
	claims, ok := parsed.Claims.(jwtlib.MapClaims)
	if !ok {
		return false
	}
	if claims["iss"] != consentTokenIssuer || claims["cid"] != req.ClientID ||
		claims["typ"] != req.SubjectType || claims["uid"] != fmt.Sprint(req.SubjectID) ||
		claims["scope"] != l.joinScopes(scopes) || claims["redirect"] != req.RedirectURI {
		return false
	}
	state, _ := claims["state"].(string)
	return state == req.State
}

func (l *OAuthLogic) filterScopes(requested, allowed []string) ([]string, error) {
	set := make(map[string]struct{}, len(allowed))
	for _, scope := range allowed {
		set[scope] = struct{}{}
	}
	for _, scope := range requested {
		if _, ok := set[scope]; !ok {
			return nil, ErrInvalidScope
		}
	}
	return requested, nil
}

func (l *OAuthLogic) newToken() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("oauth: 生成授权码失败: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(sum[:]), nil
}

// normalizeScopes 去重并规范化 scope。
// filterAllowedScopes 按客户端当前允许的 scope 裁剪刷新请求的 scope。
// 客户端缩权后，旧 refresh token 不能继续换取已移除的 scope。
func (l *OAuthLogic) filterAllowedScopes(requested, allowed []string) []string {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, scope := range allowed {
		allowedSet[strings.TrimSpace(scope)] = struct{}{}
	}
	result := make([]string, 0, len(requested))
	seen := make(map[string]struct{}, len(requested))
	for _, scope := range requested {
		scope = strings.TrimSpace(scope)
		if scope == "" {
			continue
		}
		if _, ok := allowedSet[scope]; !ok {
			continue
		}
		if _, dup := seen[scope]; dup {
			continue
		}
		seen[scope] = struct{}{}
		result = append(result, scope)
	}
	return result
}

func (l *OAuthLogic) normalizeScopes(value string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0)
	for _, item := range strings.Fields(value) {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

// joinScopes 把 scope 列表拼成空格分隔字符串。
func (l *OAuthLogic) joinScopes(scopes []string) string { return strings.Join(scopes, " ") }

func (l *OAuthLogic) scopesCovered(existing string, requested []string) bool {
	covered := make(map[string]struct{})
	for _, scope := range strings.Fields(existing) {
		covered[scope] = struct{}{}
	}
	for _, scope := range requested {
		if _, ok := covered[scope]; !ok {
			return false
		}
	}
	return true
}

func (l *OAuthLogic) mergeScopes(existing string, requested []string) []string {
	merged := append([]string{}, strings.Fields(existing)...)
	seen := make(map[string]struct{}, len(merged))
	for _, scope := range merged {
		seen[scope] = struct{}{}
	}
	for _, scope := range requested {
		if _, ok := seen[scope]; ok {
			continue
		}
		seen[scope] = struct{}{}
		merged = append(merged, scope)
	}
	return merged
}

// TokenRequest 是 /oauth/token 的请求参数。
type TokenRequest struct {
	GrantType    string
	ClientID     string
	ClientSecret string
	Code         string
	RedirectURI  string
	CodeVerifier string
	RefreshToken string
}

// TokenResult 是 OAuth2 token 响应。
type TokenResult struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int64
	Scope        string
	IDToken      string
}

// authenticateClient 校验客户端状态和密钥。
func (l *OAuthLogic) authenticateClient(ctx context.Context, clientID, secret string) (*model.OAuthClient, error) {
	client, err := l.clients.GetClient(ctx, clientID)
	if err != nil || client.Status != model.StatusEnabled {
		return nil, ErrInvalidClient
	}
	if client.SecretHash != "" {
		matched, legacy := kit.MatchOAuthSecret(client.SecretHash, secret)
		if !matched {
			return nil, ErrInvalidClient
		}
		if legacy {
			// 旧版是单次 SHA-256 摘要，校验通过后静默升级为 bcrypt。
			if hashed, hashErr := kit.HashOAuthSecret(secret); hashErr == nil {
				_ = l.clients.UpdateClientSecret(ctx, client.ClientID, hashed)
			}
		}
	}
	return client, nil
}

// Exchange 处理 authorization_code 和 refresh_token。
func (l *OAuthLogic) Exchange(ctx context.Context, req TokenRequest) (*TokenResult, error) {
	client, err := l.authenticateClient(ctx, req.ClientID, req.ClientSecret)
	if err != nil {
		return nil, err
	}
	switch req.GrantType {
	case "authorization_code":
		return l.exchangeCode(ctx, client, req)
	case "refresh_token":
		return l.refresh(ctx, client, req)
	default:
		return nil, ErrInvalidGrantType
	}
}

func (l *OAuthLogic) exchangeCode(ctx context.Context, client *model.OAuthClient, req TokenRequest) (*TokenResult, error) {
	grants, err := l.clients.GetClientGrantTypes(ctx, client.ClientID)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(grants, "authorization_code") {
		return nil, ErrInvalidGrantType
	}
	codeHash := sha256.Sum256([]byte(req.Code))
	codeSum := hex.EncodeToString(codeHash[:])
	now := l.now()
	var result *TokenResult
	// 授权码消费与令牌签发放在同一事务：消费成功后令牌必须落库，任一步失败
	// 整体回滚，用户无需重新授权。
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		code, err := oauth.NewAuthorizationCodeRepository(tx).
			ConsumeAuthorizationCode(ctx, codeSum, now)
		if err != nil {
			if errors.Is(err, oauth.ErrCodeInvalid) {
				return oauth.ErrCodeInvalid
			}
			return err
		}
		if code.ClientID != client.ClientID || code.RedirectURI != req.RedirectURI {
			return oauth.ErrCodeInvalid
		}
		if code.CodeChallenge != "" {
			if code.CodeChallengeMethod != "S256" || req.CodeVerifier == "" {
				return ErrPKCERequired
			}
			sum := sha256.Sum256([]byte(req.CodeVerifier))
			actual := base64.RawURLEncoding.EncodeToString(sum[:])
			if subtle.ConstantTimeCompare([]byte(actual), []byte(code.CodeChallenge)) != 1 {
				return ErrPKCERequired
			}
		}
		active, err := l.subjectActive(ctx, code.SubjectType, code.SubjectID)
		if err != nil {
			return err
		}
		if !active {
			return oauth.ErrCodeInvalid
		}
		scopes := l.normalizeScopes(code.Scope)
		idToken, err := l.idToken(ctx, client.ClientID, code.SubjectType, code.SubjectID, scopes,
			code.Nonce, code.SessionID, code.CreatedAt.Unix())
		if err != nil {
			return err
		}
		result, err = l.issueTokens(ctx, tx, client.ClientID, code.SubjectType, code.SubjectID, scopes)
		if err != nil {
			return err
		}
		result.IDToken = idToken
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (l *OAuthLogic) refresh(ctx context.Context, client *model.OAuthClient, req TokenRequest) (*TokenResult, error) {
	grants, err := l.clients.GetClientGrantTypes(ctx, client.ClientID)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(grants, "refresh_token") {
		return nil, ErrInvalidGrantType
	}
	now := l.now()
	hash := sha256.Sum256([]byte(req.RefreshToken))
	tokenHash := hex.EncodeToString(hash[:])
	old, err := l.tokens.FindRefreshToken(ctx, tokenHash, now)
	if err != nil {
		if !errors.Is(err, oauth.ErrTokenInvalid) {
			return nil, err
		}
		// 已轮换/已撤销的刷新令牌再次出现说明可能发生重放。即使当前查询
		// 过滤掉了历史令牌，也要回查并吊销整条令牌族。
		l.revokeReplayedFamily(ctx, tokenHash, now)
		return nil, oauth.ErrTokenInvalid
	}
	if old.ClientID != client.ClientID {
		return nil, oauth.ErrTokenInvalid
	}
	active, err := l.subjectActive(ctx, old.SubjectType, old.SubjectID)
	if err != nil {
		return nil, err
	}
	if !active {
		// 主体已被禁用或删除：吊销整条刷新链，禁止继续续期。
		_ = l.tokens.RevokeFamily(ctx, old.FamilyID, now)
		return nil, oauth.ErrTokenInvalid
	}

	// 令牌族绝对过期：轮换不能突破首次签发时确定的截止时间。
	familyExpires := old.FamilyExpiresAt
	if familyExpires.IsZero() {
		familyExpires = old.CreatedAt.Add(oauthRefreshTTL)
	}
	if !now.Before(familyExpires) {
		_ = l.tokens.RevokeFamily(ctx, old.FamilyID, now)
		return nil, oauth.ErrTokenInvalid
	}

	// 客户端可能已经缩权：按当前允许的 scope 裁剪，不能沿用旧 refresh 的 scope。
	allowed, err := l.clients.GetClientScopes(ctx, client.ClientID)
	if err != nil {
		return nil, err
	}
	requested := make([]string, 0, len(old.Scopes))
	for _, item := range old.Scopes {
		requested = append(requested, item.Scope)
	}
	scopes := l.filterAllowedScopes(requested, allowed)
	if len(scopes) == 0 {
		return nil, ErrInvalidScope
	}

	// 先完成 id_token，再进入事务；避免 token 已提交后 id_token 失败留下半成品。
	idToken, err := l.idToken(ctx, old.ClientID, old.SubjectType, old.SubjectID, scopes, "", "", 0)
	if err != nil {
		return nil, err
	}
	nextRaw, nextHash, err := l.newToken()
	if err != nil {
		return nil, err
	}
	tokenExpires := now.Add(oauthRefreshTTL)
	if tokenExpires.After(familyExpires) {
		tokenExpires = familyExpires
	}
	next := &model.OAuthRefreshToken{
		TokenHash: nextHash, ClientID: old.ClientID, SubjectType: old.SubjectType,
		SubjectID: old.SubjectID, FamilyExpiresAt: familyExpires, ExpiresAt: tokenExpires,
	}
	var result *TokenResult
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tokens := oauth.NewTokenRepository(tx)
		if _, err := tokens.RotateRefreshToken(ctx, old.TokenHash, next, scopes, now); err != nil {
			return err
		}
		res, err := l.issueAccess(ctx, tokens, old.ClientID, old.SubjectType, old.SubjectID, scopes)
		if err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		// 业务错误统一映射为 invalid_grant；数据库等基础设施错误原样返回，
		// 避免把 5xx 误报成"刷新令牌无效"。
		if errors.Is(err, oauth.ErrTokenInvalid) || errors.Is(err, oauth.ErrTokenReplay) {
			return nil, oauth.ErrTokenInvalid
		}
		return nil, err
	}
	result.RefreshToken = nextRaw
	result.IDToken = idToken
	return result, nil
}

// revokeReplayedFamily 在发现旧刷新令牌重放时吊销其所属令牌族。
// 查不到对应令牌说明只是一次随机无效请求，不做任何处理。
func (l *OAuthLogic) revokeReplayedFamily(ctx context.Context, tokenHash string, now time.Time) {
	stale, err := l.tokens.FindRefreshTokenByHash(ctx, tokenHash)
	if err != nil || stale == nil {
		return
	}
	if stale.FamilyID != "" {
		_ = l.tokens.RevokeFamily(ctx, stale.FamilyID, now)
		return
	}
	_ = l.tokens.RevokeRefreshToken(ctx, tokenHash, now)
}

// issueTokens 在给定事务中写入刷新令牌与访问令牌，返回含明文令牌的结果。
// 调用方负责在同一事务中完成 id_token 等前置校验。
func (l *OAuthLogic) issueTokens(ctx context.Context, tx *gorm.DB, clientID, subjectType string, subjectID int64, scopes []string) (*TokenResult, error) {
	refreshRaw, refreshHash, err := l.newToken()
	if err != nil {
		return nil, err
	}
	now := l.now()
	familyExpires := now.Add(oauthRefreshTTL)
	refresh := &model.OAuthRefreshToken{
		TokenHash: refreshHash, ClientID: clientID, SubjectType: subjectType,
		SubjectID: subjectID, FamilyID: refreshHash,
		FamilyExpiresAt: familyExpires, ExpiresAt: familyExpires,
	}
	tokens := oauth.NewTokenRepository(tx)
	if err := tokens.CreateRefreshToken(ctx, refresh, scopes); err != nil {
		return nil, err
	}
	result, err := l.issueAccess(ctx, tokens, clientID, subjectType, subjectID, scopes)
	if err != nil {
		return nil, err
	}
	result.RefreshToken = refreshRaw
	return result, nil
}

func (l *OAuthLogic) issueAccess(ctx context.Context, tokens *oauth.TokenRepository, clientID, subjectType string, subjectID int64, scopes []string) (*TokenResult, error) {
	raw, hash, err := l.newToken()
	if err != nil {
		return nil, err
	}
	token := &model.OAuthAccessToken{
		TokenHash: hash, ClientID: clientID, SubjectType: subjectType,
		SubjectID: subjectID, ExpiresAt: l.now().Add(time.Hour),
	}
	if err := tokens.CreateAccessToken(ctx, token, scopes); err != nil {
		return nil, err
	}
	return &TokenResult{
		AccessToken: raw, TokenType: "Bearer", ExpiresIn: 3600,
		Scope: strings.Join(scopes, " "),
	}, nil
}

// ValidateLogout 校验 OIDC 登出回跳地址。
func (l *OAuthLogic) ValidateLogout(ctx context.Context, clientID, redirectURI string) error {
	client, err := l.clients.GetClient(ctx, clientID)
	if err != nil || client.Status != model.StatusEnabled {
		return ErrInvalidClient
	}
	if redirectURI == "" {
		return nil
	}
	redirects, err := l.clients.GetClientRedirectURIs(ctx, clientID)
	if err != nil {
		return err
	}
	if !slices.Contains(redirects, redirectURI) {
		return ErrInvalidRedirectURI
	}
	return nil
}

// IntrospectResult 是 OAuth2 token introspection 响应。
type IntrospectResult struct {
	Active    bool   `json:"active"`
	ClientID  string `json:"client_id,omitempty"`
	Subject   string `json:"sub,omitempty"`
	Scope     string `json:"scope,omitempty"`
	TokenType string `json:"token_type,omitempty"`
	Exp       int64  `json:"exp,omitempty"`
	Iat       int64  `json:"iat,omitempty"`
}

// Introspect 校验客户端并返回令牌状态。
func (l *OAuthLogic) Introspect(ctx context.Context, rawToken, clientID, clientSecret string) (*IntrospectResult, error) {
	client, err := l.authenticateClient(ctx, clientID, clientSecret)
	if err != nil {
		return nil, err
	}
	// introspect 会泄露令牌是否存在、主体与 scope，只允许持有 secret 的
	// 机密客户端调用；公共客户端只能通过 /oauth/revoke 撤销自己的令牌。
	if client.SecretHash == "" {
		return nil, ErrInvalidClient
	}
	hash := sha256.Sum256([]byte(rawToken))
	sum := hex.EncodeToString(hash[:])
	if token, err := l.tokens.FindAccessToken(ctx, sum, l.now()); err == nil && token.ClientID == client.ClientID {
		active, statusErr := l.subjectActive(ctx, token.SubjectType, token.SubjectID)
		if statusErr != nil {
			return nil, statusErr
		}
		if !active {
			return &IntrospectResult{Active: false}, nil
		}
		scopes := make([]string, 0, len(token.Scopes))
		for _, item := range token.Scopes {
			scopes = append(scopes, item.Scope)
		}
		return &IntrospectResult{
			Active: true, ClientID: token.ClientID, Subject: token.SubjectType + ":" + fmt.Sprint(token.SubjectID),
			Scope: strings.Join(scopes, " "), TokenType: "Bearer",
			Exp: token.ExpiresAt.Unix(), Iat: token.CreatedAt.Unix(),
		}, nil
	}
	if token, err := l.tokens.FindRefreshToken(ctx, sum, l.now()); err == nil && token.ClientID == client.ClientID {
		active, statusErr := l.subjectActive(ctx, token.SubjectType, token.SubjectID)
		if statusErr != nil {
			return nil, statusErr
		}
		if !active {
			return &IntrospectResult{Active: false}, nil
		}
		scopes := make([]string, 0, len(token.Scopes))
		for _, item := range token.Scopes {
			scopes = append(scopes, item.Scope)
		}
		return &IntrospectResult{
			Active: true, ClientID: token.ClientID, Subject: token.SubjectType + ":" + fmt.Sprint(token.SubjectID),
			Scope: strings.Join(scopes, " "), TokenType: "refresh_token",
			Exp: token.ExpiresAt.Unix(), Iat: token.CreatedAt.Unix(),
		}, nil
	}
	return &IntrospectResult{Active: false}, nil
}

// idToken 在 openid scope 下签发 OIDC id_token。
func (l *OAuthLogic) idToken(ctx context.Context, clientID, subjectType string, subjectID int64, scopes []string, nonce, sessionID string, authTime int64) (string, error) {
	if !slices.Contains(scopes, "openid") {
		return "", nil
	}
	active, err := l.subjectActive(ctx, subjectType, subjectID)
	if err != nil {
		return "", err
	}
	if !active {
		return "", oauth.ErrTokenInvalid
	}
	if l.signer == nil {
		return "", ErrOIDCUnavailable
	}
	claims := map[string]any{
		"iss": l.signer.Issuer(), "sub": subjectType + ":" + fmt.Sprint(subjectID),
		"aud": clientID, "iat": l.now().Unix(), "exp": l.now().Add(time.Hour).Unix(),
	}
	if nonce != "" {
		claims["nonce"] = nonce
	}
	if sessionID != "" {
		claims["sid"] = sessionID
	}
	if authTime > 0 {
		claims["auth_time"] = authTime
	}
	var username, nickname, email, phone string
	switch subjectType {
	case model.OAuthSubjectAccount:
		var account model.Account
		if err := l.db.WithContext(ctx).Select("id", "username", "nickname", "email").First(&account, subjectID).Error; err != nil {
			return "", oauth.ErrTokenInvalid
		}
		username, nickname, email = account.Username, account.Nickname, account.Email
	case model.OAuthSubjectUser:
		var user model.User
		if err := l.db.WithContext(ctx).Select("id", "username", "nickname", "email", "phone").First(&user, subjectID).Error; err != nil {
			return "", oauth.ErrTokenInvalid
		}
		username, nickname, email, phone = user.Username, user.Nickname, user.Email, user.Phone
	default:
		return "", oauth.ErrTokenInvalid
	}
	for _, claim := range permission.OAuthClaimsFor(subjectType, scopes) {
		switch claim.Source {
		case permission.OAuthClaimSourceUsername:
			claims[claim.Claim] = username
		case permission.OAuthClaimSourceNickname:
			claims[claim.Claim] = nickname
		case permission.OAuthClaimSourceEmail:
			claims[claim.Claim] = email
		case permission.OAuthClaimSourcePhone:
			claims[claim.Claim] = phone
		}
	}
	return l.signer.Sign(claims)
}

// UserInfo 是 OAuth2 userinfo 返回。
type UserInfo struct {
	Subject  string
	Username string
	Nickname string
	Email    string
	Phone    string
}

// UserInfo 根据访问令牌返回主体信息。
func (l *OAuthLogic) UserInfo(ctx context.Context, rawToken string) (*UserInfo, error) {
	hash := sha256.Sum256([]byte(rawToken))
	token, err := l.tokens.FindAccessToken(ctx, hex.EncodeToString(hash[:]), l.now())
	if err != nil {
		return nil, oauth.ErrTokenInvalid
	}
	active, err := l.subjectActive(ctx, token.SubjectType, token.SubjectID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, oauth.ErrTokenInvalid
	}
	info := &UserInfo{Subject: token.SubjectType + ":" + fmt.Sprint(token.SubjectID)}
	scopeValues := make([]string, 0, len(token.Scopes))
	for _, item := range token.Scopes {
		scopeValues = append(scopeValues, item.Scope)
	}
	var username, nickname, email, phone string
	switch token.SubjectType {
	case model.OAuthSubjectAccount:
		var account model.Account
		if err := l.db.WithContext(ctx).Select("id", "username", "nickname", "email").First(&account, token.SubjectID).Error; err != nil {
			return nil, oauth.ErrTokenInvalid
		}
		username, nickname, email = account.Username, account.Nickname, account.Email
	case model.OAuthSubjectUser:
		var user model.User
		if err := l.db.WithContext(ctx).Select("id", "username", "nickname", "email", "phone").First(&user, token.SubjectID).Error; err != nil {
			return nil, oauth.ErrTokenInvalid
		}
		username, nickname, email, phone = user.Username, user.Nickname, user.Email, user.Phone
	default:
		return nil, oauth.ErrTokenInvalid
	}
	for _, claim := range permission.OAuthClaimsFor(token.SubjectType, scopeValues) {
		switch claim.Claim {
		case "preferred_username":
			info.Username = username
		case "name":
			info.Nickname = nickname
		case "email":
			info.Email = email
		case "phone_number":
			info.Phone = phone
		}
	}
	return info, nil
}

// Revoke 撤销属于指定客户端的访问令牌或刷新令牌。
func (l *OAuthLogic) Revoke(ctx context.Context, rawToken, clientID, clientSecret string) error {
	client, err := l.authenticateClient(ctx, clientID, clientSecret)
	if err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(rawToken))
	sum := hex.EncodeToString(hash[:])
	now := l.now()
	var access model.OAuthAccessToken
	if err := l.db.WithContext(ctx).Where("token_hash = ?", sum).First(&access).Error; err == nil {
		if access.ClientID != client.ClientID {
			return ErrInvalidClient
		}
		return l.tokens.RevokeAccessToken(ctx, sum, now)
	}
	var refresh model.OAuthRefreshToken
	if err := l.db.WithContext(ctx).Where("token_hash = ?", sum).First(&refresh).Error; err == nil {
		if refresh.ClientID != client.ClientID {
			return ErrInvalidClient
		}
		return l.tokens.RevokeRefreshToken(ctx, sum, now)
	}
	return nil
}

// RevokeSubjectTokens 撤销主体的全部 OAuth 访问令牌与刷新令牌（所有客户端）。
// 供禁用账号、重置密码、删除账号等安全事件调用。
func (l *OAuthLogic) RevokeSubjectTokens(ctx context.Context, subjectType string, subjectID int64) error {
	return l.tokens.RevokeSubjectTokens(ctx, subjectType, subjectID, l.now())
}

// subjectActive 报告 OAuth 主体是否存在且处于启用状态。
func (l *OAuthLogic) subjectActive(ctx context.Context, subjectType string, subjectID int64) (bool, error) {
	var count int64
	var err error
	switch subjectType {
	case model.OAuthSubjectAccount:
		err = l.db.WithContext(ctx).Model(&model.Account{}).
			Where("id = ? AND status = ?", subjectID, model.StatusEnabled).Count(&count).Error
	case model.OAuthSubjectUser:
		err = l.db.WithContext(ctx).Model(&model.User{}).
			Where("id = ? AND status = ?", subjectID, model.StatusEnabled).Count(&count).Error
	default:
		return false, ErrInvalidSubject
	}
	if err != nil {
		return false, fmt.Errorf("oauth: 查询主体状态失败: %w", err)
	}
	return count > 0, nil
}
