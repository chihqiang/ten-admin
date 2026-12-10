package admin

import (
	"context"
	"testing"

	"github.com/chihqiang/ten-go/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// newTestDeptLogic 组装 DeptLogic。
func newTestDeptLogic(t *testing.T, database *gormDB) *DeptLogic {
	t.Helper()
	return NewDeptLogic(&svc.ServiceContext{DB: database, Authz: newTestAuthorizer(t, database)})
}

func TestCreateDept(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	depts := newTestDeptLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "总部", Leader: "张三", Sort: 1})
	require.NoError(t, err)
	assert.Equal(t, int8(model.StatusEnabled), root.Status)

	child, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{ParentID: root.ID, Name: "研发部"})
	require.NoError(t, err)
	assert.Equal(t, root.ID, child.ParentID)
}

func TestCreateDeptValidation(t *testing.T) {
	database := newTestDB(t)
	depts := newTestDeptLogic(t, database)
	operator := ensureOperator(t, database)
	ctx := context.Background()

	_, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "  "})
	assert.ErrorIs(t, err, rest.ErrBadRequest)

	_, err = depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "子", ParentID: 999})
	assert.ErrorIs(t, err, ErrDeptNotFound)
}

func TestUpdateDeptRejectsCycle(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	depts := newTestDeptLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "总部"})
	require.NoError(t, err)
	child, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{ParentID: root.ID, Name: "研发部"})
	require.NoError(t, err)

	_, err = depts.Update(ctx, operator.ID, root.ID, &UpdateDeptRequest{ParentID: &root.ID})
	require.Error(t, err)
	assert.Equal(t, 400, rest.StatusOf(err))

	_, err = depts.Update(ctx, operator.ID, root.ID, &UpdateDeptRequest{ParentID: &child.ID})
	require.Error(t, err)
	assert.Equal(t, 400, rest.StatusOf(err))
}

func TestDeleteDept(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	depts := newTestDeptLogic(t, database)
	accounts := newTestAccountLogic(t, database)
	operator := seedOperator(t, database)

	root, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "总部"})
	require.NoError(t, err)
	child, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{ParentID: root.ID, Name: "研发部"})
	require.NoError(t, err)

	// 有子部门
	assert.ErrorIs(t, depts.Delete(ctx, operator.ID, root.ID), ErrDeptHasChildren)

	// 有账号
	member, err := accounts.Create(ctx, operator.ID, &CreateAccountRequest{
		Username: "member", Password: "member12345", DeptID: child.ID,
	})
	require.NoError(t, err)
	assert.ErrorIs(t, depts.Delete(ctx, operator.ID, child.ID), ErrDeptInUse)

	// 调整账号部门后可删除
	zero := int64(0)
	_, err = accounts.Update(ctx, operator.ID, member.ID, &UpdateAccountRequest{DeptID: &zero})
	require.NoError(t, err)
	require.NoError(t, depts.Delete(ctx, operator.ID, child.ID))
	require.NoError(t, depts.Delete(ctx, operator.ID, root.ID))
}

func TestDeptTree(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	depts := newTestDeptLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "总部", Sort: 1})
	require.NoError(t, err)
	_, err = depts.Create(ctx, operator.ID, &CreateDeptRequest{ParentID: root.ID, Name: "研发部", Sort: 1})
	require.NoError(t, err)

	tree, err := depts.Tree(ctx, operator.ID)
	require.NoError(t, err)
	require.Len(t, tree, 1)
	assert.Equal(t, "总部", tree[0].Name)
	require.Len(t, tree[0].Children, 1)
	assert.Equal(t, "研发部", tree[0].Children[0].Name)
}

func TestCreateAccountWithUnknownDept(t *testing.T) {
	database := newTestDB(t)
	accounts := newTestAccountLogic(t, database)
	operator := ensureOperator(t, database)

	_, err := accounts.Create(context.Background(), operator.ID, &CreateAccountRequest{
		Username: "x", Password: "x12345678", DeptID: 999,
	})
	assert.ErrorIs(t, err, ErrDeptNotFound)
}

// TestDeptOptions 验证下拉只返回启用部门并保持树形结构。
func TestDeptOptions(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	depts := newTestDeptLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "总部", Sort: 1})
	require.NoError(t, err)
	_, err = depts.Create(ctx, operator.ID, &CreateDeptRequest{ParentID: root.ID, Name: "研发部", Sort: 1})
	require.NoError(t, err)
	disabled := model.StatusDisabled
	_, err = depts.Create(ctx, operator.ID, &CreateDeptRequest{Name: "停用部门", Status: &disabled})
	require.NoError(t, err)

	options, err := depts.Options(ctx, operator.ID)
	require.NoError(t, err)
	require.Len(t, options, 1, "停用部门不应出现在下拉中")
	assert.Equal(t, "总部", options[0].Name)
	require.Len(t, options[0].Children, 1)
	assert.Equal(t, "研发部", options[0].Children[0].Name)
}

// TestDeptWriteScope 验证部门树写操作受数据范围限制。
func TestDeptWriteScope(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	depts := newTestDeptLogic(t, database)
	root := ensureOperator(t, database)

	deptA, err := depts.Create(ctx, root.ID, &CreateDeptRequest{Name: "研发部"})
	require.NoError(t, err)
	deptB, err := depts.Create(ctx, root.ID, &CreateDeptRequest{Name: "销售部"})
	require.NoError(t, err)

	manager, _ := seedRoleAccount(t, database, "manager", "dept")
	require.NoError(t, database.Model(&manager).Update("dept_id", deptA.ID).Error)

	// 可在自己部门下创建子部门。
	_, err = depts.Create(ctx, manager.ID, &CreateDeptRequest{ParentID: deptA.ID, Name: "前端组"})
	require.NoError(t, err)

	// 不能创建根部门，也不能在其他部门下创建。
	_, err = depts.Create(ctx, manager.ID, &CreateDeptRequest{Name: "私建根"})
	assert.ErrorIs(t, err, ErrDeptOutOfScope)
	_, err = depts.Create(ctx, manager.ID, &CreateDeptRequest{ParentID: deptB.ID, Name: "越界组"})
	assert.ErrorIs(t, err, ErrDeptOutOfScope)

	// 不能修改、移动或删除其他部门。
	renamed := "改名"
	_, err = depts.Update(ctx, manager.ID, deptB.ID, &UpdateDeptRequest{Name: &renamed})
	assert.ErrorIs(t, err, ErrDeptNotFound, "不可见部门按不存在处理")
	_, err = depts.Update(ctx, manager.ID, deptA.ID, &UpdateDeptRequest{ParentID: &deptB.ID})
	assert.ErrorIs(t, err, ErrDeptOutOfScope)
	assert.ErrorIs(t, depts.Delete(ctx, manager.ID, deptB.ID), ErrDeptNotFound)

	// 读接口也只看得到自己范围内的部门。
	tree, err := depts.Tree(ctx, manager.ID)
	require.NoError(t, err)
	require.Len(t, tree, 1)
	assert.Equal(t, deptA.ID, tree[0].ID)
	require.Len(t, tree[0].Children, 1, "子部门应保留")
	assert.Equal(t, "前端组", tree[0].Children[0].Name)

	options, err := depts.Options(ctx, manager.ID)
	require.NoError(t, err)
	require.Len(t, options, 1)
	assert.Equal(t, deptA.ID, options[0].ID)
	_, err = depts.Get(ctx, manager.ID, deptB.ID)
	assert.ErrorIs(t, err, ErrDeptNotFound)

	// 本部门的普通资料仍可修改。
	name := "研发中心"
	updated, err := depts.Update(ctx, manager.ID, deptA.ID, &UpdateDeptRequest{Name: &name})
	require.NoError(t, err)
	assert.Equal(t, name, updated.Name)
}
