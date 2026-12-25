package model

// 通用状态值。
const (
	StatusDisabled int8 = 0
	StatusEnabled  int8 = 1
)

// ValidStatus 报告状态值是否合法。
func ValidStatus(status int8) bool {
	return status == StatusEnabled || status == StatusDisabled
}

// 数据库表名统一使用 ten_ 前缀。模型通过 TableName 返回这些常量，
// 手写 SQL 也直接引用，避免配置与代码两套来源。
const (
	TableAccounts                = "ten_accounts"
	TableRoles                   = "ten_roles"
	TablePermissions             = "ten_permissions"
	TablePermissionGroups        = "ten_permission_groups"
	TableDepts                   = "ten_depts"
	TableSessions                = "ten_sessions"
	TableLoginAttempts           = "ten_login_attempts"
	TableOperationLogs           = "ten_operation_logs"
	TableLoginLogs               = "ten_login_logs"
	TableScheduledTasks          = "ten_scheduled_tasks"
	TableTaskRuns                = "ten_task_runs"
	TableAttachments             = "ten_attachments"
	TableRefreshTokenHistories   = "ten_refresh_token_histories"
	TablePasswordHistories       = "ten_password_histories"
	TableUserGroups              = "ten_user_groups"
	TableUsers                   = "ten_users"
	TableUserAssetLogs           = "ten_user_asset_logs"
	TableUserPasswordHistories   = "ten_user_password_histories"
	TableAccountIdentities       = "ten_account_identities"
	TableRegions                 = "ten_regions"
	TableUserAddresses           = "ten_user_addresses"
	TableAccountRoles            = "ten_account_roles"
	TableRolePermissions         = "ten_role_permissions"
	TableOAuthClients            = "ten_oauth_clients"
	TableOAuthClientScopes       = "ten_oauth_client_scopes"
	TableOAuthClientRedirectURIs = "ten_oauth_client_redirect_uris"
	TableOAuthClientGrantTypes   = "ten_oauth_client_grant_types"
	TableOAuthAuthorizationCodes = "ten_oauth_authorization_codes"
	TableOAuthConsents           = "ten_oauth_consents"
	TableOAuthAccessTokens       = "ten_oauth_access_tokens"
	TableOAuthRefreshTokens      = "ten_oauth_refresh_tokens"
	TableOAuthAccessTokenScopes  = "ten_oauth_access_token_scopes"
	TableOAuthRefreshTokenScopes = "ten_oauth_refresh_token_scopes"
)
