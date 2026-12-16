package oauth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"chihqiang/ten-admin/model"
)

// TokenRepository 负责OAuth 令牌持久化。
type TokenRepository struct {
	db *gorm.DB
}

// NewTokenRepository 创建OAuth 令牌仓储。
func NewTokenRepository(database *gorm.DB) *TokenRepository {
	return &TokenRepository{db: database}
}

// CreateAccessToken 创建访问令牌及其 scope。
func (r *TokenRepository) CreateAccessToken(ctx context.Context, token *model.OAuthAccessToken, scopes []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rows := make([]model.OAuthAccessTokenScope, 0, len(scopes))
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
			rows = append(rows, model.OAuthAccessTokenScope{Scope: scope})
		}
		if err := tx.Omit("Scopes").Create(token).Error; err != nil {
			return fmt.Errorf("oauth: 创建访问令牌失败: %w", err)
		}
		for i := range rows {
			rows[i].AccessTokenID = token.ID
		}
		if err := tx.Create(&rows).Error; err != nil {
			return fmt.Errorf("oauth: 保存访问令牌 scope 失败: %w", err)
		}
		token.Scopes = rows
		return nil
	})
}

// FindAccessToken 查询未撤销且未过期的访问令牌。
func (r *TokenRepository) FindAccessToken(ctx context.Context, tokenHash string, now time.Time) (*model.OAuthAccessToken, error) {
	var token model.OAuthAccessToken
	if err := r.db.WithContext(ctx).Preload("Scopes").
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, now).
		First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTokenInvalid
		}
		return nil, fmt.Errorf("oauth: 查询访问令牌失败: %w", err)
	}
	return &token, nil
}

// RevokeAccessToken 撤销单个访问令牌。
func (r *TokenRepository) RevokeAccessToken(ctx context.Context, tokenHash string, now time.Time) error {
	if err := r.db.WithContext(ctx).Model(&model.OAuthAccessToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).Update("revoked_at", now).Error; err != nil {
		return fmt.Errorf("oauth: 撤销访问令牌失败: %w", err)
	}
	return nil
}

// RevokeUserClientTokens 撤销用户对客户端的全部访问令牌。
func (r *TokenRepository) RevokeSubjectClientTokens(ctx context.Context, subjectType string, subjectID int64, clientID string, now time.Time) error {
	if err := r.db.WithContext(ctx).Model(&model.OAuthAccessToken{}).
		Where("subject_type = ? AND subject_id = ? AND client_id = ? AND revoked_at IS NULL", subjectType, subjectID, clientID).
		Update("revoked_at", now).Error; err != nil {
		return fmt.Errorf("oauth: 撤销用户访问令牌失败: %w", err)
	}
	return nil
}

// RevokeSubjectTokens 撤销主体在所有客户端上的访问令牌与刷新令牌。
// 用于禁用账号、重置密码、删除账号等安全事件。
func (r *TokenRepository) RevokeSubjectTokens(ctx context.Context, subjectType string, subjectID int64, now time.Time) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.OAuthAccessToken{}).
			Where("subject_type = ? AND subject_id = ? AND revoked_at IS NULL", subjectType, subjectID).
			Update("revoked_at", now).Error; err != nil {
			return fmt.Errorf("oauth: 撤销主体访问令牌失败: %w", err)
		}
		if err := tx.Model(&model.OAuthRefreshToken{}).
			Where("subject_type = ? AND subject_id = ? AND revoked_at IS NULL", subjectType, subjectID).
			Update("revoked_at", now).Error; err != nil {
			return fmt.Errorf("oauth: 撤销主体刷新令牌失败: %w", err)
		}
		return nil
	})
}

// CreateRefreshToken 创建刷新令牌及其 scope。
func (r *TokenRepository) CreateRefreshToken(ctx context.Context, token *model.OAuthRefreshToken, scopes []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		rows := make([]model.OAuthRefreshTokenScope, 0, len(scopes))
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
			rows = append(rows, model.OAuthRefreshTokenScope{Scope: scope})
		}
		if err := tx.Omit("Scopes").Create(token).Error; err != nil {
			return fmt.Errorf("oauth: 创建刷新令牌失败: %w", err)
		}
		for i := range rows {
			rows[i].RefreshTokenID = token.ID
		}
		if err := tx.Create(&rows).Error; err != nil {
			return fmt.Errorf("oauth: 保存刷新令牌 scope 失败: %w", err)
		}
		token.Scopes = rows
		return nil
	})
}

// FindRefreshToken 查询未撤销、未轮换且未过期的刷新令牌。
func (r *TokenRepository) FindRefreshToken(ctx context.Context, tokenHash string, now time.Time) (*model.OAuthRefreshToken, error) {
	var token model.OAuthRefreshToken
	if err := r.db.WithContext(ctx).Preload("Scopes").
		Where("token_hash = ? AND revoked_at IS NULL AND rotated_at IS NULL AND expires_at > ?", tokenHash, now).
		First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTokenInvalid
		}
		return nil, fmt.Errorf("oauth: 查询刷新令牌失败: %w", err)
	}
	return &token, nil
}

// FindRefreshTokenByHash 按摘要查询刷新令牌，不限制撤销/轮换/过期状态。
// 用于重放检测：调用方需要据此吊销整条令牌族。
func (r *TokenRepository) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (*model.OAuthRefreshToken, error) {
	var token model.OAuthRefreshToken
	if err := r.db.WithContext(ctx).Preload("Scopes").
		Where("token_hash = ?", tokenHash).
		First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTokenInvalid
		}
		return nil, fmt.Errorf("oauth: 查询刷新令牌失败: %w", err)
	}
	return &token, nil
}

// RotateRefreshToken 原子轮换刷新令牌。旧令牌重放时吊销整个令牌族。
//
// 重放检测不能在发现重放后直接返回错误：GORM 会回滚事务，连同刚写入的
// revoked_at 一起回滚，导致“吊销令牌族”实际不生效。这里把吊销写入事务并
// 正常提交，事务结束后再返回 ErrTokenReplay。
func (r *TokenRepository) RotateRefreshToken(ctx context.Context, oldHash string, next *model.OAuthRefreshToken, scopes []string, now time.Time) (*model.OAuthRefreshToken, error) {
	var old model.OAuthRefreshToken
	replay := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ?", oldHash).First(&old).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrTokenInvalid
			}
			return err
		}
		if old.RevokedAt != nil || old.RotatedAt != nil {
			if err := r.revokeFamilyTx(tx, old, now); err != nil {
				return err
			}
			replay = true
			return nil
		}
		if old.ExpiresAt.Before(now) {
			return ErrTokenInvalid
		}
		result := tx.Model(&model.OAuthRefreshToken{}).
			Where("id = ? AND revoked_at IS NULL AND rotated_at IS NULL", old.ID).
			Update("rotated_at", now)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			if err := r.revokeFamilyTx(tx, old, now); err != nil {
				return err
			}
			replay = true
			return nil
		}
		next.FamilyID = old.FamilyID
		if next.FamilyID == "" {
			next.FamilyID = old.TokenHash
		}
		if err := tx.Omit("Scopes").Create(next).Error; err != nil {
			return err
		}
		rows := make([]model.OAuthRefreshTokenScope, 0, len(scopes))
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
			rows = append(rows, model.OAuthRefreshTokenScope{RefreshTokenID: next.ID, Scope: scope})
		}
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
		next.Scopes = rows
		return nil
	})
	if err != nil {
		return nil, err
	}
	if replay {
		return nil, ErrTokenReplay
	}
	return &old, nil
}

// revokeFamilyTx 是 RevokeFamily 的事务内版本：吊销旧令牌所属的整个令牌族；
// 没有 family_id 的历史数据退化为只吊销当前令牌。
func (r *TokenRepository) revokeFamilyTx(tx *gorm.DB, old model.OAuthRefreshToken, now time.Time) error {
	if old.FamilyID != "" {
		return tx.Model(&model.OAuthRefreshToken{}).
			Where("family_id = ? AND revoked_at IS NULL", old.FamilyID).
			Update("revoked_at", now).Error
	}
	return tx.Model(&model.OAuthRefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", old.ID).
		Update("revoked_at", now).Error
}

// RevokeRefreshToken 撤销单个刷新令牌。
func (r *TokenRepository) RevokeRefreshToken(ctx context.Context, tokenHash string, now time.Time) error {
	if err := r.db.WithContext(ctx).Model(&model.OAuthRefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).Update("revoked_at", now).Error; err != nil {
		return fmt.Errorf("oauth: 撤销刷新令牌失败: %w", err)
	}
	return nil
}

// RevokeFamily 撤销整条刷新令牌链。
func (r *TokenRepository) RevokeFamily(ctx context.Context, familyID string, now time.Time) error {
	if err := r.db.WithContext(ctx).Model(&model.OAuthRefreshToken{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).Update("revoked_at", now).Error; err != nil {
		return fmt.Errorf("oauth: 撤销刷新令牌族失败: %w", err)
	}
	return nil
}
