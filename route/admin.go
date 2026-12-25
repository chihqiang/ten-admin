package route

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/core/tenui"
	adminhandler "chihqiang/ten-admin/handler/admin"
	"chihqiang/ten-admin/middleware"
)

// AdminRoutes 注册后台管理路由。
type AdminRoutes struct {
	api      *rest.RouteGroup
	handlers *Handlers
}

// Register 注册后台全部路由。
func (r *AdminRoutes) Register() {
	r.registerAuth()
	r.registerProfile()
	r.registerProtected()
	r.registerAttachments()
	r.registerCheckin()
	r.registerPayments()
}

// registerAuth 注册后台登录、刷新和 Passkey 登录。
func (r *AdminRoutes) registerAuth() {
	api, sc := r.api, r.handlers
	decrypt := middleware.RequestCrypt(sc.Core.RequestCrypt)
	api.AddRoute(rest.Route{Method: http.MethodPost, Path: "/auth/login", Handler: sc.AuthHandler.Login},
		rest.WithRouteMiddleware(decrypt))
	api.AddRoute(rest.Route{Method: http.MethodPost, Path: "/auth/refresh", Handler: sc.AuthHandler.Refresh},
		rest.WithRouteMiddleware(decrypt))
	api.AddRoute(rest.Route{Method: http.MethodPost, Path: "/auth/passkeys/login/options", Handler: sc.PasskeyHandler.LoginOptions},
		rest.WithRouteMiddleware(decrypt))
	api.AddRoute(rest.Route{Method: http.MethodPost, Path: "/auth/passkeys/login", Handler: sc.PasskeyHandler.Login},
		rest.WithRouteMiddleware(decrypt))
	if sc.Core.Config.Security.Captcha.Enabled {
		api.AddRoute(rest.Route{Method: http.MethodGet, Path: "/auth/captcha", Handler: sc.AdminCaptchaHandler.Generate})
	}
}

// registerProfile 注册后台个人中心路由，仅需登录。
func (r *AdminRoutes) registerProfile() {
	api, sc := r.api, r.handlers
	me := api.Group("/auth")
	me.Use(middleware.AccountProfileMiddlewares(sc.Core)...)
	me.AddRoute(rest.Route{Method: http.MethodPost, Path: "/logout", Handler: sc.AuthHandler.Logout})
	me.AddRoute(rest.Route{Method: http.MethodPost, Path: "/logout-all", Handler: sc.AuthHandler.LogoutAll})
	me.AddRoute(rest.Route{Method: http.MethodGet, Path: "/profile", Handler: sc.AuthHandler.Profile})
	me.AddRoute(rest.Route{Method: http.MethodPut, Path: "/profile", Handler: sc.AuthHandler.UpdateProfile})
	me.AddRoute(rest.Route{Method: http.MethodPut, Path: "/password", Handler: sc.AuthHandler.ChangePassword})
	me.AddRoute(rest.Route{Method: http.MethodPost, Path: "/passkeys/register/options", Handler: sc.PasskeyHandler.RegisterOptions})
	me.AddRoute(rest.Route{Method: http.MethodPost, Path: "/passkeys/register", Handler: sc.PasskeyHandler.Register})
	me.AddRoute(rest.Route{Method: http.MethodGet, Path: "/passkeys", Handler: sc.PasskeyHandler.List})
	me.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/passkeys/{id}", Handler: sc.PasskeyHandler.Delete})
}

// registerProtected 注册后台受保护业务路由。
func (r *AdminRoutes) registerProtected() {
	r.registerAccess()
	r.registerSettings()
	r.registerOAuthClients()
	r.registerOAuthGrants()
	r.registerOAuthRefreshTokens()
	r.registerUsers()
	r.registerPermissions()
	r.registerSecurity()
	r.registerOps()
}

// registerAccess 注册账号、仪表盘、角色和部门路由。
func (r *AdminRoutes) registerAccess() {
	api, sc := r.api, r.handlers
	// --- 账号管理：登录 + 权限码 ---
	accounts := api.Group("/accounts")
	accounts.Use(middleware.AccountMiddlewares(sc.Core)...)
	accounts.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.AccountHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:list")))
	accounts.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.AccountHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:create")))
	accounts.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.AccountHandler.Get},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:read")))
	accounts.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.AccountHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:update")))
	accounts.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.AccountHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:delete")))
	accounts.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/status", Handler: sc.AccountHandler.SetStatus},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:update")))
	accounts.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/password", Handler: sc.AccountHandler.ResetPassword},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:reset-password")))
	accounts.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}/passkeys", Handler: sc.PasskeyHandler.ResetAccount},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:reset-passkey")))
	accounts.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/roles", Handler: sc.AccountHandler.AssignRoles},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:account:assign-role")))

	// --- 仪表盘 / 系统监控：登录 + 权限码 ---
	dashboard := api.Group("/dashboard")
	dashboard.Use(middleware.AccountMiddlewares(sc.Core)...)
	dashboard.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.DashboardHandler.Summary},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:dashboard:view")))
	dashboard.AddRoute(rest.Route{Method: http.MethodGet, Path: "/system", Handler: sc.DashboardHandler.System},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:dashboard:view")))

	// --- 角色管理：登录 + 权限码 ---
	roles := api.Group("/roles")
	roles.Use(middleware.AccountMiddlewares(sc.Core)...)
	roleOptionRead := middleware.PermissionAny(sc.Core,
		"system:role:list", "system:account:list", "system:account:create",
		"system:account:update", "system:account:assign-role",
	)
	roles.AddRoute(rest.Route{Method: http.MethodGet, Path: "/options", Handler: sc.RoleHandler.Options},
		rest.WithRouteMiddleware(roleOptionRead))
	roles.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.RoleHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:role:list")))
	roles.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.RoleHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:role:create")))
	roles.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.RoleHandler.Get},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:role:list")))
	roles.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.RoleHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:role:update")))
	roles.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.RoleHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:role:delete")))
	roles.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/permissions", Handler: sc.RoleHandler.AssignPermissions},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:role:assign-permission")))

	// --- 部门管理：登录 + 权限码 ---
	depts := api.Group("/depts")
	depts.Use(middleware.AccountMiddlewares(sc.Core)...)
	deptOptionRead := middleware.PermissionAny(sc.Core,
		"system:dept:list", "system:account:list", "system:account:create",
		"system:account:update", "system:account:assign-role",
		"system:role:list", "system:role:create", "system:role:update",
	)
	depts.AddRoute(rest.Route{Method: http.MethodGet, Path: "/options", Handler: sc.DeptHandler.Options},
		rest.WithRouteMiddleware(deptOptionRead))
	depts.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.DeptHandler.Tree},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:dept:list")))
	depts.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.DeptHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:dept:create")))
	depts.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.DeptHandler.Get},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:dept:list")))
	depts.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.DeptHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:dept:update")))
	depts.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.DeptHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:dept:delete")))
}

// registerSettings 注册行政区划和渠道路由。
func (r *AdminRoutes) registerSettings() {
	api, sc := r.api, r.handlers
	// --- 行政区划：登录 + 权限码 ---
	regions := api.Group("/system/regions")
	regions.Use(middleware.AccountMiddlewares(sc.Core)...)
	regions.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.RegionHandler.Tree},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:region:list")))
	regions.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.RegionHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:region:create")))
	regions.AddRoute(rest.Route{Method: http.MethodGet, Path: "/children", Handler: sc.UserRegionHandler.Children},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:region:list")))
	regions.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.RegionHandler.Get},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:region:list")))
	regions.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.RegionHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:region:update")))
	regions.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.RegionHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:region:delete")))

	// --- 渠道管理：登录 + 权限码 ---
	channels := api.Group("/system/channels")
	channels.Use(middleware.AccountMiddlewares(sc.Core)...)
	channels.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.ChannelHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:channel:list")))
	channels.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.ChannelHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:channel:create")))
	channels.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.ChannelHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:channel:update")))
	channels.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.ChannelHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:channel:delete")))
}

// registerOAuthClients 注册 OAuth 客户端管理路由。
func (r *AdminRoutes) registerOAuthClients() {
	api, sc := r.api, r.handlers
	clients := api.Group("/oauth-clients")
	clients.Use(middleware.AccountMiddlewares(sc.Core)...)
	clients.AddRoute(rest.Route{Method: http.MethodGet, Path: "/options", Handler: sc.OAuthClientHandler.Options},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:client:list")))
	clients.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.OAuthClientHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:client:list")))
	clients.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.OAuthClientHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:client:create")))
	clients.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{clientId}", Handler: sc.OAuthClientHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:client:update")))
	clients.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{clientId}", Handler: sc.OAuthClientHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:client:delete")))
	clients.AddRoute(rest.Route{Method: http.MethodPost, Path: "/{clientId}/secret", Handler: sc.OAuthClientHandler.RotateSecret},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:client:rotate-secret")))
}

// registerOAuthGrants 注册授权和访问令牌管理路由。
func (r *AdminRoutes) registerOAuthGrants() {
	api, sc := r.api, r.handlers
	consents := api.Group("/oauth-consents")
	consents.Use(middleware.AccountMiddlewares(sc.Core)...)
	consents.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.OAuthGrantHandler.Consents},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:consent:list")))
	consents.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.OAuthGrantHandler.RevokeConsent},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:consent:revoke")))
	tokens := api.Group("/oauth-tokens")
	tokens.Use(middleware.AccountMiddlewares(sc.Core)...)
	tokens.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.OAuthGrantHandler.Tokens},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:token:list")))
	tokens.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.OAuthGrantHandler.RevokeToken},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:token:revoke")))
}

// registerOAuthRefreshTokens 注册刷新令牌管理路由。
func (r *AdminRoutes) registerOAuthRefreshTokens() {
	api, sc := r.api, r.handlers
	tokens := api.Group("/oauth-refresh-tokens")
	tokens.Use(middleware.AccountMiddlewares(sc.Core)...)
	tokens.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.OAuthGrantHandler.RefreshTokens},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:token:list")))
	tokens.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.OAuthGrantHandler.RevokeRefreshToken},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "oauth:token:revoke")))
}

// registerUsers 注册用户、用户组和会话路由。
func (r *AdminRoutes) registerUsers() {
	api, sc := r.api, r.handlers
	// --- 用户管理：C 端用户与用户组，后台管理接口 ---
	users := api.Group("/users")
	users.Use(middleware.AccountMiddlewares(sc.Core)...)
	users.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.UserHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:list")))
	users.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.UserHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:create")))
	users.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.UserHandler.Get},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:list")))
	users.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.UserHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:update")))
	users.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.UserHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:delete")))
	users.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/status", Handler: sc.UserHandler.SetStatus},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:update")))
	users.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/password", Handler: sc.UserHandler.ResetPassword},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:reset-password")))
	users.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}/asset-logs", Handler: sc.UserAssetHandler.Logs},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:list")))
	users.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/asset", Handler: sc.UserAssetHandler.AdjustAsset},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:asset-adjust")))
	users.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}/addresses", Handler: sc.UserAddressHandler.AdminList},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:address")))
	users.AddRoute(rest.Route{Method: http.MethodPost, Path: "/{id}/addresses", Handler: sc.UserAddressHandler.AdminCreate},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user:address")))

	userGroups := api.Group("/user-groups")
	userGroups.Use(middleware.AccountMiddlewares(sc.Core)...)
	userGroupRead := middleware.PermissionAny(sc.Core,
		"system:user-group:list", "system:user:list", "system:user:create", "system:user:update",
	)
	userGroups.AddRoute(rest.Route{Method: http.MethodGet, Path: "/options", Handler: sc.UserHandler.GroupOptions},
		rest.WithRouteMiddleware(userGroupRead))
	userGroups.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.UserHandler.ListGroups},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-group:list")))
	userGroups.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.UserHandler.CreateGroup},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-group:create")))
	userGroups.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.UserHandler.GetGroup},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-group:list")))
	userGroups.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.UserHandler.UpdateGroup},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-group:update")))
	userGroups.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.UserHandler.DeleteGroup},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-group:delete")))

	// --- 用户会话：后台查看并强制下线 C 端用户 ---
	userSessions := api.Group("/user-sessions")
	userSessions.Use(middleware.AccountMiddlewares(sc.Core)...)
	userSessions.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.UserSessionHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-session:list")))
	userSessions.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/user/{userId}", Handler: sc.UserSessionHandler.RevokeUser},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-session:delete")))
	userSessions.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.UserSessionHandler.Revoke},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:user-session:delete")))
}

// registerPermissions 注册权限目录管理路由。
// 权限目录维护仅超级管理员可用；权限选项供角色配置页使用。
func (r *AdminRoutes) registerPermissions() {
	api, sc := r.api, r.handlers
	permissions := api.Group("/permissions")
	permissions.Use(middleware.AccountMiddlewares(sc.Core)...)
	permissionOptionRead := middleware.PermissionAny(sc.Core,
		"system:role:list", "system:role:create", "system:role:update", "system:role:assign-permission",
	)
	permissions.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.PermissionHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission:list")))
	permissions.AddRoute(rest.Route{Method: http.MethodGet, Path: "/options", Handler: sc.PermissionHandler.Options},
		rest.WithRouteMiddleware(permissionOptionRead))
	permissions.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.PermissionHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission:create")))
	permissions.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.PermissionHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission:update")))
	permissions.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/status", Handler: sc.PermissionHandler.SetStatus},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission:update")))
	permissions.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.PermissionHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission:delete")))

	groups := api.Group("/permission-groups")
	groups.Use(middleware.AccountMiddlewares(sc.Core)...)
	groupRead := middleware.PermissionAny(sc.Core, "system:permission:list", "system:permission-group:list")
	groups.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.PermissionHandler.Groups},
		rest.WithRouteMiddleware(groupRead))
	groups.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.PermissionHandler.CreateGroup},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission-group:create")))
	groups.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.PermissionHandler.UpdateGroup},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission-group:update")))
	groups.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.PermissionHandler.DeleteGroup},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:permission-group:delete")))
}

// registerAttachments 注册后台附件列表和删除。
func (r *AdminRoutes) registerAttachments() {
	api, sc := r.api, r.handlers
	attachments := api.Group("/attachments")
	attachments.Use(middleware.AccountMiddlewares(sc.Core)...)
	attachments.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.AdminAttachmentHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:attachment:list")))
	attachments.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.AdminAttachmentHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:attachment:delete")))
}

// registerCheckin 注册签到后台接口。
func (r *AdminRoutes) registerCheckin() {
	api, sc := r.api, r.handlers
	checkin := api.Group("/checkin")
	checkin.Use(middleware.AccountMiddlewares(sc.Core)...)
	checkin.AddRoute(rest.Route{Method: http.MethodGet, Path: "/overview", Handler: sc.CheckinHandler.Overview},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "checkin:overview")))
	checkin.AddRoute(rest.Route{Method: http.MethodGet, Path: "/records", Handler: sc.CheckinHandler.AdminRecords},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "checkin:records")))
	checkin.AddRoute(rest.Route{Method: http.MethodGet, Path: "/ui/protocol",
		Handler: tenui.Handler(adminhandler.CheckinOverviewPage{}.Build())},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "checkin:overview")))
}

// registerSecurity 注册审计日志和在线会话路由。
func (r *AdminRoutes) registerSecurity() {
	api, sc := r.api, r.handlers
	// --- 审计日志：登录 + 权限码 ---
	audit := api.Group("/audit")
	audit.Use(middleware.AccountMiddlewares(sc.Core)...)
	audit.AddRoute(rest.Route{Method: http.MethodGet, Path: "/operations", Handler: sc.AuditHandler.Operations},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:audit:operation:list")))
	audit.AddRoute(rest.Route{Method: http.MethodGet, Path: "/logins", Handler: sc.AuditHandler.Logins},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:audit:login:list")))

	// --- 在线会话：登录 + 权限码 ---
	sessions := api.Group("/sessions")
	sessions.Use(middleware.AccountMiddlewares(sc.Core)...)
	sessions.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.AccountSessionHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:session:list")))
	sessions.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.AccountSessionHandler.Revoke},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:session:delete")))
	sessions.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/account/{accountId}", Handler: sc.AccountSessionHandler.RevokeAccount},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:session:delete")))
}

// registerOps 注册定时任务路由。
func (r *AdminRoutes) registerOps() {
	api, sc := r.api, r.handlers
	// --- 定时任务：登录 + 权限码 ---
	tasks := api.Group("/tasks")
	tasks.Use(middleware.AccountMiddlewares(sc.Core)...)
	tasks.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.TaskHandler.List},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:list")))
	tasks.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.TaskHandler.Create},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:create")))
	tasks.AddRoute(rest.Route{Method: http.MethodGet, Path: "/handlers", Handler: sc.TaskHandler.Handlers},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:list")))
	tasks.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.TaskHandler.Get},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:list")))
	tasks.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.TaskHandler.Update},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:update")))
	tasks.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.TaskHandler.Delete},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:delete")))
	tasks.AddRoute(rest.Route{Method: http.MethodPost, Path: "/{id}/run", Handler: sc.TaskHandler.Run},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:run")))
	tasks.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}/runs", Handler: sc.TaskHandler.Runs},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "system:task:list")))
}

// registerPayments 注册支付管理后台路由。
func (r *AdminRoutes) registerPayments() {
	api, sc := r.api, r.handlers
	payments := api.Group("/payments")
	payments.Use(middleware.AccountMiddlewares(sc.Core)...)
	payments.AddRoute(rest.Route{Method: http.MethodGet, Path: "/intents", Handler: sc.PaymentHandler.Intents},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "payment:intent:list")))
	payments.AddRoute(rest.Route{Method: http.MethodGet, Path: "/intents/{id}", Handler: sc.PaymentHandler.IntentDetail},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "payment:intent:read")))
	payments.AddRoute(rest.Route{Method: http.MethodPost, Path: "/intents/{id}/refund", Handler: sc.PaymentHandler.Refund},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "payment:refund:create")))
	payments.AddRoute(rest.Route{Method: http.MethodGet, Path: "/transactions", Handler: sc.PaymentHandler.Transactions},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "payment:transaction:list")))
	payments.AddRoute(rest.Route{Method: http.MethodGet, Path: "/refunds", Handler: sc.PaymentHandler.Refunds},
		rest.WithRouteMiddleware(middleware.Permission(sc.Core, "payment:refund:list")))
}
