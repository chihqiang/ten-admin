package authz

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/model"
)

var (
	// ErrSuperRoleProtected 表示非超级管理员试图操作超级管理员账号或角色。
	ErrSuperRoleProtected = rest.NewStatusError(http.StatusForbidden, "无权操作超级管理员")
	// ErrSuperRoleGrant 表示试图授予超级管理员角色。
	ErrSuperRoleGrant = rest.NewStatusError(http.StatusForbidden, "无权授予超级管理员角色")
	// ErrGrantExceedsOperator 表示试图授予超出自身权限的角色、菜单或数据范围。
	ErrGrantExceedsOperator = rest.NewStatusError(http.StatusForbidden, "不能授予超出自身权限的角色、菜单或数据范围")
	// ErrDeptOutOfScope 表示目标部门超出操作者的数据范围。
	ErrDeptOutOfScope = rest.NewStatusError(http.StatusForbidden, "目标部门超出你的数据范围")
)

// IsSuperRole 报告 code 是否是配置的超级角色。
func (a *Authorizer) IsSuperRole(code string) bool {
	return slices.Contains(a.superRoles, code)
}

// InvalidateRole 清除某角色下所有账号的授权缓存。角色菜单、状态或数据
// 范围变更后调用；没有启用缓存时直接返回。
func (a *Authorizer) InvalidateRole(ctx context.Context, roleID int64) error {
	if a.cache == nil {
		return nil
	}
	var uids []int64
	if err := a.db.WithContext(ctx).Table(model.TableAccountRoles).
		Where("role_id = ?", roleID).Pluck("account_id", &uids).Error; err != nil {
		return fmt.Errorf("authz: 查询角色账号失败: %w", err)
	}
	for _, uid := range uids {
		if err := a.Invalidate(ctx, uid); err != nil {
			return fmt.Errorf("authz: 清除权限缓存失败: %w", err)
		}
	}
	return nil
}

// EnsureCanGrantRoles 校验操作者能否授予这些角色：超级管理员不受限，
// 其他操作者只能授予不高于自身数据范围、且权限码都属于自己的角色。
func (a *Authorizer) EnsureCanGrantRoles(ctx context.Context, uid int64, roles []model.Role) error {
	if len(roles) == 0 {
		return nil
	}
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if grant.HasRole(a.superRoles) {
		return nil
	}
	return ensureRolesWithinGrant(grant, a.superRoles, roles, ErrSuperRoleGrant)
}

// EnsureCanManageRoles 校验操作者能否管理持有这些角色的账号或角色本身。
// 与授予的区别仅在于超级角色返回「无权操作超级管理员」。
func (a *Authorizer) EnsureCanManageRoles(ctx context.Context, uid int64, roles []model.Role) error {
	if len(roles) == 0 {
		return nil
	}
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if grant.HasRole(a.superRoles) {
		return nil
	}
	return ensureRolesWithinGrant(grant, a.superRoles, roles, ErrSuperRoleProtected)
}

// EnsureCanManageRole 校验操作者能否修改该角色。
func (a *Authorizer) EnsureCanManageRole(ctx context.Context, uid int64, role *model.Role) error {
	if role == nil {
		return nil
	}
	return a.EnsureCanManageRoles(ctx, uid, []model.Role{*role})
}

// EnsureCanUseSuperRoleCode 阻止非超级管理员创建超级角色。
func (a *Authorizer) EnsureCanUseSuperRoleCode(ctx context.Context, uid int64, code string) error {
	if !a.IsSuperRole(code) {
		return nil
	}
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if !grant.HasRole(a.superRoles) {
		return ErrSuperRoleProtected
	}
	return nil
}

// EnsureCanGrantMenus 校验菜单中的权限码都已在操作者授权范围内。
func (a *Authorizer) EnsureCanGrantMenus(ctx context.Context, uid int64, menus []model.Menu) error {
	if len(menus) == 0 {
		return nil
	}
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if grant.HasRole(a.superRoles) {
		return nil
	}
	for _, menu := range menus {
		if menu.Permission != "" && !grant.Contains(menu.Permission) {
			return ErrGrantExceedsOperator
		}
	}
	return nil
}

// EnsureCanGrantPermission 校验单个权限码是否可由操作者授予或维护。
// 空权限码不做限制，因为菜单容器本身不承载授权。
func (a *Authorizer) EnsureCanGrantPermission(ctx context.Context, uid int64, permission string) error {
	if permission == "" {
		return nil
	}
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if grant.HasRole(a.superRoles) || grant.Contains(permission) {
		return nil
	}
	return ErrGrantExceedsOperator
}

// EnsureCanGrantDataScope 校验操作者能否设置该数据范围。非超级管理员的
// 数据范围不能超过自身。
func (a *Authorizer) EnsureCanGrantDataScope(ctx context.Context, uid int64, scope string) error {
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if grant.HasRole(a.superRoles) {
		return nil
	}
	if DataScope(scope).Rank() > grant.MaxScope.Rank() {
		return ErrGrantExceedsOperator
	}
	return nil
}

// EnsureDeptInScope 校验目标部门位于操作者的数据范围内。0 表示未分配部门。
func (a *Authorizer) EnsureDeptInScope(ctx context.Context, uid int64, deptID int64) error {
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if grant.HasRole(a.superRoles) || grant.Predicate.All {
		return nil
	}
	// 0 表示“无部门”。非受限操作者不能把账号放进无部门状态，否则账号会
	// 从所有 dept 谓词中消失，却仍保留原有角色权限。
	if deptID == 0 {
		return ErrDeptOutOfScope
	}
	if slices.Contains(grant.Predicate.DeptIDs, deptID) {
		return nil
	}
	return ErrDeptOutOfScope
}

// EnsureCanManageDept 校验部门树的写操作。deptID 为 0 表示根节点，只有
// 不受数据范围限制的操作者才能创建根部门或把部门移动到根节点。
func (a *Authorizer) EnsureCanManageDept(ctx context.Context, uid int64, deptID int64) error {
	grant, err := a.Grant(ctx, uid)
	if err != nil {
		return err
	}
	if grant.HasRole(a.superRoles) || grant.Predicate.All {
		return nil
	}
	if deptID == 0 {
		return ErrDeptOutOfScope
	}
	if slices.Contains(grant.Predicate.DeptIDs, deptID) {
		return nil
	}
	return ErrDeptOutOfScope
}

// ensureRolesWithinGrant 是角色上限校验的共用实现。superErr 区分
// 「授予超管角色」与「管理超管角色」两种场景。
func ensureRolesWithinGrant(grant Grant, superRoles []string, roles []model.Role, superErr error) error {
	for _, role := range roles {
		// 超级角色无论启用与否都不能由非超级管理员授予或管理。
		if slices.Contains(superRoles, role.Code) {
			return superErr
		}
		if DataScope(role.DataScope).Rank() > grant.MaxScope.Rank() {
			return ErrGrantExceedsOperator
		}
		for _, menu := range role.Menus {
			if menu.Permission != "" && !grant.Contains(menu.Permission) {
				return ErrGrantExceedsOperator
			}
		}
	}
	return nil
}

// ErrPasswordChangeRequired 表示账号必须先修改初始/重置密码。
var ErrPasswordChangeRequired = rest.NewStatusError(http.StatusForbidden, "请先修改密码")

// EnsureCanManageAccount 校验操作者能否管理目标账号：不能管理角色权限高于
// 自己的账号。操作者管理自己总是允许。用于强制下线等只拿得到目标 ID 的场景。
func (a *Authorizer) EnsureCanManageAccount(ctx context.Context, operatorID, targetID int64) error {
	if operatorID == targetID {
		return nil
	}
	var account model.Account
	if err := a.db.WithContext(ctx).
		Preload("Roles").
		Preload("Roles.Menus").
		First(&account, targetID).Error; err != nil {
		return fmt.Errorf("authz: 查询目标账号角色失败: %w", err)
	}
	return a.EnsureCanManageRoles(ctx, operatorID, account.Roles)
}
