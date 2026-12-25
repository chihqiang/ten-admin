package admin

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestRequestFieldLengthLimits 验证写接口在落库前拒绝超过列宽的字段，
// 避免 MySQL strict mode 下变成 500。
func TestRequestFieldLengthLimits(t *testing.T) {
	ctx := context.Background()
	database := newTestDB(t)
	operator := ensureOperator(t, database)
	tooLong := strings.Repeat("a", 65)

	accounts := newTestAccountLogic(t, database)
	_, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: tooLong, Password: "validpass123",
	})
	assert.ErrorIs(t, err, ErrFieldTooLong)

	roles := newTestRoleLogic(t, database)
	_, err = roles.Create(ctx, operator.ID, &CreateRoleRequest{Code: tooLong, Name: "角色"})
	assert.ErrorIs(t, err, ErrFieldTooLong)

	depts := newTestDeptLogic(t, database)
	_, err = depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: tooLong})
	assert.ErrorIs(t, err, ErrFieldTooLong)

	permissions := newTestPermissionLogic(t, database)
	_, err = permissions.Create(ctx, &CreatePermissionRequest{Code: "custom:long", Name: tooLong})
	assert.ErrorIs(t, err, ErrFieldTooLong)

	tasks, _ := newTestTaskLogic(t)
	_, err = tasks.Create(ctx, &CreateTaskRequest{
		Name: tooLong, CronExpr: "@every 1h", Handler: "test.echo",
	})
	assert.ErrorIs(t, err, ErrFieldTooLong)
}
