package common

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/chihqiang/ten-go/core/hash"
	"github.com/chihqiang/ten-go/rest"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrPasswordTooShort 表示密码长度不足。
	ErrPasswordTooShort = rest.NewStatusError(http.StatusBadRequest, "密码长度不符合要求")
	// ErrPasswordTooLong 表示密码超过 bcrypt 支持的 72 字节。
	ErrPasswordTooLong = rest.NewStatusError(http.StatusBadRequest, "密码长度不能超过 72 字节")
	// ErrPasswordTooWeak 表示密码不满足复杂度要求。
	ErrPasswordTooWeak = rest.NewStatusError(http.StatusBadRequest, "密码必须包含大写字母、小写字母、数字或符号")
	// ErrPasswordReused 表示新密码与最近使用过的密码相同。
	ErrPasswordReused = rest.NewStatusError(http.StatusBadRequest, "不能使用最近使用过的密码")
)

// MinPasswordLength 是密码最小长度。
const MinPasswordLength = 8

// PasswordHashCost 是新建密码使用的 bcrypt cost。10 偏低，12 是当前推荐值；
// 已有低成本哈希会在登录成功时自动升级。
const PasswordHashCost = 12

// PasswordLogic 负责密码策略校验、加密、历史记录与落库。
type PasswordLogic struct {
	db     *gorm.DB
	policy config.Password
}

// NewPasswordLogic 创建密码服务，并为未配置的策略补默认值。
func NewPasswordLogic(core *svc.ServiceContext) *PasswordLogic {
	policy := core.Config.Security.Password
	if policy.MinLength < MinPasswordLength {
		policy.MinLength = MinPasswordLength
	}
	if policy.HistoryCount < 0 {
		policy.HistoryCount = 0
	}
	if policy.ExpireDays < 0 {
		policy.ExpireDays = 0
	}
	return &PasswordLogic{db: core.DB, policy: policy}
}

// ExpireDays 返回密码有效天数。
func (s *PasswordLogic) ExpireDays() int { return s.policy.ExpireDays }

// Validate 校验密码长度与配置的字符类别要求。
func (s *PasswordLogic) Validate(plain string) error {
	if utf8.RuneCountInString(plain) < s.policy.MinLength {
		return ErrPasswordTooShort
	}
	if len([]byte(plain)) > 72 {
		return ErrPasswordTooLong
	}
	if s.policy.RequireUpper && !strings.ContainsFunc(plain, unicode.IsUpper) {
		return ErrPasswordTooWeak
	}
	if s.policy.RequireLower && !strings.ContainsFunc(plain, unicode.IsLower) {
		return ErrPasswordTooWeak
	}
	if s.policy.RequireDigit && !strings.ContainsFunc(plain, unicode.IsDigit) {
		return ErrPasswordTooWeak
	}
	if s.policy.RequireSymbol && !strings.ContainsFunc(plain, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsSpace(r)
	}) {
		return ErrPasswordTooWeak
	}
	return nil
}

// Set 校验密码历史，加密并更新密码，同时记录修改时间与历史。
func (s *PasswordLogic) Set(ctx context.Context, account *model.Account, plain string, mustChange bool) error {
	if err := s.checkHistory(ctx, account, plain); err != nil {
		return err
	}
	encoded, err := hash.BcryptHash(plain, PasswordHashCost)
	if err != nil {
		return fmt.Errorf("password: 加密密码失败: %w", err)
	}
	now := time.Now()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(account).Updates(map[string]any{
			"password":             encoded,
			"must_change_password": mustChange,
			"password_changed_at":  now,
		}).Error; err != nil {
			return err
		}
		return s.AddHistory(tx, account.ID, encoded, now)
	})
	if err != nil {
		return fmt.Errorf("password: 更新密码失败: %w", err)
	}
	account.Password = encoded
	account.MustChangePassword = mustChange
	account.PasswordChangedAt = &now
	return nil
}

// AddHistory 写入当前密码哈希，并只保留最近 historyCount 条。
func (s *PasswordLogic) AddHistory(tx *gorm.DB, accountID int64, encoded string, now time.Time) error {
	if s.policy.HistoryCount <= 0 {
		return nil
	}
	history := model.PasswordHistory{
		AccountID: accountID, PasswordHash: encoded, CreatedAt: now,
	}
	if err := tx.Create(&history).Error; err != nil {
		return fmt.Errorf("password: 记录密码历史失败: %w", err)
	}
	var ids []int64
	if err := tx.Model(&model.PasswordHistory{}).
		Where("account_id = ?", accountID).
		Order("id DESC").Offset(s.policy.HistoryCount).Limit(1).
		Pluck("id", &ids).Error; err != nil {
		return fmt.Errorf("password: 查询密码历史失败: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Where("account_id = ? AND id <= ?", accountID, ids[0]).
		Delete(&model.PasswordHistory{}).Error; err != nil {
		return fmt.Errorf("password: 清理密码历史失败: %w", err)
	}
	return nil
}

// checkHistory 校验新密码是否与当前密码或最近 historyCount 次密码重复。
func (s *PasswordLogic) checkHistory(ctx context.Context, account *model.Account, plain string) error {
	if s.policy.HistoryCount <= 0 {
		return nil
	}
	if account.Password != "" && hash.BcryptMatch(account.Password, plain) {
		return ErrPasswordReused
	}
	var hashes []string
	if err := s.db.WithContext(ctx).Model(&model.PasswordHistory{}).
		Where("account_id = ?", account.ID).
		Order("id DESC").Limit(s.policy.HistoryCount).
		Pluck("password_hash", &hashes).Error; err != nil {
		return fmt.Errorf("password: 查询密码历史失败: %w", err)
	}
	for _, encoded := range hashes {
		if hash.BcryptMatch(encoded, plain) {
			return ErrPasswordReused
		}
	}
	return nil
}

// SetUser 校验用户密码历史、加密并更新密码，同时记录修改时间与历史。
// C 端用户与后台账号使用同一套密码策略，避免两套规则漂移。
func (s *PasswordLogic) SetUser(ctx context.Context, user *model.User, plain string) error {
	if err := s.checkUserHistory(ctx, user, plain); err != nil {
		return err
	}
	encoded, err := hash.BcryptHash(plain, PasswordHashCost)
	if err != nil {
		return fmt.Errorf("password: 加密密码失败: %w", err)
	}
	now := time.Now()
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(user).Updates(map[string]any{
			"password":            encoded,
			"password_changed_at": now,
		}).Error; err != nil {
			return err
		}
		return s.addUserHistory(tx, user.ID, encoded, now)
	})
	if err != nil {
		return fmt.Errorf("password: 更新用户密码失败: %w", err)
	}
	user.Password = encoded
	user.PasswordChangedAt = &now
	return nil
}

// addUserHistory 写入用户密码历史，并只保留最近 historyCount 条。
func (s *PasswordLogic) addUserHistory(tx *gorm.DB, userID int64, encoded string, now time.Time) error {
	if s.policy.HistoryCount <= 0 {
		return nil
	}
	history := model.UserPasswordHistory{
		UserID: userID, PasswordHash: encoded, CreatedAt: now,
	}
	if err := tx.Create(&history).Error; err != nil {
		return fmt.Errorf("password: 记录用户密码历史失败: %w", err)
	}
	var ids []int64
	if err := tx.Model(&model.UserPasswordHistory{}).
		Where("user_id = ?", userID).
		Order("id DESC").Offset(s.policy.HistoryCount).Limit(1).
		Pluck("id", &ids).Error; err != nil {
		return fmt.Errorf("password: 查询用户密码历史失败: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Where("user_id = ? AND id <= ?", userID, ids[0]).
		Delete(&model.UserPasswordHistory{}).Error; err != nil {
		return fmt.Errorf("password: 清理用户密码历史失败: %w", err)
	}
	return nil
}

// checkUserHistory 校验新密码是否与当前密码或最近 historyCount 次密码重复。
func (s *PasswordLogic) checkUserHistory(ctx context.Context, user *model.User, plain string) error {
	if s.policy.HistoryCount <= 0 {
		return nil
	}
	if user.Password != "" && hash.BcryptMatch(user.Password, plain) {
		return ErrPasswordReused
	}
	var hashes []string
	if err := s.db.WithContext(ctx).Model(&model.UserPasswordHistory{}).
		Where("user_id = ?", user.ID).
		Order("id DESC").Limit(s.policy.HistoryCount).
		Pluck("password_hash", &hashes).Error; err != nil {
		return fmt.Errorf("password: 查询用户密码历史失败: %w", err)
	}
	for _, encoded := range hashes {
		if hash.BcryptMatch(encoded, plain) {
			return ErrPasswordReused
		}
	}
	return nil
}

// AddUserHistory 记录一次用户密码历史，用于创建账号时保存初始密码。
func (s *PasswordLogic) AddUserHistory(ctx context.Context, userID int64, encoded string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.AddUserHistoryTx(tx, userID, encoded)
	})
}

// AddUserHistoryTx 在调用方事务内记录用户密码历史，保证用户创建与初始
// 密码历史要么同时成功、要么同时回滚。
func (s *PasswordLogic) AddUserHistoryTx(tx *gorm.DB, userID int64, encoded string) error {
	if s.policy.HistoryCount <= 0 {
		return nil
	}
	return s.addUserHistory(tx, userID, encoded, time.Now())
}

// RehashIfNeeded 在账号登录成功后把低成本哈希升级到当前 cost。
// 失败不影响登录，只是下次登录再试。
func (s *PasswordLogic) RehashIfNeeded(ctx context.Context, account *model.Account, plain string) {
	if account == nil || account.Password == "" {
		return
	}
	cost, err := bcrypt.Cost([]byte(account.Password))
	if err != nil || cost >= PasswordHashCost {
		return
	}
	encoded, err := hash.BcryptHash(plain, PasswordHashCost)
	if err != nil {
		return
	}
	if err := s.db.WithContext(ctx).Model(account).Update("password", encoded).Error; err != nil {
		return
	}
	account.Password = encoded
}

// RehashUserIfNeeded 在用户登录成功后把低成本哈希升级到当前 cost。
func (s *PasswordLogic) RehashUserIfNeeded(ctx context.Context, user *model.User, plain string) {
	if user == nil || user.Password == "" {
		return
	}
	cost, err := bcrypt.Cost([]byte(user.Password))
	if err != nil || cost >= PasswordHashCost {
		return
	}
	encoded, err := hash.BcryptHash(plain, PasswordHashCost)
	if err != nil {
		return
	}
	if err := s.db.WithContext(ctx).Model(user).Update("password", encoded).Error; err != nil {
		return
	}
	user.Password = encoded
}
