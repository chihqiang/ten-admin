package admin

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/chihqiang/ten-go/core/redisx"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/permission"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// AccountStats 是账号状态统计。
type AccountStats struct {
	Total    int64 `json:"total"`
	Enabled  int64 `json:"enabled"`
	Disabled int64 `json:"disabled"`
}

// UserStats 是 C 端用户状态统计。
type UserStats struct {
	Total    int64 `json:"total"`
	Enabled  int64 `json:"enabled"`
	Disabled int64 `json:"disabled"`
	TodayNew int64 `json:"todayNew"`
}

// TaskStats 是定时任务状态统计。
type TaskStats struct {
	Total   int64 `json:"total"`
	Enabled int64 `json:"enabled"`
}

// LoginStats 是登录结果统计。
type LoginStats struct {
	Success int64 `json:"success"`
	Failed  int64 `json:"failed"`
}

// LoginTrendPoint 是某一天的登录趋势。
type LoginTrendPoint struct {
	Date    string `json:"date"`
	Success int64  `json:"success"`
	Failed  int64  `json:"failed"`
}

// DashboardSummary 是仪表盘首页数据。
type DashboardSummary struct {
	Accounts           AccountStats         `json:"accounts"`
	Users              UserStats            `json:"users"`
	Roles              int64                `json:"roles"`
	Depts              int64                `json:"depts"`
	Menus              int64                `json:"menus"`
	Attachments        int64                `json:"attachments"`
	Tasks              TaskStats            `json:"tasks"`
	OnlineSessions     int64                `json:"onlineSessions"`
	UserOnlineSessions int64                `json:"userOnlineSessions"`
	Today              LoginStats           `json:"today"`
	UserTodayLogins    int64                `json:"userTodayLogins"`
	LoginTrend         []LoginTrendPoint    `json:"loginTrend"`
	RecentOperations   []model.OperationLog `json:"recentOperations"`
	RecentLogins       []model.LoginLog     `json:"recentLogins"`
}

// MemoryStats 是进程内存快照。
type MemoryStats struct {
	Alloc       uint64 `json:"alloc"`
	TotalAlloc  uint64 `json:"totalAlloc"`
	Sys         uint64 `json:"sys"`
	HeapAlloc   uint64 `json:"heapAlloc"`
	HeapInuse   uint64 `json:"heapInuse"`
	HeapObjects uint64 `json:"heapObjects"`
	NumGC       uint32 `json:"numGc"`
}

// DBStatus 是数据库连接池状态。
type DBStatus struct {
	MaxOpenConnections int    `json:"maxOpenConnections"`
	OpenConnections    int    `json:"openConnections"`
	InUse              int    `json:"inUse"`
	Idle               int    `json:"idle"`
	WaitCount          int64  `json:"waitCount"`
	WaitDurationMs     int64  `json:"waitDurationMs"`
	Error              string `json:"error,omitempty"`
}

// RedisStatus 是 Redis 连通性状态。
type RedisStatus struct {
	Enabled   bool   `json:"enabled"`
	OK        bool   `json:"ok"`
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}

// SystemStatus 是系统监控页数据。
type SystemStatus struct {
	StartedAt     time.Time   `json:"startedAt"`
	UptimeSeconds int64       `json:"uptimeSeconds"`
	GoVersion     string      `json:"goVersion"`
	NumCPU        int         `json:"numCpu"`
	Goroutines    int         `json:"goroutines"`
	Memory        MemoryStats `json:"memory"`
	DB            DBStatus    `json:"db"`
	Redis         RedisStatus `json:"redis"`
	Storage       string      `json:"storage"`
}

// DashboardLogic 聚合仪表盘与系统监控数据。
type DashboardLogic struct {
	db            *gorm.DB
	redis         *redisx.Client
	authz         *authz.Authorizer
	startedAt     time.Time
	storageDriver string
}

// NewDashboardLogic 创建 DashboardLogic。core.Authz 为 nil 时不限制数据范围。
func NewDashboardLogic(core *svc.ServiceContext) *DashboardLogic {
	return &DashboardLogic{
		db:            core.DB,
		redis:         core.Redis,
		authz:         core.Authz,
		startedAt:     time.Now(),
		storageDriver: string(core.Config.Storage.Driver),
	}
}

// Summary 返回当前操作者数据范围内的仪表盘统计、趋势与最近日志。
func (l *DashboardLogic) Summary(ctx context.Context, operatorID int64) (*DashboardSummary, error) {
	all, predicate, err := l.scope(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	visibleIDs, err := l.visibleAccountIDs(ctx, predicate, all)
	if err != nil {
		return nil, err
	}

	accounts, err := l.countAccounts(ctx, predicate, all)
	if err != nil {
		return nil, err
	}
	users, err := l.countUsers(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := l.count(ctx, &model.Role{}, "")
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计角色失败: %w", err)
	}
	depts, err := l.countDepts(ctx, predicate, all)
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计部门失败: %w", err)
	}
	menus, err := l.count(ctx, &model.Menu{}, "")
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计菜单失败: %w", err)
	}
	attachments, err := l.countByAccounts(ctx, &model.Attachment{}, "uploader_id", visibleIDs, all, "uploader_type = ?", model.UploaderTypeAccount)
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计附件失败: %w", err)
	}
	taskTotal, err := l.count(ctx, &model.ScheduledTask{}, "")
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计任务失败: %w", err)
	}
	taskEnabled, err := l.count(ctx, &model.ScheduledTask{}, "status = ?", model.StatusEnabled)
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计启用任务失败: %w", err)
	}
	online, err := l.countByAccounts(ctx, &model.Session{}, "subject_id", visibleIDs, all,
		"subject_type = ? AND expires_at > ?", model.SessionSubjectAccount, time.Now())
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计在线会话失败: %w", err)
	}
	now := time.Now()
	userOnline, err := l.count(ctx, &model.Session{},
		"subject_type = ? AND expires_at > ?", model.SessionSubjectUser, now)
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计用户在线会话失败: %w", err)
	}
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	userTodayLogins, err := l.count(ctx, &model.User{}, "last_login_at >= ?", todayStart)
	if err != nil {
		return nil, fmt.Errorf("dashboard: 统计今日登录用户失败: %w", err)
	}

	trend, today, err := l.loginTrend(ctx, 7, visibleIDs, all)
	if err != nil {
		return nil, err
	}

	// 最近日志属于审计数据：除了数据范围，还要求对应审计权限码。
	operations := make([]model.OperationLog, 0)
	if can, err := l.can(ctx, operatorID, permission.AuditOperationList); err != nil {
		return nil, err
	} else if can {
		query := l.db.WithContext(ctx).Order("id DESC").Limit(10)
		if !all {
			if len(visibleIDs) == 0 {
				query = query.Where("1 = 0")
			} else {
				query = query.Where("account_id IN ?", visibleIDs)
			}
		}
		if err := query.Find(&operations).Error; err != nil {
			return nil, fmt.Errorf("dashboard: 查询最近操作失败: %w", err)
		}
	}
	if operations == nil {
		operations = []model.OperationLog{}
	}
	// 仪表盘展示前统一对请求体脱敏，避免敏感字段外泄。
	for i := range operations {
		operations[i].RequestBody = kit.RedactSensitiveJSON(operations[i].RequestBody)
	}
	logins := make([]model.LoginLog, 0)
	if can, err := l.can(ctx, operatorID, permission.AuditLoginList); err != nil {
		return nil, err
	} else if can {
		query := l.db.WithContext(ctx).Order("id DESC").Limit(10)
		if !all {
			if len(visibleIDs) == 0 {
				query = query.Where("1 = 0")
			} else {
				query = query.Where("account_id IN ?", visibleIDs)
			}
		}
		if err := query.Find(&logins).Error; err != nil {
			return nil, fmt.Errorf("dashboard: 查询最近登录失败: %w", err)
		}
	}
	if logins == nil {
		logins = []model.LoginLog{}
	}

	return &DashboardSummary{
		Accounts:           accounts,
		Users:              users,
		Roles:              roles,
		Depts:              depts,
		Menus:              menus,
		Attachments:        attachments,
		Tasks:              TaskStats{Total: taskTotal, Enabled: taskEnabled},
		OnlineSessions:     online,
		UserOnlineSessions: userOnline,
		Today:              today,
		UserTodayLogins:    userTodayLogins,
		LoginTrend:         trend,
		RecentOperations:   operations,
		RecentLogins:       logins,
	}, nil
}

// System 返回运行时、数据库连接池与 Redis 状态。
func (l *DashboardLogic) System(ctx context.Context) *SystemStatus {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)

	dbStatus := DBStatus{}
	if sqlDB, err := l.db.DB(); err != nil {
		dbStatus.Error = err.Error()
	} else {
		stats := sqlDB.Stats()
		dbStatus = DBStatus{
			MaxOpenConnections: stats.MaxOpenConnections,
			OpenConnections:    stats.OpenConnections,
			InUse:              stats.InUse,
			Idle:               stats.Idle,
			WaitCount:          stats.WaitCount,
			WaitDurationMs:     stats.WaitDuration.Milliseconds(),
		}
	}

	redisStatus := RedisStatus{Enabled: l.redis != nil}
	if l.redis != nil {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		start := time.Now()
		if err := l.redis.Ping(pingCtx); err != nil {
			redisStatus.Error = err.Error()
		} else {
			redisStatus.OK = true
			redisStatus.LatencyMs = time.Since(start).Milliseconds()
		}
	}

	return &SystemStatus{
		StartedAt:     l.startedAt,
		UptimeSeconds: int64(time.Since(l.startedAt).Seconds()),
		GoVersion:     runtime.Version(),
		NumCPU:        runtime.NumCPU(),
		Goroutines:    runtime.NumGoroutine(),
		Memory: MemoryStats{
			Alloc:       memory.Alloc,
			TotalAlloc:  memory.TotalAlloc,
			Sys:         memory.Sys,
			HeapAlloc:   memory.HeapAlloc,
			HeapInuse:   memory.HeapInuse,
			HeapObjects: memory.HeapObjects,
			NumGC:       memory.NumGC,
		},
		DB:      dbStatus,
		Redis:   redisStatus,
		Storage: l.storageDriver,
	}
}

// scope 返回操作者的数据范围；authorizer 为 nil 时视为不限制（测试用）。
func (l *DashboardLogic) scope(ctx context.Context, operatorID int64) (bool, authz.Predicate, error) {
	if l.authz == nil {
		return true, authz.Predicate{All: true}, nil
	}
	predicate, err := l.authz.Predicate(ctx, operatorID)
	if err != nil {
		return false, authz.Predicate{}, err
	}
	return predicate.All, predicate, nil
}

// visibleAccountIDs 把数据范围展开为可见账号 ID；all 为真时返回 nil。
func (l *DashboardLogic) visibleAccountIDs(ctx context.Context, predicate authz.Predicate, all bool) ([]int64, error) {
	if all {
		return nil, nil
	}
	var ids []int64
	if err := predicate.FilterAccounts(l.db.WithContext(ctx).Model(&model.Account{})).
		Pluck("id", &ids).Error; err != nil {
		return nil, fmt.Errorf("dashboard: 查询可见账号失败: %w", err)
	}
	return ids, nil
}

// can 在 authorizer 缺失时放行，便于不依赖授权器的单元测试。
func (l *DashboardLogic) can(ctx context.Context, operatorID int64, perm string) (bool, error) {
	if l.authz == nil {
		return true, nil
	}
	return l.authz.Can(ctx, operatorID, perm)
}

func (l *DashboardLogic) countAccounts(ctx context.Context, predicate authz.Predicate, all bool) (AccountStats, error) {
	base := l.db.WithContext(ctx).Model(&model.Account{})
	if !all {
		base = predicate.FilterAccounts(base)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return AccountStats{}, fmt.Errorf("dashboard: 统计账号失败: %w", err)
	}
	var enabled int64
	enabledQuery := l.db.WithContext(ctx).Model(&model.Account{}).
		Where("status = ?", model.StatusEnabled)
	if !all {
		enabledQuery = predicate.FilterAccounts(enabledQuery)
	}
	if err := enabledQuery.Count(&enabled).Error; err != nil {
		return AccountStats{}, fmt.Errorf("dashboard: 统计启用账号失败: %w", err)
	}
	return AccountStats{Total: total, Enabled: enabled, Disabled: total - enabled}, nil
}

func (l *DashboardLogic) countUsers(ctx context.Context) (UserStats, error) {
	var total int64
	if err := l.db.WithContext(ctx).Model(&model.User{}).Count(&total).Error; err != nil {
		return UserStats{}, fmt.Errorf("dashboard: 统计用户失败: %w", err)
	}
	var enabled int64
	if err := l.db.WithContext(ctx).Model(&model.User{}).
		Where("status = ?", model.StatusEnabled).Count(&enabled).Error; err != nil {
		return UserStats{}, fmt.Errorf("dashboard: 统计启用用户失败: %w", err)
	}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var todayNew int64
	if err := l.db.WithContext(ctx).Model(&model.User{}).
		Where("created_at >= ?", todayStart).Count(&todayNew).Error; err != nil {
		return UserStats{}, fmt.Errorf("dashboard: 统计今日新增用户失败: %w", err)
	}
	return UserStats{Total: total, Enabled: enabled, Disabled: total - enabled, TodayNew: todayNew}, nil
}

func (l *DashboardLogic) countDepts(ctx context.Context, predicate authz.Predicate, all bool) (int64, error) {
	if all {
		return l.count(ctx, &model.Dept{}, "")
	}
	if len(predicate.DeptIDs) == 0 {
		return 0, nil
	}
	return l.count(ctx, &model.Dept{}, "id IN ?", predicate.DeptIDs)
}

// countByAccounts 统计按账号归属的资源。all 为真时不加限制；可见账号为空
// 时直接返回 0，避免拼出 IN () 或误统计。
func (l *DashboardLogic) countByAccounts(ctx context.Context, entity any, column string, ids []int64, all bool, where string, args ...any) (int64, error) {
	if !all && len(ids) == 0 {
		return 0, nil
	}
	query := l.db.WithContext(ctx).Model(entity)
	if where != "" {
		query = query.Where(where, args...)
	}
	if !all {
		query = query.Where(column+" IN ?", ids)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (l *DashboardLogic) count(ctx context.Context, entity any, where string, args ...any) (int64, error) {
	query := l.db.WithContext(ctx).Model(entity)
	if where != "" {
		query = query.Where(where, args...)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// loginTrend 返回最近 days 天（含今天）的登录趋势与今天统计。
func (l *DashboardLogic) loginTrend(ctx context.Context, days int, ids []int64, all bool) ([]LoginTrendPoint, LoginStats, error) {
	if days <= 0 {
		days = 7
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	start := today.AddDate(0, 0, -(days - 1))

	query := l.db.WithContext(ctx).
		Select("success", "created_at").
		Where("created_at >= ?", start)
	if !all {
		if len(ids) == 0 {
			query = query.Where("1 = 0")
		} else {
			query = query.Where("account_id IN ?", ids)
		}
	}
	var logs []model.LoginLog
	if err := query.Find(&logs).Error; err != nil {
		return nil, LoginStats{}, fmt.Errorf("dashboard: 查询登录趋势失败: %w", err)
	}

	points := make([]LoginTrendPoint, days)
	index := make(map[string]int, days)
	for i := 0; i < days; i++ {
		date := start.AddDate(0, 0, i).Format("2006-01-02")
		points[i] = LoginTrendPoint{Date: date}
		index[date] = i
	}
	for _, log := range logs {
		date := log.CreatedAt.In(now.Location()).Format("2006-01-02")
		i, ok := index[date]
		if !ok {
			continue
		}
		if log.Success {
			points[i].Success++
		} else {
			points[i].Failed++
		}
	}
	last := points[days-1]
	return points, LoginStats{Success: last.Success, Failed: last.Failed}, nil
}
