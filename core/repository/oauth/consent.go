package oauth

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"chihqiang/ten-admin/model"
)

// ConsentRepository 负责OAuth 授权同意持久化。
type ConsentRepository struct {
	db *gorm.DB
}

// NewConsentRepository 创建OAuth 授权同意仓储。
func NewConsentRepository(database *gorm.DB) *ConsentRepository {
	return &ConsentRepository{db: database}
}

// GetConsent 查询用户对客户端的授权记录。
func (r *ConsentRepository) GetConsent(ctx context.Context, subjectType string, subjectID int64, clientID string) (*model.OAuthConsent, error) {
	var consent model.OAuthConsent
	if err := r.db.WithContext(ctx).
		Where("subject_type = ? AND subject_id = ? AND client_id = ?", subjectType, subjectID, clientID).First(&consent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrConsentNotFound
		}
		return nil, fmt.Errorf("oauth: 查询授权记录失败: %w", err)
	}
	return &consent, nil
}

// UpsertConsent 创建或更新用户授权记录。
func (r *ConsentRepository) UpsertConsent(ctx context.Context, consent *model.OAuthConsent) error {
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "subject_type"}, {Name: "subject_id"}, {Name: "client_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"scope", "updated_at"}),
	}).Create(consent).Error; err != nil {
		return fmt.Errorf("oauth: 保存授权记录失败: %w", err)
	}
	return nil
}

// DeleteConsent 删除用户对客户端的授权记录。
func (r *ConsentRepository) DeleteConsent(ctx context.Context, subjectType string, subjectID int64, clientID string) error {
	if err := r.db.WithContext(ctx).
		Where("subject_type = ? AND subject_id = ? AND client_id = ?", subjectType, subjectID, clientID).Delete(&model.OAuthConsent{}).Error; err != nil {
		return fmt.Errorf("oauth: 删除授权记录失败: %w", err)
	}
	return nil
}
