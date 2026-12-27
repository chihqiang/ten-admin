package seed

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// builtinPermissionGroups 是内置权限分组及其权限目录。
// 内置权限由代码定义，任何人不可编辑或删除，只能由后台启用/禁用。
// 分组与排序与前端导航结构保持一致。
var builtinPermissionGroups = []model.PermissionGroup{
	{
		Name: "概览",
		Sort: 10,
		Permissions: []model.Permission{
			{Code: "system:dashboard:view", Name: "概览", Sort: 10},
		},
	},
	{
		Name: "用户管理",
		Sort: 100,
		Permissions: []model.Permission{
			{Code: "system:user:list", Name: "用户列表", Sort: 100},
			{Code: "system:user:create", Name: "新增用户", Sort: 101},
			{Code: "system:user:update", Name: "编辑用户", Sort: 102},
			{Code: "system:user:delete", Name: "删除用户", Sort: 103},
			{Code: "system:user:reset-password", Name: "重置密码", Sort: 104},
			{Code: "system:user:asset-adjust", Name: "资产调账", Sort: 105},
			{Code: "system:user:address", Name: "用户地址", Sort: 106},
			{Code: "system:user-group:list", Name: "用户组", Sort: 110},
			{Code: "system:user-group:create", Name: "新增用户组", Sort: 111},
			{Code: "system:user-group:update", Name: "编辑用户组", Sort: 112},
			{Code: "system:user-group:delete", Name: "删除用户组", Sort: 113},
		},
	},
	{
		Name: "会话管理",
		Sort: 200,
		Permissions: []model.Permission{
			{Code: "system:user-session:list", Name: "用户在线会话", Sort: 200},
			{Code: "system:user-session:delete", Name: "强制下线", Sort: 201},
		},
	},
	{
		Name: "会员运营",
		Sort: 300,
		Permissions: []model.Permission{
			{Code: "checkin:overview", Name: "会员签到", Sort: 300},
			{Code: "checkin:records", Name: "签到记录", Sort: 301},
		},
	},
	{
		Name: "财务",
		Sort: 400,
		Permissions: []model.Permission{
			{Code: "payment:intent:list", Name: "支付意图", Sort: 400},
			{Code: "payment:intent:read", Name: "查看支付详情", Sort: 401},
			{Code: "payment:transaction:list", Name: "支付交易", Sort: 402},
			{Code: "payment:refund:list", Name: "退款记录", Sort: 403},
			{Code: "payment:refund:create", Name: "发起退款", Sort: 404},
		},
	},
	{
		Name: "账号管理",
		Sort: 500,
		Permissions: []model.Permission{
			{Code: "system:account:list", Name: "账号管理", Sort: 500},
			{Code: "system:account:read", Name: "查看账号", Sort: 501},
			{Code: "system:account:create", Name: "新增账号", Sort: 502},
			{Code: "system:account:update", Name: "编辑账号", Sort: 503},
			{Code: "system:account:delete", Name: "删除账号", Sort: 504},
			{Code: "system:account:reset-password", Name: "重置密码", Sort: 505},
			{Code: "system:account:reset-passkey", Name: "重置 Passkey", Sort: 506},
			{Code: "system:account:assign-role", Name: "分配角色", Sort: 507},
			{Code: "system:session:list", Name: "账号在线会话", Sort: 510},
			{Code: "system:session:delete", Name: "强制下线", Sort: 511},
		},
	},
	{
		Name: "权限管理",
		Sort: 600,
		Permissions: []model.Permission{
			{Code: "system:role:list", Name: "角色管理", Sort: 600},
			{Code: "system:role:create", Name: "新增角色", Sort: 601},
			{Code: "system:role:update", Name: "编辑角色", Sort: 602},
			{Code: "system:role:delete", Name: "删除角色", Sort: 603},
			{Code: "system:role:assign-permission", Name: "分配权限", Sort: 604},
			{Code: "system:permission:list", Name: "权限管理", Sort: 610},
			{Code: "system:permission:create", Name: "新增权限", Sort: 611},
			{Code: "system:permission:update", Name: "编辑权限", Sort: 612},
			{Code: "system:permission:delete", Name: "删除权限", Sort: 613},
			{Code: "system:permission-group:list", Name: "查看分组", Sort: 620},
			{Code: "system:permission-group:create", Name: "新增分组", Sort: 621},
			{Code: "system:permission-group:update", Name: "编辑分组", Sort: 622},
			{Code: "system:permission-group:delete", Name: "删除分组", Sort: 623},
			{Code: "system:dept:list", Name: "部门管理", Sort: 630},
			{Code: "system:dept:create", Name: "新增部门", Sort: 631},
			{Code: "system:dept:update", Name: "编辑部门", Sort: 632},
			{Code: "system:dept:delete", Name: "删除部门", Sort: 633},
		},
	},
	{
		Name: "基础设置",
		Sort: 700,
		Permissions: []model.Permission{
			{Code: "system:channel:list", Name: "渠道管理", Sort: 700},
			{Code: "system:channel:create", Name: "新增渠道", Sort: 701},
			{Code: "system:channel:update", Name: "编辑渠道", Sort: 702},
			{Code: "system:channel:delete", Name: "删除渠道", Sort: 703},
			{Code: "system:region:list", Name: "行政区划", Sort: 710},
			{Code: "system:region:create", Name: "新增行政区划", Sort: 711},
			{Code: "system:region:update", Name: "编辑行政区划", Sort: 712},
			{Code: "system:region:delete", Name: "删除行政区划", Sort: 713},
		},
	},
	{
		Name: "系统工具",
		Sort: 800,
		Permissions: []model.Permission{
			{Code: "system:task:list", Name: "定时任务", Sort: 800},
			{Code: "system:task:create", Name: "新增任务", Sort: 801},
			{Code: "system:task:update", Name: "编辑任务", Sort: 802},
			{Code: "system:task:delete", Name: "删除任务", Sort: 803},
			{Code: "system:task:run", Name: "执行任务", Sort: 804},
			{Code: "system:attachment:list", Name: "附件管理", Sort: 810},
			{Code: "system:attachment:delete", Name: "删除附件", Sort: 811},
		},
	},
	{
		Name: "安全审计",
		Sort: 900,
		Permissions: []model.Permission{
			{Code: "system:audit:operation:list", Name: "操作日志", Sort: 900},
			{Code: "system:audit:login:list", Name: "登录日志", Sort: 901},
		},
	},
	{
		Name: "开放平台",
		Sort: 1000,
		Permissions: []model.Permission{
			{Code: "oauth:client:list", Name: "OAuth 客户端", Sort: 1000},
			{Code: "oauth:client:create", Name: "新增客户端", Sort: 1001},
			{Code: "oauth:client:update", Name: "编辑客户端", Sort: 1002},
			{Code: "oauth:client:delete", Name: "删除客户端", Sort: 1003},
			{Code: "oauth:client:rotate-secret", Name: "重置密钥", Sort: 1004},
			{Code: "oauth:consent:list", Name: "用户授权", Sort: 1010},
			{Code: "oauth:consent:revoke", Name: "撤销授权", Sort: 1011},
			{Code: "oauth:token:list", Name: "访问令牌", Sort: 1020},
			{Code: "oauth:token:revoke", Name: "撤销令牌", Sort: 1021},
		},
	},
}

// legacyBuiltinGroupNames 是旧版内置权限分组名称，重新分类后若已空则清理。
var legacyBuiltinGroupNames = []string{
	"仪表盘",
	"账号管理",
	"角色管理",
	"权限管理",
	"部门管理",
	"行政区划",
	"渠道管理",
	"开放平台",
	"用户管理",
	"会员签到",
	"支付管理",
	"安全审计",
	"定时任务",
	"附件管理",
}

// Permissions 确保内置权限目录存在。
// 按权限码补齐缺失的内置权限，并把已有内置权限同步到新分组与排序；
// 已存在权限的名称、启停状态等后台调整保留不变。
type Permissions struct{}

// Name 返回步骤名。
func (s *Permissions) Name() string { return "permissions" }

// Run 执行内置权限初始化与分组同步。
func (s *Permissions) Run(ctx context.Context, database *gorm.DB) error {
	return database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existingRows []model.Permission
		if err := tx.Find(&existingRows).Error; err != nil {
			return fmt.Errorf("查询内置权限失败: %w", err)
		}
		existing := make(map[string]model.Permission, len(existingRows))
		for _, row := range existingRows {
			existing[row.Code] = row
		}

		var groups []model.PermissionGroup
		if err := tx.Find(&groups).Error; err != nil {
			return fmt.Errorf("查询权限分组失败: %w", err)
		}
		groupIDs := make(map[string]int64, len(groups))
		for _, group := range groups {
			groupIDs[group.Name] = group.ID
		}

		builtinGroupNames := make(map[string]bool, len(builtinPermissionGroups))
		seen := make(map[string]bool, len(existingRows))
		items := make([]model.Permission, 0)
		for _, group := range builtinPermissionGroups {
			builtinGroupNames[group.Name] = true
			groupID, ok := groupIDs[group.Name]
			if !ok {
				item := model.PermissionGroup{Name: group.Name, Sort: group.Sort}
				if err := tx.Create(&item).Error; err != nil {
					return fmt.Errorf("创建权限分组 %q 失败: %w", group.Name, err)
				}
				groupID = item.ID
				groupIDs[group.Name] = groupID
			} else if err := tx.Model(&model.PermissionGroup{}).
				Where("id = ? AND sort <> ?", groupID, group.Sort).
				Update("sort", group.Sort).Error; err != nil {
				return fmt.Errorf("更新权限分组 %q 排序失败: %w", group.Name, err)
			}

			for _, perm := range group.Permissions {
				if seen[perm.Code] {
					return fmt.Errorf("内置权限码重复: %q", perm.Code)
				}
				seen[perm.Code] = true
				if current, exists := existing[perm.Code]; exists {
					updates := make(map[string]any, 2)
					if current.GroupID != groupID {
						updates["group_id"] = groupID
					}
					if current.Sort != perm.Sort {
						updates["sort"] = perm.Sort
					}
					if len(updates) > 0 {
						if err := tx.Model(&model.Permission{}).
							Where("id = ?", current.ID).Updates(updates).Error; err != nil {
							return fmt.Errorf("同步内置权限 %q 分组失败: %w", perm.Code, err)
						}
					}
					continue
				}
				perm.Status = model.StatusEnabled
				perm.BuiltIn = true
				perm.GroupID = groupID
				items = append(items, perm)
			}
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return fmt.Errorf("创建内置权限失败: %w", err)
			}
		}

		// 清理迁移后已经没有权限的旧内置分组；含自定义权限的旧分组保留。
		for _, name := range legacyBuiltinGroupNames {
			if builtinGroupNames[name] {
				continue
			}
			groupID, ok := groupIDs[name]
			if !ok {
				continue
			}
			var count int64
			if err := tx.Model(&model.Permission{}).
				Where("group_id = ?", groupID).Count(&count).Error; err != nil {
				return fmt.Errorf("统计权限分组 %q 权限失败: %w", name, err)
			}
			if count > 0 {
				continue
			}
			if err := tx.Delete(&model.PermissionGroup{}, groupID).Error; err != nil {
				return fmt.Errorf("清理旧权限分组 %q 失败: %w", name, err)
			}
		}
		return nil
	})
}
