package admin

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/oidc"
	"chihqiang/ten-admin/core/permission"
	oauthrepo "chihqiang/ten-admin/core/repository/oauth"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var oauthClientIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,64}$`)

var (
	// ErrOAuthClientNotFound 表示 OAuth 客户端不存在。
	ErrOAuthClientNotFound = rest.NewStatusError(http.StatusNotFound, "OAuth 客户端不存在")
	// ErrOAuthClientInvalid 表示客户端参数不合法。
	ErrOAuthClientInvalid = rest.NewStatusError(http.StatusBadRequest, "OAuth 客户端参数不合法")
	// ErrOAuthClientIDExists 表示 client_id 已存在。
	ErrOAuthClientIDExists = rest.NewStatusError(http.StatusConflict, "client_id 已存在")
	// ErrOAuthClientOIDCDisabled 表示未启用 OIDC 时配置了 openid scope。
	ErrOAuthClientOIDCDisabled = rest.NewStatusError(http.StatusBadRequest, "OIDC 未启用，不能配置 openid scope")
)

// OAuthClientView 是后台客户端视图。
type OAuthClientView struct {
	ClientID     string   `json:"clientId"`
	Name         string   `json:"name"`
	SecretSet    bool     `json:"secretSet"`
	RedirectURIs []string `json:"redirectUris"`
	Scopes       []string `json:"scopes"`
	GrantTypes   []string `json:"grantTypes"`
	SubjectTypes []string `json:"subjectTypes"`
	PKCERequired bool     `json:"pkceRequired"`
	Status       int8     `json:"status"`
	ConsentCount int64    `json:"consentCount"`
	AccessCount  int64    `json:"accessCount"`
	RefreshCount int64    `json:"refreshCount"`
	LastAuthAt   string   `json:"lastAuthAt"`
	CreatedAt    string   `json:"createdAt"`
	UpdatedAt    string   `json:"updatedAt"`
}

// OAuthClientRequest 是创建/更新客户端请求。
type OAuthClientRequest struct {
	ClientID     string   `json:"clientId"`
	Name         string   `json:"name"`
	RedirectURIs []string `json:"redirectUris"`
	Scopes       []string `json:"scopes"`
	GrantTypes   []string `json:"grantTypes"`
	SubjectTypes []string `json:"subjectTypes"`
	PKCERequired bool     `json:"pkceRequired"`
	Status       int8     `json:"status"`
}

// OAuthClientLogic 处理后台 OAuth 客户端管理。
type OAuthClientLogic struct {
	db      *gorm.DB
	clients *oauthrepo.ClientRepository
	oidc    *oidc.Signer
}

// NewOAuthClientLogic 创建 OAuth 客户端管理逻辑。
func NewOAuthClientLogic(core *svc.ServiceContext) *OAuthClientLogic {
	return &OAuthClientLogic{db: core.DB, clients: oauthrepo.NewClientRepository(core.DB), oidc: core.OIDCSigner}
}

// ListOAuthClients 分页返回客户端，并按页批量补齐关联与计数。
func (l *OAuthClientLogic) ListOAuthClients(ctx context.Context, page, size int) (*httpx.PageResult[OAuthClientView], error) {
	page, size = httpx.NormalizePage(page, size, 20)
	var total int64
	if err := l.db.WithContext(ctx).Model(&model.OAuthClient{}).Count(&total).Error; err != nil {
		return nil, err
	}
	var clients []model.OAuthClient
	if err := l.db.WithContext(ctx).Order("id DESC").
		Offset((page - 1) * size).Limit(size).Find(&clients).Error; err != nil {
		return nil, err
	}
	views, err := l.views(ctx, clients)
	if err != nil {
		return nil, err
	}
	return &httpx.PageResult[OAuthClientView]{List: views, Page: page, Size: size, Total: total}, nil
}

// CreateOAuthClient 创建客户端，返回一次性的 client_secret。
func (l *OAuthClientLogic) CreateOAuthClient(ctx context.Context, req *OAuthClientRequest) (*OAuthClientView, string, error) {
	if err := l.validateOAuthClient(req, true); err != nil {
		return nil, "", err
	}
	if _, err := l.clients.GetClient(ctx, req.ClientID); err == nil {
		return nil, "", ErrOAuthClientIDExists
	} else if err != oauthrepo.ErrClientNotFound {
		return nil, "", err
	}
	secret, err := l.newOAuthSecret()
	if err != nil {
		return nil, "", err
	}
	secretHash, err := kit.HashOAuthSecret(secret)
	if err != nil {
		return nil, "", err
	}
	client := &model.OAuthClient{
		ClientID: strings.TrimSpace(req.ClientID), Name: strings.TrimSpace(req.Name),
		SecretHash: secretHash, SubjectTypes: strings.Join(req.SubjectTypes, " "),
		PKCERequired: req.PKCERequired, Status: req.Status,
	}
	if err := l.clients.CreateClient(ctx, client, req.RedirectURIs, req.GrantTypes, req.Scopes); err != nil {
		return nil, "", err
	}
	view, err := l.view(ctx, client)
	if err != nil {
		return nil, "", err
	}
	return view, secret, nil
}

// UpdateOAuthClient 更新客户端配置。
func (l *OAuthClientLogic) UpdateOAuthClient(ctx context.Context, req *OAuthClientRequest) (*OAuthClientView, error) {
	if err := l.validateOAuthClient(req, false); err != nil {
		return nil, err
	}
	client, err := l.clients.GetClient(ctx, req.ClientID)
	if err != nil {
		return nil, ErrOAuthClientNotFound
	}
	client.Name, client.SubjectTypes = strings.TrimSpace(req.Name), strings.Join(req.SubjectTypes, " ")
	// 没有 secret 的公共客户端必须开启 PKCE，后台开关不能关闭该约束。
	if client.SecretHash == "" {
		req.PKCERequired = true
	}
	client.PKCERequired, client.Status = req.PKCERequired, req.Status
	if err := l.clients.UpdateClient(ctx, client, req.RedirectURIs, req.GrantTypes, req.Scopes); err != nil {
		return nil, err
	}
	return l.view(ctx, client)
}

// DeleteOAuthClient 删除客户端并清理授权、授权码和令牌。
func (l *OAuthClientLogic) DeleteOAuthClient(ctx context.Context, clientID string) error {
	return l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var client model.OAuthClient
		if err := tx.Where("client_id = ?", clientID).First(&client).Error; err != nil {
			return ErrOAuthClientNotFound
		}
		now := time.Now()
		if err := tx.Model(&model.OAuthAccessToken{}).
			Where("client_id = ? AND revoked_at IS NULL", clientID).Update("revoked_at", now).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.OAuthRefreshToken{}).
			Where("client_id = ? AND revoked_at IS NULL", clientID).Update("revoked_at", now).Error; err != nil {
			return err
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthConsent{}).Error; err != nil {
			return err
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthAuthorizationCode{}).Error; err != nil {
			return err
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthClientScope{}).Error; err != nil {
			return err
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthClientRedirectURI{}).Error; err != nil {
			return err
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthClientGrantType{}).Error; err != nil {
			return err
		}
		return tx.Delete(&client).Error
	})
}

// RotateOAuthSecret 重新生成 client_secret，返回一次性的新 secret。
func (l *OAuthClientLogic) RotateOAuthSecret(ctx context.Context, clientID string) (string, error) {
	client, err := l.clients.GetClient(ctx, clientID)
	if err != nil {
		return "", ErrOAuthClientNotFound
	}
	secret, err := l.newOAuthSecret()
	if err != nil {
		return "", err
	}
	secretHash, err := kit.HashOAuthSecret(secret)
	if err != nil {
		return "", err
	}
	client.SecretHash = secretHash
	if err := l.clients.UpdateClientSecret(ctx, clientID, client.SecretHash); err != nil {
		return "", err
	}
	return secret, nil
}

func (l *OAuthClientLogic) view(ctx context.Context, client *model.OAuthClient) (*OAuthClientView, error) {
	views, err := l.views(ctx, []model.OAuthClient{*client})
	if err != nil {
		return nil, err
	}
	if len(views) == 0 {
		return nil, ErrOAuthClientNotFound
	}
	return &views[0], nil
}

// views 按客户端 ID 批量补齐回调地址、scope、grant_type、计数和最近授权时间，
// 避免列表接口逐客户端查询。
func (l *OAuthClientLogic) views(ctx context.Context, clients []model.OAuthClient) ([]OAuthClientView, error) {
	if len(clients) == 0 {
		return []OAuthClientView{}, nil
	}
	ids := make([]string, 0, len(clients))
	for _, client := range clients {
		ids = append(ids, client.ClientID)
	}

	var redirects []model.OAuthClientRedirectURI
	if err := l.db.WithContext(ctx).Where("client_id IN ?", ids).
		Order("redirect_uri ASC").Find(&redirects).Error; err != nil {
		return nil, err
	}
	var scopes []model.OAuthClientScope
	if err := l.db.WithContext(ctx).Where("client_id IN ?", ids).
		Order("scope ASC").Find(&scopes).Error; err != nil {
		return nil, err
	}
	var grants []model.OAuthClientGrantType
	if err := l.db.WithContext(ctx).Where("client_id IN ?", ids).
		Order("grant_type ASC").Find(&grants).Error; err != nil {
		return nil, err
	}

	type countRow struct {
		ClientID string `gorm:"column:client_id"`
		Count    int64  `gorm:"column:count"`
	}
	var consentRows []countRow
	if err := l.db.WithContext(ctx).Model(&model.OAuthConsent{}).
		Select("client_id, COUNT(*) AS count").Where("client_id IN ?", ids).
		Group("client_id").Scan(&consentRows).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	var accessRows []countRow
	if err := l.db.WithContext(ctx).Model(&model.OAuthAccessToken{}).
		Select("client_id, COUNT(*) AS count").
		Where("client_id IN ? AND revoked_at IS NULL AND expires_at > ?", ids, now).
		Group("client_id").Scan(&accessRows).Error; err != nil {
		return nil, err
	}
	var refreshRows []countRow
	if err := l.db.WithContext(ctx).Model(&model.OAuthRefreshToken{}).
		Select("client_id, COUNT(*) AS count").
		Where("client_id IN ? AND revoked_at IS NULL AND rotated_at IS NULL AND expires_at > ?", ids, now).
		Group("client_id").Scan(&refreshRows).Error; err != nil {
		return nil, err
	}
	type lastAuthRow struct {
		ClientID string    `gorm:"column:client_id"`
		LastAuth time.Time `gorm:"column:last_auth"`
	}
	var lastAuthRows []lastAuthRow
	// 直接读取 created_at 列以保留其 DATETIME 类型；SQLite 对 MAX(datetime)
	// 聚合结果按文本返回，扫描到 time.Time 会失败。
	latestConsents := l.db.WithContext(ctx).Model(&model.OAuthConsent{}).
		Select("client_id, MAX(created_at) AS max_created_at").
		Where("client_id IN ?", ids).Group("client_id")
	if err := l.db.WithContext(ctx).Table(model.TableOAuthConsents+" AS c").
		Select("c.client_id, c.created_at AS last_auth").
		Joins("JOIN (?) AS m ON c.client_id = m.client_id AND c.created_at = m.max_created_at", latestConsents).
		Where("c.client_id IN ?", ids).
		Scan(&lastAuthRows).Error; err != nil {
		return nil, err
	}

	redirectMap := make(map[string][]string, len(clients))
	for _, row := range redirects {
		redirectMap[row.ClientID] = append(redirectMap[row.ClientID], row.RedirectURI)
	}
	scopeMap := make(map[string][]string, len(clients))
	for _, row := range scopes {
		scopeMap[row.ClientID] = append(scopeMap[row.ClientID], row.Scope)
	}
	grantMap := make(map[string][]string, len(clients))
	for _, row := range grants {
		grantMap[row.ClientID] = append(grantMap[row.ClientID], row.GrantType)
	}
	consentCount := make(map[string]int64, len(consentRows))
	for _, row := range consentRows {
		consentCount[row.ClientID] = row.Count
	}
	accessCount := make(map[string]int64, len(accessRows))
	for _, row := range accessRows {
		accessCount[row.ClientID] = row.Count
	}
	refreshCount := make(map[string]int64, len(refreshRows))
	for _, row := range refreshRows {
		refreshCount[row.ClientID] = row.Count
	}
	lastAuth := make(map[string]time.Time, len(lastAuthRows))
	for _, row := range lastAuthRows {
		lastAuth[row.ClientID] = row.LastAuth
	}

	result := make([]OAuthClientView, 0, len(clients))
	for _, client := range clients {
		lastAuthAt := ""
		if value, ok := lastAuth[client.ClientID]; ok && !value.IsZero() {
			lastAuthAt = value.Format("2006-01-02 15:04:05")
		}
		result = append(result, OAuthClientView{
			ClientID: client.ClientID, Name: client.Name, SecretSet: client.SecretHash != "",
			RedirectURIs: redirectMap[client.ClientID], Scopes: scopeMap[client.ClientID],
			GrantTypes: grantMap[client.ClientID], SubjectTypes: strings.Fields(client.SubjectTypes),
			PKCERequired: client.PKCERequired, Status: client.Status,
			ConsentCount: consentCount[client.ClientID], AccessCount: accessCount[client.ClientID],
			RefreshCount: refreshCount[client.ClientID], LastAuthAt: lastAuthAt,
			CreatedAt: client.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: client.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return result, nil
}

// OAuthClientOptions 是客户端配置可选项。
type OAuthClientOptions struct {
	SubjectTypes []string `json:"subjectTypes"`
	GrantTypes   []string `json:"grantTypes"`
	Scopes       []string `json:"scopes"`
}

// Options 返回指定主体的客户端配置可选项。
func (l *OAuthClientLogic) Options(subjectType string) *OAuthClientOptions {
	if subjectType != model.OAuthSubjectAccount && subjectType != model.OAuthSubjectUser {
		subjectType = model.OAuthSubjectAccount
	}
	scopes := permission.OAuthScopesForSubject(subjectType)
	if l.oidc == nil {
		filtered := make([]string, 0, len(scopes))
		for _, scope := range scopes {
			if scope != permission.OAuthScopeOpenID {
				filtered = append(filtered, scope)
			}
		}
		scopes = filtered
	}
	return &OAuthClientOptions{
		SubjectTypes: []string{model.OAuthSubjectAccount, model.OAuthSubjectUser},
		GrantTypes:   []string{"authorization_code", "refresh_token"},
		Scopes:       scopes,
	}
}

func (l *OAuthClientLogic) validateOAuthClient(req *OAuthClientRequest, creating bool) error {
	req.ClientID, req.Name = strings.TrimSpace(req.ClientID), strings.TrimSpace(req.Name)
	if creating && !oauthClientIDPattern.MatchString(req.ClientID) {
		return ErrOAuthClientInvalid
	}
	if req.Name == "" || len(req.Name) > 128 || len(req.RedirectURIs) == 0 || len(req.Scopes) == 0 || len(req.GrantTypes) == 0 || len(req.SubjectTypes) == 0 {
		return ErrOAuthClientInvalid
	}
	for _, redirect := range req.RedirectURIs {
		parsed, err := url.Parse(strings.TrimSpace(redirect))
		if err != nil || parsed.Fragment != "" || parsed.Host == "" ||
			(parsed.Scheme != "https" && !(parsed.Scheme == "http" && parsed.Hostname() == "localhost")) {
			return ErrOAuthClientInvalid
		}
	}
	for _, scope := range req.Scopes {
		scope = strings.TrimSpace(scope)
		if !permission.OAuthScopeAllowed(req.SubjectTypes, scope) {
			return ErrOAuthClientInvalid
		}
		if scope == permission.OAuthScopeOpenID && l.oidc == nil {
			return ErrOAuthClientOIDCDisabled
		}
	}
	for _, grant := range req.GrantTypes {
		if grant != "authorization_code" && grant != "refresh_token" {
			return ErrOAuthClientInvalid
		}
	}
	for _, subject := range req.SubjectTypes {
		if subject != model.OAuthSubjectUser && subject != model.OAuthSubjectAccount {
			return ErrOAuthClientInvalid
		}
	}
	return nil
}

func (l *OAuthClientLogic) newOAuthSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("oauth: 生成客户端密钥失败: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
