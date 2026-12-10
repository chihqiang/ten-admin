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

// Seed 在缺失时创建引导角色、菜单与管理员账号。内置菜单的路径以种子为准，
// 其余字段保留运营调整；管理员角色只在首次创建时绑定种子菜单。
func Seed(ctx context.Context, database *gorm.DB, cfg config.Config) error {
	state := &seed.State{}
	return migrate.RunSeeds(ctx, database,
		&seed.Regions{},
		&seed.AdminRole{State: state},
		&seed.Menus{State: state},
		&seed.AdminMenus{State: state},
		&seed.AdminAccount{
			State: state,
			Admin: cfg.Admin,
		},
	)
}
