package admin

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// oauthCleanupBatch 是单次删除的条数上限，避免超长 IN 列表和长时间持锁。
const oauthCleanupBatch = 500

// OAuthCleanupLogic 清理过期的 OAuth 授权码和令牌。
type OAuthCleanupLogic struct {
	db *gorm.DB
}

// NewOAuthCleanupLogic 创建 OAuth 清理逻辑。
func NewOAuthCleanupLogic(core *svc.ServiceContext) *OAuthCleanupLogic {
	return &OAuthCleanupLogic{db: core.DB}
}

// Cleanup 删除过期授权码、访问令牌和刷新令牌。按批处理，避免一次性
// 把大量 ID 读进内存，或绑定成超出数据库上限的 IN 列表。
func (l *OAuthCleanupLogic) Cleanup(ctx context.Context) (string, error) {
	now := time.Now()
	codes, err := l.deleteAuthorizationCodes(ctx, now)
	if err != nil {
		return "", fmt.Errorf("oauth: 清理过期授权码失败: %w", err)
	}
	access, err := l.deleteAccessTokens(ctx, now)
	if err != nil {
		return "", fmt.Errorf("oauth: 清理过期访问令牌失败: %w", err)
	}
	refresh, err := l.deleteRefreshTokens(ctx, now)
	if err != nil {
		return "", fmt.Errorf("oauth: 清理过期刷新令牌失败: %w", err)
	}
	return fmt.Sprintf("清理授权码 %d 条、访问令牌 %d 条、刷新令牌 %d 条", codes, access, refresh), nil
}

// deleteAuthorizationCodes 分批删除过期授权码。
func (l *OAuthCleanupLogic) deleteAuthorizationCodes(ctx context.Context, now time.Time) (int64, error) {
	var total int64
	for {
		var ids []int64
		if err := l.db.WithContext(ctx).Model(&model.OAuthAuthorizationCode{}).
			Where("expires_at < ?", now).Order("id").Limit(oauthCleanupBatch).
			Pluck("id", &ids).Error; err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}
		result := l.db.WithContext(ctx).Where("id IN ?", ids).Delete(&model.OAuthAuthorizationCode{})
		if result.Error != nil {
			return total, result.Error
		}
		total += result.RowsAffected
	}
}

// deleteAccessTokens 分批删除过期或已撤销的访问令牌及其 scope。
func (l *OAuthCleanupLogic) deleteAccessTokens(ctx context.Context, now time.Time) (int64, error) {
	var total int64
	for {
		var ids []int64
		if err := l.db.WithContext(ctx).Model(&model.OAuthAccessToken{}).
			Where("expires_at < ? OR revoked_at IS NOT NULL", now).
			Order("id").Limit(oauthCleanupBatch).Pluck("id", &ids).Error; err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}
		var deleted int64
		err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("access_token_id IN ?", ids).
				Delete(&model.OAuthAccessTokenScope{}).Error; err != nil {
				return err
			}
			result := tx.Where("id IN ?", ids).Delete(&model.OAuthAccessToken{})
			if result.Error != nil {
				return result.Error
			}
			deleted = result.RowsAffected
			return nil
		})
		if err != nil {
			return total, err
		}
		total += deleted
	}
}

// deleteRefreshTokens 分批删除过期或已撤销的刷新令牌及其 scope。
func (l *OAuthCleanupLogic) deleteRefreshTokens(ctx context.Context, now time.Time) (int64, error) {
	var total int64
	for {
		var ids []int64
		if err := l.db.WithContext(ctx).Model(&model.OAuthRefreshToken{}).
			Where("expires_at < ? OR revoked_at IS NOT NULL", now).
			Order("id").Limit(oauthCleanupBatch).Pluck("id", &ids).Error; err != nil {
			return total, err
		}
		if len(ids) == 0 {
			return total, nil
		}
		var deleted int64
		err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("refresh_token_id IN ?", ids).
				Delete(&model.OAuthRefreshTokenScope{}).Error; err != nil {
				return err
			}
			result := tx.Where("id IN ?", ids).Delete(&model.OAuthRefreshToken{})
			if result.Error != nil {
				return result.Error
			}
			deleted = result.RowsAffected
			return nil
		})
		if err != nil {
			return total, err
		}
		total += deleted
	}
}
