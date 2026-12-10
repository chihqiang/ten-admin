package admin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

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

// ListOAuthClients 返回全部客户端。
func (l *OAuthClientLogic) ListOAuthClients(ctx context.Context) ([]OAuthClientView, error) {
	clients, err := l.clients.ListClients(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]OAuthClientView, 0, len(clients))
	for _, client := range clients {
		view, err := l.view(ctx, &client)
		if err != nil {
			return nil, err
		}
		result = append(result, *view)
	}
	return result, nil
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
	sum := sha256.Sum256([]byte(secret))
	client := &model.OAuthClient{
		ClientID: strings.TrimSpace(req.ClientID), Name: strings.TrimSpace(req.Name),
		SecretHash: hex.EncodeToString(sum[:]), SubjectTypes: strings.Join(req.SubjectTypes, " "),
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
	sum := sha256.Sum256([]byte(secret))
	client.SecretHash = hex.EncodeToString(sum[:])
	if err := l.clients.UpdateClientSecret(ctx, clientID, client.SecretHash); err != nil {
		return "", err
	}
	return secret, nil
}

func (l *OAuthClientLogic) view(ctx context.Context, client *model.OAuthClient) (*OAuthClientView, error) {
	redirects, err := l.clients.GetClientRedirectURIs(ctx, client.ClientID)
	if err != nil {
		return nil, err
	}
	scopes, err := l.clients.GetClientScopes(ctx, client.ClientID)
	if err != nil {
		return nil, err
	}
	grants, err := l.clients.GetClientGrantTypes(ctx, client.ClientID)
	if err != nil {
		return nil, err
	}
	var consentCount, accessCount, refreshCount int64
	now := time.Now()
	_ = l.db.Model(&model.OAuthConsent{}).Where("client_id = ?", client.ClientID).Count(&consentCount).Error
	_ = l.db.Model(&model.OAuthAccessToken{}).
		Where("client_id = ? AND revoked_at IS NULL AND expires_at > ?", client.ClientID, now).Count(&accessCount).Error
	_ = l.db.Model(&model.OAuthRefreshToken{}).
		Where("client_id = ? AND revoked_at IS NULL AND rotated_at IS NULL AND expires_at > ?", client.ClientID, now).Count(&refreshCount).Error
	lastAuthAt := ""
	var lastConsent model.OAuthConsent
	if err := l.db.Where("client_id = ?", client.ClientID).Order("id DESC").First(&lastConsent).Error; err == nil {
		lastAuthAt = lastConsent.CreatedAt.Format("2006-01-02 15:04:05")
	}
	return &OAuthClientView{
		ClientID: client.ClientID, Name: client.Name, SecretSet: client.SecretHash != "",
		RedirectURIs: redirects, Scopes: scopes, GrantTypes: grants,
		SubjectTypes: strings.Fields(client.SubjectTypes), PKCERequired: client.PKCERequired,
		Status: client.Status, ConsentCount: consentCount, AccessCount: accessCount,
		RefreshCount: refreshCount, LastAuthAt: lastAuthAt,
		CreatedAt: client.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: client.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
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
	return &OAuthClientOptions{
		SubjectTypes: []string{model.OAuthSubjectAccount, model.OAuthSubjectUser},
		GrantTypes:   []string{"authorization_code", "refresh_token"},
		Scopes:       permission.OAuthScopesForSubject(subjectType),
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
		if !permission.OAuthScopeAllowed(req.SubjectTypes, strings.TrimSpace(scope)) {
			return ErrOAuthClientInvalid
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
