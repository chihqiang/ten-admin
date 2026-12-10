package common

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// TestAttachmentExistsByPath 验证静态文件访问只放行仍有效附件记录。
func TestAttachmentExistsByPath(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	l := NewAttachmentLogic(&svc.ServiceContext{DB: database})

	attachment := model.Attachment{
		Name: "a.png", Path: "2026/11/a.png", Driver: "local", Hash: "h",
	}
	require.NoError(t, database.Create(&attachment).Error)

	ok, err := l.ExistsByPath(ctx, "2026/11/a.png", "local")
	require.NoError(t, err)
	assert.True(t, ok)

	require.NoError(t, database.Delete(&attachment).Error)
	ok, err = l.ExistsByPath(ctx, "2026/11/a.png", "local")
	require.NoError(t, err)
	assert.False(t, ok)
}
