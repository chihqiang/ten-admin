/** 认证状态在 localStorage 中的存储键。 */
export const AUTH_STORAGE_KEY = "ten-admin-auth";

/** 「记住账号」在 localStorage 中的存储键。 */
export const REMEMBERED_USERNAME_KEY = "ten-admin-remembered-username";

/**
 * 前端使用的权限码，与后端 core/permission/permission.go 保持一致。
 *
 * 路由级权限在 types/route.ts 的 ROUTE_META 中引用这些常量；页面内的按钮、
 * 操作权限也统一从这里取，避免在组件里散落权限码字符串。
 */
export const PERMISSIONS = {
  dashboardView: "system:dashboard:view",

  accountList: "system:account:list",
  accountRead: "system:account:read",
  accountCreate: "system:account:create",
  accountUpdate: "system:account:update",
  accountDelete: "system:account:delete",
  accountResetPassword: "system:account:reset-password",
  accountResetPasskey: "system:account:reset-passkey",
  accountAssignRole: "system:account:assign-role",

  roleList: "system:role:list",
  roleCreate: "system:role:create",
  roleUpdate: "system:role:update",
  roleDelete: "system:role:delete",
  roleAssignMenu: "system:role:assign-menu",

  deptList: "system:dept:list",
  deptCreate: "system:dept:create",
  deptUpdate: "system:dept:update",
  deptDelete: "system:dept:delete",

  channelList: "system:channel:list",
  channelCreate: "system:channel:create",
  channelUpdate: "system:channel:update",
  channelDelete: "system:channel:delete",

  regionList: "system:region:list",
  regionCreate: "system:region:create",
  regionUpdate: "system:region:update",
  regionDelete: "system:region:delete",

  oauthClientList: "oauth:client:list",
  oauthClientCreate: "oauth:client:create",
  oauthClientUpdate: "oauth:client:update",
  oauthClientDelete: "oauth:client:delete",
  oauthClientRotateSecret: "oauth:client:rotate-secret",
  oauthConsentList: "oauth:consent:list",
  oauthConsentRevoke: "oauth:consent:revoke",
  oauthTokenList: "oauth:token:list",
  oauthTokenRevoke: "oauth:token:revoke",

  menuList: "system:menu:list",
  menuCreate: "system:menu:create",
  menuUpdate: "system:menu:update",
  menuDelete: "system:menu:delete",

  auditOperationList: "system:audit:operation:list",
  auditLoginList: "system:audit:login:list",

  sessionList: "system:session:list",
  sessionDelete: "system:session:delete",

  taskList: "system:task:list",
  taskCreate: "system:task:create",
  taskUpdate: "system:task:update",
  taskDelete: "system:task:delete",
  taskRun: "system:task:run",

  attachmentList: "system:attachment:list",
  attachmentDelete: "system:attachment:delete",

  userList: "system:user:list",
  userCreate: "system:user:create",
  userUpdate: "system:user:update",
  userDelete: "system:user:delete",
  userResetPassword: "system:user:reset-password",
  userAssetAdjust: "system:user:asset-adjust",

  paymentIntentList: "payment:intent:list",
  paymentIntentRead: "payment:intent:read",
  paymentTransactionList: "payment:transaction:list",
  paymentRefundList: "payment:refund:list",
  paymentRefundCreate: "payment:refund:create",

  userSessionList: "system:user-session:list",
  userSessionDelete: "system:user-session:delete",

  userGroupList: "system:user-group:list",
  userGroupCreate: "system:user-group:create",
  userGroupUpdate: "system:user-group:update",
  userGroupDelete: "system:user-group:delete",

  checkinOverview: "checkin:overview",
  checkinRecords: "checkin:records",
} as const;

/** 权限码字面量联合类型。 */
export type Permission = (typeof PERMISSIONS)[keyof typeof PERMISSIONS];
