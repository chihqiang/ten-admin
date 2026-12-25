package database

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/database/migrations"
	"chihqiang/ten-admin/model"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:db_%d?mode=memory&cache=shared", time.Now().UnixNano())
	database, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: dsn})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(database) })
	require.NoError(t, Migrate(database))
	return database
}

func TestMigrateUsesTenPrefix(t *testing.T) {
	dsn := fmt.Sprintf("file:db_prefix_%d?mode=memory&cache=shared", time.Now().UnixNano())
	database, err := orm.New(orm.Config{
		Driver:   orm.DriverSQLite,
		Database: dsn,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(database) })
	require.NoError(t, Migrate(database))

	for _, table := range []string{
		"ten_accounts", "ten_roles", "ten_permissions", "ten_permission_groups", "ten_depts",
		"ten_sessions", "ten_login_attempts", "ten_operation_logs", "ten_login_logs",
		"ten_scheduled_tasks", "ten_task_runs", "ten_attachments", "ten_password_histories",
		"ten_refresh_token_histories", "ten_account_identities", "ten_regions", "ten_user_addresses", "ten_channels", "ten_schema_migrations",
		"ten_account_roles", "ten_role_permissions",
	} {
		assert.True(t, database.Migrator().HasTable(table), "缺少表 %s", table)
	}
	assert.False(t, database.Migrator().HasTable("accounts"))
	assert.False(t, database.Migrator().HasTable("account_roles"))
	assert.False(t, database.Migrator().HasTable("ten_role_depts"))
}

func TestMigrateRecordsVersionAndIsIdempotent(t *testing.T) {
	database := newTestDB(t)

	var count int64
	require.NoError(t, database.Model(&SchemaMigration{}).Count(&count).Error)
	assert.Equal(t, int64(len(migrations.All())), count)

	require.NoError(t, Migrate(database))
	require.NoError(t, database.Model(&SchemaMigration{}).Count(&count).Error)
	assert.Equal(t, int64(len(migrations.All())), count, "重复执行不应重复记录版本")

	var record SchemaMigration
	require.NoError(t, database.First(&record, "version = ?", "202611240001").Error)
	assert.Equal(t, "initial schema", record.Name)
	assert.False(t, record.AppliedAt.IsZero())
}

func TestRollbackLastDropsSchema(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)

	for {
		var applied int64
		require.NoError(t, database.Model(&SchemaMigration{}).Count(&applied).Error)
		if applied == 0 {
			break
		}
		require.NoError(t, RollbackLast(ctx, database))
	}
	assert.False(t, database.Migrator().HasTable("ten_channels"))
	assert.False(t, database.Migrator().HasTable("ten_regions"))
	assert.False(t, database.Migrator().HasTable("ten_accounts"))
	assert.False(t, database.Migrator().HasTable("ten_role_permissions"))
	assert.False(t, database.Migrator().HasTable("ten_permissions"))
	assert.False(t, database.Migrator().HasTable("ten_permission_groups"))
	assert.False(t, database.Migrator().HasTable("ten_refresh_token_histories"))
	assert.False(t, database.Migrator().HasTable("ten_account_identities"))

	var count int64
	require.NoError(t, database.Model(&SchemaMigration{}).Count(&count).Error)
	assert.Zero(t, count)

	// 回滚后可以重新迁移。
	require.NoError(t, Migrate(database))
	assert.True(t, database.Migrator().HasTable("ten_accounts"))
	assert.True(t, database.Migrator().HasTable("ten_refresh_token_histories"))
	assert.True(t, database.Migrator().HasTable("ten_account_identities"))
}

// TestMigrateCreatesPerformanceIndexes 验证初始迁移会创建高频查询索引。
func TestMigrateCreatesPerformanceIndexes(t *testing.T) {
	database := newTestDB(t)
	indexes := []struct {
		model any
		name  string
	}{
		{&model.Account{}, "idx_ten_accounts_status"},
		{&model.User{}, "idx_ten_users_status"},
		{&model.User{}, "idx_ten_users_last_login_at"},
		{&model.User{}, "idx_ten_users_created_at"},
		{&model.LoginAttempt{}, "idx_ten_login_attempts_updated_at"},
		{&model.TaskRun{}, "idx_ten_task_runs_task_started"},
		{&model.Attachment{}, "idx_ten_attachments_path_driver"},
		{&model.UserAssetLog{}, "idx_ten_user_asset_logs_user_type"},
	}
	for _, item := range indexes {
		assert.True(t, database.Migrator().HasIndex(item.model, item.name), "缺少索引 %s", item.name)
	}
}
