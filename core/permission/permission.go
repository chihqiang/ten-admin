package permission

const (
	// DashboardView 是「仪表盘」菜单、仪表盘与系统监控接口的权限码。
	DashboardView = "system:dashboard:view"

	// AccountList 是「账号管理」菜单与账号列表接口 GET /accounts 的权限码。
	AccountList = "system:account:list"
	// AccountRead 是账号详情接口 GET /accounts/{id} 的权限码。
	AccountRead = "system:account:read"
	// AccountCreate 是新增账号接口 POST /accounts 的权限码。
	AccountCreate = "system:account:create"
	// AccountUpdate 是编辑账号 PUT /accounts/{id} 与启用/禁用 PUT /accounts/{id}/status 的权限码。
	AccountUpdate = "system:account:update"
	// AccountDelete 是删除账号接口 DELETE /accounts/{id} 的权限码。
	AccountDelete = "system:account:delete"
	// AccountResetPassword 是管理员重置密码接口 PUT /accounts/{id}/password 的权限码。
	AccountResetPassword = "system:account:reset-password"
	// AccountResetPasskey 是管理员重置账号 Passkey 接口 DELETE /accounts/{id}/passkeys 的权限码。
	AccountResetPasskey = "system:account:reset-passkey"
	// AccountAssignRole 是分配账号角色接口 PUT /accounts/{id}/roles 的权限码。
	AccountAssignRole = "system:account:assign-role"

	// RoleList 是「角色管理」菜单、角色列表 GET /roles 与角色详情 GET /roles/{id} 的权限码。
	RoleList = "system:role:list"
	// RoleCreate 是新增角色接口 POST /roles 的权限码。
	RoleCreate = "system:role:create"
	// RoleUpdate 是编辑角色接口 PUT /roles/{id} 的权限码。
	RoleUpdate = "system:role:update"
	// RoleDelete 是删除角色接口 DELETE /roles/{id} 的权限码。
	RoleDelete = "system:role:delete"
	// RoleAssignMenu 是分配角色菜单接口 PUT /roles/{id}/menus 的权限码。
	RoleAssignMenu = "system:role:assign-menu"

	// DeptList 是「部门管理」菜单、部门树 GET /depts 与部门详情 GET /depts/{id} 的权限码。
	DeptList = "system:dept:list"
	// DeptCreate 是新增部门接口 POST /depts 的权限码。
	DeptCreate = "system:dept:create"
	// DeptUpdate 是编辑部门接口 PUT /depts/{id} 的权限码。
	DeptUpdate = "system:dept:update"
	// DeptDelete 是删除部门接口 DELETE /depts/{id} 的权限码。
	DeptDelete = "system:dept:delete"

	// RegionList 是「行政区划」菜单与行政区划树 GET /system/regions 的权限码。
	RegionList = "system:region:list"
	// RegionCreate 是新增行政区划 POST /system/regions 的权限码。
	RegionCreate = "system:region:create"
	// RegionUpdate 是编辑行政区划 PUT /system/regions/{id} 的权限码。
	RegionUpdate = "system:region:update"
	// RegionDelete 是删除行政区划 DELETE /system/regions/{id} 的权限码。
	RegionDelete = "system:region:delete"

	// ChannelList 是「渠道管理」菜单与渠道列表 GET /channels 的权限码。
	ChannelList = "system:channel:list"
	// ChannelCreate 是新增渠道 POST /channels 的权限码。
	ChannelCreate = "system:channel:create"
	// ChannelUpdate 是编辑渠道 PUT /channels/{id} 的权限码。
	ChannelUpdate = "system:channel:update"
	// ChannelDelete 是删除渠道 DELETE /channels/{id} 的权限码。
	ChannelDelete = "system:channel:delete"

	// MenuList 是「菜单管理」菜单、菜单树 GET /menus 与菜单详情 GET /menus/{id} 的权限码。
	MenuList = "system:menu:list"
	// MenuCreate 是新增菜单接口 POST /menus 的权限码。
	MenuCreate = "system:menu:create"
	// MenuUpdate 是编辑菜单接口 PUT /menus/{id} 的权限码。
	MenuUpdate = "system:menu:update"
	// MenuDelete 是删除菜单接口 DELETE /menus/{id} 的权限码。
	MenuDelete = "system:menu:delete"

	// AuditOperationList 是「操作日志」菜单与操作日志列表
	// GET /audit/operations 的权限码。
	AuditOperationList = "system:audit:operation:list"
	// AuditLoginList 是登录日志列表 GET /audit/logins 的权限码。
	AuditLoginList = "system:audit:login:list"

	// SessionList 是「在线账号」菜单与在线会话列表 GET /sessions 的权限码。
	SessionList = "system:session:list"
	// SessionDelete 是强制下线 DELETE /sessions/{id} 与
	// DELETE /sessions/account/{accountId} 的权限码。
	SessionDelete = "system:session:delete"

	// TaskList 是「定时任务」菜单、任务列表与执行记录的权限码。
	TaskList = "system:task:list"
	// TaskCreate 是新增任务 POST /tasks 的权限码。
	TaskCreate = "system:task:create"
	// TaskUpdate 是编辑任务 PUT /tasks/{id} 的权限码。
	TaskUpdate = "system:task:update"
	// TaskDelete 是删除任务 DELETE /tasks/{id} 的权限码。
	TaskDelete = "system:task:delete"
	// TaskRun 是手动执行任务 POST /tasks/{id}/run 的权限码。
	TaskRun = "system:task:run"

	// PaymentIntentList 是「支付意图」菜单与列表接口的权限码。
	PaymentIntentList = "payment:intent:list"
	// PaymentIntentRead 是支付意图详情接口的权限码。
	PaymentIntentRead = "payment:intent:read"
	// PaymentTransactionList 是「支付交易」菜单与列表接口的权限码。
	PaymentTransactionList = "payment:transaction:list"
	// PaymentRefundCreate 是支付详情发起退款的权限码。
	PaymentRefundCreate = "payment:refund:create"
	// PaymentRefundList 是「退款记录」菜单与列表接口的权限码。
	PaymentRefundList = "payment:refund:list"

	// UserList 是「用户列表」菜单与用户列表 GET /users 的权限码。
	UserList = "system:user:list"
	// UserCreate 是新增用户 POST /users 的权限码。
	UserCreate = "system:user:create"
	// UserUpdate 是编辑用户、启用/禁用用户 PUT /users/{id} 的权限码。
	UserUpdate = "system:user:update"
	// UserDelete 是删除用户 DELETE /users/{id} 的权限码。
	UserDelete = "system:user:delete"
	// UserResetPassword 是重置用户密码 PUT /users/{id}/password 的权限码。
	UserResetPassword = "system:user:reset-password"
	// UserAssetAdjust 是后台资产调账（余额/积分）接口 PUT /users/{id}/asset 的权限码。
	UserAssetAdjust = "system:user:asset-adjust"
	// UserAddressManage 是后台代用户管理收货地址的权限码。
	UserAddressManage = "system:user:address"

	// UserSessionList 是「用户会话」菜单与用户会话列表 GET /user-sessions 的权限码。
	UserSessionList = "system:user-session:list"
	// UserSessionDelete 是强制下线用户会话 DELETE /user-sessions/{id} 的权限码。
	UserSessionDelete = "system:user-session:delete"

	// UserGroupList 是「用户组」菜单与用户组列表 GET /user-groups 的权限码。
	UserGroupList = "system:user-group:list"
	// UserGroupCreate 是新增用户组 POST /user-groups 的权限码。
	UserGroupCreate = "system:user-group:create"
	// UserGroupUpdate 是编辑用户组 PUT /user-groups/{id} 的权限码。
	UserGroupUpdate = "system:user-group:update"
	// UserGroupDelete 是删除用户组 DELETE /user-groups/{id} 的权限码。
	UserGroupDelete = "system:user-group:delete"

	// AttachmentList 是「附件管理」菜单与附件列表 GET /attachments 的权限码。
	AttachmentList = "system:attachment:list"
	// AttachmentDelete 是删除附件 DELETE /attachments/{id} 的权限码。
	AttachmentDelete = "system:attachment:delete"

	// OAuthClientList 是 OAuth 客户端列表权限。
	OAuthClientList = "oauth:client:list"
	// OAuthClientCreate 是创建 OAuth 客户端权限。
	OAuthClientCreate = "oauth:client:create"
	// OAuthClientUpdate 是更新 OAuth 客户端权限。
	OAuthClientUpdate = "oauth:client:update"
	// OAuthClientDelete 是删除 OAuth 客户端权限。
	OAuthClientDelete = "oauth:client:delete"
	// OAuthClientRotateSecret 是重置客户端密钥权限。
	OAuthClientRotateSecret = "oauth:client:rotate-secret"
	// OAuthConsentList 是授权列表权限。
	OAuthConsentList = "oauth:consent:list"
	// OAuthConsentRevoke 是撤销授权权限。
	OAuthConsentRevoke = "oauth:consent:revoke"
	// OAuthTokenList 是访问令牌列表权限。
	OAuthTokenList = "oauth:token:list"
	// OAuthTokenRevoke 是撤销访问令牌权限。
	OAuthTokenRevoke = "oauth:token:revoke"
	// CheckinOverview 是「会员签到」菜单与签到概览接口的权限码。
	CheckinOverview = "checkin:overview"
	// CheckinRecords 是签到记录接口的权限码。
	CheckinRecords = "checkin:records"
)
