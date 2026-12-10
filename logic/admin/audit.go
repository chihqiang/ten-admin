package admin

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chihqiang/ten-go/core/logger"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

const (
	// auditCleanupInterval 是审计日志清理的最小间隔。
	auditCleanupInterval = time.Hour
	// auditErrorBodyLimit 是失败响应体最多保留的字节数。
	auditErrorBodyLimit = 512
)

// AuditLogic 负责操作日志、登录日志的写入与查询。
type AuditLogic struct {
	db        *gorm.DB
	ips       *httpx.IPResolver
	authz     *authz.Authorizer
	enabled   bool
	retention time.Duration
	// lastCleanup 记录上次清理时间（Unix 秒），用于按小时节流。
	lastCleanup atomic.Int64
}

// NewAuditLogic 创建 AuditLogic。
func NewAuditLogic(core *svc.ServiceContext) *AuditLogic {
	cfg := core.Config.Audit
	logic := &AuditLogic{
		db:        core.DB,
		ips:       core.IPResolver,
		authz:     core.Authz,
		enabled:   cfg.Enabled,
		retention: cfg.Retention,
	}
	// 启动后的首个请求不触发清理，避免大表清理拖慢登录；之后按小时节流。
	logic.lastCleanup.Store(time.Now().Unix())
	return logic
}

// Enabled 报告是否写入审计日志。
func (l *AuditLogic) Enabled() bool {
	return l != nil && l.enabled
}

// RecordLogin 写入一条登录日志。nil 或关闭审计时静默跳过。
func (l *AuditLogic) RecordLogin(ctx context.Context, entry model.LoginLog) {
	if !l.Enabled() {
		return
	}
	entry.Username = kit.TruncateString(entry.Username, 64)
	entry.IP = kit.TruncateString(entry.IP, 64)
	entry.UserAgent = kit.TruncateString(entry.UserAgent, 255)
	entry.RequestID = kit.TruncateString(entry.RequestID, 64)
	if err := l.db.WithContext(ctx).Create(&entry).Error; err != nil {
		logger.WarnCtx(ctx, "audit: 写入登录日志失败", logger.Err(err))
		return
	}
	l.cleanupIfNeeded(ctx)
}

// scopedByAccount 按操作者的数据范围过滤带 account_id 的资源。
// authz 为 nil 时不做限制，便于不依赖授权器的单元测试。
func (l *AuditLogic) scopedByAccount(ctx context.Context, operatorID int64, db *gorm.DB) (*gorm.DB, error) {
	if l.authz == nil {
		return db, nil
	}
	ids, all, err := l.authz.VisibleAccountIDs(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	if all {
		return db, nil
	}
	if len(ids) == 0 {
		return db.Where("1 = 0"), nil
	}
	return db.Where("account_id IN ?", ids), nil
}

// ListOperationsQuery 是操作日志查询条件。
type ListOperationsQuery struct {
	Page       int
	Size       int
	AccountID  int64
	Username   string
	Action     string
	TargetType string
	Status     *int
	StartTime  time.Time
	EndTime    time.Time
}

// ListOperations 分页查询操作日志。结果按操作者的数据范围过滤。
func (l *AuditLogic) ListOperations(ctx context.Context, operatorID int64, query ListOperationsQuery) (*httpx.PageResult[model.OperationLog], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)

	db, err := l.scopedByAccount(ctx, operatorID,
		l.db.WithContext(ctx).Model(&model.OperationLog{}))
	if err != nil {
		return nil, err
	}
	if query.AccountID > 0 {
		db = db.Where("account_id = ?", query.AccountID)
	}
	if username := strings.TrimSpace(query.Username); username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	if action := strings.TrimSpace(query.Action); action != "" {
		db = db.Where("action LIKE ?", "%"+action+"%")
	}
	if targetType := strings.TrimSpace(query.TargetType); targetType != "" {
		db = db.Where("target_type = ?", targetType)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if !query.StartTime.IsZero() {
		db = db.Where("created_at >= ?", query.StartTime)
	}
	if !query.EndTime.IsZero() {
		db = db.Where("created_at <= ?", query.EndTime)
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("audit: 统计操作日志失败: %w", err)
	}

	var logs []model.OperationLog
	if err := db.Order("id DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("audit: 查询操作日志失败: %w", err)
	}
	if logs == nil {
		logs = []model.OperationLog{}
	}
	// 查询返回前统一对请求体脱敏，避免敏感字段外泄。
	for i := range logs {
		logs[i].RequestBody = kit.RedactSensitiveJSON(logs[i].RequestBody)
	}
	return &httpx.PageResult[model.OperationLog]{List: logs, Page: page, Size: size, Total: total}, nil
}

// ListLoginsQuery 是登录日志查询条件。
type ListLoginsQuery struct {
	Page      int
	Size      int
	Username  string
	IP        string
	Success   *bool
	StartTime time.Time
	EndTime   time.Time
}

// ListLogins 分页查询登录日志。结果按操作者的数据范围过滤。
func (l *AuditLogic) ListLogins(ctx context.Context, operatorID int64, query ListLoginsQuery) (*httpx.PageResult[model.LoginLog], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)

	db, err := l.scopedByAccount(ctx, operatorID,
		l.db.WithContext(ctx).Model(&model.LoginLog{}))
	if err != nil {
		return nil, err
	}
	if username := strings.TrimSpace(query.Username); username != "" {
		db = db.Where("username LIKE ?", "%"+username+"%")
	}
	if ip := strings.TrimSpace(query.IP); ip != "" {
		db = db.Where("ip = ?", ip)
	}
	if query.Success != nil {
		db = db.Where("success = ?", *query.Success)
	}
	if !query.StartTime.IsZero() {
		db = db.Where("created_at >= ?", query.StartTime)
	}
	if !query.EndTime.IsZero() {
		db = db.Where("created_at <= ?", query.EndTime)
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("audit: 统计登录日志失败: %w", err)
	}

	var logs []model.LoginLog
	if err := db.Order("id DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("audit: 查询登录日志失败: %w", err)
	}
	if logs == nil {
		logs = []model.LoginLog{}
	}
	return &httpx.PageResult[model.LoginLog]{List: logs, Page: page, Size: size, Total: total}, nil
}

// cleanupIfNeeded 按小时节流清理超过保留期的日志。
func (l *AuditLogic) cleanupIfNeeded(ctx context.Context) {
	if l.retention <= 0 {
		return
	}
	now := time.Now().Unix()
	last := l.lastCleanup.Load()
	if now-last < int64(auditCleanupInterval/time.Second) {
		return
	}
	if !l.lastCleanup.CompareAndSwap(last, now) {
		return
	}

	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if _, err := l.CleanupNow(cleanupCtx); err != nil {
		logger.WarnCtx(cleanupCtx, "audit: 清理审计日志失败", logger.Err(err))
	}
}

// CleanupNow 立即清理超过保留期的操作日志与登录日志。
func (l *AuditLogic) CleanupNow(ctx context.Context) (string, error) {
	if l.retention <= 0 {
		return "保留期为 0，跳过清理", nil
	}
	cutoff := time.Now().Add(-l.retention)
	result := l.db.WithContext(ctx).
		Where("created_at < ?", cutoff).Delete(&model.OperationLog{})
	if result.Error != nil {
		return "", fmt.Errorf("audit: 清理操作日志失败: %w", result.Error)
	}
	operationCount := result.RowsAffected
	result = l.db.WithContext(ctx).
		Where("created_at < ?", cutoff).Delete(&model.LoginLog{})
	if result.Error != nil {
		return "", fmt.Errorf("audit: 清理登录日志失败: %w", result.Error)
	}
	return fmt.Sprintf("清理操作日志 %d 条、登录日志 %d 条",
		operationCount, result.RowsAffected), nil
}
