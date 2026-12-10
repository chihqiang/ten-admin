package migrate

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type testRecord struct {
	Version   string `gorm:"size:32;primaryKey"`
	Name      string `gorm:"size:128"`
	AppliedAt time.Time
}

func (testRecord) TableName() string { return "ten_test_schema_migrations" }

type testRow struct {
	ID int64 `gorm:"primaryKey"`
}

func (testRow) TableName() string { return "ten_core_migration_demo" }

func TestRunnerAppliesOnce(t *testing.T) {
	dsn := fmt.Sprintf("file:core_migrate_%d?mode=memory&cache=shared", time.Now().UnixNano())
	database, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	runner := New(&testRecord{}, Migration{
		Version: "1",
		Name:    "create demo",
		Up: func(db *gorm.DB) error {
			return db.AutoMigrate(&testRow{})
		},
		Down: func(db *gorm.DB) error {
			return db.Migrator().DropTable(&testRow{})
		},
	})
	require.NoError(t, runner.Run(context.Background(), database))
	require.NoError(t, runner.Run(context.Background(), database))

	assert.True(t, database.Migrator().HasTable(&testRow{}))
	var count int64
	require.NoError(t, database.Model(&testRecord{}).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

func TestRunnerRollbackLast(t *testing.T) {
	dsn := fmt.Sprintf("file:core_migrate_%d?mode=memory&cache=shared", time.Now().UnixNano())
	database, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	runner := New(&testRecord{}, Migration{
		Version: "1",
		Name:    "create demo",
		Up: func(db *gorm.DB) error {
			return db.AutoMigrate(&testRow{})
		},
		Down: func(db *gorm.DB) error {
			return db.Migrator().DropTable(&testRow{})
		},
	})
	require.NoError(t, runner.Run(context.Background(), database))
	require.NoError(t, runner.RollbackLast(context.Background(), database))

	assert.False(t, database.Migrator().HasTable(&testRow{}))
	var count int64
	require.NoError(t, database.Model(&testRecord{}).Count(&count).Error)
	assert.Zero(t, count)
}
