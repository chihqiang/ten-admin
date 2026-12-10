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

var (
	// ErrInvalidUserSession 表示用户会话不存在、已过期或不属于当前用户。
	ErrInvalidUserSession = errors.New("session: 用户会话无效或已失效")
	// ErrInvalidUserRefreshToken 表示用户刷新令牌不存在或已过期。
	ErrInvalidUserRefreshToken = errors.New("session: 用户刷新令牌无效或已过期")
)

// UserSession 负责 C 端用户会话的创建、校验与吊销。
type userSession struct {
	store *Store
}

var _ UserSession = (*userSession)(nil)

// NewUserSession 创建用户会话管理器。
func NewUserSession(database *gorm.DB) UserSession {
	return &userSession{store: NewStore(database)}
}

// Create 新建用户会话并返回会话 ID。
func (m *userSession) Create(ctx context.Context, userID int64, expiresAt time.Time, meta Meta) (string, error) {
	return m.store.Create(ctx, model.SessionSubjectUser, userID, expiresAt, meta)
}

// Validate 校验用户会话存在、未过期且属于 userID。
func (m *userSession) Validate(ctx context.Context, userID int64, sid string) error {
	return m.store.Validate(ctx, model.SessionSubjectUser, userID, sid)
}

// Revoke 吊销指定用户会话；会话不存在时视为成功。
func (m *userSession) Revoke(ctx context.Context, userID int64, sid string) error {
	return m.store.Revoke(ctx, model.SessionSubjectUser, userID, sid)
}

// RevokeAll 吊销用户全部会话。
func (m *userSession) RevokeAll(ctx context.Context, userID int64) error {
	return m.store.RevokeAll(ctx, model.SessionSubjectUser, userID)
}

// RevokeByID 按会话 ID 强制下线用户会话。
func (m *userSession) RevokeByID(ctx context.Context, sid string) error {
	return m.store.RevokeByID(ctx, model.SessionSubjectUser, sid)
}

// SetRefresh 为用户会话写入刷新令牌摘要与过期时间。
func (m *userSession) SetRefresh(ctx context.Context, sid string, tokenHash string, expiresAt time.Time) error {
	return m.store.SetRefresh(ctx, model.SessionSubjectUser, sid, tokenHash, expiresAt)
}

// RotateRefresh 校验并轮换用户刷新令牌。
func (m *userSession) RotateRefresh(ctx context.Context, token string, ttl time.Duration) (int64, string, string, time.Time, error) {
	return m.store.RotateRefresh(ctx, model.SessionSubjectUser, token, ttl)
}

// CleanupExpired 删除已过期的用户会话，返回删除数量。
func (m *userSession) CleanupExpired(ctx context.Context) (int64, error) {
	return m.store.CleanupExpired(ctx)
}

// UserListQuery 是后台查询用户会话的条件。
type UserListQuery struct {
	Page           int
	Size           int
	UserID         int64
	Username       string
	IP             string
	UserAgent      string
	IncludeExpired bool
}

// UserItem 是用户会话列表项，附带用户信息。
type UserItem struct {
	ID         string    `gorm:"column:id" json:"sessionId"`
	UserID     int64     `gorm:"column:user_id" json:"userId"`
	Username   string    `gorm:"column:username" json:"username"`
	Nickname   string    `gorm:"column:nickname" json:"nickname"`
	IP         string    `gorm:"column:ip" json:"ip"`
	UserAgent  string    `gorm:"column:user_agent" json:"userAgent"`
	ExpiresAt  time.Time `gorm:"column:expires_at" json:"expiresAt"`
	LastSeenAt time.Time `gorm:"column:last_seen_at" json:"lastSeenAt"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"createdAt"`
}

// List 分页查询用户会话。
func (m *userSession) List(ctx context.Context, query UserListQuery) (*httpx.PageResult[UserItem], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	sessionTable := model.TableSessions
	userTable := model.TableUsers
	db := m.store.db.WithContext(ctx).Model(&model.Session{}).
		Joins(fmt.Sprintf("LEFT JOIN %s ON %s.id = %s.subject_id", userTable, userTable, sessionTable)).
		Where(sessionTable+".subject_type = ?", model.SessionSubjectUser)
	if !query.IncludeExpired {
		db = db.Where(sessionTable+".expires_at > ?", time.Now())
	}
	if query.UserID > 0 {
		db = db.Where(sessionTable+".subject_id = ?", query.UserID)
	}
	if username := strings.TrimSpace(query.Username); username != "" {
		db = db.Where(userTable+".username LIKE ?", "%"+username+"%")
	}
	if ip := strings.TrimSpace(query.IP); ip != "" {
		db = db.Where(sessionTable+".ip = ?", ip)
	}
	if userAgent := strings.TrimSpace(query.UserAgent); userAgent != "" {
		db = db.Where(sessionTable+".user_agent LIKE ?", "%"+userAgent+"%")
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("session: 统计用户会话失败: %w", err)
	}
	var items []UserItem
	selects := fmt.Sprintf(
		"%s.id AS id, %s.subject_id AS user_id, "+
			"%s.username AS username, %s.nickname AS nickname, "+
			"%s.ip AS ip, %s.user_agent AS user_agent, "+
			"%s.expires_at AS expires_at, %s.last_seen_at AS last_seen_at, "+
			"%s.created_at AS created_at",
		sessionTable, sessionTable,
		userTable, userTable,
		sessionTable, sessionTable,
		sessionTable, sessionTable,
		sessionTable,
	)
	if err := db.Select(selects).
		Order(fmt.Sprintf("%s.last_seen_at DESC, %s.created_at DESC", sessionTable, sessionTable)).
		Offset((page - 1) * size).Limit(size).
		Scan(&items).Error; err != nil {
		return nil, fmt.Errorf("session: 查询用户会话失败: %w", err)
	}
	if items == nil {
		items = []UserItem{}
	}
	return &httpx.PageResult[UserItem]{List: items, Page: page, Size: size, Total: total}, nil
}
