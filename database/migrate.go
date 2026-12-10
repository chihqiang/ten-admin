package database

import (
	"context"
	"time"

	"gorm.io/gorm"

	"chihqiang/ten-admin/database/migrate"
	dbmigrations "chihqiang/ten-admin/database/migrations"
)

// SchemaMigration 记录已执行的数据库迁移版本。
type SchemaMigration struct {
	Version   string    `gorm:"size:32;primaryKey" json:"version"`
	Name      string    `gorm:"size:128" json:"name"`
	AppliedAt time.Time `json:"appliedAt"`
}

// TableName 返回迁移记录表名。
func (SchemaMigration) TableName() string { return "ten_schema_migrations" }

// Migrate 按版本执行未应用的迁移，每次启动调用都是安全的。
func Migrate(database *gorm.DB) error {
	return migrate.New(&SchemaMigration{}, dbmigrations.All()...).Run(context.Background(), database)
}

// Rollback 回滚到 targetVersion（保留该版本），targetVersion 为空时回滚全部。
func Rollback(ctx context.Context, database *gorm.DB, targetVersion string) error {
	return migrate.New(&SchemaMigration{}, dbmigrations.All()...).
		Rollback(ctx, database, targetVersion)
}

// RollbackLast 回滚最后一个已应用版本。
func RollbackLast(ctx context.Context, database *gorm.DB) error {
	return migrate.New(&SchemaMigration{}, dbmigrations.All()...).
		RollbackLast(ctx, database)
}
