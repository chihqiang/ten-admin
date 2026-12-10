package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/chihqiang/ten-go/core/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/model"
)

// subjectSpec 描述不同会话主体的差异。
type subjectSpec struct {
	// subjectType 是 ten_sessions.subject_type。
	subjectType string
	// subjectTable 是校验主体状态时 join 的表。
	subjectTable string
	// invalid 是会话无效时返回的业务错误。
	invalid error
	// refreshInvalid 是刷新令牌无效时返回的业务错误。
	refreshInvalid error
}

// subjectSpecs 是账号/用户会话的差异协议。
var subjectSpecs = map[string]subjectSpec{
	model.SessionSubjectAccount: {
		subjectType: model.SessionSubjectAccount, subjectTable: model.TableAccounts,
		invalid: ErrInvalidAccountSession, refreshInvalid: ErrInvalidAccountRefreshToken,
	},
	model.SessionSubjectUser: {
		subjectType: model.SessionSubjectUser, subjectTable: model.TableUsers,
		invalid: ErrInvalidUserSession, refreshInvalid: ErrInvalidUserRefreshToken,
	},
}

// Store 是账号和用户会话共用的 GORM 生命周期实现。
type Store struct {
	db *gorm.DB
	// Refresh 是刷新令牌历史存储。
	Refresh *RefreshStore
}

// NewStore 创建会话存储。
func NewStore(db *gorm.DB) *Store {
	return &Store{db: db, Refresh: NewRefreshStore(db)}
}

func (s *Store) create(ctx context.Context, subject subjectSpec, subjectID int64, expiresAt time.Time, meta Meta) (string, error) {
	now := time.Now()
	if err := s.db.WithContext(ctx).Where("expires_at < ?", now).Delete(&model.Session{}).Error; err != nil {
		logger.Warn("session: 清理过期会话失败", logger.Err(err))
	}
	if err := s.Refresh.Cleanup(ctx, now); err != nil {
		logger.Warn("session: 清理过期刷新令牌失败", logger.Err(err))
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("session: 生成会话 ID 失败: %w", err)
	}
	id := hex.EncodeToString(buf)
	record := model.Session{
		ID: id, SubjectType: subject.subjectType, SubjectID: subjectID,
		IP: kit.TruncateString(meta.IP, 64), UserAgent: kit.TruncateString(meta.UserAgent, 255),
		LastSeenAt: now, ExpiresAt: expiresAt, RefreshExpiresAt: expiresAt,
	}
	if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
		return "", fmt.Errorf("session: 创建会话失败: %w", err)
	}
	return id, nil
}

func (s *Store) validate(ctx context.Context, subject subjectSpec, subjectID int64, sid string) error {
	if sid == "" {
		return subject.invalid
	}
	var record struct {
		ID            string    `gorm:"column:id"`
		SubjectID     int64     `gorm:"column:subject_id"`
		ExpiresAt     time.Time `gorm:"column:expires_at"`
		LastSeenAt    time.Time `gorm:"column:last_seen_at"`
		SubjectStatus int8      `gorm:"column:subject_status"`
	}
	err := s.db.WithContext(ctx).
		Table(model.TableSessions+" AS s").
		Select("s.id AS id, s.subject_id AS subject_id, s.expires_at AS expires_at, "+
			"s.last_seen_at AS last_seen_at, p.status AS subject_status").
		Joins("JOIN "+subject.subjectTable+" AS p ON p.id = s.subject_id AND p.deleted_at IS NULL").
		Where("s.id = ? AND s.subject_type = ?", sid, subject.subjectType).
		Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return subject.invalid
	}
	if err != nil {
		return fmt.Errorf("session: 查询会话失败: %w", err)
	}
	if record.SubjectID != subjectID {
		return subject.invalid
	}
	if record.SubjectStatus != model.StatusEnabled {
		_ = s.db.WithContext(ctx).Where("id = ? AND subject_type = ?", sid, subject.subjectType).
			Delete(&model.Session{}).Error
		_ = s.Refresh.Delete(ctx, subject.subjectType, sid)
		return subject.invalid
	}
	now := time.Now()
	if !now.Before(record.ExpiresAt) {
		_ = s.db.WithContext(ctx).Where("id = ? AND subject_type = ?", sid, subject.subjectType).
			Delete(&model.Session{}).Error
		_ = s.Refresh.Delete(ctx, subject.subjectType, sid)
		return subject.invalid
	}
	if now.Sub(record.LastSeenAt) >= touchInterval {
		if err := s.db.WithContext(ctx).Model(&model.Session{}).
			Where("id = ? AND subject_type = ?", sid, subject.subjectType).
			Update("last_seen_at", now).Error; err != nil {
			logger.WarnCtx(ctx, "session: 刷新最后活跃时间失败", logger.Err(err))
		}
	}
	return nil
}

func (s *Store) revoke(ctx context.Context, subject subjectSpec, subjectID int64, sid string) error {
	if sid == "" {
		return nil
	}
	result := s.db.WithContext(ctx).
		Where("id = ? AND subject_type = ? AND subject_id = ?", sid, subject.subjectType, subjectID).
		Delete(&model.Session{})
	if result.Error != nil {
		return fmt.Errorf("session: 注销会话失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil
	}
	return s.Refresh.Delete(ctx, subject.subjectType, sid)
}

func (s *Store) revokeByID(ctx context.Context, subject subjectSpec, sid string) error {
	if sid == "" {
		return nil
	}
	if err := s.db.WithContext(ctx).
		Where("id = ? AND subject_type = ?", sid, subject.subjectType).
		Delete(&model.Session{}).Error; err != nil {
		return fmt.Errorf("session: 强制下线失败: %w", err)
	}
	return s.Refresh.Delete(ctx, subject.subjectType, sid)
}

func (s *Store) revokeAll(ctx context.Context, subject subjectSpec, subjectID int64) error {
	var ids []string
	if err := s.db.WithContext(ctx).Model(&model.Session{}).
		Where("subject_type = ? AND subject_id = ?", subject.subjectType, subjectID).
		Pluck("id", &ids).Error; err != nil {
		return fmt.Errorf("session: 查询会话失败: %w", err)
	}
	if err := s.db.WithContext(ctx).
		Where("subject_type = ? AND subject_id = ?", subject.subjectType, subjectID).
		Delete(&model.Session{}).Error; err != nil {
		return fmt.Errorf("session: 清理会话失败: %w", err)
	}
	return s.Refresh.DeleteBySessions(ctx, subject.subjectType, ids)
}

func (s *Store) setRefresh(ctx context.Context, subject subjectSpec, sid, tokenHash string, expiresAt time.Time) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.Session{}).
			Where("id = ? AND subject_type = ?", sid, subject.subjectType).
			Updates(map[string]any{
				"refresh_hash":       tokenHash,
				"refresh_expires_at": expiresAt,
				"expires_at":         expiresAt,
			})
		if result.Error != nil {
			return fmt.Errorf("session: 写入刷新令牌失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return subject.invalid
		}
		return NewRefreshStore(tx).Record(ctx, subject.subjectType, sid, tokenHash, expiresAt)
	})
}

func (s *Store) rotateRefresh(ctx context.Context, subject subjectSpec, token string, ttl time.Duration) (int64, string, string, time.Time, error) {
	if token == "" {
		return 0, "", "", time.Time{}, subject.refreshInvalid
	}
	tokenHash := HashRefreshToken(token)
	var record model.Session
	err := s.db.WithContext(ctx).
		Where("refresh_hash = ? AND subject_type = ?", tokenHash, subject.subjectType).
		First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		history, historyErr := s.Refresh.Find(ctx, tokenHash)
		if historyErr != nil {
			return 0, "", "", time.Time{}, historyErr
		}
		if history != nil && history.SubjectType == subject.subjectType {
			if delErr := s.db.WithContext(ctx).
				Where("id = ? AND subject_type = ?", history.SessionID, subject.subjectType).
				Delete(&model.Session{}).Error; delErr != nil {
				return 0, "", "", time.Time{}, fmt.Errorf("session: 吊销重放会话失败: %w", delErr)
			}
			if delErr := s.Refresh.Delete(ctx, subject.subjectType, history.SessionID); delErr != nil {
				return 0, "", "", time.Time{}, delErr
			}
		}
		return 0, "", "", time.Time{}, subject.refreshInvalid
	}
	if err != nil {
		return 0, "", "", time.Time{}, fmt.Errorf("session: 查询刷新令牌失败: %w", err)
	}
	now := time.Now()
	if !now.Before(record.RefreshExpiresAt) || !now.Before(record.ExpiresAt) {
		_ = s.db.WithContext(ctx).Where("id = ? AND subject_type = ?", record.ID, subject.subjectType).
			Delete(&model.Session{}).Error
		_ = s.Refresh.Delete(ctx, subject.subjectType, record.ID)
		return 0, "", "", time.Time{}, subject.refreshInvalid
	}
	newToken, err := NewRefreshToken()
	if err != nil {
		return 0, "", "", time.Time{}, err
	}
	newExpiry := now.Add(ttl)
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.Session{}).
			Where("id = ? AND subject_type = ? AND refresh_hash = ?", record.ID, subject.subjectType, tokenHash).
			Updates(map[string]any{
				"refresh_hash":       HashRefreshToken(newToken),
				"refresh_expires_at": newExpiry,
				"expires_at":         newExpiry,
				"last_seen_at":       now,
			})
		if result.Error != nil {
			return fmt.Errorf("session: 轮换刷新令牌失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return subject.refreshInvalid
		}
		return NewRefreshStore(tx).Record(ctx, subject.subjectType, record.ID, HashRefreshToken(newToken), newExpiry)
	})
	if err != nil {
		return 0, "", "", time.Time{}, err
	}
	return record.SubjectID, record.ID, newToken, newExpiry, nil
}

func (s *Store) cleanupExpired(ctx context.Context) (int64, error) {
	now := time.Now()
	result := s.db.WithContext(ctx).Where("expires_at < ?", now).Delete(&model.Session{})
	if result.Error != nil {
		return 0, fmt.Errorf("session: 清理过期会话失败: %w", result.Error)
	}
	if err := s.Refresh.Cleanup(ctx, now); err != nil {
		return result.RowsAffected, err
	}
	return result.RowsAffected, nil
}

// Create 为指定主体类型创建会话。
func (s *Store) Create(ctx context.Context, subjectType string, subjectID int64, expiresAt time.Time, meta Meta) (string, error) {
	spec, ok := subjectSpecs[subjectType]
	if !ok {
		return "", fmt.Errorf("session: 未知主体类型 %q", subjectType)
	}
	return s.create(ctx, spec, subjectID, expiresAt, meta)
}

// Validate 校验指定主体类型的会话。
func (s *Store) Validate(ctx context.Context, subjectType string, subjectID int64, sid string) error {
	spec, ok := subjectSpecs[subjectType]
	if !ok {
		return fmt.Errorf("session: 未知主体类型 %q", subjectType)
	}
	return s.validate(ctx, spec, subjectID, sid)
}

// Revoke 吊销指定主体的单个会话。
func (s *Store) Revoke(ctx context.Context, subjectType string, subjectID int64, sid string) error {
	spec, ok := subjectSpecs[subjectType]
	if !ok {
		return fmt.Errorf("session: 未知主体类型 %q", subjectType)
	}
	return s.revoke(ctx, spec, subjectID, sid)
}

// RevokeByID 按会话 ID 强制下线。
func (s *Store) RevokeByID(ctx context.Context, subjectType, sid string) error {
	spec, ok := subjectSpecs[subjectType]
	if !ok {
		return fmt.Errorf("session: 未知主体类型 %q", subjectType)
	}
	return s.revokeByID(ctx, spec, sid)
}

// RevokeAll 吊销指定主体的全部会话。
func (s *Store) RevokeAll(ctx context.Context, subjectType string, subjectID int64) error {
	spec, ok := subjectSpecs[subjectType]
	if !ok {
		return fmt.Errorf("session: 未知主体类型 %q", subjectType)
	}
	return s.revokeAll(ctx, spec, subjectID)
}

// SetRefresh 写入刷新令牌摘要和过期时间。
func (s *Store) SetRefresh(ctx context.Context, subjectType, sid, tokenHash string, expiresAt time.Time) error {
	spec, ok := subjectSpecs[subjectType]
	if !ok {
		return fmt.Errorf("session: 未知主体类型 %q", subjectType)
	}
	return s.setRefresh(ctx, spec, sid, tokenHash, expiresAt)
}

// RotateRefresh 轮换刷新令牌。
func (s *Store) RotateRefresh(ctx context.Context, subjectType, token string, ttl time.Duration) (int64, string, string, time.Time, error) {
	spec, ok := subjectSpecs[subjectType]
	if !ok {
		return 0, "", "", time.Time{}, fmt.Errorf("session: 未知主体类型 %q", subjectType)
	}
	return s.rotateRefresh(ctx, spec, token, ttl)
}

// CleanupExpired 清理过期会话。
func (s *Store) CleanupExpired(ctx context.Context) (int64, error) {
	return s.cleanupExpired(ctx)
}

// RefreshStore 封装刷新令牌历史的数据库操作。
// 绑定普通 DB 时用于查询/删除，绑定 tx 时用于事务内写入。
type RefreshStore struct {
	db *gorm.DB
}

// NewRefreshStore 创建刷新令牌历史存储。
func NewRefreshStore(db *gorm.DB) *RefreshStore {
	return &RefreshStore{db: db}
}

// Record 记录一个已签发的刷新令牌摘要。
func (s *RefreshStore) Record(ctx context.Context, subjectType, sessionID, tokenHash string, expiresAt time.Time) error {
	if tokenHash == "" {
		return nil
	}
	row := model.RefreshTokenHistory{
		SubjectType: subjectType,
		SessionID:   sessionID,
		TokenHash:   tokenHash,
		ExpiresAt:   expiresAt,
	}
	if err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&row).Error; err != nil {
		return fmt.Errorf("session: 记录刷新令牌历史失败: %w", err)
	}
	return nil
}

// Find 按摘要查历史。未找到返回 nil, nil。
func (s *RefreshStore) Find(ctx context.Context, tokenHash string) (*model.RefreshTokenHistory, error) {
	var row model.RefreshTokenHistory
	err := s.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("session: 查询刷新令牌历史失败: %w", err)
	}
	return &row, nil
}

// Delete 删除某个会话的全部历史令牌。
func (s *RefreshStore) Delete(ctx context.Context, subjectType, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	if err := s.db.WithContext(ctx).
		Where("subject_type = ? AND session_id = ?", subjectType, sessionID).
		Delete(&model.RefreshTokenHistory{}).Error; err != nil {
		return fmt.Errorf("session: 删除刷新令牌历史失败: %w", err)
	}
	return nil
}

// DeleteBySessions 批量删除多个会话的历史令牌。
func (s *RefreshStore) DeleteBySessions(ctx context.Context, subjectType string, sessionIDs []string) error {
	if len(sessionIDs) == 0 {
		return nil
	}
	if err := s.db.WithContext(ctx).
		Where("subject_type = ? AND session_id IN ?", subjectType, sessionIDs).
		Delete(&model.RefreshTokenHistory{}).Error; err != nil {
		return fmt.Errorf("session: 批量删除刷新令牌历史失败: %w", err)
	}
	return nil
}

// Cleanup 清理已过期的历史令牌。
func (s *RefreshStore) Cleanup(ctx context.Context, now time.Time) error {
	if err := s.db.WithContext(ctx).
		Where("expires_at < ?", now).
		Delete(&model.RefreshTokenHistory{}).Error; err != nil {
		return fmt.Errorf("session: 清理刷新令牌历史失败: %w", err)
	}
	return nil
}
