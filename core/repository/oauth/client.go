package oauth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// ClientRepository 负责OAuth 客户端持久化。
type ClientRepository struct {
	db *gorm.DB
}

// NewClientRepository 创建OAuth 客户端仓储。
func NewClientRepository(database *gorm.DB) *ClientRepository {
	return &ClientRepository{db: database}
}

// CreateClient 创建 OAuth 客户端及其允许的 scope。
func (r *ClientRepository) CreateClient(ctx context.Context, client *model.OAuthClient, redirectURIs, grantTypes, scopes []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		redirectRows := make([]model.OAuthClientRedirectURI, 0, len(redirectURIs))
		seenRedirect := make(map[string]struct{}, len(redirectURIs))
		for _, uri := range redirectURIs {
			uri = strings.TrimSpace(uri)
			if uri == "" {
				continue
			}
			if _, ok := seenRedirect[uri]; ok {
				continue
			}
			seenRedirect[uri] = struct{}{}
			redirectRows = append(redirectRows, model.OAuthClientRedirectURI{ClientID: client.ClientID, RedirectURI: uri})
		}
		grantRows := make([]model.OAuthClientGrantType, 0, len(grantTypes))
		seenGrant := make(map[string]struct{}, len(grantTypes))
		for _, grantType := range grantTypes {
			grantType = strings.TrimSpace(grantType)
			if grantType == "" {
				continue
			}
			if _, ok := seenGrant[grantType]; ok {
				continue
			}
			seenGrant[grantType] = struct{}{}
			grantRows = append(grantRows, model.OAuthClientGrantType{ClientID: client.ClientID, GrantType: grantType})
		}
		rows := make([]model.OAuthClientScope, 0, len(scopes))
		seen := make(map[string]struct{}, len(scopes))
		for _, scope := range scopes {
			scope = strings.TrimSpace(scope)
			if scope == "" {
				continue
			}
			if _, ok := seen[scope]; ok {
				continue
			}
			seen[scope] = struct{}{}
			rows = append(rows, model.OAuthClientScope{ClientID: client.ClientID, Scope: scope})
		}
		client.RedirectURIs = redirectRows
		client.GrantTypes = grantRows
		client.Scopes = rows
		if err := tx.Omit("RedirectURIs", "GrantTypes", "Scopes").Create(client).Error; err != nil {
			return fmt.Errorf("oauth: 创建客户端失败: %w", err)
		}
		if err := tx.Model(client).Association("RedirectURIs").Replace(redirectRows); err != nil {
			return fmt.Errorf("oauth: 保存客户端回调地址失败: %w", err)
		}
		if err := tx.Model(client).Association("GrantTypes").Replace(grantRows); err != nil {
			return fmt.Errorf("oauth: 保存客户端 grant_type 失败: %w", err)
		}
		if err := tx.Model(client).Association("Scopes").Replace(rows); err != nil {
			return fmt.Errorf("oauth: 保存客户端 scope 失败: %w", err)
		}
		return nil
	})
}

// GetClientRedirectURIs 返回客户端允许的回调地址。
func (r *ClientRepository) GetClientRedirectURIs(ctx context.Context, clientID string) ([]string, error) {
	var uris []string
	if err := r.db.WithContext(ctx).Model(&model.OAuthClientRedirectURI{}).
		Where("client_id = ?", clientID).Order("redirect_uri ASC").Pluck("redirect_uri", &uris).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询客户端回调地址失败: %w", err)
	}
	return uris, nil
}

// GetClientGrantTypes 返回客户端允许的 grant_type。
func (r *ClientRepository) GetClientGrantTypes(ctx context.Context, clientID string) ([]string, error) {
	var grants []string
	if err := r.db.WithContext(ctx).Model(&model.OAuthClientGrantType{}).
		Where("client_id = ?", clientID).Order("grant_type ASC").Pluck("grant_type", &grants).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询客户端 grant_type 失败: %w", err)
	}
	return grants, nil
}

// GetClientScopes 返回客户端允许的 scope。
func (r *ClientRepository) GetClientScopes(ctx context.Context, clientID string) ([]string, error) {
	var scopes []string
	if err := r.db.WithContext(ctx).Model(&model.OAuthClientScope{}).
		Where("client_id = ?", clientID).Order("scope ASC").Pluck("scope", &scopes).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询客户端 scope 失败: %w", err)
	}
	return scopes, nil
}

// GetClient 按 client_id 查询客户端。
func (r *ClientRepository) GetClient(ctx context.Context, clientID string) (*model.OAuthClient, error) {
	var client model.OAuthClient
	if err := r.db.WithContext(ctx).Where("client_id = ?", clientID).First(&client).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClientNotFound
		}
		return nil, fmt.Errorf("oauth: 查询客户端失败: %w", err)
	}
	return &client, nil
}

// ListClients 返回全部 OAuth 客户端。
func (r *ClientRepository) ListClients(ctx context.Context) ([]model.OAuthClient, error) {
	var clients []model.OAuthClient
	if err := r.db.WithContext(ctx).Order("id DESC").Find(&clients).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询客户端列表失败: %w", err)
	}
	return clients, nil
}

// UpdateClient 更新 OAuth 客户端及其允许的 scope。
func (r *ClientRepository) UpdateClient(ctx context.Context, client *model.OAuthClient, redirectURIs, grantTypes, scopes []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.OAuthClient{}).Where("client_id = ?", client.ClientID).
			Updates(map[string]any{
				"name": client.Name, "subject_types": client.SubjectTypes,
				"pkce_required": client.PKCERequired, "status": client.Status,
			})
		if result.Error != nil {
			return fmt.Errorf("oauth: 更新客户端失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrClientNotFound
		}
		redirectRows := make([]model.OAuthClientRedirectURI, 0, len(redirectURIs))
		seenRedirect := make(map[string]struct{}, len(redirectURIs))
		for _, uri := range redirectURIs {
			uri = strings.TrimSpace(uri)
			if uri == "" {
				continue
			}
			if _, ok := seenRedirect[uri]; ok {
				continue
			}
			seenRedirect[uri] = struct{}{}
			redirectRows = append(redirectRows, model.OAuthClientRedirectURI{ClientID: client.ClientID, RedirectURI: uri})
		}
		if err := tx.Where("client_id = ?", client.ClientID).Delete(&model.OAuthClientRedirectURI{}).Error; err != nil {
			return fmt.Errorf("oauth: 保存客户端回调地址失败: %w", err)
		}
		if len(redirectRows) > 0 {
			if err := tx.Create(&redirectRows).Error; err != nil {
				return fmt.Errorf("oauth: 保存客户端回调地址失败: %w", err)
			}
		}
		grantRows := make([]model.OAuthClientGrantType, 0, len(grantTypes))
		seenGrant := make(map[string]struct{}, len(grantTypes))
		for _, grantType := range grantTypes {
			grantType = strings.TrimSpace(grantType)
			if grantType == "" {
				continue
			}
			if _, ok := seenGrant[grantType]; ok {
				continue
			}
			seenGrant[grantType] = struct{}{}
			grantRows = append(grantRows, model.OAuthClientGrantType{ClientID: client.ClientID, GrantType: grantType})
		}
		if err := tx.Where("client_id = ?", client.ClientID).Delete(&model.OAuthClientGrantType{}).Error; err != nil {
			return fmt.Errorf("oauth: 保存客户端 grant_type 失败: %w", err)
		}
		if len(grantRows) > 0 {
			if err := tx.Create(&grantRows).Error; err != nil {
				return fmt.Errorf("oauth: 保存客户端 grant_type 失败: %w", err)
			}
		}
		rows := make([]model.OAuthClientScope, 0, len(scopes))
		seen := make(map[string]struct{}, len(scopes))
		for _, scope := range scopes {
			scope = strings.TrimSpace(scope)
			if scope == "" {
				continue
			}
			if _, ok := seen[scope]; ok {
				continue
			}
			seen[scope] = struct{}{}
			rows = append(rows, model.OAuthClientScope{ClientID: client.ClientID, Scope: scope})
		}
		if err := tx.Where("client_id = ?", client.ClientID).Delete(&model.OAuthClientScope{}).Error; err != nil {
			return fmt.Errorf("oauth: 保存客户端 scope 失败: %w", err)
		}
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return fmt.Errorf("oauth: 保存客户端 scope 失败: %w", err)
			}
		}
		return nil
	})
}

// UpdateClientSecret 更新客户端密钥摘要。
func (r *ClientRepository) UpdateClientSecret(ctx context.Context, clientID, secretHash string) error {
	result := r.db.WithContext(ctx).Model(&model.OAuthClient{}).
		Where("client_id = ?", clientID).Update("secret_hash", secretHash)
	if result.Error != nil {
		return fmt.Errorf("oauth: 更新客户端密钥失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrClientNotFound
	}
	return nil
}

// DeleteClient 删除 OAuth 客户端。
func (r *ClientRepository) DeleteClient(ctx context.Context, clientID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("client_id = ?", clientID).Delete(&model.OAuthClient{})
		if result.Error != nil {
			return fmt.Errorf("oauth: 删除客户端失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrClientNotFound
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthClientScope{}).Error; err != nil {
			return fmt.Errorf("oauth: 删除客户端 scope 失败: %w", err)
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthClientGrantType{}).Error; err != nil {
			return fmt.Errorf("oauth: 删除客户端 grant_type 失败: %w", err)
		}
		if err := tx.Where("client_id = ?", clientID).Delete(&model.OAuthClientRedirectURI{}).Error; err != nil {
			return fmt.Errorf("oauth: 删除客户端回调地址失败: %w", err)
		}
		return nil
	})
}
