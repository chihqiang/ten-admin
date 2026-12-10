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
func (r *Runner) Run(ctx context.Context, database *gorm.DB) error {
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
