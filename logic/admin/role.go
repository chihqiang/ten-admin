package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/database"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrRoleBuiltIn 表示内置角色不可删除或改编码。
	ErrRoleBuiltIn = rest.NewStatusError(http.StatusBadRequest, "内置角色不可修改编码或删除")
	// ErrRoleInUse 表示角色仍被账号使用，无法删除。
	ErrRoleInUse = rest.NewStatusError(http.StatusConflict, "角色已被账号使用，请先解除分配")
	// ErrPermissionNotFound 表示权限不存在。
	ErrPermissionNotFound = rest.NewStatusError(http.StatusBadRequest, "权限不存在")
	// ErrSuperRoleDisabled 表示试图禁用超级管理员角色。
	ErrSuperRoleDisabled = rest.NewStatusError(http.StatusBadRequest, "超级管理员角色不可禁用")
)

// RoleLogic 处理角色的增删改查与权限分配。
type RoleLogic struct {
	db    *gorm.DB
	authz *authz.Authorizer
}

// NewRoleLogic 创建 RoleLogic。
func NewRoleLogic(core *svc.ServiceContext) *RoleLogic {
	return &RoleLogic{db: core.DB, authz: core.Authz}
}

// ListRolesQuery 是角色列表的查询条件。
type ListRolesQuery struct {
	Page    int    `json:"page"`
	Size    int    `json:"size"`
	Keyword string `json:"keyword"` // 匹配编码或名称
	Status  *int8  `json:"status"`
}

// List 分页查询角色。非超级管理员只能看到自己可管理的角色。
func (l *RoleLogic) List(ctx context.Context, operatorID int64, query ListRolesQuery) (*httpx.PageResult[model.Role], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)

	db := l.db.WithContext(ctx).Model(&model.Role{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("code LIKE ? OR name LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	db, err := l.applyManageableFilter(ctx, operatorID, db)
	if err != nil {
		return nil, err
	}
	db = db.Preload("Permissions").Order("id ASC")

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("role: 统计角色失败: %w", err)
	}
	var roles []model.Role
	if err := db.Offset((page - 1) * size).Limit(size).Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("role: 查询角色失败: %w", err)
	}
	return &httpx.PageResult[model.Role]{List: roles, Page: page, Size: size, Total: total}, nil
}

// applyManageableFilter 把「操作者能否管理该角色」下推到 SQL，条件与
// ensureRolesWithinGrant 对齐：非超管角色、数据范围排名、权限码。
func (l *RoleLogic) applyManageableFilter(ctx context.Context, operatorID int64, db *gorm.DB) (*gorm.DB, error) {
	grant, err := l.authz.Grant(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	if grant.HasRole(l.authz.SuperRoles()) {
		return db, nil
	}

	if superRoles := l.authz.SuperRoles(); len(superRoles) > 0 {
		db = db.Where("code NOT IN ?", superRoles)
	}
	if scopes := grant.MaxScope.ManageableValues(); len(scopes) > 0 {
		db = db.Where("data_scope IN ?", scopes)
	} else {
		db = db.Where("1 = 0")
	}

	// 角色的每个启用权限码都必须属于操作者；禁用权限不生效也不参与限制。
	rolePermissions := fmt.Sprintf(
		"NOT EXISTS (SELECT 1 FROM %s rp JOIN %s p ON p.id = rp.permission_id AND p.deleted_at IS NULL WHERE rp.role_id = %s.id AND p.status = ?",
		model.TableRolePermissions, model.TablePermissions, model.TableRoles)
	if len(grant.Perms) == 0 {
		db = db.Where(rolePermissions+")", model.StatusEnabled)
	} else {
		db = db.Where(rolePermissions+" AND p.code NOT IN ?)", model.StatusEnabled, grant.Perms)
	}
	return db, nil
}

// Get 按 ID 查询角色（含权限）。不可管理的角色按不存在处理。
func (l *RoleLogic) Get(ctx context.Context, operatorID, id int64) (*model.Role, error) {
	role, err := l.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanManageRole(ctx, operatorID, role); err != nil {
		return nil, ErrRoleNotFound
	}
	return role, nil
}

// get 按 ID 读取角色，不做操作者范围校验，供内部已校验流程使用。
func (l *RoleLogic) get(ctx context.Context, id int64) (*model.Role, error) {
	var role model.Role
	err := l.db.WithContext(ctx).Preload("Permissions").First(&role, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRoleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("role: 查询角色失败: %w", err)
	}
	return &role, nil
}

// CreateRoleRequest 是新增角色的入参。
type CreateRoleRequest struct {
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	Remark        string  `json:"remark"`
	Status        *int8   `json:"status"`
	PermissionIDs []int64 `json:"permissionIds"`
	// DataScope 是数据范围，缺省为 self（仅本人），避免误授权。
	DataScope string `json:"dataScope"`
}

// Validate 做基础校验。
func (r *CreateRoleRequest) Validate() error {
	r.Code = strings.TrimSpace(r.Code)
	r.Name = strings.TrimSpace(r.Name)
	if r.Code == "" || r.Name == "" {
		return rest.ErrBadRequest
	}
	if !kit.WithinRunes(r.Code, 64) || !kit.WithinRunes(r.Name, 64) || !kit.WithinRunes(r.Remark, 255) {
		return ErrFieldTooLong
	}
	if r.DataScope == "" {
		r.DataScope = string(authz.ScopeSelf)
	}
	if !authz.DataScope(r.DataScope).Valid() {
		return rest.NewStatusError(http.StatusBadRequest, "数据范围取值非法")
	}
	if r.Status != nil && *r.Status != model.StatusEnabled && *r.Status != model.StatusDisabled {
		return rest.ErrBadRequest
	}
	return nil
}

// Create 新增角色。操作者只能授予自己拥有的权限，且新角色的数据范围
// 不能高于自己；超级管理员不受限制。
func (l *RoleLogic) Create(ctx context.Context, operatorID int64, req *CreateRoleRequest) (*model.Role, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanUseSuperRoleCode(ctx, operatorID, req.Code); err != nil {
		return nil, err
	}

	permissions, err := l.findPermissions(ctx, req.PermissionIDs)
	if err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanGrantPermissions(ctx, operatorID, permissionCodes(permissions)); err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanGrantDataScope(ctx, operatorID, req.DataScope); err != nil {
		return nil, err
	}

	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	role := model.Role{
		Code: req.Code, Name: req.Name, Remark: req.Remark,
		Status: status, DataScope: req.DataScope, Permissions: permissions,
	}
	if err := l.db.WithContext(ctx).Create(&role).Error; err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, rest.NewStatusError(http.StatusConflict, "角色编码已存在")
		}
		return nil, fmt.Errorf("role: 创建角色失败: %w", err)
	}
	return l.get(ctx, role.ID)
}

// UpdateRoleRequest 是编辑角色的入参。nil 字段表示不修改。
type UpdateRoleRequest struct {
	Name          *string `json:"name"`
	Remark        *string `json:"remark"`
	Status        *int8   `json:"status"`
	PermissionIDs []int64 `json:"permissionIds"`
	// DataScope 非空时更新数据范围。
	DataScope *string `json:"dataScope"`
}

// Validate 校验编辑角色的字段长度。
func (r *UpdateRoleRequest) Validate() error {
	if r.Name != nil && !kit.WithinRunes(strings.TrimSpace(*r.Name), 64) {
		return ErrFieldTooLong
	}
	if r.Remark != nil && !kit.WithinRunes(*r.Remark, 255) {
		return ErrFieldTooLong
	}
	return nil
}

// Update 编辑角色。编码不可修改，避免破坏已有授权引用。所有变更先校验
// 再落库，避免部分字段已更新而后续校验失败。
func (l *RoleLogic) Update(ctx context.Context, operatorID, id int64, req *UpdateRoleRequest) (*model.Role, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	role, err := l.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanManageRole(ctx, operatorID, role); err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.Name != nil {
		if name := strings.TrimSpace(*req.Name); name != "" {
			updates["name"] = name
		}
	}
	if req.Remark != nil {
		updates["remark"] = *req.Remark
	}
	if req.Status != nil {
		if *req.Status != model.StatusEnabled && *req.Status != model.StatusDisabled {
			return nil, rest.ErrBadRequest
		}
		if *req.Status == model.StatusDisabled && l.authz.IsSuperRole(role.Code) {
			return nil, ErrSuperRoleDisabled
		}
		updates["status"] = *req.Status
	}

	var permissions []model.Permission
	if req.PermissionIDs != nil {
		permissions, err = l.findPermissions(ctx, req.PermissionIDs)
		if err != nil {
			return nil, err
		}
		if err := l.authz.EnsureCanGrantPermissions(ctx, operatorID, permissionCodes(permissions)); err != nil {
			return nil, err
		}
	}

	scope := ""
	if req.DataScope != nil {
		scope = strings.TrimSpace(*req.DataScope)
		if scope == "" {
			scope = string(authz.ScopeSelf)
		}
		if !authz.DataScope(scope).Valid() {
			return nil, rest.NewStatusError(http.StatusBadRequest, "数据范围取值非法")
		}
		if err := l.authz.EnsureCanGrantDataScope(ctx, operatorID, scope); err != nil {
			return nil, err
		}
	}

	// 状态、权限和数据范围必须原子更新；否则中途失败会留下
	// “角色已禁用但缓存仍放行”或“权限已换、范围未换”的中间态。
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(role).Updates(updates).Error; err != nil {
				return fmt.Errorf("role: 更新角色失败: %w", err)
			}
		}
		if req.PermissionIDs != nil {
			if err := tx.Model(role).Association("Permissions").Replace(permissions); err != nil {
				return fmt.Errorf("role: 更新角色权限失败: %w", err)
			}
		}
		if req.DataScope != nil {
			if err := tx.Model(role).Update("data_scope", scope).Error; err != nil {
				return fmt.Errorf("role: 更新数据范围失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 事务提交后再失效缓存，避免读到未提交的中间状态。
	if err := l.authz.InvalidateRole(ctx, id); err != nil {
		return nil, err
	}
	return l.get(ctx, id)
}

// Delete 删除角色。内置角色、超级管理员角色与仍被账号使用的角色不可删除。
func (l *RoleLogic) Delete(ctx context.Context, operatorID, id int64) error {
	role, err := l.get(ctx, id)
	if err != nil {
		return err
	}
	if role.Code == database.AdminRoleCode || l.authz.IsSuperRole(role.Code) {
		return ErrRoleBuiltIn
	}
	if err := l.authz.EnsureCanManageRole(ctx, operatorID, role); err != nil {
		return err
	}

	var accounts int64
	if err := l.db.WithContext(ctx).Table(model.TableAccountRoles).
		Where("role_id = ?", id).Count(&accounts).Error; err != nil {
		return fmt.Errorf("role: 统计角色账号失败: %w", err)
	}
	if accounts > 0 {
		return ErrRoleInUse
	}

	// 权限关联必须和软删除一起提交，避免删除失败后关联已丢。
	if err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(role).Association("Permissions").Clear(); err != nil {
			return fmt.Errorf("role: 解除角色权限失败: %w", err)
		}
		// 角色是软删除，uniqueIndex 仍会占用原 code。删除前改成一次性
		// tombstone，允许后续用同一编码重建角色。
		tombstone := fmt.Sprintf("deleted-%d-%d", role.ID, time.Now().UnixNano())
		if err := tx.Model(role).UpdateColumn("code", tombstone).Error; err != nil {
			return fmt.Errorf("role: 释放角色编码失败: %w", err)
		}
		if err := tx.Delete(&model.Role{}, id).Error; err != nil {
			return fmt.Errorf("role: 删除角色失败: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// AssignPermissions 覆盖角色的权限集合。操作者只能把拥有的权限码分配给角色。
func (l *RoleLogic) AssignPermissions(ctx context.Context, operatorID, id int64, permissionIDs []int64) error {
	role, err := l.get(ctx, id)
	if err != nil {
		return err
	}
	if err := l.authz.EnsureCanManageRole(ctx, operatorID, role); err != nil {
		return err
	}
	permissions, err := l.findPermissions(ctx, permissionIDs)
	if err != nil {
		return err
	}
	if err := l.authz.EnsureCanGrantPermissions(ctx, operatorID, permissionCodes(permissions)); err != nil {
		return err
	}
	if err := l.db.WithContext(ctx).Model(role).Association("Permissions").Replace(permissions); err != nil {
		return fmt.Errorf("role: 分配权限失败: %w", err)
	}
	return l.authz.InvalidateRole(ctx, id)
}

// findPermissions 按 ID 加载权限，任一不存在即报错。
func (l *RoleLogic) findPermissions(ctx context.Context, ids []int64) ([]model.Permission, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	unique := kit.Unique(ids)
	var permissions []model.Permission
	if err := l.db.WithContext(ctx).Find(&permissions, unique).Error; err != nil {
		return nil, fmt.Errorf("role: 查询权限失败: %w", err)
	}
	if len(permissions) != len(unique) {
		return nil, ErrPermissionNotFound
	}
	return permissions, nil
}

// permissionCodes 提取权限码集合，供防越权校验使用。
func permissionCodes(permissions []model.Permission) []string {
	codes := make([]string, 0, len(permissions))
	for _, item := range permissions {
		codes = append(codes, item.Code)
	}
	return codes
}

// RoleOption 是下拉选择使用的角色摘要。
type RoleOption struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	DataScope string `json:"dataScope"`
}

// Options 返回操作者可以授予的启用角色，供账号表单与列表筛选下拉使用。
func (l *RoleLogic) Options(ctx context.Context, operatorID int64) ([]RoleOption, error) {
	db, err := l.applyManageableFilter(ctx, operatorID,
		l.db.WithContext(ctx).Model(&model.Role{}).Where("status = ?", model.StatusEnabled))
	if err != nil {
		return nil, err
	}
	var roles []model.Role
	if err := db.Order("id ASC").Limit(500).Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("role: 查询角色选项失败: %w", err)
	}
	options := make([]RoleOption, 0, len(roles))
	for _, role := range roles {
		options = append(options, RoleOption{
			ID: role.ID, Code: role.Code, Name: role.Name, DataScope: role.DataScope,
		})
	}
	return options, nil
}
