package user

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chihqiang/ten-go/core/hash"
	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/session"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrUserNotFound 表示用户不存在。
	ErrUserNotFound = rest.NewStatusError(http.StatusNotFound, "用户不存在")
	// ErrUserGroupNotFound 表示用户组不存在。
	ErrUserGroupNotFound = rest.NewStatusError(http.StatusNotFound, "用户组不存在")
	// ErrUserUsernameExists 表示用户账号已存在。
	ErrUserUsernameExists = rest.NewStatusError(http.StatusConflict, "用户账号已存在")
	// ErrUserUsernameInvalid 表示用户账号长度不合法。
	ErrUserUsernameInvalid = rest.NewStatusError(http.StatusBadRequest, "用户账号长度需为 2-64 个字符")
	// ErrUserGroupInUse 表示用户组下仍有用户，不能删除。
	ErrUserGroupInUse = rest.NewStatusError(http.StatusConflict, "用户组下还有用户，不能删除")
	// ErrFieldTooLong 表示字段超过数据库列宽。
	ErrFieldTooLong = rest.NewStatusError(http.StatusBadRequest, "字段长度超出限制")
	// ErrInvalidEmail 表示邮箱格式不正确。
	ErrInvalidEmail = rest.NewStatusError(http.StatusBadRequest, "邮箱格式不正确")
)

// UserLogic 处理用户与用户组的后台管理。
type UserLogic struct {
	db        *gorm.DB
	passwords *commonlogic.PasswordLogic
	sessions  session.UserSession
	oauth     *commonlogic.OAuthLogic
}

// NewUserLogic 创建 UserLogic。core.UserSession 可为 nil，仅用于测试。
func NewUserLogic(core *svc.ServiceContext) *UserLogic {
	return &UserLogic{
		db:        core.DB,
		passwords: commonlogic.NewPasswordLogic(core),
		sessions:  core.UserSession,
		oauth:     commonlogic.NewOAuthLogic(core),
	}
}

// ListUsersQuery 是用户列表查询条件。
type ListUsersQuery struct {
	Page    int
	Size    int
	Keyword string
	Status  *int8
	GroupID int64
}

// List 分页查询用户。
func (l *UserLogic) List(ctx context.Context, query ListUsersQuery) (*httpx.PageResult[model.User], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	db := l.db.WithContext(ctx).Model(&model.User{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where(
			"username LIKE ? OR nickname LIKE ? OR email LIKE ? OR phone LIKE ?",
			like, like, like, like,
		)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	if query.GroupID > 0 {
		db = db.Where("group_id = ?", query.GroupID)
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("user: 统计用户失败: %w", err)
	}
	var users []model.User
	if err := db.Order("id DESC").Offset((page - 1) * size).Limit(size).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("user: 查询用户失败: %w", err)
	}
	if users == nil {
		users = []model.User{}
	}
	for i := range users {
		users[i].Sanitize()
	}
	return &httpx.PageResult[model.User]{List: users, Page: page, Size: size, Total: total}, nil
}

// Get 按 ID 查询用户。
func (l *UserLogic) Get(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	err := l.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("user: 查询用户失败: %w", err)
	}
	return user.Sanitize(), nil
}

// CreateUserRequest 是新增用户的入参。
type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	GroupID  int64  `json:"groupId"`
	Status   *int8  `json:"status"`
}

// Validate 做基础校验。
func (r *CreateUserRequest) Validate() error {
	r.Username = strings.TrimSpace(r.Username)
	r.Nickname = strings.TrimSpace(r.Nickname)
	r.Avatar = strings.TrimSpace(r.Avatar)
	r.Phone = strings.TrimSpace(r.Phone)
	r.Email = strings.TrimSpace(r.Email)
	usernameLength := utf8.RuneCountInString(r.Username)
	if usernameLength < 2 || usernameLength > 64 {
		return ErrUserUsernameInvalid
	}
	if !kit.WithinRunes(r.Nickname, 64) || !kit.WithinRunes(r.Avatar, 255) ||
		!kit.WithinRunes(r.Phone, 32) || !kit.WithinRunes(r.Email, 128) {
		return ErrFieldTooLong
	}
	if r.Email != "" && !kit.ValidEmail(r.Email) {
		return ErrInvalidEmail
	}
	if r.Status != nil && !model.ValidStatus(*r.Status) {
		return rest.ErrBadRequest
	}
	return nil
}

// Create 新增用户。
func (l *UserLogic) Create(ctx context.Context, req *CreateUserRequest) (*model.User, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := l.passwords.Validate(req.Password); err != nil {
		return nil, err
	}
	if err := l.ensureGroupExists(ctx, req.GroupID); err != nil {
		return nil, err
	}
	encoded, err := hash.BcryptHash(req.Password, commonlogic.PasswordHashCost)
	if err != nil {
		return nil, fmt.Errorf("user: 加密密码失败: %w", err)
	}
	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}
	now := time.Now()
	user := model.User{
		Username: req.Username, Password: encoded,
		PasswordChangedAt: &now,
		Nickname:          nickname, Avatar: req.Avatar,
		Phone: req.Phone, Email: req.Email,
		GroupID: req.GroupID, Status: status,
	}
	// 用户与初始密码历史必须原子写入：历史缺失会让“改回旧密码”检测失效。
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return l.passwords.AddUserHistoryTx(tx, user.ID, encoded)
	})
	if err != nil {
		if orm.IsDuplicatedKey(err) {
			return nil, ErrUserUsernameExists
		}
		return nil, fmt.Errorf("user: 创建用户失败: %w", err)
	}
	return l.Get(ctx, user.ID)
}

// UpdateUserRequest 是编辑用户的入参；nil 字段表示不修改。
type UpdateUserRequest struct {
	Nickname *string `json:"nickname"`
	Avatar   *string `json:"avatar"`
	Phone    *string `json:"phone"`
	Email    *string `json:"email"`
	GroupID  *int64  `json:"groupId"`
	Status   *int8   `json:"status"`
}

// Validate 校验编辑用户的字段长度。
func (r *UpdateUserRequest) Validate() error {
	if r.Nickname != nil && !kit.WithinRunes(strings.TrimSpace(*r.Nickname), 64) {
		return ErrFieldTooLong
	}
	if r.Avatar != nil && !kit.WithinRunes(strings.TrimSpace(*r.Avatar), 255) {
		return ErrFieldTooLong
	}
	if r.Phone != nil && !kit.WithinRunes(strings.TrimSpace(*r.Phone), 32) {
		return ErrFieldTooLong
	}
	if r.Email != nil && !kit.WithinRunes(strings.TrimSpace(*r.Email), 128) {
		return ErrFieldTooLong
	}
	return nil
}

// Update 编辑用户。
func (l *UserLogic) Update(ctx context.Context, id int64, req *UpdateUserRequest) (*model.User, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	user, err := l.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": time.Now()}
	if req.Nickname != nil {
		updates["nickname"] = strings.TrimSpace(*req.Nickname)
	}
	if req.Avatar != nil {
		updates["avatar"] = strings.TrimSpace(*req.Avatar)
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.Email != nil {
		email := strings.TrimSpace(*req.Email)
		if email != "" && !kit.ValidEmail(email) {
			return nil, ErrInvalidEmail
		}
		updates["email"] = email
	}
	if req.GroupID != nil {
		if err := l.ensureGroupExists(ctx, *req.GroupID); err != nil {
			return nil, err
		}
		updates["group_id"] = *req.GroupID
	}
	if req.Status != nil {
		if !model.ValidStatus(*req.Status) {
			return nil, rest.ErrBadRequest
		}
		updates["status"] = *req.Status
	}
	if err := l.db.WithContext(ctx).Model(user).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("user: 更新用户失败: %w", err)
	}
	if req.Status != nil && *req.Status == model.StatusDisabled {
		if err := l.revokeCredentials(ctx, id); err != nil {
			return nil, fmt.Errorf("user: 禁用用户后撤销凭证失败: %w", err)
		}
	}
	return l.Get(ctx, user.ID)
}

// revokeCredentials 让用户的会话与 OAuth 令牌全部失效。用于禁用、重置密码、
// 删除等安全事件；两件事独立执行，不能因为一个失败跳过另一个。
func (l *UserLogic) revokeCredentials(ctx context.Context, id int64) error {
	var sessionErr, tokenErr error
	if l.sessions != nil {
		sessionErr = l.sessions.RevokeAll(ctx, id)
	}
	if l.oauth != nil {
		tokenErr = l.oauth.RevokeSubjectTokens(ctx, model.OAuthSubjectUser, id)
	}
	return errors.Join(sessionErr, tokenErr)
}

// SetStatus 启用/禁用用户。
func (l *UserLogic) SetStatus(ctx context.Context, id int64, status int8) error {
	if !model.ValidStatus(status) {
		return rest.ErrBadRequest
	}
	result := l.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return fmt.Errorf("user: 更新用户状态失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	if status == model.StatusDisabled {
		if err := l.revokeCredentials(ctx, id); err != nil {
			return fmt.Errorf("user: 禁用用户后撤销凭证失败: %w", err)
		}
	}
	return nil
}

// ResetPassword 重置用户密码。
func (l *UserLogic) ResetPassword(ctx context.Context, id int64, password string) error {
	if err := l.passwords.Validate(password); err != nil {
		return err
	}
	var user model.User
	if err := l.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return fmt.Errorf("user: 查询用户失败: %w", err)
	}
	if err := l.passwords.SetUser(ctx, &user, password); err != nil {
		return err
	}
	if err := l.revokeCredentials(ctx, id); err != nil {
		return fmt.Errorf("user: 重置密码后撤销凭证失败: %w", err)
	}
	return nil
}

// Delete 删除用户。
func (l *UserLogic) Delete(ctx context.Context, id int64) error {
	var result *gorm.DB
	err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := releaseUsername(tx, id); err != nil {
			return err
		}
		result = tx.Delete(&model.User{}, id)
		return result.Error
	})
	if err != nil {
		return fmt.Errorf("user: 删除用户失败: %w", err)
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	if err := l.revokeCredentials(ctx, id); err != nil {
		return fmt.Errorf("user: 删除用户后撤销凭证失败: %w", err)
	}
	return nil
}

// releaseUsername 在软删除前改写用户名，释放唯一键。用户表使用软删除，
// 若保留原用户名，之后重新注册同名账号会命中唯一索引却查不到记录。
func releaseUsername(tx *gorm.DB, id int64) error {
	tombstone := fmt.Sprintf("deleted-%d-%d", id, time.Now().UnixNano())
	if err := tx.Model(&model.User{}).Where("id = ?", id).
		UpdateColumn("username", tombstone).Error; err != nil {
		return fmt.Errorf("user: 释放用户名失败: %w", err)
	}
	return nil
}

// ListUserGroupsQuery 是用户组列表查询条件。
type ListUserGroupsQuery struct {
	Page    int
	Size    int
	Keyword string
	Status  *int8
}

// ListGroups 分页查询用户组。
func (l *UserLogic) ListGroups(ctx context.Context, query ListUserGroupsQuery) (*httpx.PageResult[model.UserGroup], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	db := l.db.WithContext(ctx).Model(&model.UserGroup{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("name LIKE ? OR remark LIKE ?", like, like)
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("user: 统计用户组失败: %w", err)
	}
	var groups []model.UserGroup
	if err := db.Order("sort ASC, id ASC").Offset((page - 1) * size).Limit(size).
		Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("user: 查询用户组失败: %w", err)
	}
	if groups == nil {
		groups = []model.UserGroup{}
	}
	return &httpx.PageResult[model.UserGroup]{List: groups, Page: page, Size: size, Total: total}, nil
}

// GroupOptions 返回启用的用户组，供用户表单下拉使用。
func (l *UserLogic) GroupOptions(ctx context.Context) ([]model.UserGroup, error) {
	var groups []model.UserGroup
	if err := l.db.WithContext(ctx).
		Where("status = ?", model.StatusEnabled).
		Order("sort ASC, id ASC").Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("user: 查询用户组选项失败: %w", err)
	}
	if groups == nil {
		groups = []model.UserGroup{}
	}
	return groups, nil
}

// GetGroup 按 ID 查询用户组。
func (l *UserLogic) GetGroup(ctx context.Context, id int64) (*model.UserGroup, error) {
	var group model.UserGroup
	err := l.db.WithContext(ctx).First(&group, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserGroupNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("user: 查询用户组失败: %w", err)
	}
	return &group, nil
}

// CreateUserGroupRequest 是新增用户组的入参。
type CreateUserGroupRequest struct {
	Name   string `json:"name"`
	Status *int8  `json:"status"`
	Sort   int    `json:"sort"`
	Remark string `json:"remark"`
}

// CreateGroup 新增用户组。
func (l *UserLogic) CreateGroup(ctx context.Context, req *CreateUserGroupRequest) (*model.UserGroup, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return nil, rest.ErrBadRequest
	}
	if !kit.WithinRunes(strings.TrimSpace(req.Remark), 255) {
		return nil, ErrFieldTooLong
	}
	status := model.StatusEnabled
	if req.Status != nil {
		if !model.ValidStatus(*req.Status) {
			return nil, rest.ErrBadRequest
		}
		status = *req.Status
	}
	group := model.UserGroup{
		Name: name, Status: status, Sort: req.Sort,
		Remark: strings.TrimSpace(req.Remark),
	}
	if err := l.db.WithContext(ctx).Create(&group).Error; err != nil {
		return nil, fmt.Errorf("user: 创建用户组失败: %w", err)
	}
	return &group, nil
}

// UpdateUserGroupRequest 是编辑用户组的入参；nil 字段表示不修改。
type UpdateUserGroupRequest struct {
	Name   *string `json:"name"`
	Status *int8   `json:"status"`
	Sort   *int    `json:"sort"`
	Remark *string `json:"remark"`
}

// UpdateGroup 编辑用户组。
func (l *UserLogic) UpdateGroup(ctx context.Context, id int64, req *UpdateUserGroupRequest) (*model.UserGroup, error) {
	group, err := l.GetGroup(ctx, id)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{"updated_at": time.Now()}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || utf8.RuneCountInString(name) > 64 {
			return nil, rest.ErrBadRequest
		}
		updates["name"] = name
	}
	if req.Status != nil {
		if !model.ValidStatus(*req.Status) {
			return nil, rest.ErrBadRequest
		}
		updates["status"] = *req.Status
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Remark != nil {
		remark := strings.TrimSpace(*req.Remark)
		if !kit.WithinRunes(remark, 255) {
			return nil, ErrFieldTooLong
		}
		updates["remark"] = remark
	}
	if err := l.db.WithContext(ctx).Model(group).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("user: 更新用户组失败: %w", err)
	}
	return l.GetGroup(ctx, group.ID)
}

// DeleteGroup 删除用户组；组下仍有用户时拒绝。
func (l *UserLogic) DeleteGroup(ctx context.Context, id int64) error {
	if _, err := l.GetGroup(ctx, id); err != nil {
		return err
	}
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.User{}).
		Where("group_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("user: 统计用户组用户失败: %w", err)
	}
	if count > 0 {
		return ErrUserGroupInUse
	}
	if err := l.db.WithContext(ctx).Delete(&model.UserGroup{}, id).Error; err != nil {
		return fmt.Errorf("user: 删除用户组失败: %w", err)
	}
	return nil
}

func (l *UserLogic) ensureGroupExists(ctx context.Context, groupID int64) error {
	if groupID <= 0 {
		return nil
	}
	if _, err := l.GetGroup(ctx, groupID); err != nil {
		return err
	}
	return nil
}
