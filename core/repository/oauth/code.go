package oauth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// AuthorizationCodeRepository 负责OAuth 授权码持久化。
type AuthorizationCodeRepository struct {
	db *gorm.DB
}

// NewAuthorizationCodeRepository 创建OAuth 授权码仓储。
func NewAuthorizationCodeRepository(database *gorm.DB) *AuthorizationCodeRepository {
	return &AuthorizationCodeRepository{db: database}
}

// CreateAuthorizationCode 创建一次性授权码。
func (r *AuthorizationCodeRepository) CreateAuthorizationCode(ctx context.Context, code *model.OAuthAuthorizationCode) error {
	if err := r.db.WithContext(ctx).Create(code).Error; err != nil {
		return fmt.Errorf("oauth: 创建授权码失败: %w", err)
	}
	return nil
}

// ConsumeAuthorizationCode 原子消费授权码；过期、已使用或不存在的授权码都返回 ErrCodeInvalid。
func (r *AuthorizationCodeRepository) ConsumeAuthorizationCode(ctx context.Context, codeHash string, now time.Time) (*model.OAuthAuthorizationCode, error) {
	var code model.OAuthAuthorizationCode
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("code_hash = ?", codeHash).First(&code).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCodeInvalid
			}
			return err
		}
		if code.UsedAt != nil || code.ExpiresAt.Before(now) {
			return ErrCodeInvalid
		}
		result := tx.Model(&model.OAuthAuthorizationCode{}).
			Where("id = ? AND used_at IS NULL", code.ID).Update("used_at", now)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrCodeInvalid
		}
		code.UsedAt = &now
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &code, nil
}

// GetAuthorizationCode 查询未使用且未过期的授权码，不消费。
func (r *AuthorizationCodeRepository) GetAuthorizationCode(ctx context.Context, codeHash string, now time.Time) (*model.OAuthAuthorizationCode, error) {
	var code model.OAuthAuthorizationCode
	if err := r.db.WithContext(ctx).Where("code_hash = ?", codeHash).First(&code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCodeInvalid
		}
		return nil, fmt.Errorf("oauth: 查询授权码失败: %w", err)
	}
	if code.UsedAt != nil || code.ExpiresAt.Before(now) {
		return nil, ErrCodeInvalid
	}
	return &code, nil
}

// MarkAuthorizationCodeUsed 原子标记授权码已使用。
func (r *AuthorizationCodeRepository) MarkAuthorizationCodeUsed(ctx context.Context, id int64, now time.Time) error {
	result := r.db.WithContext(ctx).Model(&model.OAuthAuthorizationCode{}).
		Where("id = ? AND used_at IS NULL", id).Update("used_at", now)
	if result.Error != nil {
		return fmt.Errorf("oauth: 消费授权码失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrCodeInvalid
	}
	return nil
}

// DeleteExpiredAuthorizationCodes 清理过期授权码。
func (r *AuthorizationCodeRepository) DeleteExpiredAuthorizationCodes(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).Where("expires_at < ?", before).Delete(&model.OAuthAuthorizationCode{})
	if result.Error != nil {
		return 0, fmt.Errorf("oauth: 清理授权码失败: %w", result.Error)
	}
	return result.RowsAffected, nil
}
