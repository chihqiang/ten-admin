import type { Permission } from "@/types/auth";
import { PERMISSIONS } from "@/types/auth";
import type { LucideIcon } from "lucide-react";
import {
  Building2,
  CalendarCheck,
  AlertTriangle,
  ChartNoAxesColumn,
  ClipboardList,
  KeyRound,
  Code2,
  Clock3,
  LayoutDashboard,
  LogIn,
  FolderTree,
  History,
  Map,
  Menu as MenuIcon,
  Package,
  Monitor,
  Paperclip,
  ReceiptText,
  Share2,
  ScrollText,
  Settings2,
  ShieldCheck,
  UserCog,
  Wallet,
  UserRound,
  Users,
  Wrench,
} from "lucide-react";

/** 页面路径常量。与后端菜单的 Path 保持一致（database/seed/menus.go）。 */
export const ROUTES = {
  home: "/",
  dashboard: "/dashboard",
  profile: "/profile",
  accounts: "/access/account",
  roles: "/access/role",
  menus: "/access/menu",
  depts: "/access/dept",
  regions: "/settings/region",
  channels: "/settings/channel",
  oauthClients: "/open/oauth",
  oauthConsents: "/open/consent",
  oauthTokens: "/open/token",
  users: "/user/list",
  userGroups: "/user/group",
  userSessions: "/user/session",
  operation: "/security/operation",
  loginLog: "/security/login",
  online: "/security/online",
  tasks: "/ops/task",
  attachments: "/ops/attachment",
  checkin: "/user/checkin",
  checkinRecords: "/user/checkin/records",
  paymentIntents: "/payment/intents",
  paymentTransactions: "/payment/transactions",
  paymentRefunds: "/payment/refunds",
  login: "/login",
} as const;

/** 一级分组默认图标；未配置 menu.icon 时使用。 */
export const GROUP_ICONS: Record<string, LucideIcon> = {
  "/access": ShieldCheck,
  "/settings": Settings2,
  "/system": Settings2,
  "/user": Users,
  "/security": ShieldCheck,
  "/ops": Wrench,
};

/** 数据库 menu.icon 允许使用的 Lucide 组件名。 */
export const MENU_ICONS: Record<string, LucideIcon> = {
  LayoutDashboard,
  Users,
  ShieldCheck,
  Building2,
  FolderTree,
  History,
  Map,
  Menu: MenuIcon,
  Package,
  ReceiptText,
  Share2,
  UserCog,
  Monitor,
  ScrollText,
  LogIn,
  Clock3,
  Paperclip,
  Wallet,
  UserRound,
  CalendarCheck,
  AlertTriangle,
  ChartNoAxesColumn,
  ClipboardList,
  KeyRound,
  Code2,
};

/**
 * 页面元数据。
 *
 * title 用于标签页与文档标题兜底；
 * permissions 是访问该页面所需的权限码，任意一个命中即可；
 * icon 用于侧边栏展示。
 */
export interface RouteMeta {
  readonly title: string;
  readonly permissions: readonly Permission[];
  readonly icon: LucideIcon;
}

/**
 * 路径 → 页面元数据，是前端路由标题、权限与图标的唯一来源。
 *
 * 权限码与接口守卫使用的 system:<资源>:<动作> 保持一致。
 */
export const ROUTE_META = {
  // 首页只做跳转，所有登录用户可访问。
  [ROUTES.home]: {
    title: "首页",
    permissions: [],
    icon: LayoutDashboard,
  },
  [ROUTES.dashboard]: {
    title: "仪表盘",
    permissions: [PERMISSIONS.dashboardView],
    icon: LayoutDashboard,
  },
  [ROUTES.accounts]: {
    title: "账号管理",
    permissions: [PERMISSIONS.accountList],
    icon: Users,
  },
  [ROUTES.roles]: {
    title: "角色管理",
    permissions: [PERMISSIONS.roleList],
    icon: ShieldCheck,
  },
  [ROUTES.depts]: {
    title: "部门管理",
    permissions: [PERMISSIONS.deptList],
    icon: Building2,
  },
  [ROUTES.regions]: {
    title: "行政区划",
    permissions: [PERMISSIONS.regionList],
    icon: Map,
  },
  [ROUTES.channels]: {
    title: "渠道管理",
    permissions: [PERMISSIONS.channelList],
    icon: Share2,
  },
  [ROUTES.menus]: {
    title: "菜单管理",
    permissions: [PERMISSIONS.menuList],
    icon: MenuIcon,
  },
  [ROUTES.users]: {
    title: "用户列表",
    permissions: [PERMISSIONS.userList],
    icon: Users,
  },
  [ROUTES.userGroups]: {
    title: "用户组",
    permissions: [PERMISSIONS.userGroupList],
    icon: UserCog,
  },
  [ROUTES.userSessions]: {
    title: "用户会话",
    permissions: [PERMISSIONS.userSessionList],
    icon: Monitor,
  },
  [ROUTES.operation]: {
    title: "操作日志",
    permissions: [PERMISSIONS.auditOperationList],
    icon: ScrollText,
  },
  [ROUTES.loginLog]: {
    title: "登录日志",
    permissions: [PERMISSIONS.auditLoginList],
    icon: LogIn,
  },
  [ROUTES.online]: {
    title: "在线账号",
    permissions: [PERMISSIONS.sessionList],
    icon: Monitor,
  },
  [ROUTES.tasks]: {
    title: "定时任务",
    permissions: [PERMISSIONS.taskList],
    icon: Clock3,
  },
  [ROUTES.attachments]: {
    title: "附件管理",
    permissions: [PERMISSIONS.attachmentList],
    icon: Paperclip,
  },
  [ROUTES.checkin]: {
    title: "会员签到",
    permissions: [PERMISSIONS.checkinOverview],
    icon: CalendarCheck,
  },
  [ROUTES.oauthClients]: {
    title: "OAuth 客户端",
    permissions: [PERMISSIONS.oauthClientList],
    icon: ShieldCheck,
  },
  [ROUTES.oauthConsents]: {
    title: "用户授权",
    permissions: [PERMISSIONS.oauthConsentList],
    icon: ShieldCheck,
  },
  [ROUTES.oauthTokens]: {
    title: "访问令牌",
    permissions: [PERMISSIONS.oauthTokenList],
    icon: KeyRound,
  },
  [ROUTES.paymentIntents]: {
    title: "支付意图",
    permissions: [PERMISSIONS.paymentIntentList],
    icon: ReceiptText,
  },
  [ROUTES.paymentTransactions]: {
    title: "支付交易",
    permissions: [PERMISSIONS.paymentTransactionList],
    icon: Wallet,
  },
  [ROUTES.paymentRefunds]: {
    title: "退款记录",
    permissions: [PERMISSIONS.paymentRefundList],
    icon: ReceiptText,
  },
  [ROUTES.checkinRecords]: {
    title: "签到记录",
    permissions: [PERMISSIONS.checkinRecords],
    icon: ClipboardList,
  },
  // 个人中心不在侧边栏展示，但需要权限映射与标题兜底。
  [ROUTES.profile]: {
    title: "个人中心",
    permissions: [],
    icon: UserRound,
  },
} as const satisfies Record<string, RouteMeta>;

/** 已登记元数据的页面路径。 */
export type RoutePath = keyof typeof ROUTE_META;

/** 详情页按列表路径前缀继承权限；避免 `/payment/intents/{id}` 落到默认放行。 */
const ROUTE_PREFIX_PERMISSIONS: readonly [string, readonly Permission[]][] = [
  ["/payment/intents/", [PERMISSIONS.paymentIntentRead] as const],
];

/** 返回页面所需权限码；未登记的路径返回 undefined。 */
export function routePermissions(pathname: string): readonly string[] | undefined {
  const direct = ROUTE_META[pathname as RoutePath]?.permissions;
  if (direct) return direct;
  for (const [prefix, permissions] of ROUTE_PREFIX_PERMISSIONS) {
    if (pathname.startsWith(prefix)) return permissions;
  }
  return undefined;
}

/** 返回页面图标；未登记的路径返回 undefined。 */
export function routeIcon(pathname: string): LucideIcon | undefined {
  return ROUTE_META[pathname as RoutePath]?.icon;
}

/** 返回一级分组的默认图标；支持按路径前缀匹配。 */
export function groupIcon(pathname: string): LucideIcon | undefined {
  if (GROUP_ICONS[pathname]) return GROUP_ICONS[pathname];
  for (const [prefix, icon] of Object.entries(GROUP_ICONS)) {
    if (pathname.startsWith(`${prefix}/`)) return icon;
  }
  return undefined;
}

/** 优先使用数据库菜单配置的图标，未知或为空时回退到路径图标。 */
export function menuIcon(icon: string | undefined, pathname: string): LucideIcon | undefined {
  if (icon && Object.prototype.hasOwnProperty.call(MENU_ICONS, icon)) {
    return MENU_ICONS[icon];
  }
  return routeIcon(pathname);
}

/** 返回页面标题；未登记的路径返回 undefined。 */
export function routeTitle(pathname: string): string | undefined {
  return ROUTE_META[pathname as RoutePath]?.title;
}
