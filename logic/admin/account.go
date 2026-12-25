package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chihqiang/ten-go/core/hash"
	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/core/repository/session"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrFieldTooLong 表示字段超过数据库列宽。
	ErrFieldTooLong = rest.NewStatusError(http.StatusBadRequest, "字段长度超出限制")
	// ErrAccountNotFound 表示账号不存在。
	ErrAccountNotFound = rest.NewStatusError(http.StatusNotFound, "账号不存在")
	// ErrRoleNotFound 表示角色不存在。
	ErrRoleNotFound = rest.NewStatusError(http.StatusBadRequest, "角色不存在")
	// ErrCannotDeleteSelf 表示不能删除自己。
	ErrCannotDeleteSelf = rest.NewStatusError(http.StatusBadRequest, "不能删除当前登录账号")
	// ErrCannotDisableSelf 表示不能禁用自己，避免把自己锁在系统外。
	ErrCannotDisableSelf = rest.NewStatusError(http.StatusBadRequest, "不能禁用当前登录账号")
	// ErrSelfPasswordReset 表示不能通过管理员接口重置自己的密码。
	ErrSelfPasswordReset = rest.NewStatusError(http.StatusBadRequest, "修改自己的密码请使用个人中心")
	// 以下授权上限错误由 authz 统一定义，本包保留别名便于调用方引用。
	ErrSuperRoleProtected   = authz.ErrSuperRoleProtected
	ErrSuperRoleGrant       = authz.ErrSuperRoleGrant
	ErrGrantExceedsOperator = authz.ErrGrantExceedsOperator
	ErrDeptOutOfScope       = authz.ErrDeptOutOfScope
	// ErrLastSuperAdmin 表示操作会导致系统失去最后一个启用的超级管理员。
	ErrLastSuperAdmin = rest.NewStatusError(http.StatusConflict, "系统至少需要保留一个启用的超级管理员")
)

// AccountLogic 处理账号的增删改查。
type AccountLogic struct {
	db        *gorm.DB
	authz     *authz.Authorizer
	sessions  session.AccountSession
	passwords *commonlogic.PasswordLogic
	oauth     *commonlogic.OAuthLogic
}

// NewAccountLogic 创建 AccountLogic。
func NewAccountLogic(core *svc.ServiceContext) *AccountLogic {
	return &AccountLogic{
		db:        core.DB,
		authz:     core.Authz,
		sessions:  core.AccountSession,
		passwords: commonlogic.NewPasswordLogic(core),
		oauth:     commonlogic.NewOAuthLogic(core),
	}
}

// ListAccountsQuery 是账号列表的查询条件。
type ListAccountsQuery struct {
	Page     int    `json:"page"`
	Size     int    `json:"size"`
	Keyword  string `json:"keyword"`  // 匹配账号名、昵称、邮箱
	Status   *int8  `json:"status"`   // 空表示不限
	RoleCode string `json:"roleCode"` // 按角色编码过滤
	// DeptID 非零时只返回该部门的账号；IncludeChildDepts 为真时包含全部下级部门。
	DeptID            int64 `json:"deptId"`
	IncludeChildDepts bool  `json:"includeChildDepts"`
}

// List 分页查询账号。结果按操作者的数据范围过滤：超级角色不限，
// 其余账号只能看到其数据范围内的部门与本人。
func (l *AccountLogic) List(ctx context.Context, operatorID int64, query ListAccountsQuery) (*httpx.PageResult[model.Account], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)

	predicate, err := l.authz.Predicate(ctx, operatorID)
	if err != nil {
		return nil, err
	}

	db := predicate.FilterAccounts(l.db.WithContext(ctx).Model(&model.Account{}))
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?", like, like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.DeptID > 0 {
		deptIDs := []int64{query.DeptID}
		if query.IncludeChildDepts {
			ids, err := l.authz.Descendants(ctx, query.DeptID)
			if err != nil {
				return nil, err
			}
			deptIDs = ids
		}
		db = db.Where("dept_id IN ?", deptIDs)
	}
	if code := strings.TrimSpace(query.RoleCode); code != "" {
		db = db.Where("id IN (?)",
			l.db.Model(&model.Account{}).
				Joins(fmt.Sprintf("JOIN %s ON %s.account_id = %s.id", model.TableAccountRoles, model.TableAccountRoles, model.TableAccounts)).
				Joins(fmt.Sprintf("JOIN %s ON %s.id = %s.role_id", model.TableRoles, model.TableRoles, model.TableAccountRoles)).
				Where(model.TableRoles+".code = ?", code).
				Select(model.TableAccounts+".id"))
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("account: 统计账号失败: %w", err)
	}

	var accounts []model.Account
	if err := db.Preload("Roles").
		Order("id DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&accounts).Error; err != nil {
		return nil, fmt.Errorf("account: 查询账号失败: %w", err)
	}
	if accounts == nil {
		accounts = []model.Account{}
	}
	for i := range accounts {
		accounts[i].Sanitize()
	}
	return &httpx.PageResult[model.Account]{List: accounts, Page: page, Size: size, Total: total}, nil
}

// Get 按 ID 查询账号，并校验其位于操作者的数据范围内。
// 记录不存在与越界都返回 ErrAccountNotFound，避免泄露目标是否存在；
// 操作者始终可以读取自己。
func (l *AccountLogic) Get(ctx context.Context, operatorID, id int64) (*model.Account, error) {
	account, err := l.getScoped(ctx, operatorID, id)
	if err != nil {
		return nil, err
	}
	return account.Sanitize(), nil
}

// getScoped 加载账号并校验数据范围；操作者访问自己时跳过范围检查。
func (l *AccountLogic) getScoped(ctx context.Context, operatorID, id int64) (*model.Account, error) {
	query := l.db.WithContext(ctx).Preload("Roles").Where("id = ?", id)
	if operatorID != id {
		predicate, err := l.authz.Predicate(ctx, operatorID)
		if err != nil {
			return nil, err
		}
		query = predicate.FilterAccounts(query)
	}

	var account model.Account
	err := query.First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("account: 查询账号失败: %w", err)
	}
	return &account, nil
}

// CreateAccountRequest 是新增账号的入参。
type CreateAccountRequest struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	Nickname string  `json:"nickname"`
	Email    string  `json:"email"`
	Phone    string  `json:"phone"`
	Status   *int8   `json:"status"`
	DeptID   int64   `json:"deptId"`
	RoleIDs  []int64 `json:"roleIds"`
	// MustChangePassword 为空时默认 true，要求新账号首次登录后改密。
	MustChangePassword *bool `json:"mustChangePassword"`
}

// Validate 做基础校验。
func (r *CreateAccountRequest) Validate() error {
	r.Username = strings.TrimSpace(r.Username)
	r.Nickname = strings.TrimSpace(r.Nickname)
	r.Email = strings.TrimSpace(r.Email)
	r.Phone = strings.TrimSpace(r.Phone)
	if r.Username == "" {
		return rest.ErrBadRequest
	}
	if !kit.WithinRunes(r.Username, 64) || !kit.WithinRunes(r.Nickname, 64) ||
		!kit.WithinRunes(r.Email, 128) || !kit.WithinRunes(r.Phone, 32) {
		return ErrFieldTooLong
	}
	if r.Email != "" && !kit.ValidEmail(r.Email) {
		return ErrInvalidEmail
	}
	if r.Status != nil && *r.Status != model.StatusEnabled && *r.Status != model.StatusDisabled {
		return rest.ErrBadRequest
	}
	return nil
}

// Create 新增账号。操作者只能把账号放入自己可见的部门，并且只能授予
// 自己有权授予的角色；超级管理员不受限制。
func (l *AccountLogic) Create(ctx context.Context, operatorID int64, req *CreateAccountRequest) (*model.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := l.passwords.Validate(req.Password); err != nil {
		return nil, err
	}

	roles, err := l.findRoles(ctx, req.RoleIDs)
	if err != nil {
		return nil, err
	}
	if err := l.authz.EnsureCanGrantRoles(ctx, operatorID, roles); err != nil {
		return nil, err
	}
	for i := range roles {
		roles[i].ClearPermissions()
	}
	if err := l.ensureDeptExists(ctx, req.DeptID); err != nil {
		return nil, err
	}
	if err := l.authz.EnsureDeptInScope(ctx, operatorID, req.DeptID); err != nil {
		return nil, err
	}

	encoded, err := hash.BcryptHash(req.Password, commonlogic.PasswordHashCost)
	if err != nil {
		return nil, fmt.Errorf("account: 加密密码失败: %w", err)
	}
	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	mustChange := true
	if req.MustChangePassword != nil {
		mustChange = *req.MustChangePassword
	}

	now := time.Now()
	account := model.Account{
		Username:           req.Username,
		Password:           encoded,
		Nickname:           req.Nickname,
		Email:              req.Email,
		Phone:              req.Phone,
		Status:             status,
		MustChangePassword: mustChange,
		PasswordChangedAt:  &now,
		DeptID:             req.DeptID,
		Roles:              roles,
	}
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&account).Error; err != nil {
			return err
		}
		return l.passwords.AddHistory(tx, account.ID, encoded, now)
	})
	if err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, rest.NewStatusError(409, "account: 账号名已存在")
		}
		return nil, fmt.Errorf("account: 创建账号失败: %w", err)
	}
	return account.Sanitize(), nil
}

// UpdateAccountRequest 是编辑账号的入参。nil 字段表示不修改。
type UpdateAccountRequest struct {
	Nickname *string `json:"nickname"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Status   *int8   `json:"status"`
	DeptID   *int64  `json:"deptId"`
}

// Validate 校验编辑账号的字段长度。
func (r *UpdateAccountRequest) Validate() error {
	if r.Nickname != nil && !kit.WithinRunes(strings.TrimSpace(*r.Nickname), 64) {
		return ErrFieldTooLong
	}
	if r.Email != nil && !kit.WithinRunes(strings.TrimSpace(*r.Email), 128) {
		return ErrFieldTooLong
	}
	if r.Phone != nil && !kit.WithinRunes(strings.TrimSpace(*r.Phone), 32) {
		return ErrFieldTooLong
	}
	return nil
}

// Update 编辑账号资料。目标账号必须位于操作者的数据范围内，且操作者
// 不能修改权限高于自己的账号；修改部门时目标部门也必须可见。
func (l *AccountLogic) Update(ctx context.Context, operatorID, id int64, req *UpdateAccountRequest) (*model.Account, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	account, err := l.getScoped(ctx, operatorID, id)
	if err != nil {
		return nil, err
	}
	if err := l.ensureCanManageAccount(ctx, operatorID, account.ID); err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.Nickname != nil {
		updates["nickname"] = strings.TrimSpace(*req.Nickname)
	}
	if req.Email != nil {
		email := strings.TrimSpace(*req.Email)
		if email != "" && !kit.ValidEmail(email) {
			return nil, ErrInvalidEmail
		}
		updates["email"] = email
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.Status != nil {
		if *req.Status != model.StatusEnabled && *req.Status != model.StatusDisabled {
			return nil, rest.ErrBadRequest
		}
		if *req.Status == model.StatusDisabled && id == operatorID {
			return nil, ErrCannotDisableSelf
		}
		updates["status"] = *req.Status
	}
	if req.DeptID != nil {
		if err := l.ensureDeptExists(ctx, *req.DeptID); err != nil {
			return nil, err
		}
		if err := l.authz.EnsureDeptInScope(ctx, operatorID, *req.DeptID); err != nil {
			return nil, err
		}
		updates["dept_id"] = *req.DeptID
	}
	if len(updates) == 0 {
		return account.Sanitize(), nil
	}
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.Status != nil && *req.Status == model.StatusDisabled {
			var target model.Account
			if err := tx.Preload("Roles").First(&target, id).Error; err != nil {
				return err
			}
			if target.Status == model.StatusEnabled && target.HasSuperRole(l.authz.SuperRoles()) {
				if err := l.lockSuperAdmins(ctx, tx); err != nil {
					return err
				}
				if err := l.ensureLastSuperAdminRemains(ctx, tx, &target); err != nil {
					return err
				}
			}
		}
		return tx.Model(account).Updates(updates).Error
	})
	if err != nil {
		return nil, fmt.Errorf("account: 更新账号失败: %w", err)
	}
	// 部门与状态会影响数据范围的展开结果，必须清除授权缓存；禁用账号
	// 还要吊销会话。两件事都要执行，不能因为前者失败就跳过后者。
	var invalidateErr, revokeErr error
	if req.DeptID != nil || req.Status != nil {
		invalidateErr = l.authz.Invalidate(ctx, id)
	}
	if req.Status != nil && *req.Status == model.StatusDisabled {
		revokeErr = l.revokeCredentials(ctx, id)
	}
	if invalidateErr != nil || revokeErr != nil {
		return nil, errors.Join(invalidateErr, revokeErr)
	}
	return l.Get(ctx, operatorID, id)
}

// Delete 软删除账号。不能删除自己，目标账号必须位于操作者的数据范围内，
// 且操作者不能删除权限高于自己的账号或最后一个启用的超级管理员。
func (l *AccountLogic) Delete(ctx context.Context, operatorID, id int64) error {
	if id == operatorID {
		return ErrCannotDeleteSelf
	}
	account, err := l.getScoped(ctx, operatorID, id)
	if err != nil {
		return err
	}
	if err := l.ensureCanManageAccount(ctx, operatorID, account.ID); err != nil {
		return err
	}
	var result *gorm.DB
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var target model.Account
		if err := tx.Preload("Roles").First(&target, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAccountNotFound
			}
			return err
		}
		if target.Status == model.StatusEnabled && target.HasSuperRole(l.authz.SuperRoles()) {
			if err := l.lockSuperAdmins(ctx, tx); err != nil {
				return err
			}
			if err := l.ensureLastSuperAdminRemains(ctx, tx, &target); err != nil {
				return err
			}
		}
		// 账号是软删除，uniqueIndex 仍会占用原用户名。删除前改写成一次性
		// tombstone，允许后续重新创建同名账号。
		tombstone := fmt.Sprintf("deleted-%d-%d", target.ID, time.Now().UnixNano())
		if err := tx.Model(&model.Account{}).Where("id = ?", id).
			UpdateColumn("username", tombstone).Error; err != nil {
			return fmt.Errorf("account: 释放账号名失败: %w", err)
		}
		result = tx.Delete(&model.Account{}, id)
		return result.Error
	})
	if err != nil {
		return err
	}
	if result.RowsAffected == 0 {
		return ErrAccountNotFound
	}
	invalidateErr := l.authz.Invalidate(ctx, id)
	revokeErr := l.revokeCredentials(ctx, id)
	if invalidateErr != nil || revokeErr != nil {
		return fmt.Errorf("account: 清理账号授权失败: %w", errors.Join(invalidateErr, revokeErr))
	}
	return nil
}

// SetStatus 启用或禁用账号。目标账号必须位于操作者的数据范围内，
// 且操作者不能禁用权限高于自己的账号或最后一个启用的超级管理员。
func (l *AccountLogic) SetStatus(ctx context.Context, operatorID, id int64, status int8) error {
	if status != model.StatusEnabled && status != model.StatusDisabled {
		return rest.ErrBadRequest
	}
	if id == operatorID && status == model.StatusDisabled {
		return ErrCannotDisableSelf
	}
	account, err := l.getScoped(ctx, operatorID, id)
	if err != nil {
		return err
	}
	if err := l.ensureCanManageAccount(ctx, operatorID, account.ID); err != nil {
		return err
	}
	var result *gorm.DB
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if status == model.StatusDisabled {
			var target model.Account
			if err := tx.Preload("Roles").First(&target, id).Error; err != nil {
				return err
			}
			if target.Status == model.StatusEnabled && target.HasSuperRole(l.authz.SuperRoles()) {
				if err := l.lockSuperAdmins(ctx, tx); err != nil {
					return err
				}
				if err := l.ensureLastSuperAdminRemains(ctx, tx, &target); err != nil {
					return err
				}
			}
		}
		result = tx.Model(&model.Account{}).Where("id = ?", id).Update("status", status)
		return result.Error
	})
	if err != nil {
		return fmt.Errorf("account: 更新状态失败: %w", err)
	}
	if result.RowsAffected == 0 {
		return ErrAccountNotFound
	}
	invalidateErr := l.authz.Invalidate(ctx, id)
	if status != model.StatusDisabled {
		return invalidateErr
	}
	revokeErr := l.revokeCredentials(ctx, id)
	if invalidateErr != nil || revokeErr != nil {
		return errors.Join(invalidateErr, revokeErr)
	}
	return nil
}

// ResetPassword 由管理员重置他人密码。目标账号必须位于操作者的数据范围内，
// 且操作者不能重置权限高于自己的账号。
func (l *AccountLogic) ResetPassword(ctx context.Context, operatorID, id int64, newPassword string) error {
	if id == operatorID {
		return ErrSelfPasswordReset
	}
	if err := l.passwords.Validate(newPassword); err != nil {
		return err
	}
	account, err := l.getScoped(ctx, operatorID, id)
	if err != nil {
		return err
	}
	if err := l.ensureCanManageAccount(ctx, operatorID, account.ID); err != nil {
		return err
	}
	if err := l.passwords.Set(ctx, account, newPassword, true); err != nil {
		return err
	}
	return l.revokeCredentials(ctx, id)
}

// AssignRoles 覆盖账号的角色集合。操作者只能授予自己有权授予的角色；
// 目标账号不能权限高于操作者，也不能因此失去最后一个启用的超级管理员。
func (l *AccountLogic) AssignRoles(ctx context.Context, operatorID, id int64, roleIDs []int64) error {
	account, err := l.getScoped(ctx, operatorID, id)
	if err != nil {
		return err
	}
	if err := l.ensureCanManageAccount(ctx, operatorID, account.ID); err != nil {
		return err
	}
	roles, err := l.findRoles(ctx, roleIDs)
	if err != nil {
		return err
	}
	if err := l.authz.EnsureCanGrantRoles(ctx, operatorID, roles); err != nil {
		return err
	}
	hasSuper := false
	for i := range roles {
		if roles[i].IsEnabledSuper(l.authz.SuperRoles()) {
			hasSuper = true
			break
		}
	}
	for i := range roles {
		roles[i].ClearPermissions()
	}
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if !hasSuper {
			var target model.Account
			if err := tx.Preload("Roles").First(&target, id).Error; err != nil {
				return err
			}
			if target.Status == model.StatusEnabled && target.HasSuperRole(l.authz.SuperRoles()) {
				if err := l.lockSuperAdmins(ctx, tx); err != nil {
					return err
				}
				if err := l.ensureLastSuperAdminRemains(ctx, tx, &target); err != nil {
					return err
				}
			}
		}
		return tx.Model(account).Association("Roles").Replace(roles)
	})
	if err != nil {
		return fmt.Errorf("account: 分配角色失败: %w", err)
	}
	return l.authz.Invalidate(ctx, id)
}

// findRoles 按 ID 加载角色并预加载权限，任一角色不存在即报错。
func (l *AccountLogic) findRoles(ctx context.Context, ids []int64) ([]model.Role, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	unique := kit.Unique(ids)
	var roles []model.Role
	if err := l.db.WithContext(ctx).
		Preload("Permissions").
		Find(&roles, unique).Error; err != nil {
		return nil, fmt.Errorf("account: 查询角色失败: %w", err)
	}
	if len(roles) != len(unique) {
		return nil, ErrRoleNotFound
	}
	return roles, nil
}

// ensureCanManageAccount 校验操作者能否管理目标账号：不能管理超级管理员，
// 也不能管理角色权限高于自己的账号（否则可通过重置密码接管对方权限）。
func (l *AccountLogic) ensureCanManageAccount(ctx context.Context, operatorID, targetID int64) error {
	if operatorID == targetID {
		return nil
	}
	roles, err := l.rolesOfAccount(ctx, targetID)
	if err != nil {
		return err
	}
	return l.authz.EnsureCanManageRoles(ctx, operatorID, roles)
}

// rolesOfAccount 加载账号的全部角色及权限，用于判断目标账号的权限上限。
func (l *AccountLogic) rolesOfAccount(ctx context.Context, uid int64) ([]model.Role, error) {
	var account model.Account
	err := l.db.WithContext(ctx).
		Preload("Roles").
		Preload("Roles.Permissions").
		First(&account, uid).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("account: 查询账号角色失败: %w", err)
	}
	return account.Roles, nil
}

// lockSuperAdmins 在事务内锁定所有启用的超级管理员账号。并发禁用、删除或
// 降级不同超管时，它们会在这里串行化，避免各自都认为“还有其他超管”。
func (l *AccountLogic) lockSuperAdmins(ctx context.Context, tx *gorm.DB) error {
	var accounts []model.Account
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Model(&model.Account{}).
		Select(model.TableAccounts+".id").
		Joins(fmt.Sprintf("JOIN %s ON %s.account_id = %s.id", model.TableAccountRoles, model.TableAccountRoles, model.TableAccounts)).
		Joins(fmt.Sprintf("JOIN %s ON %s.id = %s.role_id", model.TableRoles, model.TableRoles, model.TableAccountRoles)).
		Where(fmt.Sprintf("%s.code IN ? AND %s.status = ?", model.TableRoles, model.TableRoles), l.authz.SuperRoles(), model.StatusEnabled).
		Where(model.TableAccounts+".status = ?", model.StatusEnabled).
		Order(model.TableAccounts + ".id").
		Find(&accounts).Error
	if err != nil {
		return fmt.Errorf("account: 锁定超级管理员失败: %w", err)
	}
	return nil
}

// ensureLastSuperAdminRemains 在目标账号是启用的超级管理员时，确认还有
// 其他启用的超级管理员，避免删除、禁用或降级导致系统失去全部超管。
// 调用方必须已在事务内执行 lockSuperAdmins。
func (l *AccountLogic) ensureLastSuperAdminRemains(ctx context.Context, tx *gorm.DB, target *model.Account) error {
	if target.Status != model.StatusEnabled || !target.HasSuperRole(l.authz.SuperRoles()) {
		return nil
	}
	var count int64
	err := tx.WithContext(ctx).Model(&model.Account{}).
		Joins(fmt.Sprintf("JOIN %s ON %s.account_id = %s.id", model.TableAccountRoles, model.TableAccountRoles, model.TableAccounts)).
		Joins(fmt.Sprintf("JOIN %s ON %s.id = %s.role_id", model.TableRoles, model.TableRoles, model.TableAccountRoles)).
		Where(fmt.Sprintf("%s.code IN ? AND %s.status = ?", model.TableRoles, model.TableRoles), l.authz.SuperRoles(), model.StatusEnabled).
		Where(fmt.Sprintf("%s.status = ? AND %s.id <> ?", model.TableAccounts, model.TableAccounts), model.StatusEnabled, target.ID).
		Distinct(model.TableAccounts + ".id").Count(&count).Error
	if err != nil {
		return fmt.Errorf("account: 统计超级管理员失败: %w", err)
	}
	if count == 0 {
		return ErrLastSuperAdmin
	}
	return nil
}

// ensureDeptExists 校验部门存在；0 表示不指定部门。
func (l *AccountLogic) ensureDeptExists(ctx context.Context, deptID int64) error {
	if deptID == 0 {
		return nil
	}
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.Dept{}).
		Where("id = ?", deptID).Count(&count).Error; err != nil {
		return fmt.Errorf("account: 校验部门失败: %w", err)
	}
	if count == 0 {
		return ErrDeptNotFound
	}
	return nil
}

// revokeCredentials 让账号已签发的会话与 OAuth 令牌全部失效。用于禁用、
// 重置密码、删除等安全事件；两件事独立执行，不能因为一个失败跳过另一个。
func (l *AccountLogic) revokeCredentials(ctx context.Context, uid int64) error {
	var sessionErr, tokenErr error
	if l.sessions != nil {
		sessionErr = l.sessions.RevokeAll(ctx, uid)
	}
	if l.oauth != nil {
		tokenErr = l.oauth.RevokeSubjectTokens(ctx, model.OAuthSubjectAccount, uid)
	}
	return errors.Join(sessionErr, tokenErr)
}
