package route

import (
	"net/http"

	"chihqiang/ten-admin/middleware"
	"github.com/chihqiang/ten-go/rest"
)

// UserRoutes 注册 C 端用户路由。
type UserRoutes struct {
	api      *rest.RouteGroup
	handlers *Handlers
}

// Register 注册 C 端全部路由。
func (r *UserRoutes) Register() {
	r.registerAuth()
	r.registerPayment()
}

// registerAuth 注册用户认证、个人中心和地址路由。
func (r *UserRoutes) registerAuth() {
	api, sc := r.api, r.handlers
	decrypt := middleware.RequestCrypt(sc.Core.RequestCrypt)

	api.AddRoute(rest.Route{
		Method: http.MethodPost, Path: "/user/auth/register", Handler: sc.UserAuthHandler.Register,
	}, rest.WithRouteMiddleware(decrypt))
	api.AddRoute(rest.Route{Method: http.MethodGet, Path: "/user/auth/captcha", Handler: sc.UserCaptchaHandler.Generate})
	api.AddRoute(rest.Route{
		Method: http.MethodPost, Path: "/user/auth/login", Handler: sc.UserAuthHandler.Login,
	}, rest.WithRouteMiddleware(decrypt))
	api.AddRoute(rest.Route{
		Method: http.MethodPost, Path: "/user/auth/refresh", Handler: sc.UserAuthHandler.Refresh,
	}, rest.WithRouteMiddleware(decrypt))
	userAuth := api.Group("/user/auth")
	userAuth.Use(middleware.UserMiddlewares(sc.Core)...)
	userAuth.AddRoute(rest.Route{Method: http.MethodPost, Path: "/logout", Handler: sc.UserAuthHandler.Logout})
	userAuth.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/account", Handler: sc.UserAuthHandler.DeleteAccount})
	userAuth.AddRoute(rest.Route{Method: http.MethodGet, Path: "/profile", Handler: sc.UserAuthHandler.Profile})
	userAuth.AddRoute(rest.Route{Method: http.MethodPut, Path: "/profile", Handler: sc.UserAuthHandler.UpdateProfile})
	userAuth.AddRoute(rest.Route{Method: http.MethodPut, Path: "/password", Handler: sc.UserAuthHandler.ChangePassword})
	sessions := api.Group("/user/sessions")
	sessions.Use(middleware.UserMiddlewares(sc.Core)...)
	sessions.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.UserAuthHandler.Sessions})
	sessions.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.UserAuthHandler.RevokeSession})

	regions := api.Group("/regions")
	regions.Use(middleware.UserMiddlewares(sc.Core)...)
	regions.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.UserRegionHandler.Children})

	checkin := api.Group("/user/checkin")
	checkin.Use(middleware.UserMiddlewares(sc.Core)...)
	checkin.AddRoute(rest.Route{Method: http.MethodPost, Path: "/check-in", Handler: sc.UserCheckinHandler.CheckIn})
	checkin.AddRoute(rest.Route{Method: http.MethodGet, Path: "/status", Handler: sc.UserCheckinHandler.Status})
	checkin.AddRoute(rest.Route{Method: http.MethodGet, Path: "/records", Handler: sc.UserCheckinHandler.Records})

	assets := api.Group("/user/assets")
	assets.Use(middleware.UserMiddlewares(sc.Core)...)
	assets.AddRoute(rest.Route{Method: http.MethodGet, Path: "/logs", Handler: sc.MyUserAssetHandler.MyLogs})

	addresses := api.Group("/user/addresses")
	addresses.Use(middleware.UserMiddlewares(sc.Core)...)
	addresses.AddRoute(rest.Route{Method: http.MethodGet, Path: "", Handler: sc.UserAddressHandler.List})
	addresses.AddRoute(rest.Route{Method: http.MethodPost, Path: "", Handler: sc.UserAddressHandler.Create})
	addresses.AddRoute(rest.Route{Method: http.MethodGet, Path: "/{id}", Handler: sc.UserAddressHandler.Get})
	addresses.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}", Handler: sc.UserAddressHandler.Update})
	addresses.AddRoute(rest.Route{Method: http.MethodDelete, Path: "/{id}", Handler: sc.UserAddressHandler.Delete})
	addresses.AddRoute(rest.Route{Method: http.MethodPut, Path: "/{id}/default", Handler: sc.UserAddressHandler.SetDefault})
}

// registerPayment 注册公开支付页和余额支付接口。
func (r *UserRoutes) registerPayment() {
	api, sc := r.api, r.handlers
	api.AddRoute(rest.Route{Method: http.MethodGet, Path: "/pay/{token}", Handler: sc.UserPaymentHandler.Public})
	userPay := api.Group("/user/pay")
	userPay.Use(middleware.UserMiddlewares(sc.Core)...)
	userPay.AddRoute(rest.Route{Method: http.MethodPost, Path: "/{token}/balance", Handler: sc.UserPaymentHandler.Balance})
}
