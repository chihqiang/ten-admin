package seed

import "chihqiang/ten-admin/model"

// State 在同一次种子执行过程中共享中间结果。
type State struct {
	Role        *model.Role
	RoleCreated bool
	Menus       []model.Menu
}
