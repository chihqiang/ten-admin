package migrations

import (
	"gorm.io/gorm"

	"chihqiang/ten-admin/database/migrate"
	"chihqiang/ten-admin/model"
)

// Migration202611240001 是初始表结构迁移。
var Migration202611240001 = migrate.Migration{
	Version: "202611240001",
	Name:    "initial schema",
	Up: func(database *gorm.DB) error {
		// 迁移显式列出表结构，避免 model 包维护全局模型清单。
		return database.AutoMigrate(
			&model.Account{}, &model.Role{}, &model.PermissionGroup{}, &model.Permission{}, &model.Dept{},
			&model.Session{}, &model.LoginAttempt{},
			&model.OperationLog{}, &model.LoginLog{},
			&model.ScheduledTask{}, &model.TaskRun{},
			&model.Attachment{}, &model.RefreshTokenHistory{}, &model.PasswordHistory{},
			&model.UserGroup{}, &model.User{}, &model.UserPasswordHistory{},
			&model.UserAssetLog{}, &model.CheckinRecord{}, &model.CheckinStat{}, &model.AccountIdentity{},
			&model.Region{}, &model.UserAddress{}, &model.Channel{},
			&model.PaymentIntent{}, &model.PaymentTransaction{}, &model.PaymentToken{},
			&model.PaymentCallback{}, &model.PaymentRefund{}, &model.PaymentEvent{},
			&model.OAuthClient{}, &model.OAuthClientScope{}, &model.OAuthClientRedirectURI{}, &model.OAuthClientGrantType{}, &model.OAuthAuthorizationCode{}, &model.OAuthConsent{},
			&model.OAuthAccessToken{}, &model.OAuthRefreshToken{}, &model.OAuthAccessTokenScope{}, &model.OAuthRefreshTokenScope{},
		)
	},
	Down: func(database *gorm.DB) error {
		return database.Migrator().DropTable(
			model.TableAccountRoles, model.TableRolePermissions, model.TablePermissions, model.TablePermissionGroups, model.TableRegions, model.TableUserAddresses,
			model.TableAccountIdentities, model.TablePasswordHistories, model.TableRefreshTokenHistories,
			model.TableUserPasswordHistories, model.TableUserAssetLogs, model.TableCheckinRecords,
			model.TableCheckinStats, model.TableUsers,
			model.TableAttachments, model.TableTaskRuns,
			model.TableScheduledTasks, model.TableOperationLogs, model.TableLoginLogs,
			model.TableLoginAttempts, model.TableSessions,
			model.TableDepts, model.TableRoles, model.TableAccounts, model.TableChannels,
			model.TableUserGroups,
			model.TablePaymentEvents, model.TablePaymentRefunds, model.TablePaymentCallbacks,
			model.TablePaymentTokens, model.TablePaymentTransactions, model.TablePaymentIntents,
			model.TableOAuthRefreshTokens, model.TableOAuthAccessTokens, model.TableOAuthRefreshTokenScopes, model.TableOAuthAccessTokenScopes, model.TableOAuthConsents,
			model.TableOAuthAuthorizationCodes, model.TableOAuthClientScopes, model.TableOAuthClientRedirectURIs, model.TableOAuthClientGrantTypes, model.TableOAuthClients,
		)
	},
}
