package admin

import (
	"context"
	"testing"

	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// newTestAttachmentLogic 使用指定依赖组装后台 AttachmentLogic。
func newTestAttachmentLogic(t *testing.T, database *gorm.DB, store tenstorage.Storage, driver string) *AttachmentLogic {
	t.Helper()
	return NewAttachmentLogic(&svc.ServiceContext{
		DB:      database,
		Storage: store,
		Config:  config.Config{Storage: config.Storage{Config: tenstorage.Config{Driver: tenstorage.Driver(driver)}}},
	})
}

func TestAttachmentCleanupDeleted(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	store, err := tenstorage.NewLocal(&tenstorage.LocalConfig{RootDir: t.TempDir(), URL: "/uploads"})
	require.NoError(t, err)
	files := newTestAttachmentLogic(t, database, store, "local")

	require.NoError(t, store.Write(ctx, "2026/11/a.png", []byte("data")))
	attachment := model.Attachment{
		Name: "a.png", Path: "2026/11/a.png", URL: "/uploads/2026/11/a.png",
		Driver: "local", Mime: "image/png", Size: 4, Hash: "hash",
	}
	require.NoError(t, database.Create(&attachment).Error)
	require.NoError(t, database.Delete(&attachment).Error)

	message, err := files.CleanupDeleted(ctx)
	require.NoError(t, err)
	assert.Contains(t, message, "清理已删除附件 1 条")

	exists, err := store.Exists(ctx, "2026/11/a.png")
	require.NoError(t, err)
	assert.False(t, exists)

	var count int64
	require.NoError(t, database.Unscoped().Model(&model.Attachment{}).Count(&count).Error)
	assert.Zero(t, count)
}

// TestAttachmentListFilters 验证列表按 MIME 过滤时使用的列名与模型一致。
func TestAttachmentListFilters(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	l := newTestAttachmentLogic(t, database, nil, "")

	first := model.Attachment{
		Name: "first.png", Path: "2026/11/first.png", Driver: "local",
		Mime: "image/png", Size: 4, Hash: "h1", UploaderType: model.UploaderTypeAccount, UploaderID: 7,
	}
	second := model.Attachment{
		Name: "second.jpg", Path: "2026/11/second.jpg", Driver: "local",
		Mime: "image/jpeg", Size: 8, Hash: "h2", UploaderType: model.UploaderTypeAccount, UploaderID: 9,
	}
	require.NoError(t, database.Create(&first).Error)
	require.NoError(t, database.Create(&second).Error)

	byMime, err := l.List(ctx, 0, ListAttachmentsQuery{Mime: "image/jpeg"})
	require.NoError(t, err)
	require.Len(t, byMime.List, 1)
	assert.Equal(t, second.ID, byMime.List[0].ID)

	all, err := l.List(ctx, 0, ListAttachmentsQuery{})
	require.NoError(t, err)
	assert.EqualValues(t, 2, all.Total)
}
