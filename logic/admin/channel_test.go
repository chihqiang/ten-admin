package admin

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

func TestChannelCRUD(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	channels := NewChannelLogic(&svc.ServiceContext{DB: db})

	created, err := channels.Create(ctx, &ChannelRequest{Code: "wechat", Name: "微信", Sort: 1})
	require.NoError(t, err)
	assert.Equal(t, int8(1), created.Status)

	rows, err := channels.List(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)

	_, err = channels.Create(ctx, &ChannelRequest{Code: "wechat", Name: "重复"})
	assert.Error(t, err)

	status := int8(0)
	updated, err := channels.Update(ctx, created.ID, &ChannelRequest{Code: "wechat", Name: "微信渠道", Status: &status})
	require.NoError(t, err)
	assert.Equal(t, "微信渠道", updated.Name)

	var stored model.Channel
	require.NoError(t, db.First(&stored, created.ID).Error)
	assert.Equal(t, int8(0), stored.Status)

	require.NoError(t, channels.Delete(ctx, created.ID))
	rows, err = channels.List(ctx)
	require.NoError(t, err)
	assert.Empty(t, rows)
}
