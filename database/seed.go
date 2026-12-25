package database

import (
	"context"

	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/database/migrate"
	"chihqiang/ten-admin/database/seed"
)

// AdminRoleCode 是引导账号使用的超级角色编码。
const AdminRoleCode = seed.AdminRoleCode

// Seed 在缺失时创建引导角色、内置权限目录与管理员账号。
// 内置权限由代码定义并同步接口映射，只保留后台调整过的启停状态。
func Seed(ctx context.Context, database *gorm.DB, cfg config.Config) error {
	state := &seed.State{}
	return migrate.RunSeeds(ctx, database,
		&seed.Regions{},
		&seed.AdminRole{State: state},
		&seed.Permissions{},
		&seed.AdminAccount{
			State: state,
			Admin: cfg.Admin,
		},
	)
}
