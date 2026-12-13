package route

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest"

	adminhandler "chihqiang/ten-admin/handler/admin"
	commonhandler "chihqiang/ten-admin/handler/common"
	userhandler "chihqiang/ten-admin/handler/user"
	adminlogic "chihqiang/ten-admin/logic/admin"
	commonlogic "chihqiang/ten-admin/logic/common"
	userlogic "chihqiang/ten-admin/logic/user"
	"chihqiang/ten-admin/svc"
)

// Router 负责创建接口分组并挂载各类路由。
type Router struct {
	server   *rest.Server
	handlers *Handlers
}

// Register 创建 Handler 集合并注册全部接口。
func Register(server *rest.Server, core *svc.ServiceContext) error {
	handlers, err := NewHandlers(context.Background(), core)
	if err != nil {
		return err
	}
	(&Router{server: server, handlers: handlers}).Register()
	return nil
}

// Register 注册公共、后台与用户路由，并挂载本地附件静态访问。
func (r *Router) Register() {

	api := r.server.Group("/api/v1")
	(&CommonRoutes{api: api, server: r.server, handlers: r.handlers}).Register()
	(&AdminRoutes{api: api, handlers: r.handlers}).Register()
	(&UserRoutes{api: api, handlers: r.handlers}).Register()
	r.registerAttachmentUploads()
}

// registerAttachmentUploads 挂载本地附件静态访问。仅 local 驱动需要。
func (r *Router) registerAttachmentUploads() {
	if r.handlers.Core.Config.Storage.Driver != "" && r.handlers.Core.Config.Storage.Driver != tenstorage.DriverLocal {
		return
	}
	mount := "/uploads"
	if local := r.handlers.Core.Config.Storage.Local; local != nil && strings.TrimSpace(local.URL) != "" {
		if parsed, err := url.Parse(strings.TrimSpace(local.URL)); err == nil {
			if path := strings.Trim(parsed.Path, "/"); path != "" {
				mount = "/" + path
			}
		}
	}
	pattern := mount + "/{path...}"
	r.server.HandleFunc(http.MethodGet, pattern, r.handlers.AttachmentHandler.Serve)
	r.server.HandleFunc(http.MethodHead, pattern, r.handlers.AttachmentHandler.Serve)
}

// Handlers 是路由共享的 Handler 和核心依赖。
type Handlers struct {
	Core                    *svc.ServiceContext
	AuthHandler             *adminhandler.AuthHandler
	AdminCaptchaHandler     *commonhandler.CaptchaHandler
	UserCaptchaHandler      *commonhandler.CaptchaHandler
	SiteHandler             *commonhandler.SiteHandler
	OAuthHandler            *commonhandler.OAuthHandler
	OAuthClientHandler      *adminhandler.OAuthClientHandler
	OAuthGrantHandler       *adminhandler.OAuthGrantHandler
	AccountHandler          *adminhandler.AccountHandler
	UserHandler             *adminhandler.UserHandler
	UserAssetHandler        *adminhandler.UserAssetHandler
	MyUserAssetHandler      *userhandler.UserAssetHandler
	UserAuthHandler         *userhandler.UserAuthHandler
	UserSessionHandler      *adminhandler.UserSessionHandler
	RoleHandler             *adminhandler.RoleHandler
	MenuHandler             *adminhandler.MenuHandler
	DeptHandler             *adminhandler.DeptHandler
	RegionHandler           *adminhandler.RegionHandler
	UserRegionHandler       *userhandler.RegionHandler
	ChannelHandler          *adminhandler.ChannelHandler
	UserAddressHandler      *userhandler.UserAddressHandler
	AuditHandler            *adminhandler.AuditHandler
	AccountSessionHandler   *adminhandler.AccountSessionHandler
	AttachmentHandler       *commonhandler.AttachmentHandler
	AdminAttachmentHandler  *adminhandler.AttachmentHandler
	AttachmentUploadHandler *commonhandler.AttachmentUploadHandler
	TaskHandler             *adminhandler.TaskHandler
	DashboardHandler        *adminhandler.DashboardHandler
	PaymentHandler          *adminhandler.PaymentHandler
	UserPaymentHandler      *userhandler.PaymentHandler
	PasskeyHandler          *adminhandler.PasskeyHandler
	CheckinHandler          *adminhandler.CheckinHandler
	UserCheckinHandler      *userhandler.CheckinHandler
}

// NewHandlers 创建路由共享的 Handler。
func NewHandlers(ctx context.Context, core *svc.ServiceContext) (*Handlers, error) {
	cfg := core.Config

	attachment := commonlogic.NewAttachmentLogic(core)
	adminAttachment := adminlogic.NewAttachmentLogic(core)
	attachmentUpload := commonlogic.NewAttachmentUploadLogic(core)
	audit := adminlogic.NewAuditLogic(core)
	auth := adminlogic.NewAuthLogic(core)
	passkey, err := adminlogic.NewPasskeyLogic(core)
	if err != nil {
		return nil, err
	}
	account := adminlogic.NewAccountLogic(core)
	user := userlogic.NewUserLogic(core)
	adminUserAsset := adminlogic.NewUserAssetLogic(core)
	userAsset := userlogic.NewUserAssetLogic(core)
	userAuth := userlogic.NewUserAuthLogic(core)
	role := adminlogic.NewRoleLogic(core)
	menu := adminlogic.NewMenuLogic(core)
	dept := adminlogic.NewDeptLogic(core)
	region := adminlogic.NewRegionLogic(core)
	userRegion := userlogic.NewRegionLogic(core)
	channel := adminlogic.NewChannelLogic(core)
	userAddress := userlogic.NewUserAddressLogic(core)
	dashboard := adminlogic.NewDashboardLogic(core)
	payment, err := userlogic.NewPaymentLogic(core)
	if err != nil {
		return nil, err
	}
	adminPayment := adminlogic.NewPaymentLogic(core)
	taskLogic := adminlogic.NewTaskLogic(core)
	checkin := adminlogic.NewCheckinLogic(core)
	userCheckin := userlogic.NewCheckinLogic(core)

	// Handler 只依赖对应的 Logic 和核心运行时组件。
	adminCaptcha := commonlogic.NewCaptchaLogic(core, core.LoginLimiter)
	userCaptcha := commonlogic.NewCaptchaLogic(core, core.UserLoginLimiter)
	adminCaptchaHandler := commonhandler.NewCaptchaHandler(adminCaptcha, core.IPResolver)
	userCaptchaHandler := commonhandler.NewCaptchaHandler(userCaptcha, core.IPResolver)
	authHandler := adminhandler.NewAuthHandler(auth, core.IPResolver, adminCaptcha)
	siteHandler := commonhandler.NewSiteHandler(core)
	oauthHandler := commonhandler.NewOAuthHandler(core)
	oauthClientHandler := adminhandler.NewOAuthClientHandler(adminlogic.NewOAuthClientLogic(core))
	oauthGrantHandler := adminhandler.NewOAuthGrantHandler(adminlogic.NewOAuthGrantLogic(core))
	accountHandler := adminhandler.NewAccountHandler(account)
	userHandler := adminhandler.NewUserHandler(user)
	userAssetHandler := adminhandler.NewUserAssetHandler(adminUserAsset)
	myUserAssetHandler := userhandler.NewUserAssetHandler(userAsset)
	userAuthHandler := userhandler.NewUserAuthHandler(userAuth, core, userCaptcha)
	userSessionHandler := adminhandler.NewUserSessionHandler(core.UserSession)
	roleHandler := adminhandler.NewRoleHandler(role)
	menuHandler := adminhandler.NewMenuHandler(menu)
	deptHandler := adminhandler.NewDeptHandler(dept)
	regionHandler := adminhandler.NewRegionHandler(region)
	userRegionHandler := userhandler.NewRegionHandler(userRegion)
	channelHandler := adminhandler.NewChannelHandler(channel)
	userAddressHandler := userhandler.NewUserAddressHandler(userAddress)
	auditHandler := adminhandler.NewAuditHandler(audit)
	accountSessionHandler := adminhandler.NewAccountSessionHandler(core.AccountSession, core.Authz)
	attachmentHandler := commonhandler.NewAttachmentHandler(attachment, core.Storage, cfg.Storage)
	adminAttachmentHandler := adminhandler.NewAttachmentHandler(adminAttachment)
	attachmentUploadHandler := commonhandler.NewAttachmentUploadHandler(attachmentUpload)
	taskHandler := adminhandler.NewTaskHandler(taskLogic)
	dashboardHandler := adminhandler.NewDashboardHandler(dashboard)
	passkeyHandler := adminhandler.NewPasskeyHandler(passkey, core.IPResolver)
	adminPaymentHandler := adminhandler.NewPaymentHandler(adminPayment)
	userPaymentHandler := userhandler.NewPaymentHandler(payment, core)
	checkinHandler := adminhandler.NewCheckinHandler(checkin)
	userCheckinHandler := userhandler.NewCheckinHandler(userCheckin)

	app := &Handlers{
		Core:        core,
		AuthHandler: authHandler, AdminCaptchaHandler: adminCaptchaHandler, UserCaptchaHandler: userCaptchaHandler,
		SiteHandler: siteHandler, OAuthHandler: oauthHandler, OAuthClientHandler: oauthClientHandler, OAuthGrantHandler: oauthGrantHandler, AccountHandler: accountHandler,
		UserHandler: userHandler, UserAssetHandler: userAssetHandler, MyUserAssetHandler: myUserAssetHandler,
		UserAuthHandler:    userAuthHandler,
		UserSessionHandler: userSessionHandler, RoleHandler: roleHandler, MenuHandler: menuHandler,
		DeptHandler: deptHandler, RegionHandler: regionHandler, UserRegionHandler: userRegionHandler,
		ChannelHandler:     channelHandler,
		UserAddressHandler: userAddressHandler, AuditHandler: auditHandler,
		AccountSessionHandler: accountSessionHandler, AttachmentHandler: attachmentHandler,
		AdminAttachmentHandler: adminAttachmentHandler, AttachmentUploadHandler: attachmentUploadHandler,
		TaskHandler: taskHandler, DashboardHandler: dashboardHandler,
		PaymentHandler: adminPaymentHandler, UserPaymentHandler: userPaymentHandler,
		PasskeyHandler: passkeyHandler, CheckinHandler: checkinHandler, UserCheckinHandler: userCheckinHandler,
	}
	return app, nil
}
