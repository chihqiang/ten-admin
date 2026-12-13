package migrate

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Migration 是一个可执行的数据库迁移。
type Migration struct {
	Version string
	Name    string
	Up      func(*gorm.DB) error
	Down    func(*gorm.DB) error
}

// Record 是迁移记录模型需要满足的最小接口，由调用方定义具体表名。
type Record interface {
	TableName() string
}

// Runner 按版本顺序执行迁移，并记录已应用版本。
type Runner struct {
	record     Record
	migrations []Migration
}

// New 创建迁移执行器。record 用于创建/查询版本记录表。
func New(record Record, migrations ...Migration) *Runner {
	return &Runner{record: record, migrations: migrations}
}

// Rollback 回滚到 targetVersion（保留该版本），targetVersion 为空时回滚全部。
func (r *Runner) Rollback(ctx context.Context, database *gorm.DB, targetVersion string) error {
	if err := database.WithContext(ctx).AutoMigrate(r.record); err != nil {
		return fmt.Errorf("migrate: 创建迁移记录表失败: %w", err)
	}
	table := r.record.TableName()

	targetIndex := -1
	if targetVersion != "" {
		for i, item := range r.migrations {
			if item.Version == targetVersion {
				targetIndex = i
				break
			}
		}
		if targetIndex == -1 {
			return fmt.Errorf("migrate: 未知回滚目标 %s", targetVersion)
		}
	}

	var appliedVersions []string
	if err := database.WithContext(ctx).Table(table).
		Pluck("version", &appliedVersions).Error; err != nil {
		return fmt.Errorf("migrate: 查询迁移记录失败: %w", err)
	}
	applied := make(map[string]struct{}, len(appliedVersions))
	for _, version := range appliedVersions {
		applied[version] = struct{}{}
	}

	for i := len(r.migrations) - 1; i > targetIndex; i-- {
		item := r.migrations[i]
		if _, ok := applied[item.Version]; !ok {
			continue
		}
		if item.Down == nil {
			return fmt.Errorf("migrate: 版本 %s(%s) 未定义 Down", item.Version, item.Name)
		}
		if err := database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := item.Down(tx); err != nil {
				return err
			}
			return tx.Table(table).Where("version = ?", item.Version).Delete(nil).Error
		}); err != nil {
			return fmt.Errorf("migrate: 版本 %s(%s) 回滚失败: %w", item.Version, item.Name, err)
		}
	}
	return nil
}

// RollbackLast 回滚最后一个已应用版本。
func (r *Runner) RollbackLast(ctx context.Context, database *gorm.DB) error {
	if err := database.WithContext(ctx).AutoMigrate(r.record); err != nil {
		return fmt.Errorf("migrate: 创建迁移记录表失败: %w", err)
	}
	table := r.record.TableName()
	var appliedVersions []string
	if err := database.WithContext(ctx).Table(table).
		Pluck("version", &appliedVersions).Error; err != nil {
		return fmt.Errorf("migrate: 查询迁移记录失败: %w", err)
	}
	applied := make(map[string]struct{}, len(appliedVersions))
	for _, version := range appliedVersions {
		applied[version] = struct{}{}
	}
	for i := len(r.migrations) - 1; i >= 0; i-- {
		if _, ok := applied[r.migrations[i].Version]; !ok {
			continue
		}
		target := ""
		if i > 0 {
			target = r.migrations[i-1].Version
		}
		return r.Rollback(ctx, database, target)
	}
	return nil
}

// Run 执行所有未应用版本。已应用的版本会跳过，重复调用是安全的。
// 迁移过程固定在同一条连接上，并用数据库级锁串行化多实例启动。
func (r *Runner) Run(ctx context.Context, database *gorm.DB) error {
	return database.WithContext(ctx).Connection(func(conn *gorm.DB) error {
		unlock, err := acquireMigrationLock(ctx, conn)
		if err != nil {
			return err
		}
		defer unlock()
		return r.runMigrations(ctx, conn)
	})
}

// acquireMigrationLock 获取迁移专用锁。锁绑定在单条数据库连接上，
// 因此调用方必须把整个迁移过程放在同一个 Connection 回调里。
func acquireMigrationLock(ctx context.Context, database *gorm.DB) (func(), error) {
	switch database.Dialector.Name() {
	case "mysql":
		var got int
		if err := database.WithContext(ctx).
			Raw("SELECT GET_LOCK(?, ?)", "ten_admin_migrate", 30).Scan(&got).Error; err != nil {
			return nil, fmt.Errorf("migrate: 获取迁移锁失败: %w", err)
		}
		if got != 1 {
			return nil, fmt.Errorf("migrate: 获取迁移锁超时")
		}
		return func() {
			_ = database.WithContext(context.Background()).
				Exec("SELECT RELEASE_LOCK(?)", "ten_admin_migrate").Error
		}, nil
	case "postgres":
		const lockKey int64 = 0x74656e61646d696e
		if err := database.WithContext(ctx).
			Exec("SELECT pg_advisory_lock(?)", lockKey).Error; err != nil {
			return nil, fmt.Errorf("migrate: 获取迁移锁失败: %w", err)
		}
		return func() {
			_ = database.WithContext(context.Background()).
				Exec("SELECT pg_advisory_unlock(?)", lockKey).Error
		}, nil
	default:
		// SQLite 单文件写锁已能串行化；多实例 SQLite 不在支持范围。
		return func() {}, nil
	}
}

func (r *Runner) runMigrations(ctx context.Context, database *gorm.DB) error {
	if err := database.WithContext(ctx).AutoMigrate(r.record); err != nil {
		return fmt.Errorf("migrate: 创建迁移记录表失败: %w", err)
	}
	table := r.record.TableName()

	var appliedVersions []string
	if err := database.WithContext(ctx).Table(table).
		Pluck("version", &appliedVersions).Error; err != nil {
		return fmt.Errorf("migrate: 查询迁移记录失败: %w", err)
	}
	applied := make(map[string]struct{}, len(appliedVersions))
	for _, version := range appliedVersions {
		applied[version] = struct{}{}
	}

	for _, item := range r.migrations {
		if _, ok := applied[item.Version]; ok {
			continue
		}
		if err := database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := item.Up(tx); err != nil {
				return err
			}
			return tx.Table(table).Create(map[string]any{
				"version":    item.Version,
				"name":       item.Name,
				"applied_at": time.Now(),
			}).Error
		}); err != nil {
			return fmt.Errorf("migrate: 版本 %s(%s) 执行失败: %w", item.Version, item.Name, err)
		}
	}
	return nil
}
