package seed

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"chihqiang/ten-admin/core/permission"
	"chihqiang/ten-admin/model"
)

// Menus 确保种子菜单存在。
type Menus struct {
	State *State
}

// Name 返回步骤名。
func (s *Menus) Name() string { return "menus" }

// Run 执行菜单初始化，递归查找/创建逻辑都在实现 Seed 接口的类型上。
func (s *Menus) Run(_ context.Context, database *gorm.DB) error {
	tree := []model.Menu{
		{
			Name: "仪表盘", Path: "/dashboard", Permission: permission.DashboardView,
			Type: model.MenuTypeMenu, Sort: 0,
		},
		{
			Name: "权限管理", Path: "/access", Type: model.MenuTypeMenu, Sort: 100,
			Children: []model.Menu{
				{
					Name: "账号管理", Path: "/access/account", Permission: permission.AccountList,
					Type: model.MenuTypeMenu, Sort: 1,
					Children: []model.Menu{
						{Name: "查看账号", Permission: permission.AccountRead, Type: model.MenuTypeButton, Sort: 1},
						{Name: "新增账号", Permission: permission.AccountCreate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "编辑账号", Permission: permission.AccountUpdate, Type: model.MenuTypeButton, Sort: 3},
						{Name: "删除账号", Permission: permission.AccountDelete, Type: model.MenuTypeButton, Sort: 4},
						{Name: "重置密码", Permission: permission.AccountResetPassword, Type: model.MenuTypeButton, Sort: 5},
						{Name: "重置 Passkey", Permission: permission.AccountResetPasskey, Type: model.MenuTypeButton, Sort: 6},
						{Name: "分配角色", Permission: permission.AccountAssignRole, Type: model.MenuTypeButton, Sort: 7},
					},
				},
				{
					Name: "角色管理", Path: "/access/role", Permission: permission.RoleList,
					Type: model.MenuTypeMenu, Sort: 2,
					Children: []model.Menu{
						{Name: "新增角色", Permission: permission.RoleCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑角色", Permission: permission.RoleUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除角色", Permission: permission.RoleDelete, Type: model.MenuTypeButton, Sort: 3},
						{Name: "分配菜单", Permission: permission.RoleAssignMenu, Type: model.MenuTypeButton, Sort: 4},
					},
				},
				{
					Name: "菜单管理", Path: "/access/menu", Permission: permission.MenuList,
					Type: model.MenuTypeMenu, Sort: 3,
					Children: []model.Menu{
						{Name: "新增菜单", Permission: permission.MenuCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑菜单", Permission: permission.MenuUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除菜单", Permission: permission.MenuDelete, Type: model.MenuTypeButton, Sort: 3},
					},
				},
				{
					Name: "部门管理", Path: "/access/dept", Permission: permission.DeptList,
					Type: model.MenuTypeMenu, Sort: 4,
					Children: []model.Menu{
						{Name: "新增部门", Permission: permission.DeptCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑部门", Permission: permission.DeptUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除部门", Permission: permission.DeptDelete, Type: model.MenuTypeButton, Sort: 3},
					},
				},
			},
		},
		{
			Name: "基础设置", Path: "/settings", Type: model.MenuTypeMenu, Sort: 102,
			Children: []model.Menu{
				{
					Name: "渠道管理", Path: "/settings/channel", Permission: permission.ChannelList,
					Type: model.MenuTypeMenu, Sort: 1,
					Children: []model.Menu{
						{Name: "新增渠道", Permission: permission.ChannelCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑渠道", Permission: permission.ChannelUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除渠道", Permission: permission.ChannelDelete, Type: model.MenuTypeButton, Sort: 3},
					},
				},
				{
					Name: "行政区划", Path: "/settings/region", Permission: permission.RegionList,
					Type: model.MenuTypeMenu, Sort: 2,
					Children: []model.Menu{
						{Name: "新增行政区划", Permission: permission.RegionCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑行政区划", Permission: permission.RegionUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除行政区划", Permission: permission.RegionDelete, Type: model.MenuTypeButton, Sort: 3},
					},
				},
			},
		},
		{
			Name: "开放平台", Path: "/open", Type: model.MenuTypeMenu, Icon: "Code2", Sort: 103,
			Children: []model.Menu{
				{
					Name: "OAuth 客户端", Path: "/open/oauth", Permission: permission.OAuthClientList,
					Type: model.MenuTypeMenu, Sort: 1,
					Children: []model.Menu{
						{Name: "新增客户端", Permission: permission.OAuthClientCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑客户端", Permission: permission.OAuthClientUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除客户端", Permission: permission.OAuthClientDelete, Type: model.MenuTypeButton, Sort: 3},
						{Name: "重置密钥", Permission: permission.OAuthClientRotateSecret, Type: model.MenuTypeButton, Sort: 4},
					},
				},
				{
					Name: "用户授权", Path: "/open/consent", Permission: permission.OAuthConsentList,
					Type: model.MenuTypeMenu, Sort: 2,
					Children: []model.Menu{
						{Name: "撤销授权", Permission: permission.OAuthConsentRevoke, Type: model.MenuTypeButton, Sort: 1},
					},
				},
				{
					Name: "访问令牌", Path: "/open/token", Permission: permission.OAuthTokenList,
					Type: model.MenuTypeMenu, Sort: 3,
					Children: []model.Menu{
						{Name: "撤销令牌", Permission: permission.OAuthTokenRevoke, Type: model.MenuTypeButton, Sort: 1},
					},
				},
			},
		},
		{
			Name: "用户管理", Path: "/user", Type: model.MenuTypeMenu, Sort: 100,
			Children: []model.Menu{
				{
					Name: "用户列表", Path: "/user/list", Permission: permission.UserList,
					Type: model.MenuTypeMenu, Sort: 1,
					Children: []model.Menu{
						{Name: "新增用户", Permission: permission.UserCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑用户", Permission: permission.UserUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除用户", Permission: permission.UserDelete, Type: model.MenuTypeButton, Sort: 3},
						{Name: "重置密码", Permission: permission.UserResetPassword, Type: model.MenuTypeButton, Sort: 4},
						{Name: "资产调账", Permission: permission.UserAssetAdjust, Type: model.MenuTypeButton, Sort: 5},
						{Name: "用户地址", Permission: permission.UserAddressManage, Type: model.MenuTypeButton, Sort: 6},
					},
				},
				{
					Name: "用户组", Path: "/user/group", Permission: permission.UserGroupList,
					Type: model.MenuTypeMenu, Sort: 2,
					Children: []model.Menu{
						{Name: "新增用户组", Permission: permission.UserGroupCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑用户组", Permission: permission.UserGroupUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除用户组", Permission: permission.UserGroupDelete, Type: model.MenuTypeButton, Sort: 3},
					},
				},
				{
					Name: "用户会话", Path: "/user/session", Permission: permission.UserSessionList,
					Type: model.MenuTypeMenu, Sort: 3,
					Children: []model.Menu{
						{Name: "强制下线", Permission: permission.UserSessionDelete, Type: model.MenuTypeButton, Sort: 1},
					},
				},
				{
					Name: "会员签到", Path: "/user/checkin", Permission: permission.CheckinOverview,
					Type: model.MenuTypeMenu, Icon: "CalendarCheck", Sort: 4,
				},
			},
		},
		{
			Name: "支付管理", Path: "/payment", Type: model.MenuTypeMenu, Sort: 101,
			Children: []model.Menu{
				{
					Name: "支付意图", Path: "/payment/intents", Permission: permission.PaymentIntentList,
					Type: model.MenuTypeMenu, Sort: 1,
					Children: []model.Menu{
						{Name: "查看详情", Permission: permission.PaymentIntentRead, Type: model.MenuTypeButton, Sort: 1},
					},
				},
				{
					Name: "支付交易", Path: "/payment/transactions", Permission: permission.PaymentTransactionList,
					Type: model.MenuTypeMenu, Sort: 2,
				},
				{
					Name: "退款记录", Path: "/payment/refunds", Permission: permission.PaymentRefundList,
					Type: model.MenuTypeMenu, Sort: 3,
					Children: []model.Menu{
						{Name: "发起退款", Permission: permission.PaymentRefundCreate, Type: model.MenuTypeButton, Sort: 1},
					},
				},
			},
		},
		{
			Name: "安全审计", Path: "/security", Type: model.MenuTypeMenu, Sort: 110,
			Children: []model.Menu{
				{
					Name: "操作日志", Path: "/security/operation", Permission: permission.AuditOperationList,
					Type: model.MenuTypeMenu, Sort: 1,
				},
				{
					Name: "登录日志", Path: "/security/login", Permission: permission.AuditLoginList,
					Type: model.MenuTypeMenu, Sort: 2,
				},
				{
					Name: "在线账号", Path: "/security/online", Permission: permission.SessionList,
					Type: model.MenuTypeMenu, Sort: 3,
					Children: []model.Menu{
						{Name: "强制下线", Permission: permission.SessionDelete, Type: model.MenuTypeButton, Sort: 1},
					},
				},
			},
		},
		{
			Name: "系统运维", Path: "/ops", Type: model.MenuTypeMenu, Sort: 120,
			Children: []model.Menu{
				{
					Name: "定时任务", Path: "/ops/task", Permission: permission.TaskList,
					Type: model.MenuTypeMenu, Sort: 1,
					Children: []model.Menu{
						{Name: "新增任务", Permission: permission.TaskCreate, Type: model.MenuTypeButton, Sort: 1},
						{Name: "编辑任务", Permission: permission.TaskUpdate, Type: model.MenuTypeButton, Sort: 2},
						{Name: "删除任务", Permission: permission.TaskDelete, Type: model.MenuTypeButton, Sort: 3},
						{Name: "执行任务", Permission: permission.TaskRun, Type: model.MenuTypeButton, Sort: 4},
					},
				},
				{
					Name: "附件管理", Path: "/ops/attachment", Permission: permission.AttachmentList,
					Type: model.MenuTypeMenu, Sort: 2,
					Children: []model.Menu{
						{Name: "删除附件", Permission: permission.AttachmentDelete, Type: model.MenuTypeButton, Sort: 1},
					},
				},
			},
		},
	}

	var all []model.Menu
	var walk func(parentID int64, nodes []model.Menu) error
	walk = func(parentID int64, nodes []model.Menu) error {
		for _, node := range nodes {
			key := node.Permission
			if key == "" {
				key = node.Name
			}

			// 按权限码全局判重，而不是按“当前父节点 + 权限码”。运营在菜单
			// 管理页移动或改名内置菜单后，旧实现会在原父节点下重复创建，
			// 撞 permission_key 唯一索引，导致下次启动直接失败。
			var query *gorm.DB
			if node.Permission != "" {
				query = database.Where("permission = ?", node.Permission)
			} else {
				// 无权限的分组按路径识别，避免分组改名后重复创建。
				query = database.Where("path = ? AND type = ?", node.Path, node.Type)
			}

			var existing model.Menu
			err := query.Order("id ASC").First(&existing).Error
			var menu *model.Menu
			switch {
			case err == nil:
				// 已存在则复用；路径是代码约定，路径变化时同步父级。
				// 无权限分组由代码管理名称，其他情况下保留运营调整过的位置。
				changed := false
				if existing.Path != node.Path {
					existing.Path = node.Path
					existing.ParentID = parentID
					changed = true
				}
				if node.Permission == "" && existing.Name != node.Name {
					existing.Name = node.Name
					changed = true
				}
				if changed {
					if err := database.Save(&existing).Error; err != nil {
						return fmt.Errorf("更新菜单 %q 失败: %w", key, err)
					}
				}
				menu = &existing
			case errors.Is(err, gorm.ErrRecordNotFound):
				node.ParentID = parentID
				node.Status = model.StatusEnabled
				if err := database.Create(&node).Error; err != nil {
					// 并发启动或历史脏数据可能抢在查询与创建之间写入；
					// 回查一次，存在就复用，避免整个服务启动失败。
					if findErr := query.Order("id ASC").First(&existing).Error; findErr != nil {
						return fmt.Errorf("创建菜单 %q 失败: %w", key, err)
					}
					menu = &existing
				} else {
					menu = &node
				}
			default:
				return fmt.Errorf("查询菜单 %q 失败: %w", key, err)
			}

			all = append(all, *menu)
			if err := walk(menu.ID, node.Children); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(0, tree); err != nil {
		return err
	}
	if err := cleanupLegacyMenus(database); err != nil {
		return err
	}
	s.State.Menus = all
	return nil
}

// legacyMenuPermissions 是历史版本使用过、后来被重命名的内置权限码。
// 启动时清理旧菜单及角色关联，避免角色分配里出现重复按钮。
var legacyMenuPermissions = []string{
	"system:user:balance",
}

func cleanupLegacyMenus(database *gorm.DB) error {
	for _, permission := range legacyMenuPermissions {
		var count int64
		if err := database.Model(&model.Menu{}).Where("permission = ?", permission).Count(&count).Error; err != nil {
			return fmt.Errorf("查询旧菜单 %q 失败: %w", permission, err)
		}
		if count == 0 {
			continue
		}
		// 先删角色关联，再删菜单本身；旧菜单不再出现在角色分配里。
		if err := database.Exec(
			"DELETE FROM "+model.TableRoleMenus+" WHERE menu_id IN (SELECT id FROM "+model.TableMenus+" WHERE permission = ?)",
			permission,
		).Error; err != nil {
			return fmt.Errorf("清理旧菜单角色关联 %q 失败: %w", permission, err)
		}
		if err := database.Exec("DELETE FROM "+model.TableMenus+" WHERE permission = ?", permission).Error; err != nil {
			return fmt.Errorf("清理旧菜单 %q 失败: %w", permission, err)
		}
	}
	return nil
}
