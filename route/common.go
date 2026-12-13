package route

import (
	"net/http"

	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/middleware"
)

// CommonRoutes 注册多个终端共用的能力路由。
type CommonRoutes struct {
	api      *rest.RouteGroup
	server   *rest.Server
	handlers *Handlers
}

// Register 注册公共能力路由。
func (r *CommonRoutes) Register() {
	r.registerAttachments()
	r.registerSiteConfig()
	r.registerRequestCrypt()
	r.registerOAuth()
}

// registerAttachments 注册后台和 C 端共用的上传入口。
func (r *CommonRoutes) registerAttachments() {
	sc := r.handlers
	attachments := r.api.Group("/attachments")
	attachments.Use(middleware.PrincipalMiddlewares(r.handlers.Core)...)
	attachments.AddRoute(rest.Route{Method: http.MethodPost, Path: "/upload", Handler: sc.AttachmentUploadHandler.Upload})
	attachments.AddRoute(rest.Route{Method: http.MethodPost, Path: "/remote", Handler: sc.AttachmentUploadHandler.ImportImageFromRemote})

}

func (r *CommonRoutes) registerSiteConfig() {
	r.api.AddRoute(rest.Route{Method: http.MethodGet, Path: "/site/config", Handler: r.handlers.SiteHandler.Config})
}

// registerOAuth 注册 OAuth2 标准端点和授权确认 API。
func (r *CommonRoutes) registerOAuth() {
	sc := r.handlers
	r.server.HandleFunc(http.MethodGet, "/.well-known/oauth-authorization-server", sc.OAuthHandler.Discovery)
	r.server.HandleFunc(http.MethodPost, "/oauth/token", sc.OAuthHandler.Token)
	r.server.HandleFunc(http.MethodPost, "/oauth/revoke", sc.OAuthHandler.Revoke)
	r.server.HandleFunc(http.MethodPost, "/oauth/introspect", sc.OAuthHandler.Introspect)
	r.server.HandleFunc(http.MethodGet, "/.well-known/jwks.json", sc.OAuthHandler.JWKS)
	r.server.HandleFunc(http.MethodGet, "/.well-known/openid-configuration", sc.OAuthHandler.Discovery)
	r.server.HandleFunc(http.MethodGet, "/oauth/userinfo", sc.OAuthHandler.UserInfo)

	oauth := r.api.Group("/oauth")
	oauth.Use(middleware.PrincipalMiddlewares(sc.Core)...)
	oauth.AddRoute(rest.Route{Method: http.MethodPost, Path: "/authorize", Handler: sc.OAuthHandler.Authorize})
	r.api.AddRoute(rest.Route{Method: http.MethodPost, Path: "/oauth/logout/validate", Handler: sc.OAuthHandler.ValidateLogout})
}

// registerRequestCrypt 注册请求加密公钥。
func (r *CommonRoutes) registerRequestCrypt() {
	if r.handlers.Core.RequestCrypt == nil {
		return
	}
	r.api.AddRoute(rest.Route{
		Method: http.MethodGet, Path: "/security/keys", Handler: r.handlers.SiteHandler.RequestCryptKeys,
	})
}
