package middleware

import (
	"github.com/chihqiang/ten-go/rest/chain"

	"chihqiang/ten-admin/core/crypt"
	"chihqiang/ten-admin/core/repository/authz"
	"chihqiang/ten-admin/svc"
)

// AccountMiddlewares 返回后台账号完整中间件链。
func AccountMiddlewares(core *svc.ServiceContext) []chain.Middleware {
	return []chain.Middleware{
		NewAuthMiddleware(core, authz.SubjectTypeAccount).Handle,
		NewAccountSessionMiddleware(core.AccountSession).Handle,
		NewPasswordMiddleware(core).Handle,
		NewAuthorizationMiddleware(core).Handle,
		NewAuditMiddleware(core).Handle,
	}
}

// AccountAuthenticatedMiddlewares 返回认证之后的后台账号中间件链。
func AccountAuthenticatedMiddlewares(core *svc.ServiceContext) []chain.Middleware {
	return []chain.Middleware{
		NewAccountSessionMiddleware(core.AccountSession).Handle,
		NewPasswordMiddleware(core).Handle,
		NewAuthorizationMiddleware(core).Handle,
		NewAuditMiddleware(core).Handle,
	}
}

// AccountProfileMiddlewares 返回个人中心中间件链，不强制修改密码。
func AccountProfileMiddlewares(core *svc.ServiceContext) []chain.Middleware {
	return []chain.Middleware{
		NewAuthMiddleware(core, authz.SubjectTypeAccount).Handle,
		NewAccountSessionMiddleware(core.AccountSession).Handle,
		NewAuditMiddleware(core).Handle,
	}
}

// AccountSessionMiddlewares 返回后台账号认证和会话中间件链。
func AccountSessionMiddlewares(core *svc.ServiceContext) []chain.Middleware {
	return []chain.Middleware{
		NewAuthMiddleware(core, authz.SubjectTypeAccount).Handle,
		NewAccountSessionMiddleware(core.AccountSession).Handle,
		NewAuthorizationMiddleware(core).Handle,
	}
}

// UserMiddlewares 返回 C 端用户完整中间件链。
func UserMiddlewares(core *svc.ServiceContext) []chain.Middleware {
	return []chain.Middleware{
		NewAuthMiddleware(core, authz.SubjectTypeUser).Handle,
		NewUserSessionMiddleware(core.UserSession).Handle,
		NewUserActiveMiddleware(core).Handle,
	}
}

// UserAuthenticatedMiddlewares 返回认证之后的 C 端用户中间件链。
func UserAuthenticatedMiddlewares(core *svc.ServiceContext) []chain.Middleware {
	return []chain.Middleware{
		NewUserSessionMiddleware(core.UserSession).Handle,
		NewUserActiveMiddleware(core).Handle,
	}
}

// PrincipalMiddlewares 返回认证和 Principal 中间件链。
func PrincipalMiddlewares(core *svc.ServiceContext) []chain.Middleware {
	return []chain.Middleware{NewAuthMiddleware(core, "").Handle, NewPrincipalMiddleware(core).Handle}
}

// Permission 返回权限码中间件。
func Permission(core *svc.ServiceContext, code string) chain.Middleware {
	return NewPermissionMiddleware(core, code).Handle
}

// PermissionAny 返回任意权限码中间件。
func PermissionAny(core *svc.ServiceContext, codes ...string) chain.Middleware {
	return NewPermissionAnyMiddleware(core, codes...).Handle
}

// RequestCrypt 返回请求解密中间件。
func RequestCrypt(decryptor *crypt.Decryptor) chain.Middleware {
	return NewRequestCryptMiddleware(decryptor).Handle
}
