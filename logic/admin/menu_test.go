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

// newTestMenuLogic 组装 MenuLogic。
func newTestMenuLogic(t *testing.T, database *gormDB) *MenuLogic {
	t.Helper()
	return NewMenuLogic(&svc.ServiceContext{DB: database, Authz: newTestAuthorizer(t, database)})
}

func TestCreateMenu(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "系统管理", Path: "/system", Type: 1})
	require.NoError(t, err)
	assert.Equal(t, int8(model.StatusEnabled), root.Status)

	button, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		ParentID: root.ID, Name: "新增", Permission: "system:thing:create", Type: 2,
		Icon: "plus", Component: "system/thing/create", Redirect: "/system/thing",
		Hidden: true, KeepAlive: true,
	})
	require.NoError(t, err)
	assert.Equal(t, model.MenuTypeButton, button.Type)
	assert.Equal(t, "plus", button.Icon)
	assert.Equal(t, "system/thing/create", button.Component)
	assert.Equal(t, "/system/thing", button.Redirect)
	assert.True(t, button.Hidden)
	assert.True(t, button.KeepAlive)
}

func TestCreateMenuValidation(t *testing.T) {
	database := newTestDB(t)
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)
	ctx := context.Background()

	_, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "", Type: 1})
	assert.ErrorIs(t, err, rest.ErrBadRequest)

	_, err = menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "x", Type: 9})
	assert.ErrorIs(t, err, rest.ErrBadRequest)

	// 按钮必须带权限码
	_, err = menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "按钮", Type: 2})
	require.Error(t, err)
	assert.Equal(t, 400, rest.StatusOf(err))

	// 父节点必须存在
	_, err = menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "x", ParentID: 999, Type: 1})
	assert.ErrorIs(t, err, ErrMenuNotFound)
}

func TestCreateMenuDuplicatePermission(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	_, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "A", Permission: "dup:perm", Type: 2})
	require.NoError(t, err)

	_, err = menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "B", Permission: "dup:perm", Type: 2})
	require.Error(t, err)
	assert.Equal(t, 409, rest.StatusOf(err))
}

func TestUpdateMenu(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	menu, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "旧名", Path: "/old", Type: 1})
	require.NoError(t, err)

	name := "新名"
	path := "/new"
	updated, err := menus.Update(ctx, operator.ID, menu.ID, &UpdateMenuRequest{Name: &name, Path: &path})
	require.NoError(t, err)
	assert.Equal(t, "新名", updated.Name)
	assert.Equal(t, "/new", updated.Path)
}

func TestUpdateMenuRejectsCycle(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "根", Type: 1})
	require.NoError(t, err)
	child, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "子", ParentID: root.ID, Type: 1})
	require.NoError(t, err)

	// 父节点设为自己
	_, err = menus.Update(ctx, operator.ID, root.ID, &UpdateMenuRequest{ParentID: &root.ID})
	require.Error(t, err)
	assert.Equal(t, 400, rest.StatusOf(err))

	// 父节点设为自己的子节点
	_, err = menus.Update(ctx, operator.ID, root.ID, &UpdateMenuRequest{ParentID: &child.ID})
	require.Error(t, err)
	assert.Equal(t, 400, rest.StatusOf(err))
}

func TestDeleteMenu(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "根", Type: 1})
	require.NoError(t, err)
	child, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "子", ParentID: root.ID, Type: 1})
	require.NoError(t, err)

	// 有子节点时拒绝
	err = menus.Delete(ctx, operator.ID, root.ID)
	assert.ErrorIs(t, err, ErrMenuHasChildren)

	require.NoError(t, menus.Delete(ctx, operator.ID, child.ID))
	require.NoError(t, menus.Delete(ctx, operator.ID, root.ID))
}

// TestMenuOptions 验证下拉返回启用节点、保留按钮并维持树形结构。
// TestMenuPermissionCannotExceedOperator 验证不能通过创建/修改菜单
// 把没有的权限码挂到自己已有的菜单上。
func TestMenuPermissionCannotExceedOperator(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)

	owned := seedMenu(t, database, "system:menu:update")
	manager, _ := seedRoleAccount(t, database, "manager", "dept", owned)

	forbidden := "system:account:delete"
	_, err := menus.Create(ctx, manager.ID, &CreateMenuRequest{
		Name: "越权按钮", Permission: forbidden, Type: 2,
	})
	assert.ErrorIs(t, err, ErrGrantExceedsOperator)

	permission := forbidden
	_, err = menus.Update(ctx, manager.ID, owned.ID, &UpdateMenuRequest{Permission: &permission})
	assert.ErrorIs(t, err, ErrGrantExceedsOperator)

	// 也不能启停自己没有的菜单，否则可间接改变角色权限。
	high := model.Menu{
		Name: "删除账号", Permission: forbidden,
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&high).Error)
	disabled := model.StatusDisabled
	_, err = menus.Update(ctx, manager.ID, high.ID, &UpdateMenuRequest{Status: &disabled})
	assert.ErrorIs(t, err, ErrGrantExceedsOperator)

	// 自己的权限码可以正常维护。
	allowed := "system:menu:update"
	updated, err := menus.Update(ctx, manager.ID, owned.ID, &UpdateMenuRequest{Permission: &allowed})
	require.NoError(t, err)
	assert.Equal(t, allowed, updated.Permission)
}

// TestButtonRequiresPermissionOnUpdate 验证菜单改成按钮时必须带权限码。
func TestButtonRequiresPermissionOnUpdate(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	menu, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "空菜单", Type: 1})
	require.NoError(t, err)

	button := int8(model.MenuTypeButton)
	_, err = menus.Update(ctx, operator.ID, menu.ID, &UpdateMenuRequest{Type: &button})
	require.Error(t, err)
	assert.Equal(t, 400, rest.StatusOf(err))

	// 先补权限码再改类型即可。
	permission := "system:thing:create"
	_, err = menus.Update(ctx, operator.ID, menu.ID, &UpdateMenuRequest{Type: &button, Permission: &permission})
	require.NoError(t, err)

	// 已是按钮时也不能把权限码清空。
	empty := ""
	_, err = menus.Update(ctx, operator.ID, menu.ID, &UpdateMenuRequest{Permission: &empty})
	require.Error(t, err)
	assert.Equal(t, 400, rest.StatusOf(err))
}

// TestDeleteMenuClearsRoleAssociation 验证删除菜单时通过 GORM 关联清理 role_menus。
func TestDeleteMenuClearsRoleAssociation(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	menu, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		Name: "关联按钮", Permission: "assoc:perm", Type: 2,
	})
	require.NoError(t, err)

	var role model.Role
	require.NoError(t, database.Where("code = ?", "admin").First(&role).Error)
	require.NoError(t, database.Model(&role).Association("Menus").Append(menu))

	countAssociation := func() int64 {
		var count int64
		require.NoError(t, database.Table(model.TableRoleMenus).
			Where("menu_id = ?", menu.ID).Count(&count).Error)
		return count
	}
	require.Equal(t, int64(1), countAssociation())

	require.NoError(t, menus.Delete(ctx, operator.ID, menu.ID))
	assert.Zero(t, countAssociation(), "删除菜单后 role_menus 关联应被清理")
}

// TestMenuPermissionUniqueIndex 验证数据库层对非空权限码的唯一约束。
func TestMenuPermissionUniqueIndex(t *testing.T) {
	database := newTestDB(t)

	first := model.Menu{
		Name: "A", Permission: "dup:db",
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&first).Error)

	second := model.Menu{
		Name: "B", Permission: "dup:db",
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.Error(t, database.Create(&second).Error, "唯一索引应拒绝重复权限码")

	// 空权限码写 NULL，允许多个菜单容器共存。
	for _, name := range []string{"容器一", "容器二"} {
		menu := model.Menu{Name: name, Type: model.MenuTypeMenu, Status: model.StatusEnabled}
		require.NoError(t, database.Create(&menu).Error)
	}
}

// TestMenuOptionsFiltersByGrant 验证非超管只看到自己拥有的权限码。
// TestDeletedMenuPermissionCanBeReused 验证软删除菜单会释放权限码唯一键。
func TestDeletedMenuPermissionCanBeReused(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	first, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		Name: "旧按钮", Permission: "reuse:perm", Type: 2,
	})
	require.NoError(t, err)
	require.NoError(t, menus.Delete(ctx, operator.ID, first.ID))

	_, err = menus.Create(ctx, operator.ID, &CreateMenuRequest{
		Name: "新按钮", Permission: "reuse:perm", Type: 2,
	})
	require.NoError(t, err, "软删除菜单不应长期占用权限码")
}

// TestMenuTreeFiltersByGrant 验证非超管只能看到自己拥有的菜单。
// TestMenuChildrenPaginationAndFilters 验证按层懒加载的分页、子节点计数与过滤。
func TestMenuChildrenPaginationAndFilters(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "系统管理", Type: 1, Sort: 1})
	require.NoError(t, err)

	children := make([]*model.Menu, 0, 3)
	for i, name := range []string{"菜单一", "菜单二", "菜单三"} {
		child, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
			ParentID: root.ID, Name: name, Type: 1, Sort: i + 1,
		})
		require.NoError(t, err)
		children = append(children, child)
	}
	_, err = menus.Create(ctx, operator.ID, &CreateMenuRequest{
		ParentID: children[0].ID, Name: "新增", Permission: "system:demo:create", Type: 2,
	})
	require.NoError(t, err)

	// 根层分页：每页 1 条时 total 仍返回完整数量。
	page, err := menus.Children(ctx, operator.ID, ListChildrenQuery{Page: 1, Size: 1})
	require.NoError(t, err)
	assert.Equal(t, 1, page.Page)
	assert.Equal(t, 1, page.Size)
	assert.EqualValues(t, 1, page.Total)
	require.Len(t, page.List, 1)
	assert.Equal(t, root.ID, page.List[0].ID)
	assert.EqualValues(t, 3, page.List[0].ChildrenCount)

	// 子层计数：只有第一个子节点下面有按钮。
	childrenPage, err := menus.Children(ctx, operator.ID, ListChildrenQuery{ParentID: root.ID, Size: 10})
	require.NoError(t, err)
	assert.EqualValues(t, 3, childrenPage.Total)
	require.Len(t, childrenPage.List, 3)
	assert.EqualValues(t, 1, childrenPage.List[0].ChildrenCount)
	assert.Zero(t, childrenPage.List[1].ChildrenCount)

	// 关键词过滤。
	filtered, err := menus.Children(ctx, operator.ID, ListChildrenQuery{ParentID: root.ID, Keyword: "菜单二"})
	require.NoError(t, err)
	assert.EqualValues(t, 1, filtered.Total)
	assert.Equal(t, "菜单二", filtered.List[0].Name)

	// 类型过滤：子层没有按钮。
	buttonType := int8(model.MenuTypeButton)
	buttons, err := menus.Children(ctx, operator.ID, ListChildrenQuery{ParentID: root.ID, Type: &buttonType})
	require.NoError(t, err)
	assert.Zero(t, buttons.Total)

	// 状态过滤。
	disabled := int8(model.StatusDisabled)
	_, err = menus.Update(ctx, operator.ID, children[1].ID, &UpdateMenuRequest{Status: &disabled})
	require.NoError(t, err)
	disabledList, err := menus.Children(ctx, operator.ID, ListChildrenQuery{ParentID: root.ID, Status: &disabled})
	require.NoError(t, err)
	assert.EqualValues(t, 1, disabledList.Total)
	assert.Equal(t, children[1].ID, disabledList.List[0].ID)
}

// TestMenuSearchReturnsAncestors 验证搜索命中节点时返回从根到父节点的路径。
func TestMenuSearchReturnsAncestors(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "系统管理", Type: 1})
	require.NoError(t, err)
	child, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		ParentID: root.ID, Name: "订单管理", Permission: "order:list", Type: 1,
	})
	require.NoError(t, err)
	grandchild, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		ParentID: child.ID, Name: "新增订单", Permission: "order:create", Type: 2,
	})
	require.NoError(t, err)

	results, err := menus.Search(ctx, operator.ID, "新增订单", 10)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, grandchild.ID, results[0].ID)
	require.Len(t, results[0].Ancestors, 2)
	assert.Equal(t, root.ID, results[0].Ancestors[0].ID)
	assert.Equal(t, child.ID, results[0].Ancestors[1].ID)
	assert.Zero(t, results[0].ChildrenCount)

	// 顶级菜单命中也必须返回空数组，而不是 JSON null。
	rootResults, err := menus.Search(ctx, operator.ID, "系统管理", 10)
	require.NoError(t, err)
	require.Len(t, rootResults, 1)
	assert.NotNil(t, rootResults[0].Ancestors)
	assert.Empty(t, rootResults[0].Ancestors)

	// 权限码与路径同样参与搜索。
	byPermission, err := menus.Search(ctx, operator.ID, "order:create", 10)
	require.NoError(t, err)
	require.Len(t, byPermission, 1)
	assert.Equal(t, grandchild.ID, byPermission[0].ID)

	// 空关键词返回空结果，不展开整棵树。
	empty, err := menus.Search(ctx, operator.ID, "   ", 10)
	require.NoError(t, err)
	assert.Empty(t, empty)

	// limit 生效。
	limited, err := menus.Search(ctx, operator.ID, "订单", 1)
	require.NoError(t, err)
	assert.Len(t, limited, 1)
}

// TestMenuChildrenFiltersByGrant 验证懒加载与搜索都按操作者权限过滤，
// 且子节点计数只统计可见节点，避免出现空箭头。
func TestMenuChildrenFiltersByGrant(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	root := model.Menu{Name: "系统管理", Type: model.MenuTypeMenu, Status: model.StatusEnabled}
	require.NoError(t, database.Create(&root).Error)
	visible := model.Menu{
		ParentID: root.ID, Name: "订单管理", Permission: "order:read",
		Type: model.MenuTypeMenu, Status: model.StatusEnabled,
	}
	hidden := model.Menu{
		ParentID: root.ID, Name: "删除订单", Permission: "order:delete",
		Type: model.MenuTypeButton, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&visible).Error)
	require.NoError(t, database.Create(&hidden).Error)

	menus := newTestMenuLogic(t, database)
	viewer, _ := seedRoleAccount(t, database, "viewer", "all", root, visible)

	page, err := menus.Children(ctx, viewer.ID, ListChildrenQuery{})
	require.NoError(t, err)
	require.Len(t, page.List, 1)
	assert.Equal(t, root.ID, page.List[0].ID)
	assert.EqualValues(t, 1, page.List[0].ChildrenCount)

	children, err := menus.Children(ctx, viewer.ID, ListChildrenQuery{ParentID: root.ID})
	require.NoError(t, err)
	require.Len(t, children.List, 1)
	assert.Equal(t, visible.ID, children.List[0].ID)

	results, err := menus.Search(ctx, viewer.ID, "删除订单", 10)
	require.NoError(t, err)
	assert.Empty(t, results)

	// 超级管理员可以看到全部子节点。
	superChildren, err := menus.Children(ctx, ensureOperator(t, database).ID, ListChildrenQuery{ParentID: root.ID})
	require.NoError(t, err)
	assert.EqualValues(t, 2, superChildren.Total)
}

// TestMenuDescendants 验证下级 ID 查询、状态过滤与权限过滤。
func TestMenuDescendants(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)
	operator := ensureOperator(t, database)

	root, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{Name: "系统管理", Type: 1})
	require.NoError(t, err)
	child, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		ParentID: root.ID, Name: "账号管理", Permission: "system:account:list", Type: 1,
	})
	require.NoError(t, err)
	button, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		ParentID: child.ID, Name: "新增账号", Permission: "system:account:create", Type: 2,
	})
	require.NoError(t, err)
	sibling, err := menus.Create(ctx, operator.ID, &CreateMenuRequest{
		ParentID: root.ID, Name: "角色管理", Permission: "system:role:list", Type: 1,
	})
	require.NoError(t, err)

	ids, err := menus.Descendants(ctx, operator.ID, root.ID, nil)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{child.ID, button.ID, sibling.ID}, ids)

	leaf, err := menus.Descendants(ctx, operator.ID, button.ID, nil)
	require.NoError(t, err)
	assert.Empty(t, leaf)

	// 状态过滤：禁用 sibling 后只返回启用的下级。
	disabled := int8(model.StatusDisabled)
	_, err = menus.Update(ctx, operator.ID, sibling.ID, &UpdateMenuRequest{Status: &disabled})
	require.NoError(t, err)
	enabled := int8(model.StatusEnabled)
	enabledIDs, err := menus.Descendants(ctx, operator.ID, root.ID, &enabled)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{child.ID, button.ID}, enabledIDs)

	// 权限过滤：非超管只看到自己可见的下级。
	viewer, _ := seedRoleAccount(t, database, "viewer", "all", *root, *child)
	viewerIDs, err := menus.Descendants(ctx, viewer.ID, root.ID, nil)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{child.ID}, viewerIDs)
}

// TestMenuChildrenPromotesOrphansForScopedOperator 验证非超管在懒加载根层
// 也能看到「父节点不可见但自己可见」的菜单，与整棵树接口行为一致。
func TestMenuChildrenPromotesOrphansForScopedOperator(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	menus := newTestMenuLogic(t, database)

	parent := model.Menu{
		Name: "隐藏父级", Permission: "hidden:parent",
		Type: model.MenuTypeMenu, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&parent).Error)
	child := model.Menu{
		ParentID: parent.ID, Name: "可见子级", Permission: "visible:child",
		Type: model.MenuTypeMenu, Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&child).Error)

	viewer, _ := seedRoleAccount(t, database, "viewer", "all", child)
	page, err := menus.Children(ctx, viewer.ID, ListChildrenQuery{})
	require.NoError(t, err)
	require.Len(t, page.List, 1)
	assert.Equal(t, child.ID, page.List[0].ID)
}
