package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/config"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/svc"
)

func TestUserGroupAndUserCRUD(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	users := NewUserLogic(&svc.ServiceContext{
		DB:     database,
		Config: config.Config{Security: config.Security{Password: config.Password{MinLength: 8}}},
	})

	group, err := users.CreateGroup(ctx, &CreateUserGroupRequest{
		Name: "普通用户", Sort: 1,
	})
	require.NoError(t, err)
	require.NotZero(t, group.ID)

	user, err := users.Create(ctx, &CreateUserRequest{
		Username: "user001", Password: "password123",
		Nickname: "测试用户", GroupID: group.ID,
	})
	require.NoError(t, err)
	require.NotZero(t, user.ID)
	assert.Equal(t, group.ID, user.GroupID)
	assert.Empty(t, user.Password, "密码不应出现在返回结果中")

	page, err := users.List(ctx, ListUsersQuery{})
	require.NoError(t, err)
	assert.EqualValues(t, 1, page.Total)
	require.Len(t, page.List, 1)

	// 用户名重复。
	_, err = users.Create(ctx, &CreateUserRequest{
		Username: "user001", Password: "password123",
	})
	assert.ErrorIs(t, err, ErrUserUsernameExists)

	// 用户组下还有用户时不能删除。
	assert.ErrorIs(t, users.DeleteGroup(ctx, group.ID), ErrUserGroupInUse)

	// 重置密码与状态。
	require.NoError(t, users.ResetPassword(ctx, user.ID, "newpassword123"))
	require.NoError(t, users.SetStatus(ctx, user.ID, 0))

	// 删除用户后可以删除用户组，并且可以重新使用同一用户名。
	require.NoError(t, users.Delete(ctx, user.ID))
	recreated, err := users.Create(ctx, &CreateUserRequest{
		Username: "user001", Password: "password123",
	})
	require.NoError(t, err, "软删除后应允许重新创建同名用户")
	require.NoError(t, users.Delete(ctx, recreated.ID))
	require.NoError(t, users.DeleteGroup(ctx, group.ID))
}

// TestResetPasswordRejectsReuse 验证 C 端用户密码历史生效，旧密码不能再次使用。
func TestResetPasswordRejectsReuse(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	users := NewUserLogic(&svc.ServiceContext{
		DB: database,
		Config: config.Config{Security: config.Security{
			Password: config.Password{MinLength: 8, HistoryCount: 5},
		}},
	})

	user, err := users.Create(ctx, &CreateUserRequest{
		Username: "reuse001", Password: "password123",
	})
	require.NoError(t, err)
	require.NoError(t, users.ResetPassword(ctx, user.ID, "newpassword123"))

	// 改回旧密码必须被历史拦截。
	assert.ErrorIs(t, users.ResetPassword(ctx, user.ID, "password123"),
		commonlogic.ErrPasswordReused)
	// 当前密码同样不能复用。
	assert.ErrorIs(t, users.ResetPassword(ctx, user.ID, "newpassword123"),
		commonlogic.ErrPasswordReused)
}
