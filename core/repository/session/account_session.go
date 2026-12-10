package session

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/model"
)

// ErrInvalidAccountSession 表示会话不存在、已过期或不属于当前账号。
var ErrInvalidAccountSession = errors.New("session: 会话无效或已失效")

// ErrInvalidAccountRefreshToken 表示刷新令牌不存在或已过期。
var ErrInvalidAccountRefreshToken = errors.New("session: 刷新令牌无效或已过期")

// AccountListQuery 是在线会话的查询条件。
type AccountListQuery struct {
	Page      int
	Size      int
	AccountID int64
	// SID 非空时只查询指定会话，用于强制下线前做归属校验。
	SID       string
	Username  string
	IP        string
	UserAgent string
	// IncludeExpired 为真时包含已过期会话，默认只看在线会话。
	IncludeExpired bool
	// RestrictAccounts 为真时只返回 AccountIDs 内的会话，用于数据范围过滤。
	RestrictAccounts bool
	// AccountIDs 是数据范围内可见的账号 ID。
	AccountIDs []int64
}

// AccountItem 是在线会话列表项，附带账号信息。
type AccountItem struct {
	ID         string    `gorm:"column:id" json:"sessionId"`
	AccountID  int64     `gorm:"column:account_id" json:"accountId"`
	Username   string    `gorm:"column:username" json:"username"`
	Nickname   string    `gorm:"column:nickname" json:"nickname"`
	IP         string    `gorm:"column:ip" json:"ip"`
	UserAgent  string    `gorm:"column:user_agent" json:"userAgent"`
	ExpiresAt  time.Time `gorm:"column:expires_at" json:"expiresAt"`
	LastSeenAt time.Time `gorm:"column:last_seen_at" json:"lastSeenAt"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
}

// AccountSession 负责后台账号会话的创建、校验与吊销。
type accountSession struct {
	store *Store
}

var _ AccountSession = (*accountSession)(nil)

// NewAccountSession 创建后台账号会话管理器。
func NewAccountSession(database *gorm.DB) AccountSession {
	return &accountSession{store: NewStore(database)}
}

// Create 新建会话并返回会话 ID。
func (m *accountSession) Create(ctx context.Context, uid int64, expiresAt time.Time, meta Meta) (string, error) {
	return m.store.Create(ctx, model.SessionSubjectAccount, uid, expiresAt, meta)
}

// Validate 校验会话存在、未过期且属于 uid。
func (m *accountSession) Validate(ctx context.Context, uid int64, sid string) error {
	return m.store.Validate(ctx, model.SessionSubjectAccount, uid, sid)
}

// Revoke 吊销 uid 名下的指定会话；会话不存在时视为成功。
func (m *accountSession) Revoke(ctx context.Context, uid int64, sid string) error {
	return m.store.Revoke(ctx, model.SessionSubjectAccount, uid, sid)
}

// RevokeAll 吊销账号全部会话，用于改密、禁用与删除账号。
func (m *accountSession) RevokeAll(ctx context.Context, uid int64) error {
	return m.store.RevokeAll(ctx, model.SessionSubjectAccount, uid)
}

// RevokeByID 按会话 ID 强制下线。
func (m *accountSession) RevokeByID(ctx context.Context, sid string) error {
	return m.store.RevokeByID(ctx, model.SessionSubjectAccount, sid)
}

// SetRefresh 为会话写入刷新令牌摘要与过期时间。
func (m *accountSession) SetRefresh(ctx context.Context, sid string, tokenHash string, expiresAt time.Time) error {
	return m.store.SetRefresh(ctx, model.SessionSubjectAccount, sid, tokenHash, expiresAt)
}

// RotateRefresh 校验并轮换刷新令牌，返回账号、会话 ID、新刷新令牌与过期时间。
func (m *accountSession) RotateRefresh(ctx context.Context, token string, ttl time.Duration) (int64, string, string, time.Time, error) {
	return m.store.RotateRefresh(ctx, model.SessionSubjectAccount, token, ttl)
}

// CleanupExpired 删除已过期会话，返回删除数量。
func (m *accountSession) CleanupExpired(ctx context.Context) (int64, error) {
	return m.store.CleanupExpired(ctx)
}

// List 分页查询在线会话，默认不包含已过期记录。
func (m *accountSession) List(ctx context.Context, query AccountListQuery) (*httpx.PageResult[AccountItem], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)

	sessionTable := model.TableSessions
	accountTable := model.TableAccounts
	db := m.store.db.WithContext(ctx).Model(&model.Session{}).
		Joins(fmt.Sprintf("LEFT JOIN %s ON %s.id = %s.subject_id", accountTable, accountTable, sessionTable)).
		Where(sessionTable+".subject_type = ?", model.SessionSubjectAccount)
	if !query.IncludeExpired {
		db = db.Where(sessionTable+".expires_at > ?", time.Now())
	}
	if query.RestrictAccounts {
		if len(query.AccountIDs) == 0 {
			db = db.Where("1 = 0")
		} else {
			db = db.Where(sessionTable+".subject_id IN ?", query.AccountIDs)
		}
	}
	if query.AccountID > 0 {
		db = db.Where(sessionTable+".subject_id = ?", query.AccountID)
	}
	if query.SID != "" {
		db = db.Where(sessionTable+".id = ?", query.SID)
	}
	if username := strings.TrimSpace(query.Username); username != "" {
		db = db.Where(accountTable+".username LIKE ?", "%"+username+"%")
	}
	if ip := strings.TrimSpace(query.IP); ip != "" {
		db = db.Where(sessionTable+".ip = ?", ip)
	}
	if userAgent := strings.TrimSpace(query.UserAgent); userAgent != "" {
		db = db.Where(sessionTable+".user_agent LIKE ?", "%"+userAgent+"%")
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("session: 统计在线会话失败: %w", err)
	}

	var items []AccountItem
	selects := fmt.Sprintf(
		"%s.id AS id, %s.subject_id AS account_id, "+
			"%s.username AS username, %s.nickname AS nickname, "+
			"%s.ip AS ip, %s.user_agent AS user_agent, "+
			"%s.expires_at AS expires_at, %s.last_seen_at AS last_seen_at, "+
			"%s.created_at AS created_at",
		sessionTable, sessionTable,
		accountTable, accountTable,
		sessionTable, sessionTable,
		sessionTable, sessionTable,
		sessionTable,
	)
	if err := db.Select(selects).
		Order(fmt.Sprintf("%s.last_seen_at DESC, %s.created_at DESC", sessionTable, sessionTable)).
		Offset((page - 1) * size).Limit(size).
		Scan(&items).Error; err != nil {
		return nil, fmt.Errorf("session: 查询在线会话失败: %w", err)
	}
	if items == nil {
		items = []AccountItem{}
	}
	return &httpx.PageResult[AccountItem]{List: items, Page: page, Size: size, Total: total}, nil
}
