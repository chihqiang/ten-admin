package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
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

var (
	// ErrPermissionBuiltIn 表示内置权限不可编辑或删除。
	ErrPermissionBuiltIn = rest.NewStatusError(http.StatusForbidden, "内置权限不可编辑或删除")
	// ErrPermissionCodeExists 表示权限码已存在。
	ErrPermissionCodeExists = rest.NewStatusError(http.StatusConflict, "权限码已存在")
	// ErrPermissionGroupNotFound 表示权限分组不存在。
	ErrPermissionGroupNotFound = rest.NewStatusError(http.StatusBadRequest, "权限分组不存在")
	// ErrPermissionGroupExists 表示分组名称已存在。
	ErrPermissionGroupExists = rest.NewStatusError(http.StatusConflict, "分组名称已存在")
	// ErrPermissionGroupInUse 表示分组下存在权限，无法删除。
	ErrPermissionGroupInUse = rest.NewStatusError(http.StatusConflict, "分组下存在权限，无法删除")
)

var permissionCodePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_:-]*$`)

// PermissionLogic 处理权限目录管理。
type PermissionLogic struct {
	db    *gorm.DB
	authz *authz.Authorizer
}

// NewPermissionLogic 创建 PermissionLogic。
func NewPermissionLogic(core *svc.ServiceContext) *PermissionLogic {
	return &PermissionLogic{db: core.DB, authz: core.Authz}
}

// ListPermissionsQuery 是权限列表的查询条件。
type ListPermissionsQuery struct {
	Page    int    `json:"page"`
	Size    int    `json:"size"`
	Keyword string `json:"keyword"`
	Status  *int8  `json:"status"`
	GroupID *int64 `json:"groupId"`
}

// List 分页查询权限目录。
func (l *PermissionLogic) List(ctx context.Context, query ListPermissionsQuery) (*httpx.PageResult[model.Permission], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)

	db := l.db.WithContext(ctx).Model(&model.Permission{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("code LIKE ? OR name LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.GroupID != nil {
		db = db.Where("group_id = ?", *query.GroupID)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("permission: 统计权限失败: %w", err)
	}
	var items []model.Permission
	if err := db.Preload("Group").Order("sort ASC, id ASC").
		Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("permission: 查询权限失败: %w", err)
	}
	if items == nil {
		items = []model.Permission{}
	}
	return &httpx.PageResult[model.Permission]{List: items, Page: page, Size: size, Total: total}, nil
}

// PermissionOption 是角色配置页使用的权限摘要。
type PermissionOption struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	GroupID   int64  `json:"groupId"`
	GroupName string `json:"groupName"`
	Sort      int    `json:"sort"`
	Status    int8   `json:"status"`
}

// Options 返回角色配置页可选择的权限。超级管理员可见全部权限，
// 其他账号仅可见自己已有权限码对应的权限项。
func (l *PermissionLogic) Options(ctx context.Context, operatorID int64) ([]PermissionOption, error) {
	grant, err := l.authz.Grant(ctx, operatorID)
	if err != nil {
		return nil, err
	}
	db := l.db.WithContext(ctx).Model(&model.Permission{}).
		Select(model.TablePermissions + ".*").
		Joins("LEFT JOIN " + model.TablePermissionGroups + " ON " + model.TablePermissionGroups + ".id = " + model.TablePermissions + ".group_id").
		Preload("Group").
		Order("COALESCE(" + model.TablePermissionGroups + ".sort, 0) ASC, " +
			model.TablePermissions + ".sort ASC, " + model.TablePermissions + ".id ASC")
	if !grant.HasRole(l.authz.SuperRoles()) {
		if len(grant.Perms) == 0 {
			return []PermissionOption{}, nil
		}
		db = db.Where(model.TablePermissions+".code IN ?", grant.Perms)
	}
	var rows []model.Permission
	if err := db.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("permission: 查询权限选项失败: %w", err)
	}
	options := make([]PermissionOption, 0, len(rows))
	for _, row := range rows {
		groupName := ""
		if row.Group != nil {
			groupName = row.Group.Name
		}
		options = append(options, PermissionOption{
			ID: row.ID, Code: row.Code, Name: row.Name,
			GroupID: row.GroupID, GroupName: groupName,
			Sort: row.Sort, Status: row.Status,
		})
	}
	return options, nil
}

// PermissionGroupOption 是权限分组摘要。
type PermissionGroupOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Sort int    `json:"sort"`
}

// Groups 返回全部权限分组，供权限表单选择与分组管理。
func (l *PermissionLogic) Groups(ctx context.Context) ([]PermissionGroupOption, error) {
	var rows []model.PermissionGroup
	if err := l.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("permission: 查询权限分组失败: %w", err)
	}
	options := make([]PermissionGroupOption, 0, len(rows))
	for _, row := range rows {
		options = append(options, PermissionGroupOption{ID: row.ID, Name: row.Name, Sort: row.Sort})
	}
	return options, nil
}

// SaveGroupRequest 是新增或编辑权限分组的入参。
type SaveGroupRequest struct {
	Name string `json:"name"`
	Sort int    `json:"sort"`
}

// Validate 校验分组字段。
func (r *SaveGroupRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return rest.ErrBadRequest
	}
	if !kit.WithinRunes(r.Name, 64) {
		return ErrFieldTooLong
	}
	return nil
}

// CreateGroup 新增权限分组。
func (l *PermissionLogic) CreateGroup(ctx context.Context, req *SaveGroupRequest) (*model.PermissionGroup, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	var exists int64
	if err := l.db.WithContext(ctx).Model(&model.PermissionGroup{}).
		Where("name = ?", req.Name).Count(&exists).Error; err != nil {
		return nil, fmt.Errorf("permission: 检查分组名称失败: %w", err)
	}
	if exists > 0 {
		return nil, ErrPermissionGroupExists
	}
	group := model.PermissionGroup{Name: req.Name, Sort: req.Sort}
	if err := l.db.WithContext(ctx).Create(&group).Error; err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, ErrPermissionGroupExists
		}
		return nil, fmt.Errorf("permission: 创建权限分组失败: %w", err)
	}
	return &group, nil
}

// UpdateGroup 编辑权限分组名称与排序。
func (l *PermissionLogic) UpdateGroup(ctx context.Context, id int64, req *SaveGroupRequest) (*model.PermissionGroup, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	var group model.PermissionGroup
	if err := l.db.WithContext(ctx).First(&group, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPermissionGroupNotFound
		}
		return nil, fmt.Errorf("permission: 查询权限分组失败: %w", err)
	}
	var exists int64
	if err := l.db.WithContext(ctx).Model(&model.PermissionGroup{}).
		Where("name = ? AND id <> ?", req.Name, id).Count(&exists).Error; err != nil {
		return nil, fmt.Errorf("permission: 检查分组名称失败: %w", err)
	}
	if exists > 0 {
		return nil, ErrPermissionGroupExists
	}
	if err := l.db.WithContext(ctx).Model(&group).
		Updates(map[string]any{"name": req.Name, "sort": req.Sort}).Error; err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, ErrPermissionGroupExists
		}
		return nil, fmt.Errorf("permission: 更新权限分组失败: %w", err)
	}
	group.Name = req.Name
	group.Sort = req.Sort
	return &group, nil
}

// DeleteGroup 删除空权限分组；分组下仍有权限时拒绝删除。
func (l *PermissionLogic) DeleteGroup(ctx context.Context, id int64) error {
	var group model.PermissionGroup
	if err := l.db.WithContext(ctx).First(&group, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPermissionGroupNotFound
		}
		return fmt.Errorf("permission: 查询权限分组失败: %w", err)
	}
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.Permission{}).
		Where("group_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("permission: 统计分组权限失败: %w", err)
	}
	if count > 0 {
		return ErrPermissionGroupInUse
	}
	if err := l.db.WithContext(ctx).Delete(&group).Error; err != nil {
		return fmt.Errorf("permission: 删除权限分组失败: %w", err)
	}
	return nil
}

// CreatePermissionRequest 是新增权限的入参。
type CreatePermissionRequest struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	GroupID int64  `json:"groupId"`
	Sort    int    `json:"sort"`
	Status  *int8  `json:"status"`
	Remark  string `json:"remark"`
}

// Validate 做基础校验。
func (r *CreatePermissionRequest) Validate() error {
	r.Code = strings.TrimSpace(r.Code)
	r.Name = strings.TrimSpace(r.Name)
	r.Remark = strings.TrimSpace(r.Remark)
	if r.Code == "" || r.Name == "" {
		return rest.ErrBadRequest
	}
	if !permissionCodePattern.MatchString(r.Code) || !kit.WithinRunes(r.Code, 128) {
		return rest.NewStatusError(http.StatusBadRequest, "权限码格式非法")
	}
	if !kit.WithinRunes(r.Name, 64) || !kit.WithinRunes(r.Remark, 255) {
		return ErrFieldTooLong
	}
	if r.Status != nil && *r.Status != model.StatusEnabled && *r.Status != model.StatusDisabled {
		return rest.ErrBadRequest
	}
	return nil
}

// Create 新增自定义权限。
func (l *PermissionLogic) Create(ctx context.Context, req *CreatePermissionRequest) (*model.Permission, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	var exists int64
	if err := l.db.WithContext(ctx).Model(&model.Permission{}).
		Where("code = ?", req.Code).Count(&exists).Error; err != nil {
		return nil, fmt.Errorf("permission: 检查权限码失败: %w", err)
	}
	if exists > 0 {
		return nil, ErrPermissionCodeExists
	}
	if err := l.ensureGroupExists(ctx, req.GroupID); err != nil {
		return nil, err
	}
	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	item := model.Permission{
		Code: req.Code, Name: req.Name, GroupID: req.GroupID, Sort: req.Sort,
		Status: status, Remark: req.Remark, BuiltIn: false,
	}
	if err := l.db.WithContext(ctx).Create(&item).Error; err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, ErrPermissionCodeExists
		}
		return nil, fmt.Errorf("permission: 创建权限失败: %w", err)
	}
	return l.get(ctx, item.ID)
}

// UpdatePermissionRequest 是编辑自定义权限的入参。
type UpdatePermissionRequest struct {
	Name    *string `json:"name"`
	GroupID *int64  `json:"groupId"`
	Sort    *int    `json:"sort"`
	Remark  *string `json:"remark"`
}

// Validate 校验编辑权限的字段长度。
func (r *UpdatePermissionRequest) Validate() error {
	if r.Name != nil {
		name := strings.TrimSpace(*r.Name)
		if name == "" {
			return rest.ErrBadRequest
		}
		if !kit.WithinRunes(name, 64) {
			return ErrFieldTooLong
		}
	}
	if r.Remark != nil && !kit.WithinRunes(strings.TrimSpace(*r.Remark), 255) {
		return ErrFieldTooLong
	}
	return nil
}

// Update 编辑自定义权限的基础信息（权限码与内置标识不可修改）。
func (l *PermissionLogic) Update(ctx context.Context, id int64, req *UpdatePermissionRequest) (*model.Permission, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	item, err := l.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if item.BuiltIn {
		return nil, ErrPermissionBuiltIn
	}
	if req.GroupID != nil {
		if err := l.ensureGroupExists(ctx, *req.GroupID); err != nil {
			return nil, err
		}
	}
	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.GroupID != nil {
		updates["group_id"] = *req.GroupID
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Remark != nil {
		updates["remark"] = strings.TrimSpace(*req.Remark)
	}
	if len(updates) > 0 {
		if err := l.db.WithContext(ctx).Model(&model.Permission{}).
			Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("permission: 更新权限失败: %w", err)
		}
	}
	return l.get(ctx, id)
}

// SetStatus 启停权限。内置权限也允许启停，其他字段不可修改。
func (l *PermissionLogic) SetStatus(ctx context.Context, id int64, status int8) (*model.Permission, error) {
	if status != model.StatusEnabled && status != model.StatusDisabled {
		return nil, rest.ErrBadRequest
	}
	item, err := l.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := l.db.WithContext(ctx).Model(item).Update("status", status).Error; err != nil {
		return nil, fmt.Errorf("permission: 更新权限状态失败: %w", err)
	}
	if l.authz != nil {
		l.authz.InvalidateAll(ctx)
	}
	return l.get(ctx, id)
}

// Delete 删除自定义权限。内置权限不可删除；删除时清理角色关联。
func (l *PermissionLogic) Delete(ctx context.Context, id int64) error {
	item, err := l.get(ctx, id)
	if err != nil {
		return err
	}
	if item.BuiltIn {
		return ErrPermissionBuiltIn
	}
	item.Group = nil
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(item).Association("Roles").Clear(); err != nil {
			return fmt.Errorf("permission: 清理角色权限关联失败: %w", err)
		}
		// 软删除前释放权限码唯一键，允许后续用同一编码重建权限。
		if err := tx.Model(item).UpdateColumn("code_key", nil).Error; err != nil {
			return fmt.Errorf("permission: 释放权限码失败: %w", err)
		}
		if err := tx.Delete(item).Error; err != nil {
			return fmt.Errorf("permission: 删除权限失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if l.authz != nil {
		l.authz.InvalidateAll(ctx)
	}
	return nil
}

func (l *PermissionLogic) get(ctx context.Context, id int64) (*model.Permission, error) {
	var item model.Permission
	err := l.db.WithContext(ctx).Preload("Group").First(&item, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrPermissionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("permission: 查询权限失败: %w", err)
	}
	return &item, nil
}

func (l *PermissionLogic) ensureGroupExists(ctx context.Context, groupID int64) error {
	if groupID == 0 {
		return nil
	}
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.PermissionGroup{}).
		Where("id = ?", groupID).Count(&count).Error; err != nil {
		return fmt.Errorf("permission: 校验权限分组失败: %w", err)
	}
	if count == 0 {
		return ErrPermissionGroupNotFound
	}
	return nil
}
