package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/chihqiang/ten-go/rest/token"

	"chihqiang/ten-admin/core/httpx"
)

// ClaimSID 是 JWT 中指向会话记录的自定义声明。账号会话和用户会话共用该声明。
const ClaimSID = "sid"

// touchInterval 是刷新会话最后活跃时间的最小间隔，避免每个请求都写库。
const touchInterval = time.Minute

// Meta 是创建会话时采集的客户端信息。
type Meta struct {
	IP        string
	UserAgent string
}

// PageResult 是会话分页结果。

// Session 是会话存储接口。账号会话和用户会话共用同一套生命周期方法，
// 具体实现可以是 GORM，也可以是 Redis。
type Session[T any, Q any] interface {
	Create(ctx context.Context, subjectID int64, expiresAt time.Time, meta Meta) (string, error)
	Validate(ctx context.Context, subjectID int64, sid string) error
	Revoke(ctx context.Context, subjectID int64, sid string) error
	RevokeByID(ctx context.Context, sid string) error
	RevokeAll(ctx context.Context, subjectID int64) error
	SetRefresh(ctx context.Context, sid string, tokenHash string, expiresAt time.Time) error
	RotateRefresh(ctx context.Context, token string, ttl time.Duration) (int64, string, string, time.Time, error)
	List(ctx context.Context, query Q) (*httpx.PageResult[T], error)
	CleanupExpired(ctx context.Context) (int64, error)
}

// AccountSession 是后台账号会话接口。
type AccountSession = Session[AccountItem, AccountListQuery]

// UserSession 是 C 端用户会话接口。
type UserSession = Session[UserItem, UserListQuery]

// SID 从认证中间件写入的上下文读取会话 ID。
func SID(ctx context.Context) (string, bool) {
	value, ok := token.Claim(ctx, ClaimSID)
	if !ok {
		return "", false
	}
	sid, ok := value.(string)
	return sid, ok && sid != ""
}

// NewRefreshToken 生成随机刷新令牌。
func NewRefreshToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("session: 生成刷新令牌失败: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// HashRefreshToken 返回刷新令牌的 SHA-256 摘要，数据库中只保存摘要。
func HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// requireSession 构造会话校验中间件。
