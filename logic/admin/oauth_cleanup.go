package admin

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// OAuthCleanupLogic 清理过期的 OAuth 授权码和令牌。
type OAuthCleanupLogic struct {
	db *gorm.DB
}

// NewOAuthCleanupLogic 创建 OAuth 清理逻辑。
func NewOAuthCleanupLogic(core *svc.ServiceContext) *OAuthCleanupLogic {
	return &OAuthCleanupLogic{db: core.DB}
}

// Cleanup 删除过期授权码、访问令牌和刷新令牌。
func (l *OAuthCleanupLogic) Cleanup(ctx context.Context) (string, error) {
	now := time.Now()
	var counts [3]int64
	err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		codeResult := tx.Where("expires_at < ?", now).Delete(&model.OAuthAuthorizationCode{})
		if codeResult.Error != nil {
			return codeResult.Error
		}
		counts[0] = codeResult.RowsAffected

		var accessIDs []int64
		if err := tx.Model(&model.OAuthAccessToken{}).
			Where("expires_at < ? OR revoked_at IS NOT NULL", now).Pluck("id", &accessIDs).Error; err != nil {
			return err
		}
		if len(accessIDs) > 0 {
			if err := tx.Where("access_token_id IN ?", accessIDs).Delete(&model.OAuthAccessTokenScope{}).Error; err != nil {
				return err
			}
			result := tx.Where("id IN ?", accessIDs).Delete(&model.OAuthAccessToken{})
			if result.Error != nil {
				return result.Error
			}
			counts[1] = result.RowsAffected
		}

		var refreshIDs []int64
		if err := tx.Model(&model.OAuthRefreshToken{}).
			Where("expires_at < ? OR revoked_at IS NOT NULL", now).Pluck("id", &refreshIDs).Error; err != nil {
			return err
		}
		if len(refreshIDs) > 0 {
			if err := tx.Where("refresh_token_id IN ?", refreshIDs).Delete(&model.OAuthRefreshTokenScope{}).Error; err != nil {
				return err
			}
			result := tx.Where("id IN ?", refreshIDs).Delete(&model.OAuthRefreshToken{})
			if result.Error != nil {
				return result.Error
			}
			counts[2] = result.RowsAffected
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("oauth: 清理过期数据失败: %w", err)
	}
	return fmt.Sprintf("清理授权码 %d 条、访问令牌 %d 条、刷新令牌 %d 条", counts[0], counts[1], counts[2]), nil
}
