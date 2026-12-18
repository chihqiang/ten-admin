package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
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
	db    *gorm.DB
	authz *authz.Authorizer
}

// NewOAuthGrantLogic 创建授权管理逻辑。core.Authz 用于按数据范围过滤授权主体。
func NewOAuthGrantLogic(core *svc.ServiceContext) *OAuthGrantLogic {
	return &OAuthGrantLogic{db: core.DB, authz: core.Authz}
}

// applyScope 按操作者的数据范围限制可见的授权主体；受限管理员只能看到数据
// 范围内后台账号的授权，C 端用户不属于组织数据范围。
func (l *OAuthGrantLogic) applyScope(ctx context.Context, operatorID int64, db *gorm.DB) (*gorm.DB, error) {
	if l.authz == nil {
		return db, nil
	}
	sub, all, err := l.authz.VisibleAccountsQuery(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	if all {
		return db, nil
	}
	return db.Where("subject_type = ? AND subject_id IN (?)", model.OAuthSubjectAccount, sub), nil
}

// ensureSubjectInScope 校验授权主体位于操作者的数据范围内；不可见时按不存在处理。
func (l *OAuthGrantLogic) ensureSubjectInScope(ctx context.Context, operatorID int64, subjectType string, subjectID int64) error {
	if l.authz == nil {
		return nil
	}
	ids, all, err := l.authz.VisibleAccountIDs(ctx, operatorID)
	if err != nil {
		return err
	}
	if all {
		return nil
	}
	if subjectType != model.OAuthSubjectAccount || !slices.Contains(ids, subjectID) {
		return ErrOAuthGrantNotFound
	}
	return nil
}

// withKeyword 让关键词同时匹配客户端 ID、客户端名称和授权主体名。
// 主体名通过子查询匹配，避免与授权表联表后分页出现重复行。
func (l *OAuthGrantLogic) withKeyword(db *gorm.DB, keyword string) *gorm.DB {
	like := "%" + keyword + "%"
	clients := l.db.Model(&model.OAuthClient{}).Select("client_id").
		Where("name LIKE ?", like)
	accounts := l.db.Model(&model.Account{}).Select("id").
		Where("username LIKE ? OR nickname LIKE ?", like, like)
	users := l.db.Model(&model.User{}).Select("id").
		Where("username LIKE ? OR nickname LIKE ?", like, like)
	return db.Where(
		"client_id LIKE ? OR client_id IN (?) OR "+
			"(subject_type = ? AND subject_id IN (?)) OR (subject_type = ? AND subject_id IN (?))",
		like, clients, model.OAuthSubjectAccount, accounts, model.OAuthSubjectUser, users,
	)
}

// ListConsents 分页查询操作者数据范围内的用户授权。
func (l *OAuthGrantLogic) ListConsents(ctx context.Context, operatorID int64, page, size int, keyword string) (*httpx.PageResult[OAuthConsentView], error) {
	page, size = httpx.NormalizePage(page, size, 20)
	db, err := l.applyScope(ctx, operatorID, l.db.WithContext(ctx).Model(&model.OAuthConsent{}))
	if err != nil {
		return nil, err
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		db = l.withKeyword(db, keyword)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("oauth: 统计授权失败: %w", err)
	}
	var rows []model.OAuthConsent
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询授权失败: %w", err)
	}
	accountIDs := make([]int64, 0, len(rows))
	userIDs := make([]int64, 0, len(rows))
	clientIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		switch row.SubjectType {
		case model.OAuthSubjectAccount:
			accountIDs = append(accountIDs, row.SubjectID)
		case model.OAuthSubjectUser:
			userIDs = append(userIDs, row.SubjectID)
		}
		clientIDs = append(clientIDs, row.ClientID)
	}
	names := l.subjectNames(ctx, accountIDs, userIDs)
	clients := l.clientNames(ctx, clientIDs)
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

// RevokeConsent 撤销操作者数据范围内的用户授权并吊销对应令牌。
func (l *OAuthGrantLogic) RevokeConsent(ctx context.Context, operatorID, id int64) error {
	return l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var consent model.OAuthConsent
		if err := tx.First(&consent, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOAuthGrantNotFound
			}
			return err
		}
		if err := l.ensureSubjectInScope(ctx, operatorID, consent.SubjectType, consent.SubjectID); err != nil {
			return err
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

// ListTokens 分页查询操作者数据范围内的访问令牌。
func (l *OAuthGrantLogic) ListTokens(ctx context.Context, operatorID int64, page, size int, keyword string) (*httpx.PageResult[OAuthTokenView], error) {
	page, size = httpx.NormalizePage(page, size, 20)
	db, err := l.applyScope(ctx, operatorID, l.db.WithContext(ctx).Model(&model.OAuthAccessToken{}))
	if err != nil {
		return nil, err
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		db = l.withKeyword(db, keyword)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("oauth: 统计访问令牌失败: %w", err)
	}
	var rows []model.OAuthAccessToken
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询访问令牌失败: %w", err)
	}
	accountIDs := make([]int64, 0, len(rows))
	userIDs := make([]int64, 0, len(rows))
	clientIDs := make([]string, 0, len(rows))
	tokenIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		switch row.SubjectType {
		case model.OAuthSubjectAccount:
			accountIDs = append(accountIDs, row.SubjectID)
		case model.OAuthSubjectUser:
			userIDs = append(userIDs, row.SubjectID)
		}
		clientIDs = append(clientIDs, row.ClientID)
		tokenIDs = append(tokenIDs, row.ID)
	}
	names := l.subjectNames(ctx, accountIDs, userIDs)
	clients := l.clientNames(ctx, clientIDs)
	scopesByToken := l.accessTokenScopes(ctx, tokenIDs)
	list := make([]OAuthTokenView, 0, len(rows))
	for _, row := range rows {
		status := "active"
		if row.RevokedAt != nil {
			status = "revoked"
		} else if row.ExpiresAt.Before(time.Now()) {
			status = "expired"
		}
		scopes := scopesByToken[row.ID]
		revoked := ""
		if row.RevokedAt != nil {
			revoked = row.RevokedAt.Format("2006-01-02 15:04:05")
		}
		list = append(list, OAuthTokenView{
			ID: row.ID, TokenHash: kit.MaskSecret(row.TokenHash), SubjectType: row.SubjectType, SubjectID: row.SubjectID,
			SubjectName: names[row.SubjectType+":"+fmt.Sprint(row.SubjectID)],
			ClientID:    row.ClientID, ClientName: clients[row.ClientID], Scopes: scopes,
			ExpiresAt: row.ExpiresAt.Format("2006-01-02 15:04:05"), RevokedAt: revoked,
			CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"), Status: status,
		})
	}
	return &httpx.PageResult[OAuthTokenView]{List: list, Page: page, Size: size, Total: total}, nil
}

// RevokeToken 撤销操作者数据范围内的访问令牌。
func (l *OAuthGrantLogic) RevokeToken(ctx context.Context, operatorID, id int64) error {
	var token model.OAuthAccessToken
	if err := l.db.WithContext(ctx).Select("id", "subject_type", "subject_id").First(&token, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOAuthGrantNotFound
		}
		return err
	}
	if err := l.ensureSubjectInScope(ctx, operatorID, token.SubjectType, token.SubjectID); err != nil {
		return err
	}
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

// ListRefreshTokens 分页查询操作者数据范围内的刷新令牌。
func (l *OAuthGrantLogic) ListRefreshTokens(ctx context.Context, operatorID int64, page, size int, keyword string) (*httpx.PageResult[OAuthRefreshTokenView], error) {
	page, size = httpx.NormalizePage(page, size, 20)
	db, err := l.applyScope(ctx, operatorID, l.db.WithContext(ctx).Model(&model.OAuthRefreshToken{}))
	if err != nil {
		return nil, err
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		db = l.withKeyword(db, keyword)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("oauth: 统计刷新令牌失败: %w", err)
	}
	var rows []model.OAuthRefreshToken
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("oauth: 查询刷新令牌失败: %w", err)
	}
	accountIDs := make([]int64, 0, len(rows))
	userIDs := make([]int64, 0, len(rows))
	clientIDs := make([]string, 0, len(rows))
	tokenIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		switch row.SubjectType {
		case model.OAuthSubjectAccount:
			accountIDs = append(accountIDs, row.SubjectID)
		case model.OAuthSubjectUser:
			userIDs = append(userIDs, row.SubjectID)
		}
		clientIDs = append(clientIDs, row.ClientID)
		tokenIDs = append(tokenIDs, row.ID)
	}
	names := l.subjectNames(ctx, accountIDs, userIDs)
	clients := l.clientNames(ctx, clientIDs)
	scopesByToken := l.refreshTokenScopes(ctx, tokenIDs)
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
			ID: row.ID, TokenHash: kit.MaskSecret(row.TokenHash), SubjectType: row.SubjectType, SubjectID: row.SubjectID,
			SubjectName: names[row.SubjectType+":"+fmt.Sprint(row.SubjectID)],
			ClientID:    row.ClientID, ClientName: clients[row.ClientID], Scopes: scopesByToken[row.ID],
			FamilyID: row.FamilyID, ExpiresAt: row.ExpiresAt.Format("2006-01-02 15:04:05"),
			RotatedAt: rotated, RevokedAt: revoked, CreatedAt: row.CreatedAt.Format("2006-01-02 15:04:05"), Status: status,
		})
	}
	return &httpx.PageResult[OAuthRefreshTokenView]{List: list, Page: page, Size: size, Total: total}, nil
}

// RevokeRefreshToken 撤销操作者数据范围内的刷新令牌。
func (l *OAuthGrantLogic) RevokeRefreshToken(ctx context.Context, operatorID, id int64) error {
	var token model.OAuthRefreshToken
	if err := l.db.WithContext(ctx).Select("id", "subject_type", "subject_id").First(&token, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOAuthGrantNotFound
		}
		return err
	}
	if err := l.ensureSubjectInScope(ctx, operatorID, token.SubjectType, token.SubjectID); err != nil {
		return err
	}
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

func (l *OAuthGrantLogic) clientNames(ctx context.Context, clientIDs []string) map[string]string {
	result := make(map[string]string, len(clientIDs))
	if len(clientIDs) == 0 {
		return result
	}
	var rows []model.OAuthClient
	_ = l.db.WithContext(ctx).Select("client_id", "name").
		Where("client_id IN ?", clientIDs).Find(&rows).Error
	for _, row := range rows {
		result[row.ClientID] = row.Name
	}
	return result
}

func (l *OAuthGrantLogic) subjectNames(ctx context.Context, accountIDs, userIDs []int64) map[string]string {
	result := make(map[string]string, len(accountIDs)+len(userIDs))
	if len(accountIDs) > 0 {
		var accounts []model.Account
		_ = l.db.WithContext(ctx).Select("id", "username", "nickname").
			Where("id IN ?", accountIDs).Find(&accounts).Error
		for _, row := range accounts {
			result[model.OAuthSubjectAccount+":"+fmt.Sprint(row.ID)] = row.Nickname
		}
	}
	if len(userIDs) > 0 {
		var users []model.User
		_ = l.db.WithContext(ctx).Select("id", "username", "nickname").
			Where("id IN ?", userIDs).Find(&users).Error
		for _, row := range users {
			result[model.OAuthSubjectUser+":"+fmt.Sprint(row.ID)] = row.Nickname
		}
	}
	return result
}

func (l *OAuthGrantLogic) accessTokenScopes(ctx context.Context, tokenIDs []int64) map[int64]string {
	result := make(map[int64]string, len(tokenIDs))
	if len(tokenIDs) == 0 {
		return result
	}
	var rows []model.OAuthAccessTokenScope
	_ = l.db.WithContext(ctx).Where("access_token_id IN ?", tokenIDs).
		Order("access_token_id ASC, scope ASC").Find(&rows).Error
	group := make(map[int64][]string, len(tokenIDs))
	for _, row := range rows {
		group[row.AccessTokenID] = append(group[row.AccessTokenID], row.Scope)
	}
	for id, scopes := range group {
		result[id] = strings.Join(scopes, " ")
	}
	return result
}

func (l *OAuthGrantLogic) refreshTokenScopes(ctx context.Context, tokenIDs []int64) map[int64]string {
	result := make(map[int64]string, len(tokenIDs))
	if len(tokenIDs) == 0 {
		return result
	}
	var rows []model.OAuthRefreshTokenScope
	_ = l.db.WithContext(ctx).Where("refresh_token_id IN ?", tokenIDs).
		Order("refresh_token_id ASC, scope ASC").Find(&rows).Error
	group := make(map[int64][]string, len(tokenIDs))
	for _, row := range rows {
		group[row.RefreshTokenID] = append(group[row.RefreshTokenID], row.Scope)
	}
	for id, scopes := range group {
		result[id] = strings.Join(scopes, " ")
	}
	return result
}
