package seed

import (
	"context"

	"gorm.io/gorm"
)

// AdminMenus 在管理员角色首次创建时绑定全部种子菜单。
type AdminMenus struct {
	State *State
}

// Name 返回步骤名。
func (s *AdminMenus) Name() string { return "admin menus" }

// Run 执行管理员角色菜单绑定。
func (s *AdminMenus) Run(ctx context.Context, database *gorm.DB) error {
	if !s.State.RoleCreated {
		return nil
	}
	return database.WithContext(ctx).Model(s.State.Role).
		Association("Menus").Replace(s.State.Menus)
}
