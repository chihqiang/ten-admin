package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrDeptNotFound 表示部门不存在。
	ErrDeptNotFound = rest.NewStatusError(http.StatusBadRequest, "部门不存在")
	// ErrDeptHasChildren 表示部门仍有子部门，不能删除。
	ErrDeptHasChildren = rest.NewStatusError(http.StatusConflict, "部门存在子部门，请先删除子部门")
	// ErrDeptInUse 表示部门下仍有账号，不能删除。
	ErrDeptInUse = rest.NewStatusError(http.StatusConflict, "部门下仍有账号，请先调整账号部门")
)

// DeptLogic 处理组织架构的增删改查。
type DeptLogic struct {
	db    *gorm.DB
	authz *authz.Authorizer
}

// NewDeptLogic 创建 DeptLogic。
func NewDeptLogic(core *svc.ServiceContext) *DeptLogic {
	return &DeptLogic{db: core.DB, authz: core.Authz}
}

// Tree 返回操作者可见的部门树。
func (l *DeptLogic) Tree(ctx context.Context, operatorID int64) ([]model.Dept, error) {
	var rows []model.Dept
	if err := l.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("dept: 查询部门失败: %w", err)
	}
	rows, err := l.filterVisible(ctx, operatorID, rows)
	if err != nil {
		return nil, err
	}
	return kit.BuildTree(rows,
		func(d model.Dept) int64 { return d.ID },
		func(d model.Dept) int64 { return d.ParentID },
		func(d *model.Dept, children []model.Dept) { d.Children = children },
	), nil
}

// Options 返回操作者可见的启用部门树，供账号表单与列表筛选下拉使用。
func (l *DeptLogic) Options(ctx context.Context, operatorID int64) ([]model.Dept, error) {
	var rows []model.Dept
	if err := l.db.WithContext(ctx).
		Where("status = ?", model.StatusEnabled).
		Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("dept: 查询部门选项失败: %w", err)
	}
	rows, err := l.filterVisible(ctx, operatorID, rows)
	if err != nil {
		return nil, err
	}
	return kit.BuildTree(rows,
		func(d model.Dept) int64 { return d.ID },
		func(d model.Dept) int64 { return d.ParentID },
		func(d *model.Dept, children []model.Dept) { d.Children = children },
	), nil
}

// Get 按 ID 查询操作者可见的部门；不可见时按不存在处理。
func (l *DeptLogic) Get(ctx context.Context, operatorID, id int64) (*model.Dept, error) {
	var dept model.Dept
	err := l.db.WithContext(ctx).First(&dept, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDeptNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("dept: 查询部门失败: %w", err)
	}
	visible, all, err := l.visible(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	if !all {
		if _, ok := visible[id]; !ok {
			return nil, ErrDeptNotFound
		}
	}
	return &dept, nil
}

// CreateDeptRequest 是新增部门的入参。
type CreateDeptRequest struct {
	ParentID int64  `json:"parentId"`
	Name     string `json:"name"`
	Leader   string `json:"leader"`
	Sort     int    `json:"sort"`
	Status   *int8  `json:"status"`
}

// Validate 做基础校验。
func (r *CreateDeptRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Leader = strings.TrimSpace(r.Leader)
	if r.Name == "" {
		return rest.ErrBadRequest
	}
	if !kit.WithinRunes(r.Name, 64) || !kit.WithinRunes(r.Leader, 64) {
		return ErrFieldTooLong
	}
	if r.Status != nil && *r.Status != model.StatusEnabled && *r.Status != model.StatusDisabled {
		return rest.ErrBadRequest
	}
	return nil
}

// Create 新增部门。非超级管理员只能在自身数据范围内的部门下创建子部门，
// 创建根部门要求不受数据范围限制。
func (l *DeptLogic) Create(ctx context.Context, operatorID int64, req *CreateDeptRequest) (*model.Dept, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanManageDept(ctx, operatorID, req.ParentID); err != nil {
		return nil, err
	}
	if req.ParentID != 0 {
		if _, err := l.Get(ctx, operatorID, req.ParentID); err != nil {
			return nil, err
		}
	}

	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	dept := model.Dept{
		ParentID: req.ParentID, Name: req.Name, Leader: req.Leader,
		Sort: req.Sort, Status: status,
	}
	if err := l.db.WithContext(ctx).Create(&dept).Error; err != nil {
		return nil, fmt.Errorf("dept: 创建部门失败: %w", err)
	}
	l.authz.InvalidateAll(ctx)
	return &dept, nil
}

// UpdateDeptRequest 是编辑部门的入参。nil 字段表示不修改。
type UpdateDeptRequest struct {
	ParentID *int64  `json:"parentId"`
	Name     *string `json:"name"`
	Leader   *string `json:"leader"`
	Sort     *int    `json:"sort"`
	Status   *int8   `json:"status"`
}

// Validate 校验编辑部门的字段长度。
func (r *UpdateDeptRequest) Validate() error {
	if r.Name != nil && !kit.WithinRunes(strings.TrimSpace(*r.Name), 64) {
		return ErrFieldTooLong
	}
	if r.Leader != nil && !kit.WithinRunes(strings.TrimSpace(*r.Leader), 64) {
		return ErrFieldTooLong
	}
	return nil
}

// Update 编辑部门。非超级管理员只能修改自身数据范围内的部门，且新的
// 上级部门也必须在范围内；移动到根节点要求不受数据范围限制。
func (l *DeptLogic) Update(ctx context.Context, operatorID, id int64, req *UpdateDeptRequest) (*model.Dept, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	dept, err := l.Get(ctx, operatorID, id)
	if err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanManageDept(ctx, operatorID, id); err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, rest.NewStatusError(http.StatusBadRequest, "上级部门不能是自己")
		}
		if err := l.authz.EnsureCanManageDept(ctx, operatorID, *req.ParentID); err != nil {
			return nil, err
		}
		if *req.ParentID != 0 {
			if _, err := l.Get(ctx, operatorID, *req.ParentID); err != nil {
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
	if req.Leader != nil {
		updates["leader"] = *req.Leader
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Status != nil {
		if *req.Status != model.StatusEnabled && *req.Status != model.StatusDisabled {
			return nil, rest.ErrBadRequest
		}
		updates["status"] = *req.Status
	}

	if len(updates) == 0 {
		return dept, nil
	}
	if err := l.db.WithContext(ctx).Model(dept).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("dept: 更新部门失败: %w", err)
	}
	// 部门层级变化会影响 dept 的展开结果。
	l.authz.InvalidateAll(ctx)
	return l.Get(ctx, operatorID, id)
}

// Delete 删除部门。存在子部门或在用账号时拒绝；非超级管理员只能删除
// 自身数据范围内的部门。
func (l *DeptLogic) Delete(ctx context.Context, operatorID, id int64) error {
	if _, err := l.Get(ctx, operatorID, id); err != nil {
		return err
	}
	if err := l.authz.EnsureCanManageDept(ctx, operatorID, id); err != nil {
		return err
	}

	var children int64
	if err := l.db.WithContext(ctx).Model(&model.Dept{}).
		Where("parent_id = ?", id).Count(&children).Error; err != nil {
		return fmt.Errorf("dept: 统计子部门失败: %w", err)
	}
	if children > 0 {
		return ErrDeptHasChildren
	}

	var accounts int64
	if err := l.db.WithContext(ctx).Model(&model.Account{}).
		Where("dept_id = ?", id).Count(&accounts).Error; err != nil {
		return fmt.Errorf("dept: 统计部门账号失败: %w", err)
	}
	if accounts > 0 {
		return ErrDeptInUse
	}

	if err := l.db.WithContext(ctx).Delete(&model.Dept{}, id).Error; err != nil {
		return fmt.Errorf("dept: 删除部门失败: %w", err)
	}
	l.authz.InvalidateAll(ctx)
	return nil
}

// visible 返回操作者可见的部门集合；all 为真表示不受限。
func (l *DeptLogic) visible(ctx context.Context, operatorID int64) (map[int64]struct{}, bool, error) {
	grant, err := l.authz.Grant(ctx, operatorID)
	if err != nil {
		return nil, false, err
	}
	if grant.HasRole(l.authz.SuperRoles()) || grant.Predicate.All {
		return nil, true, nil
	}
	visible := make(map[int64]struct{}, len(grant.Predicate.DeptIDs))
	for _, id := range grant.Predicate.DeptIDs {
		visible[id] = struct{}{}
	}
	return visible, false, nil
}

// filterVisible 过滤掉操作者数据范围外的部门。
func (l *DeptLogic) filterVisible(ctx context.Context, operatorID int64, rows []model.Dept) ([]model.Dept, error) {
	visible, all, err := l.visible(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	if all {
		return rows, nil
	}
	filtered := make([]model.Dept, 0, len(rows))
	for _, row := range rows {
		if _, ok := visible[row.ID]; ok {
			filtered = append(filtered, row)
		}
	}
	return filtered, nil
}

// ensureNoCycle 确保把 id 的上级改成 parentID 后不会形成环。
func (l *DeptLogic) ensureNoCycle(ctx context.Context, id, parentID int64) error {
	visited := map[int64]struct{}{}
	for current := parentID; current != 0; {
		if current == id {
			return rest.NewStatusError(http.StatusBadRequest, "不能把部门移动到自己的下级部门")
		}
		if _, seen := visited[current]; seen {
			break
		}
		visited[current] = struct{}{}

		var parent model.Dept
		if err := l.db.WithContext(ctx).Select("id", "parent_id").
			First(&parent, current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return fmt.Errorf("dept: 校验上级部门失败: %w", err)
		}
		current = parent.ParentID
	}
	return nil
}
