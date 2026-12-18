package admin

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chihqiang/ten-go/core/hash"
	"github.com/chihqiang/ten-go/core/orm"
	"github.com/chihqiang/ten-go/rest/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/core/repository/session"
	"chihqiang/ten-admin/database"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var dbSeq atomic.Int64

// newTestDB 创建独立的内存 SQLite 库并完成迁移。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:logic_%d_%d?mode=memory&cache=shared", time.Now().UnixNano(), dbSeq.Add(1))
	db, err := orm.New(orm.Config{Driver: orm.DriverSQLite, Database: dsn})
	require.NoError(t, err)
	t.Cleanup(func() { _ = orm.Close(db) })
	require.NoError(t, database.Migrate(db))
	return db
}

// newTestServiceContext 组装测试用 ServiceContext，configure 可覆盖用例需要的依赖。
func newTestServiceContext(t *testing.T, database *gorm.DB, configure func(*svc.ServiceContext)) *svc.ServiceContext {
	t.Helper()
	core := &svc.ServiceContext{DB: database}
	if configure != nil {
		configure(core)
	}
	return core
}

// newTestAuthCore 组装 AuthLogic 所需的最小 ServiceContext。
func newTestAuthCore(t *testing.T, database *gorm.DB, configure func(*svc.ServiceContext)) *svc.ServiceContext {
	t.Helper()
	core := newTestServiceContext(t, database, func(core *svc.ServiceContext) {
		core.Config = config.Config{
			JWT:      testJWT(),
			Security: config.Security{Password: config.Password{MinLength: 8}},
		}
		core.Authz = newTestAuthorizer(t, database)
		core.TokenParser = newTestParser(t)
		core.AccountSession = session.NewAccountSession(database)
		if configure != nil {
			configure(core)
		}
	})
	core.LoginLimiter = kit.NewLimiter(core.Config.Security.Login.RateLimit, core.Config.Security.Login.RateWindow)
	return core
}

// newTestAuthLogic 组装 AuthLogic。
func newTestAuthLogic(t *testing.T, database *gorm.DB) *AuthLogic {
	t.Helper()
	return NewAuthLogic(newTestAuthCore(t, database, nil))
}

func testJWT() config.JWT {
	return config.JWT{Config: token.Config{Secret: "test-secret-at-least-32-bytes-long"}, Expire: time.Hour, Issuer: "test"}
}

// seedAccount 创建账号（密码为 password）与可选角色。
func seedAccount(t *testing.T, database *gorm.DB, username, password string, status int8, roles ...model.Role) model.Account {
	t.Helper()
	encoded, err := hash.BcryptHashDefault(password)
	require.NoError(t, err)
	for i := range roles {
		// 已落库的角色（带 ID）直接复用，避免重复插入。
		if roles[i].ID == 0 {
			require.NoError(t, database.Create(&roles[i]).Error)
		}
	}
	account := model.Account{
		Username: username, Password: encoded, Nickname: username, Status: status,
	}
	if len(roles) > 0 {
		account.Roles = roles
	}
	require.NoError(t, database.Create(&account).Error)
	return account
}

// seedAccountInDept 直接写库创建指定部门的普通账号，用于数据范围用例的准备。
func seedAccountInDept(t *testing.T, database *gorm.DB, username, password string, deptID int64) model.Account {
	t.Helper()
	encoded, err := hash.BcryptHashDefault(password)
	require.NoError(t, err)
	account := model.Account{
		Username: username, Password: encoded,
		Status: model.StatusEnabled, DeptID: deptID,
	}
	require.NoError(t, database.Create(&account).Error)
	return account
}

// seedDept 直接写库创建部门，用于数据范围用例的准备。
func seedDept(t *testing.T, database *gorm.DB, parentID int64, name string) model.Dept {
	t.Helper()
	dept := model.Dept{
		ParentID: parentID, Name: name,
		Status: model.StatusEnabled,
	}
	require.NoError(t, database.Create(&dept).Error)
	return dept
}

// ensureOperator 返回测试用的超级管理员；同一数据库内只创建一次。
func ensureOperator(t *testing.T, database *gorm.DB) model.Account {
	t.Helper()
	var account model.Account
	err := database.Preload("Roles").Where("username = ?", "root").First(&account).Error
	if err == nil {
		return account
	}
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	return seedOperator(t, database)
}

// seedRoleAccount 创建带指定数据范围与菜单的普通账号（非超级管理员）。
func seedRoleAccount(t *testing.T, database *gorm.DB, username, scope string, menus ...model.Menu) (model.Account, model.Role) {
	t.Helper()
	if scope == "" {
		scope = "self"
	}
	role := model.Role{
		Code: username + "-role", Name: username,
		Status: model.StatusEnabled, DataScope: scope,
	}
	require.NoError(t, database.Create(&role).Error)
	if len(menus) > 0 {
		require.NoError(t, database.Model(&role).Association("Menus").Replace(menus))
	}
	account := seedAccount(t, database, username, username+"12345", model.StatusEnabled)
	require.NoError(t, database.Model(&account).Association("Roles").Replace([]model.Role{role}))
	return account, role
}

// --- 登录 ---

func TestLoginSuccess(t *testing.T) {
	database := newTestDB(t)
	account := seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth := newTestAuthLogic(t, database)

	result, err := auth.Login(context.Background(), &LoginRequest{Username: "admin", Password: "admin123"}, "127.0.0.1")
	require.NoError(t, err)
	assert.NotEmpty(t, result.Token)
	assert.Equal(t, account.ID, result.Account.ID)
	assert.True(t, result.ExpiresAt.After(time.Now()))
	assert.Empty(t, result.Account.Password, "密码不应出现在返回结果中")
}

func TestLoginWrongPassword(t *testing.T) {
	database := newTestDB(t)
	seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth := newTestAuthLogic(t, database)

	_, err := auth.Login(context.Background(), &LoginRequest{Username: "admin", Password: "nope"}, "127.0.0.1")
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestLoginUnknownAccount(t *testing.T) {
	database := newTestDB(t)
	auth := newTestAuthLogic(t, database)

	_, err := auth.Login(context.Background(), &LoginRequest{Username: "ghost", Password: "whatever"}, "127.0.0.1")
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestLoginDisabledAccount(t *testing.T) {
	database := newTestDB(t)
	seedAccount(t, database, "admin", "admin123", model.StatusDisabled)
	auth := newTestAuthLogic(t, database)

	_, err := auth.Login(context.Background(), &LoginRequest{Username: "admin", Password: "admin123"}, "127.0.0.1")
	assert.ErrorIs(t, err, ErrAccountDisabled)
}

func TestLoginRejectsEmptyFields(t *testing.T) {
	req := &LoginRequest{}
	assert.ErrorIs(t, req.Validate(), ErrInvalidCredentials)
}

func TestLoginTrimsUsername(t *testing.T) {
	database := newTestDB(t)
	account := seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth := newTestAuthLogic(t, database)

	result, err := auth.Login(context.Background(),
		&LoginRequest{Username: "  admin  ", Password: "admin123"}, "127.0.0.1")
	require.NoError(t, err)
	assert.Equal(t, account.ID, result.Account.ID)
}

// --- 当前账号与改密 ---

func TestProfileReturnsRolesPermissionsMenus(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	menuRoot := model.Menu{Name: "系统管理", Type: model.MenuTypeMenu, Status: model.StatusEnabled, Sort: 1}
	require.NoError(t, database.Create(&menuRoot).Error)
	menuChild := model.Menu{
		ParentID: menuRoot.ID, Name: "账号管理", Path: "/access/account",
		Permission: "system:account:list", Type: model.MenuTypeMenu, Status: model.StatusEnabled, Sort: 1,
	}
	require.NoError(t, database.Create(&menuChild).Error)

	role := model.Role{Code: "viewer", Name: "只读", Status: model.StatusEnabled}
	require.NoError(t, database.Create(&role).Error)
	require.NoError(t, database.Model(&role).Association("Menus").
		Replace([]model.Menu{menuRoot, menuChild}))

	account := seedAccount(t, database, "viewer1", "viewer123", model.StatusEnabled)
	require.NoError(t, database.Model(&account).Association("Roles").Replace([]model.Role{role}))

	auth := newTestAuthLogic(t, database)
	profile, err := auth.Profile(ctx, account.ID)
	require.NoError(t, err)

	assert.Equal(t, []string{"viewer"}, profile.Roles)
	assert.Equal(t, []string{"system:account:list"}, profile.Permissions)
	require.Len(t, profile.Menus, 1)
	assert.Equal(t, "系统管理", profile.Menus[0].Name)
	require.Len(t, profile.Menus[0].Children, 1)
	assert.Equal(t, "账号管理", profile.Menus[0].Children[0].Name)
}

func TestProfileSuperRoleSeesAllMenus(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()

	for _, name := range []string{"菜单A", "菜单B"} {
		require.NoError(t, database.Create(&model.Menu{
			Name: name, Type: model.MenuTypeMenu, Status: model.StatusEnabled,
		}).Error)
	}
	account := seedAccount(t, database, "root", "root12345", model.StatusEnabled,
		model.Role{Code: "admin", Name: "超级管理员", Status: model.StatusEnabled})

	auth := newTestAuthLogic(t, database)
	profile, err := auth.Profile(ctx, account.ID)
	require.NoError(t, err)
	assert.Len(t, profile.Menus, 2, "超级角色应看到全部菜单")
}

func TestChangePassword(t *testing.T) {
	database := newTestDB(t)
	ctx := context.Background()
	account := seedAccount(t, database, "admin", "admin123", model.StatusEnabled)
	auth := newTestAuthLogic(t, database)

	// 旧密码错误
	err := auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "wrong", NewPassword: "newpassword1",
	})
	assert.ErrorIs(t, err, ErrOldPasswordMismatch)

	// 新密码过短
	err = auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "admin123", NewPassword: "short",
	})
	assert.ErrorIs(t, err, commonlogic.ErrPasswordTooShort)

	// 成功后用新密码登录
	err = auth.ChangePassword(ctx, account.ID, &ChangePasswordRequest{
		OldPassword: "admin123", NewPassword: "newpassword1",
	})
	require.NoError(t, err)

	_, err = auth.Login(ctx, &LoginRequest{Username: "admin", Password: "newpassword1"}, "127.0.0.1")
	require.NoError(t, err)
	_, err = auth.Login(ctx, &LoginRequest{Username: "admin", Password: "admin123"}, "127.0.0.1")
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

// TestNormalizePage 验证分页参数收敛规则。
func TestNormalizePage(t *testing.T) {
	page, size := httpx.NormalizePage(0, 0, 10)
	assert.Equal(t, 1, page)
	assert.Equal(t, 10, size)

	page, size = httpx.NormalizePage(-5, 1000, 10)
	assert.Equal(t, 1, page)
	assert.Equal(t, 100, size, "每页最多 100 条")
}
