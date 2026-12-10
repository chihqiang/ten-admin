package admin

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// ErrOAuthGrantNotFound 表示授权或令牌不存在。
var ErrOAuthGrantNotFound = rest.NewStatusError(http.StatusNotFound, "记录不存在")

// OAuthConsentView 是授权列表项。
type OAuthConsentView struct {
	ID          int64  `json:"id"`
	SubjectType string `json:"subjectType"`
	SubjectID   int64  `json:"subjectId"`
	SubjectName string `json:"subjectName"`
	ClientID    string `json:"clientId"`
	ClientName  string `json:"clientName"`
	Scope       string `json:"scope"`
	CreatedAt   string `json:"createdAt"`
}

// OAuthTokenView 是访问令牌列表项。
type OAuthTokenView struct {
	ID          int64  `json:"id"`
	TokenHash   string `json:"tokenHash"`
	SubjectType string `json:"subjectType"`
	SubjectID   int64  `json:"subjectId"`
	SubjectName string `json:"subjectName"`
	ClientID    string `json:"clientId"`
	ClientName  string `json:"clientName"`
	Scopes      string `json:"scopes"`
	ExpiresAt   string `json:"expiresAt"`
	RevokedAt   string `json:"revokedAt"`
	CreatedAt   string `json:"createdAt"`
	Status      string `json:"status"`
}

// OAuthRefreshTokenView 是刷新令牌列表项。
type OAuthRefreshTokenView struct {
	ID          int64  `json:"id"`
	TokenHash   string `json:"tokenHash"`
	SubjectType string `json:"subjectType"`
	SubjectID   int64  `json:"subjectId"`
	SubjectName string `json:"subjectName"`
	ClientID    string `json:"clientId"`
	ClientName  string `json:"clientName"`
	Scopes      string `json:"scopes"`
	FamilyID    string `json:"familyId"`
	ExpiresAt   string `json:"expiresAt"`
	RotatedAt   string `json:"rotatedAt"`
	RevokedAt   string `json:"revokedAt"`
	CreatedAt   string `json:"createdAt"`
	Status      string `json:"status"`
}

// OAuthGrantLogic 处理后台用户授权和访问令牌。
type OAuthGrantLogic struct {
	db *gorm.DB
}

// NewOAuthGrantLogic 创建授权管理逻辑。
func NewOAuthGrantLogic(core *svc.ServiceContext) *OAuthGrantLogic {
	return &OAuthGrantLogic{db: core.DB}
}

// ListConsents 分页查询用户授权。
func (l *OAuthGrantLogic) ListConsents(ctx context.Context, page, size int, keyword string) (*httpx.PageResult[OAuthConsentView], error) {
	page, size = httpx.NormalizePage(page, size, 20)
	db := l.db.WithContext(ctx).Model(&model.OAuthConsent{})
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		db = db.Where("client_id LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("oauth: 统计授权失败: %w", err)
	}
	var rows []model.OAuthConsent
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询授权失败: %w", err)
	}
	names := l.subjectNames(ctx, rows)
	clients := l.clientNames(ctx)
	list := make([]OAuthConsentView, 0, len(rows))
	for _, row := range rows {
		list = append(list, OAuthConsentView{
			ID: row.ID, SubjectType: row.SubjectType, SubjectID: row.SubjectID,
			SubjectName: names[row.SubjectType+":"+fmt.Sprint(row.SubjectID)],
			ClientID:    row.ClientID, ClientName: clients[row.ClientID], Scope: row.Scope,
			CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &httpx.PageResult[OAuthConsentView]{List: list, Page: page, Size: size, Total: total}, nil
}

// RevokeConsent 撤销用户授权并吊销对应令牌。
func (l *OAuthGrantLogic) RevokeConsent(ctx context.Context, id int64) error {
	return l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var consent model.OAuthConsent
		if err := tx.First(&consent, id).Error; err != nil {
			return ErrOAuthGrantNotFound
		}
		now := time.Now()
		if err := tx.Model(&model.OAuthAccessToken{}).
			Where("subject_type = ? AND subject_id = ? AND client_id = ? AND revoked_at IS NULL",
				consent.SubjectType, consent.SubjectID, consent.ClientID).Update("revoked_at", now).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.OAuthRefreshToken{}).
			Where("subject_type = ? AND subject_id = ? AND client_id = ? AND revoked_at IS NULL",
				consent.SubjectType, consent.SubjectID, consent.ClientID).Update("revoked_at", now).Error; err != nil {
			return err
		}
		return tx.Delete(&consent).Error
	})
}

// ListTokens 分页查询访问令牌。
func (l *OAuthGrantLogic) ListTokens(ctx context.Context, page, size int, keyword string) (*httpx.PageResult[OAuthTokenView], error) {
	page, size = httpx.NormalizePage(page, size, 20)
	db := l.db.WithContext(ctx).Model(&model.OAuthAccessToken{})
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		db = db.Where("client_id LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("oauth: 统计访问令牌失败: %w", err)
	}
	var rows []model.OAuthAccessToken
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询访问令牌失败: %w", err)
	}
	names := l.subjectNames(ctx, nil)
	clients := l.clientNames(ctx)
	list := make([]OAuthTokenView, 0, len(rows))
	for _, row := range rows {
		status := "active"
		if row.RevokedAt != nil {
			status = "revoked"
		} else if row.ExpiresAt.Before(time.Now()) {
			status = "expired"
		}
		scopes := l.tokenScopes(ctx, row.ID)
		revoked := ""
		if row.RevokedAt != nil {
			revoked = row.RevokedAt.Format("2006-01-02 15:04:05")
		}
		list = append(list, OAuthTokenView{
			ID: row.ID, TokenHash: row.TokenHash, SubjectType: row.SubjectType, SubjectID: row.SubjectID,
			SubjectName: names[row.SubjectType+":"+fmt.Sprint(row.SubjectID)],
			ClientID:    row.ClientID, ClientName: clients[row.ClientID], Scopes: scopes,
			ExpiresAt: row.ExpiresAt.Format("2006-01-02 15:04:05"), RevokedAt: revoked,
			CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"), Status: status,
		})
	}
	return &httpx.PageResult[OAuthTokenView]{List: list, Page: page, Size: size, Total: total}, nil
}

// RevokeToken 撤销访问令牌。
func (l *OAuthGrantLogic) RevokeToken(ctx context.Context, id int64) error {
	result := l.db.WithContext(ctx).Model(&model.OAuthAccessToken{}).
		Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", time.Now())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrOAuthGrantNotFound
	}
	return nil
}

// ListRefreshTokens 分页查询刷新令牌。
func (l *OAuthGrantLogic) ListRefreshTokens(ctx context.Context, page, size int, keyword string) (*httpx.PageResult[OAuthRefreshTokenView], error) {
	page, size = httpx.NormalizePage(page, size, 20)
	db := l.db.WithContext(ctx).Model(&model.OAuthRefreshToken{})
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		db = db.Where("client_id LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("oauth: 统计刷新令牌失败: %w", err)
	}
	var rows []model.OAuthRefreshToken
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询刷新令牌失败: %w", err)
	}
	names := l.subjectNames(ctx, nil)
	clients := l.clientNames(ctx)
	list := make([]OAuthRefreshTokenView, 0, len(rows))
	for _, row := range rows {
		status := "active"
		if row.RevokedAt != nil {
			status = "revoked"
		} else if row.RotatedAt != nil {
			status = "rotated"
		} else if row.ExpiresAt.Before(time.Now()) {
			status = "expired"
		}
		rotated, revoked := "", ""
		if row.RotatedAt != nil {
			rotated = row.RotatedAt.Format("2006-01-02 15:04:05")
		}
		if row.RevokedAt != nil {
			revoked = row.RevokedAt.Format("2006-01-02 15:04:05")
		}
		list = append(list, OAuthRefreshTokenView{
			ID: row.ID, TokenHash: row.TokenHash, SubjectType: row.SubjectType, SubjectID: row.SubjectID,
			SubjectName: names[row.SubjectType+":"+fmt.Sprint(row.SubjectID)],
			ClientID:    row.ClientID, ClientName: clients[row.ClientID], Scopes: l.refreshTokenScopes(ctx, row.ID),
			FamilyID: row.FamilyID, ExpiresAt: row.ExpiresAt.Format("2006-01-02 15:04:05"),
			RotatedAt: rotated, RevokedAt: revoked, CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"), Status: status,
		})
	}
	return &httpx.PageResult[OAuthRefreshTokenView]{List: list, Page: page, Size: size, Total: total}, nil
}

// RevokeRefreshToken 撤销刷新令牌。
func (l *OAuthGrantLogic) RevokeRefreshToken(ctx context.Context, id int64) error {
	result := l.db.WithContext(ctx).Model(&model.OAuthRefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", time.Now())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrOAuthGrantNotFound
	}
	return nil
}

func (l *OAuthGrantLogic) clientNames(ctx context.Context) map[string]string {
	var rows []model.OAuthClient
	_ = l.db.WithContext(ctx).Select("client_id", "name").Find(&rows).Error
	result := make(map[string]string, len(rows))
	for _, row := range rows {
		result[row.ClientID] = row.Name
	}
	return result
}

func (l *OAuthGrantLogic) subjectNames(ctx context.Context, _ []model.OAuthConsent) map[string]string {
	result := make(map[string]string)
	var accounts []model.Account
	_ = l.db.WithContext(ctx).Select("id", "username", "nickname").Find(&accounts).Error
	for _, row := range accounts {
		result[model.OAuthSubjectAccount+":"+fmt.Sprint(row.ID)] = row.Nickname
	}
	var users []model.User
	_ = l.db.WithContext(ctx).Select("id", "username", "nickname").Find(&users).Error
	for _, row := range users {
		result[model.OAuthSubjectUser+":"+fmt.Sprint(row.ID)] = row.Nickname
	}
	return result
}

func (l *OAuthGrantLogic) tokenScopes(ctx context.Context, tokenID int64) string {
	var scopes []string
	_ = l.db.WithContext(ctx).Model(&model.OAuthAccessTokenScope{}).
		Where("access_token_id = ?", tokenID).Order("scope ASC").Pluck("scope", &scopes).Error
	return strings.Join(scopes, " ")
}

func (l *OAuthGrantLogic) refreshTokenScopes(ctx context.Context, tokenID int64) string {
	var scopes []string
	_ = l.db.WithContext(ctx).Model(&model.OAuthRefreshTokenScope{}).
		Where("refresh_token_id = ?", tokenID).Order("scope ASC").Pluck("scope", &scopes).Error
	return strings.Join(scopes, " ")
}
