package seed

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// builtinPermissionGroups 是内置权限分组及其权限目录。
// 内置权限由代码定义，任何人不可编辑或删除，只能由后台启用/禁用。
var builtinPermissionGroups = []model.PermissionGroup{
	{
		Name: "仪表盘",
		Sort: 10,
		Permissions: []model.Permission{
			{Code: "system:dashboard:view", Name: "仪表盘", Sort: 10},
		},
	},
	{
		Name: "账号管理",
		Sort: 100,
		Permissions: []model.Permission{
			{Code: "system:account:list", Name: "账号管理", Sort: 100},
			{Code: "system:account:read", Name: "查看账号", Sort: 101},
			{Code: "system:account:create", Name: "新增账号", Sort: 102},
			{Code: "system:account:update", Name: "编辑账号", Sort: 103},
			{Code: "system:account:delete", Name: "删除账号", Sort: 104},
			{Code: "system:account:reset-password", Name: "重置密码", Sort: 105},
			{Code: "system:account:reset-passkey", Name: "重置 Passkey", Sort: 106},
			{Code: "system:account:assign-role", Name: "分配角色", Sort: 107},
		},
	},
	{
		Name: "角色管理",
		Sort: 200,
		Permissions: []model.Permission{
			{Code: "system:role:list", Name: "角色管理", Sort: 200},
			{Code: "system:role:create", Name: "新增角色", Sort: 201},
			{Code: "system:role:update", Name: "编辑角色", Sort: 202},
			{Code: "system:role:delete", Name: "删除角色", Sort: 203},
			{Code: "system:role:assign-permission", Name: "分配权限", Sort: 204},
		},
	},
	{
		Name: "权限管理",
		Sort: 250,
		Permissions: []model.Permission{
			{Code: "system:permission:list", Name: "权限管理", Sort: 250},
			{Code: "system:permission:create", Name: "新增权限", Sort: 251},
			{Code: "system:permission:update", Name: "编辑权限", Sort: 252},
			{Code: "system:permission:delete", Name: "删除权限", Sort: 253},
			{Code: "system:permission-group:list", Name: "查看分组", Sort: 254},
			{Code: "system:permission-group:create", Name: "新增分组", Sort: 255},
			{Code: "system:permission-group:update", Name: "编辑分组", Sort: 256},
			{Code: "system:permission-group:delete", Name: "删除分组", Sort: 257},
		},
	},
	{
		Name: "部门管理",
		Sort: 300,
		Permissions: []model.Permission{
			{Code: "system:dept:list", Name: "部门管理", Sort: 300},
			{Code: "system:dept:create", Name: "新增部门", Sort: 301},
			{Code: "system:dept:update", Name: "编辑部门", Sort: 302},
			{Code: "system:dept:delete", Name: "删除部门", Sort: 303},
		},
	},
	{
		Name: "行政区划",
		Sort: 400,
		Permissions: []model.Permission{
			{Code: "system:region:list", Name: "行政区划", Sort: 400},
			{Code: "system:region:create", Name: "新增行政区划", Sort: 401},
			{Code: "system:region:update", Name: "编辑行政区划", Sort: 402},
			{Code: "system:region:delete", Name: "删除行政区划", Sort: 403},
		},
	},
	{
		Name: "渠道管理",
		Sort: 500,
		Permissions: []model.Permission{
			{Code: "system:channel:list", Name: "渠道管理", Sort: 500},
			{Code: "system:channel:create", Name: "新增渠道", Sort: 501},
			{Code: "system:channel:update", Name: "编辑渠道", Sort: 502},
			{Code: "system:channel:delete", Name: "删除渠道", Sort: 503},
		},
	},
	{
		Name: "开放平台",
		Sort: 600,
		Permissions: []model.Permission{
			{Code: "oauth:client:list", Name: "OAuth 客户端", Sort: 600},
			{Code: "oauth:client:create", Name: "新增客户端", Sort: 601},
			{Code: "oauth:client:update", Name: "编辑客户端", Sort: 602},
			{Code: "oauth:client:delete", Name: "删除客户端", Sort: 603},
			{Code: "oauth:client:rotate-secret", Name: "重置密钥", Sort: 604},
			{Code: "oauth:consent:list", Name: "用户授权", Sort: 610},
			{Code: "oauth:consent:revoke", Name: "撤销授权", Sort: 611},
			{Code: "oauth:token:list", Name: "访问令牌", Sort: 620},
			{Code: "oauth:token:revoke", Name: "撤销令牌", Sort: 621},
		},
	},
	{
		Name: "用户管理",
		Sort: 700,
		Permissions: []model.Permission{
			{Code: "system:user:list", Name: "用户列表", Sort: 700},
			{Code: "system:user:create", Name: "新增用户", Sort: 701},
			{Code: "system:user:update", Name: "编辑用户", Sort: 702},
			{Code: "system:user:delete", Name: "删除用户", Sort: 703},
			{Code: "system:user:reset-password", Name: "重置密码", Sort: 704},
			{Code: "system:user:asset-adjust", Name: "资产调账", Sort: 705},
			{Code: "system:user:address", Name: "用户地址", Sort: 706},
			{Code: "system:user-group:list", Name: "用户组", Sort: 710},
			{Code: "system:user-group:create", Name: "新增用户组", Sort: 711},
			{Code: "system:user-group:update", Name: "编辑用户组", Sort: 712},
			{Code: "system:user-group:delete", Name: "删除用户组", Sort: 713},
			{Code: "system:user-session:list", Name: "用户会话", Sort: 720},
			{Code: "system:user-session:delete", Name: "强制下线", Sort: 721},
		},
	},
	{
		Name: "会员签到",
		Sort: 730,
		Permissions: []model.Permission{
			{Code: "checkin:overview", Name: "会员签到", Sort: 730},
			{Code: "checkin:records", Name: "签到记录", Sort: 731},
		},
	},
	{
		Name: "支付管理",
		Sort: 800,
		Permissions: []model.Permission{
			{Code: "payment:intent:list", Name: "支付意图", Sort: 800},
			{Code: "payment:intent:read", Name: "查看支付详情", Sort: 801},
			{Code: "payment:transaction:list", Name: "支付交易", Sort: 802},
			{Code: "payment:refund:list", Name: "退款记录", Sort: 803},
			{Code: "payment:refund:create", Name: "发起退款", Sort: 804},
		},
	},
	{
		Name: "安全审计",
		Sort: 900,
		Permissions: []model.Permission{
			{Code: "system:audit:operation:list", Name: "操作日志", Sort: 900},
			{Code: "system:audit:login:list", Name: "登录日志", Sort: 901},
			{Code: "system:session:list", Name: "在线账号", Sort: 902},
			{Code: "system:session:delete", Name: "强制下线", Sort: 903},
		},
	},
	{
		Name: "定时任务",
		Sort: 1000,
		Permissions: []model.Permission{
			{Code: "system:task:list", Name: "定时任务", Sort: 1000},
			{Code: "system:task:create", Name: "新增任务", Sort: 1001},
			{Code: "system:task:update", Name: "编辑任务", Sort: 1002},
			{Code: "system:task:delete", Name: "删除任务", Sort: 1003},
			{Code: "system:task:run", Name: "执行任务", Sort: 1004},
		},
	},
	{
		Name: "附件管理",
		Sort: 1010,
		Permissions: []model.Permission{
			{Code: "system:attachment:list", Name: "附件管理", Sort: 1010},
			{Code: "system:attachment:delete", Name: "删除附件", Sort: 1011},
		},
	},
}

// Permissions 确保内置权限目录存在。
// 按权限码补齐缺失的内置分组与权限；已存在的数据不覆盖名称、排序与启停状态。
type Permissions struct{}

// Name 返回步骤名。
func (s *Permissions) Name() string { return "permissions" }

// Run 执行内置权限初始化。
func (s *Permissions) Run(ctx context.Context, database *gorm.DB) error {
	return database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existingCodes []string
		if err := tx.Model(&model.Permission{}).Pluck("code", &existingCodes).Error; err != nil {
			return fmt.Errorf("查询内置权限失败: %w", err)
		}
		existing := make(map[string]bool, len(existingCodes))
		for _, code := range existingCodes {
			existing[code] = true
		}

		type missingGroup struct {
			name        string
			sort        int
			permissions []model.Permission
		}
		seen := make(map[string]bool, len(existingCodes))
		var groupsToInsert []missingGroup
		for _, group := range builtinPermissionGroups {
			var missing []model.Permission
			for _, perm := range group.Permissions {
				if seen[perm.Code] {
					return fmt.Errorf("内置权限码重复: %q", perm.Code)
				}
				seen[perm.Code] = true
				if existing[perm.Code] {
					continue
				}
				perm.Status = model.StatusEnabled
				perm.BuiltIn = true
				missing = append(missing, perm)
			}
			if len(missing) > 0 {
				groupsToInsert = append(groupsToInsert, missingGroup{
					name: group.Name, sort: group.Sort, permissions: missing,
				})
			}
		}
		if len(groupsToInsert) == 0 {
			return nil
		}

		var groups []model.PermissionGroup
		if err := tx.Find(&groups).Error; err != nil {
			return fmt.Errorf("查询权限分组失败: %w", err)
		}
		groupIDs := make(map[string]int64, len(groups))
		for _, group := range groups {
			groupIDs[group.Name] = group.ID
		}

		items := make([]model.Permission, 0)
		for _, entry := range groupsToInsert {
			groupID, ok := groupIDs[entry.name]
			if !ok {
				group := model.PermissionGroup{Name: entry.name, Sort: entry.sort}
				if err := tx.Create(&group).Error; err != nil {
					return fmt.Errorf("创建权限分组 %q 失败: %w", entry.name, err)
				}
				groupID = group.ID
				groupIDs[entry.name] = groupID
			}
			for _, perm := range entry.permissions {
				perm.GroupID = groupID
				items = append(items, perm)
			}
		}
		if err := tx.Create(&items).Error; err != nil {
			return fmt.Errorf("创建内置权限失败: %w", err)
		}
		return nil
	})
}
