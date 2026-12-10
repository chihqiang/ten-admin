package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// ErrMenuHasChildren 表示菜单仍有子节点，不能删除。
var ErrMenuHasChildren = rest.NewStatusError(http.StatusConflict, "菜单存在子节点，请先删除子节点")

// MenuLogic 处理菜单的增删改查。
type MenuLogic struct {
	db    *gorm.DB
	authz *authz.Authorizer
}

// NewMenuLogic 创建 MenuLogic。
func NewMenuLogic(core *svc.ServiceContext) *MenuLogic {
	return &MenuLogic{db: core.DB, authz: core.Authz}
}

// Get 按 ID 查询菜单。
func (l *MenuLogic) Get(ctx context.Context, id int64) (*model.Menu, error) {
	var menu model.Menu
	err := l.db.WithContext(ctx).First(&menu, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMenuNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("menu: 查询菜单失败: %w", err)
	}
	return &menu, nil
}

// GetVisible 按操作者可见性查询菜单；不可见时按不存在处理。
func (l *MenuLogic) GetVisible(ctx context.Context, operatorID, id int64) (*model.Menu, error) {
	db, err := l.applyMenuVisibility(ctx, operatorID,
		l.db.WithContext(ctx).Model(&model.Menu{}).Where("id = ?", id))
	if err != nil {
		return nil, err
	}
	var menu model.Menu
	if err := db.First(&menu).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMenuNotFound
		}
		return nil, fmt.Errorf("menu: 查询菜单失败: %w", err)
	}
	return &menu, nil
}

// CreateMenuRequest 是新增菜单的入参。
type CreateMenuRequest struct {
	ParentID   int64  `json:"parentId"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	Permission string `json:"permission"`
	Icon       string `json:"icon"`
	Component  string `json:"component"`
	Redirect   string `json:"redirect"`
	Hidden     bool   `json:"hidden"`
	KeepAlive  bool   `json:"keepAlive"`
	Type       int8   `json:"type"`
	Sort       int    `json:"sort"`
	Status     *int8  `json:"status"`
}

// Validate 做基础校验。
func (r *CreateMenuRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Permission = strings.TrimSpace(r.Permission)
	if r.Name == "" {
		return rest.ErrBadRequest
	}
	if !kit.WithinRunes(r.Name, 64) || !kit.WithinRunes(r.Permission, 128) ||
		!kit.WithinRunes(r.Path, 255) || !kit.WithinRunes(r.Icon, 64) ||
		!kit.WithinRunes(r.Component, 255) || !kit.WithinRunes(r.Redirect, 255) {
		return ErrFieldTooLong
	}
	if r.Type == 0 {
		r.Type = int8(model.MenuTypeMenu)
	}
	if r.Type != int8(model.MenuTypeMenu) && r.Type != int8(model.MenuTypeButton) {
		return rest.ErrBadRequest
	}
	if r.Type == int8(model.MenuTypeButton) && r.Permission == "" {
		return rest.NewStatusError(http.StatusBadRequest, "按钮类型必须填写权限码")
	}
	if r.Status != nil && *r.Status != model.StatusEnabled && *r.Status != model.StatusDisabled {
		return rest.ErrBadRequest
	}
	return nil
}

// Create 新增菜单。操作者只能创建自己拥有的权限码，避免借菜单创建
// 直接给自己已有角色增加权限；超级管理员不受限制。
func (l *MenuLogic) Create(ctx context.Context, operatorID int64, req *CreateMenuRequest) (*model.Menu, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanGrantPermission(ctx, operatorID, req.Permission); err != nil {
		return nil, err
	}
	if req.ParentID != 0 {
		if _, err := l.GetVisible(ctx, operatorID, req.ParentID); err != nil {
			return nil, err
		}
	}
	if err := l.ensurePermissionFree(ctx, req.Permission, 0); err != nil {
		return nil, err
	}

	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	menu := model.Menu{
		ParentID: req.ParentID, Name: req.Name, Path: req.Path,
		Permission: req.Permission, Icon: req.Icon, Component: req.Component,
		Redirect: req.Redirect, Hidden: req.Hidden, KeepAlive: req.KeepAlive,
		Type: model.MenuType(req.Type), Sort: req.Sort, Status: status,
	}
	if err := l.db.WithContext(ctx).Create(&menu).Error; err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, rest.NewStatusError(http.StatusConflict, "权限码已存在")
		}
		return nil, fmt.Errorf("menu: 创建菜单失败: %w", err)
	}
	l.authz.InvalidateAll(ctx)
	return &menu, nil
}

// UpdateMenuRequest 是编辑菜单的入参。nil 字段表示不修改。
type UpdateMenuRequest struct {
	ParentID   *int64  `json:"parentId"`
	Name       *string `json:"name"`
	Path       *string `json:"path"`
	Permission *string `json:"permission"`
	Icon       *string `json:"icon"`
	Component  *string `json:"component"`
	Redirect   *string `json:"redirect"`
	Hidden     *bool   `json:"hidden"`
	KeepAlive  *bool   `json:"keepAlive"`
	Type       *int8   `json:"type"`
	Sort       *int    `json:"sort"`
	Status     *int8   `json:"status"`
}

// Validate 校验编辑菜单的字段长度。
func (r *UpdateMenuRequest) Validate() error {
	if r.Name != nil && !kit.WithinRunes(strings.TrimSpace(*r.Name), 64) {
		return ErrFieldTooLong
	}
	if r.Permission != nil && !kit.WithinRunes(strings.TrimSpace(*r.Permission), 128) {
		return ErrFieldTooLong
	}
	if r.Path != nil && !kit.WithinRunes(*r.Path, 255) {
		return ErrFieldTooLong
	}
	if r.Icon != nil && !kit.WithinRunes(*r.Icon, 64) {
		return ErrFieldTooLong
	}
	if r.Component != nil && !kit.WithinRunes(*r.Component, 255) {
		return ErrFieldTooLong
	}
	if r.Redirect != nil && !kit.WithinRunes(*r.Redirect, 255) {
		return ErrFieldTooLong
	}
	return nil
}

// Update 编辑菜单。修改权限码时，操作者只能改成自己拥有的权限码。
func (l *MenuLogic) Update(ctx context.Context, operatorID, id int64, req *UpdateMenuRequest) (*model.Menu, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	menu, err := l.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	// 先校验操作者是否有权维护这个菜单（现有权限码归属），再允许改路径、
	// 组件、父节点等字段；否则 menu:update 可以改动任意高权限菜单。
	if err := l.authz.EnsureCanGrantPermission(ctx, operatorID, menu.Permission); err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, rest.NewStatusError(http.StatusBadRequest, "父节点不能是自己")
		}
		if *req.ParentID != 0 {
			if _, err := l.GetVisible(ctx, operatorID, *req.ParentID); err != nil {
				return nil, err
			}
			if err := l.ensureNoCycle(ctx, id, *req.ParentID); err != nil {
				return nil, err
			}
		}
		updates["parent_id"] = *req.ParentID
	}
	if req.Name != nil {
		if name := strings.TrimSpace(*req.Name); name != "" {
			updates["name"] = name
		}
	}
	if req.Path != nil {
		updates["path"] = *req.Path
	}
	if req.Icon != nil {
		updates["icon"] = *req.Icon
	}
	if req.Component != nil {
		updates["component"] = *req.Component
	}
	if req.Redirect != nil {
		updates["redirect"] = *req.Redirect
	}
	if req.Hidden != nil {
		updates["hidden"] = *req.Hidden
	}
	if req.KeepAlive != nil {
		updates["keep_alive"] = *req.KeepAlive
	}
	permission := menu.Permission
	if req.Permission != nil {
		permission = strings.TrimSpace(*req.Permission)
		if err := l.authz.EnsureCanGrantPermission(ctx, operatorID, permission); err != nil {
			return nil, err
		}
		if err := l.ensurePermissionFree(ctx, permission, id); err != nil {
			return nil, err
		}
		updates["permission"] = permission
		if permission == "" {
			updates["permission_key"] = nil
		} else {
			updates["permission_key"] = permission
		}
	}
	menuType := menu.Type
	if req.Type != nil {
		if *req.Type != int8(model.MenuTypeMenu) && *req.Type != int8(model.MenuTypeButton) {
			return nil, rest.ErrBadRequest
		}
		menuType = model.MenuType(*req.Type)
		updates["type"] = *req.Type
	}
	// 按钮必须始终带权限码，否则该菜单无法承载任何授权。
	if menuType == model.MenuTypeButton && permission == "" {
		return nil, rest.NewStatusError(http.StatusBadRequest, "按钮类型必须填写权限码")
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Status != nil {
		if *req.Status != model.StatusEnabled && *req.Status != model.StatusDisabled {
			return nil, rest.ErrBadRequest
		}
		// 启停会直接影响角色的权限，非超级管理员只能操作自己拥有的权限码。
		if err := l.authz.EnsureCanGrantPermission(ctx, operatorID, menu.Permission); err != nil {
			return nil, err
		}
		updates["status"] = *req.Status
	}

	if len(updates) == 0 {
		return menu, nil
	}
	if err := l.db.WithContext(ctx).Model(menu).Updates(updates).Error; err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, rest.NewStatusError(http.StatusConflict, "权限码已存在")
		}
		return nil, fmt.Errorf("menu: 更新菜单失败: %w", err)
	}
	l.authz.InvalidateAll(ctx)
	return l.Get(ctx, id)
}

// Delete 删除菜单。存在子节点时拒绝，删除前解除角色关联；操作者只能
// 删除自己拥有权限码的菜单，避免误删或破坏更高权限的菜单。
func (l *MenuLogic) Delete(ctx context.Context, operatorID, id int64) error {
	menu, err := l.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := l.authz.EnsureCanGrantPermission(ctx, operatorID, menu.Permission); err != nil {
		return err
	}

	var children int64
	if err := l.db.WithContext(ctx).Model(&model.Menu{}).
		Where("parent_id = ?", id).Count(&children).Error; err != nil {
		return fmt.Errorf("menu: 统计子菜单失败: %w", err)
	}
	if children > 0 {
		return ErrMenuHasChildren
	}

	// 解除关联、释放唯一键、软删除必须原子提交，否则中途失败会让菜单
	// 仍在但所有角色已丢失该权限，或唯一键已释放造成重复权限码。
	if err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(menu).Association("Roles").Clear(); err != nil {
			return fmt.Errorf("menu: 解除菜单角色关联失败: %w", err)
		}
		if err := tx.Model(&model.Menu{}).Where("id = ?", id).
			UpdateColumn("permission_key", nil).Error; err != nil {
			return fmt.Errorf("menu: 释放权限码唯一键失败: %w", err)
		}
		if err := tx.Delete(&model.Menu{}, id).Error; err != nil {
			return fmt.Errorf("menu: 删除菜单失败: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}
	l.authz.InvalidateAll(ctx)
	return nil
}

// ensurePermissionFree 校验权限码未被其他菜单占用；空权限码不校验。
// 这是菜单表的唯一性约束，与操作者授权无关，因此保留在 MenuLogic。
func (l *MenuLogic) ensurePermissionFree(ctx context.Context, permission string, selfID int64) error {
	if permission == "" {
		return nil
	}
	var count int64
	query := l.db.WithContext(ctx).Model(&model.Menu{}).Where("permission = ?", permission)
	if selfID != 0 {
		query = query.Where("id <> ?", selfID)
	}
	if err := query.Count(&count).Error; err != nil {
		return fmt.Errorf("menu: 校验权限码失败: %w", err)
	}
	if count > 0 {
		return rest.NewStatusError(http.StatusConflict, "权限码已存在")
	}
	return nil
}

// ensureNoCycle 确保把 id 的父节点改成 parentID 后不会形成环。
func (l *MenuLogic) ensureNoCycle(ctx context.Context, id, parentID int64) error {
	visited := map[int64]struct{}{}
	for current := parentID; current != 0; {
		if current == id {
			return rest.NewStatusError(http.StatusBadRequest, "不能把节点移动到自己的子节点下")
		}
		if _, seen := visited[current]; seen {
			break // 数据已存在环，交由上游处理，避免死循环
		}
		visited[current] = struct{}{}

		var parent model.Menu
		if err := l.db.WithContext(ctx).Select("id", "parent_id").
			First(&parent, current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return fmt.Errorf("menu: 校验父节点失败: %w", err)
		}
		current = parent.ParentID
	}
	return nil
}

// ListChildrenQuery 是懒加载菜单树的查询条件。
type ListChildrenQuery struct {
	// ParentID 为 0 时查询顶级菜单。
	ParentID int64
	Page     int
	Size     int
	Keyword  string
	// Type 为空表示不按类型过滤。
	Type *int8
	// Status 为空表示不按状态过滤。
	Status *int8
}

// MenuNode 是懒加载树的节点：只返回节点本身与可见的直接子节点数量，
// 不展开子树；前端据此决定是否显示展开按钮并按需请求下一层。
type MenuNode struct {
	model.Menu
	// ChildrenCount 是调用者可见的直接子节点数量。
	ChildrenCount int64 `json:"childrenCount"`
}

// MenuAncestor 是搜索命中节点的祖先，用于展示完整路径。
type MenuAncestor struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// MenuSearchResult 是搜索命中的菜单及其从根到父节点的可见路径。
type MenuSearchResult struct {
	MenuNode
	Ancestors []MenuAncestor `json:"ancestors"`
}

const (
	defaultMenuSearchLimit = 20
	maxMenuSearchLimit     = 100
)

// applyMenuVisibility 把「操作者可见菜单」条件追加到查询上。超级角色不过滤；
// 其他账号只能看到空权限码的容器菜单，以及自己已经拥有的权限码。
func (l *MenuLogic) applyMenuVisibility(ctx context.Context, operatorID int64, db *gorm.DB) (*gorm.DB, error) {
	grant, err := l.authz.Grant(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	if grant.HasRole(l.authz.SuperRoles()) {
		return db, nil
	}
	if len(grant.Perms) == 0 {
		return db.Where("permission = ''"), nil
	}
	return db.Where("permission = '' OR permission IN ?", grant.Perms), nil
}

// Children 按层返回菜单，供管理页懒加载使用。ChildrenCount 只统计调用者
// 可见的直接子节点，保证展开后不会出现「有箭头但没有可见子节点」。
//
// 非超管按权限码过滤：父节点不可见时其子节点不会出现在当前层，但子节点
// 仍可通过 Search 直接命中（返回可见祖先链），与整棵树接口的可见性语义一致。
func (l *MenuLogic) Children(ctx context.Context, operatorID int64, query ListChildrenQuery) (*httpx.PageResult[MenuNode], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 100, 500)

	db, err := l.applyMenuVisibility(ctx, operatorID,
		l.db.WithContext(ctx).Model(&model.Menu{}))
	if err != nil {
		return nil, err
	}
	if query.ParentID == 0 {
		// 非超管：父节点不可见时，可见的子节点提升为根节点，
		// 与整棵树接口的 kit.BuildTree 行为保持一致，避免出现「孤儿菜单」。
		grant, err := l.authz.Grant(ctx, operatorID)
		if err != nil {
			return nil, err
		}
		if grant.HasRole(l.authz.SuperRoles()) {
			db = db.Where("parent_id = 0")
		} else {
			visible, err := l.applyMenuVisibility(ctx, operatorID,
				l.db.WithContext(ctx).Model(&model.Menu{}).Select("id"))
			if err != nil {
				return nil, err
			}
			db = db.Where("parent_id = 0 OR parent_id NOT IN (?)", visible)
		}
	} else {
		db = db.Where("parent_id = ?", query.ParentID)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("name LIKE ? OR permission LIKE ? OR path LIKE ?", like, like, like)
	}
	if query.Type != nil {
		db = db.Where("type = ?", *query.Type)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("menu: 统计子菜单失败: %w", err)
	}

	var rows []model.Menu
	if err := db.Order("sort ASC, id ASC").
		Offset((page - 1) * size).Limit(size).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("menu: 查询子菜单失败: %w", err)
	}
	if rows == nil {
		rows = []model.Menu{}
	}

	counts, err := l.childCounts(ctx, operatorID, rows)
	if err != nil {
		return nil, err
	}
	nodes := make([]MenuNode, len(rows))
	for i := range rows {
		nodes[i] = MenuNode{Menu: rows[i], ChildrenCount: counts[rows[i].ID]}
	}
	return &httpx.PageResult[MenuNode]{List: nodes, Page: page, Size: size, Total: total}, nil
}

// childCounts 用一次分组查询统计一批菜单各自的可见直接子节点数量。
func (l *MenuLogic) childCounts(ctx context.Context, operatorID int64, rows []model.Menu) (map[int64]int64, error) {
	if len(rows) == 0 {
		return map[int64]int64{}, nil
	}
	ids := make([]int64, len(rows))
	for i := range rows {
		ids[i] = rows[i].ID
	}

	db, err := l.applyMenuVisibility(ctx, operatorID,
		l.db.WithContext(ctx).Model(&model.Menu{}).
			Select("parent_id, COUNT(*) AS total").
			Where("parent_id IN ?", ids).
			Group("parent_id"))
	if err != nil {
		return nil, err
	}
	var counts []struct {
		ParentID int64
		Total    int64
	}
	if err := db.Scan(&counts).Error; err != nil {
		return nil, fmt.Errorf("menu: 统计子菜单数量失败: %w", err)
	}
	result := make(map[int64]int64, len(counts))
	for _, item := range counts {
		result[item.ParentID] = item.Total
	}
	return result, nil
}

// Descendants 返回菜单的全部下级 ID（不含自身），按调用者可见性过滤。
// status 非空时只统计指定状态的菜单，用于角色分配等只需要启用菜单的场景。
func (l *MenuLogic) Descendants(ctx context.Context, operatorID, id int64, status *int8) ([]int64, error) {
	if id <= 0 {
		return []int64{}, nil
	}

	db, err := l.applyMenuVisibility(ctx, operatorID,
		l.db.WithContext(ctx).Model(&model.Menu{}).Select("id", "parent_id"))
	if err != nil {
		return nil, err
	}
	if status != nil {
		db = db.Where("status = ?", *status)
	}

	var rows []model.Menu
	if err := db.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("menu: 查询下级菜单失败: %w", err)
	}

	children := make(map[int64][]int64, len(rows))
	for _, row := range rows {
		children[row.ParentID] = append(children[row.ParentID], row.ID)
	}

	seen := map[int64]struct{}{id: {}}
	result := make([]int64, 0)
	queue := []int64{id}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, childID := range children[current] {
			if _, dup := seen[childID]; dup {
				continue
			}
			seen[childID] = struct{}{}
			result = append(result, childID)
			queue = append(queue, childID)
		}
	}
	return result, nil
}

// Search 按名称、权限码或路径搜索菜单，并返回每个命中节点的可见祖先链。
// 空关键词直接返回空结果，避免把整棵树当成搜索结果下发。
func (l *MenuLogic) Search(ctx context.Context, operatorID int64, keyword string, limit int) ([]MenuSearchResult, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return []MenuSearchResult{}, nil
	}
	if limit <= 0 {
		limit = defaultMenuSearchLimit
	}
	if limit > maxMenuSearchLimit {
		limit = maxMenuSearchLimit
	}

	db, err := l.applyMenuVisibility(ctx, operatorID, l.db.WithContext(ctx).Model(&model.Menu{}))
	if err != nil {
		return nil, err
	}
	like := "%" + keyword + "%"
	var matches []model.Menu
	if err := db.Where("name LIKE ? OR permission LIKE ? OR path LIKE ?", like, like, like).
		Order("sort ASC, id ASC").Limit(limit).
		Find(&matches).Error; err != nil {
		return nil, fmt.Errorf("menu: 搜索菜单失败: %w", err)
	}
	if len(matches) == 0 {
		return []MenuSearchResult{}, nil
	}

	ancestors, err := l.ancestors(ctx, operatorID, matches)
	if err != nil {
		return nil, err
	}
	counts, err := l.childCounts(ctx, operatorID, matches)
	if err != nil {
		return nil, err
	}

	results := make([]MenuSearchResult, len(matches))
	for i := range matches {
		results[i] = MenuSearchResult{
			MenuNode:  MenuNode{Menu: matches[i], ChildrenCount: counts[matches[i].ID]},
			Ancestors: ancestors[matches[i].ID],
		}
	}
	return results, nil
}

// ancestors 逐层向上收集可见祖先，返回每个菜单从根到父节点的路径。
// 已禁用或权限码不可见的祖先会被跳过，与整棵树接口的可见性语义保持一致。
func (l *MenuLogic) ancestors(ctx context.Context, operatorID int64, menus []model.Menu) (map[int64][]MenuAncestor, error) {
	nodes := make(map[int64]model.Menu)
	pending := make(map[int64]struct{})
	for _, menu := range menus {
		if menu.ParentID != 0 {
			pending[menu.ParentID] = struct{}{}
		}
	}

	for len(pending) > 0 {
		ids := make([]int64, 0, len(pending))
		for id := range pending {
			ids = append(ids, id)
		}

		db, err := l.applyMenuVisibility(ctx, operatorID,
			l.db.WithContext(ctx).Model(&model.Menu{}).Where("id IN ?", ids))
		if err != nil {
			return nil, err
		}
		var rows []model.Menu
		if err := db.Find(&rows).Error; err != nil {
			return nil, fmt.Errorf("menu: 查询祖先菜单失败: %w", err)
		}

		pending = make(map[int64]struct{})
		for _, row := range rows {
			nodes[row.ID] = row
			if row.ParentID == 0 {
				continue
			}
			if _, loaded := nodes[row.ParentID]; !loaded {
				pending[row.ParentID] = struct{}{}
			}
		}
	}

	result := make(map[int64][]MenuAncestor, len(menus))
	for _, menu := range menus {
		chain := make([]MenuAncestor, 0)
		seen := make(map[int64]struct{}, 8)
		for parentID := menu.ParentID; parentID != 0; {
			if _, dup := seen[parentID]; dup {
				break // 数据存在环时终止，避免死循环
			}
			seen[parentID] = struct{}{}

			parent, ok := nodes[parentID]
			if !ok {
				break
			}
			chain = append(chain, MenuAncestor{ID: parent.ID, Name: parent.Name})
			parentID = parent.ParentID
		}
		for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
			chain[i], chain[j] = chain[j], chain[i]
		}
		result[menu.ID] = chain
	}
	return result, nil
}
