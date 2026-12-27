import type { LucideIcon } from "lucide-react";
import {
  Building2,
  CalendarCheck,
  ClipboardList,
  Clock3,
  Code2,
  KeyRound,
  LayoutDashboard,
  LogIn,
  Map as MapIcon,
  Monitor,
  Paperclip,
  ReceiptText,
  ScrollText,
  Settings2,
  Share2,
  ShieldCheck,
  UserCog,
  UserRound,
  Users,
  Wallet,
  Wrench,
} from "lucide-react";

/** 前端静态导航节点；导航、页面权限与标题统一由前端配置控制。 */
export interface NavNode {
  /** 稳定标识，用于展开状态与列表 key。 */
  id: string;
  /** 展示名称。 */
  name: string;
  /** 路由路径；分组节点为分组前缀。 */
  path: string;
  /** 图标。 */
  icon: LucideIcon;
  /** 访问该节点所需权限码。 */
  permission?: string;
  /** 是否隐藏。 */
  hidden?: boolean;
  /** 是否仅超级管理员可见。 */
  superOnly?: boolean;
  /** 子节点。 */
  children?: NavNode[];
}

interface RouteMeta {
  title: string;
  icon: LucideIcon;
}

/** 页面路径常量。 */
export const ROUTES = {
  home: "/",
  dashboard: "/dashboard",
  profile: "/profile",
  accounts: "/access/account",
  roles: "/access/role",
  permissions: "/access/permission",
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

/** 静态导航配置，权限码直接配置在节点上。 */
export const NAV_DEFINITION: readonly NavNode[] = [
  {
    id: "dashboard",
    name: "概览",
    path: ROUTES.dashboard,
    icon: LayoutDashboard,
    permission: "system:dashboard:view",
  },
  {
    id: "accounts",
    name: "账号管理",
    path: "/access",
    icon: UserCog,
    children: [
      {
        id: "account",
        name: "账号管理",
        path: ROUTES.accounts,
        icon: Users,
        permission: "system:account:list",
      },
      {
        id: "online",
        name: "账号在线会话",
        path: ROUTES.online,
        icon: Monitor,
        permission: "system:session:list",
      },
    ],
  },
  {
    id: "access",
    name: "权限管理",
    path: "/access",
    icon: ShieldCheck,
    children: [
      {
        id: "role",
        name: "角色管理",
        path: ROUTES.roles,
        icon: ShieldCheck,
        permission: "system:role:list",
      },
      {
        id: "permission",
        name: "权限管理",
        path: ROUTES.permissions,
        icon: ShieldCheck,
        permission: "system:permission:list",
      },
      {
        id: "dept",
        name: "部门管理",
        path: ROUTES.depts,
        icon: Building2,
        permission: "system:dept:list",
      },
    ],
  },
  {
    id: "user",
    name: "用户管理",
    path: "/user",
    icon: Users,
    children: [
      {
        id: "user-list",
        name: "用户列表",
        path: ROUTES.users,
        icon: Users,
        permission: "system:user:list",
      },
      {
        id: "user-group",
        name: "用户组",
        path: ROUTES.userGroups,
        icon: UserCog,
        permission: "system:user-group:list",
      },
    ],
  },
  {
    id: "user-sessions",
    name: "会话管理",
    path: "/user",
    icon: Monitor,
    children: [
      {
        id: "user-session",
        name: "用户在线会话",
        path: ROUTES.userSessions,
        icon: Monitor,
        permission: "system:user-session:list",
      },
    ],
  },
  {
    id: "member",
    name: "会员运营",
    path: "/member",
    icon: CalendarCheck,
    children: [
      {
        id: "checkin",
        name: "会员签到",
        path: ROUTES.checkin,
        icon: CalendarCheck,
        permission: "checkin:overview",
      },
    ],
  },
  {
    id: "payment",
    name: "财务",
    path: "/payment",
    icon: ReceiptText,
    children: [
      {
        id: "payment-intent",
        name: "支付意图",
        path: ROUTES.paymentIntents,
        icon: ReceiptText,
        permission: "payment:intent:list",
      },
      {
        id: "payment-transaction",
        name: "支付交易",
        path: ROUTES.paymentTransactions,
        icon: Wallet,
        permission: "payment:transaction:list",
      },
      {
        id: "payment-refund",
        name: "退款记录",
        path: ROUTES.paymentRefunds,
        icon: ReceiptText,
        permission: "payment:refund:list",
      },
    ],
  },
  {
    id: "settings",
    name: "基础设置",
    path: "/settings",
    icon: Settings2,
    children: [
      {
        id: "channel",
        name: "渠道管理",
        path: ROUTES.channels,
        icon: Share2,
        permission: "system:channel:list",
      },
      {
        id: "region",
        name: "行政区划",
        path: ROUTES.regions,
        icon: MapIcon,
        permission: "system:region:list",
      },
    ],
  },
  {
    id: "tools",
    name: "系统工具",
    path: "/ops",
    icon: Wrench,
    children: [
      {
        id: "task",
        name: "定时任务",
        path: ROUTES.tasks,
        icon: Clock3,
        permission: "system:task:list",
      },
      {
        id: "attachment",
        name: "附件管理",
        path: ROUTES.attachments,
        icon: Paperclip,
        permission: "system:attachment:list",
      },
    ],
  },
  {
    id: "open",
    name: "开放平台",
    path: "/open",
    icon: Code2,
    children: [
      {
        id: "oauth-client",
        name: "OAuth 客户端",
        path: ROUTES.oauthClients,
        icon: ShieldCheck,
        permission: "oauth:client:list",
      },
      {
        id: "oauth-consent",
        name: "用户授权",
        path: ROUTES.oauthConsents,
        icon: ShieldCheck,
        permission: "oauth:consent:list",
      },
      {
        id: "oauth-token",
        name: "访问令牌",
        path: ROUTES.oauthTokens,
        icon: KeyRound,
        permission: "oauth:token:list",
      },
    ],
  },
  {
    id: "security",
    name: "安全审计",
    path: "/security",
    icon: ShieldCheck,
    children: [
      {
        id: "operation",
        name: "操作日志",
        path: ROUTES.operation,
        icon: ScrollText,
        permission: "system:audit:operation:list",
      },
      {
        id: "login-log",
        name: "登录日志",
        path: ROUTES.loginLog,
        icon: LogIn,
        permission: "system:audit:login:list",
      },
    ],
  },
  // 以下页面不在侧边栏展示，但参与页面标题与权限判断。
  {
    id: "home",
    name: "首页",
    path: ROUTES.home,
    icon: LayoutDashboard,
    hidden: true,
  },
  {
    id: "profile",
    name: "个人中心",
    path: ROUTES.profile,
    icon: UserRound,
    hidden: true,
  },
  {
    id: "checkin-records",
    name: "签到记录",
    path: ROUTES.checkinRecords,
    icon: ClipboardList,
    permission: "checkin:records",
    hidden: true,
  },
];

/** 左侧一级导航分段定义；把顶层分组归入主段，用于两级侧栏。 */
export interface NavSection {
  key: string;
  /** 一级导航短标签。 */
  label: string;
  icon: LucideIcon;
  /** 该主段包含的顶层导航分组 id。 */
  groupIds: readonly string[];
}

/** 一级导航分段：数组顺序即侧栏 Rail 的展示顺序。 */
export const NAV_SECTIONS: readonly NavSection[] = [
  { key: "user", label: "用户", icon: Users, groupIds: ["user", "user-sessions"] },
  { key: "operations", label: "运营", icon: CalendarCheck, groupIds: ["member"] },
  { key: "payment", label: "财务", icon: ReceiptText, groupIds: ["payment"] },
  { key: "access", label: "账户", icon: ShieldCheck, groupIds: ["accounts", "access"] },
  {
    key: "system",
    label: "系统",
    icon: Settings2,
    groupIds: ["settings", "tools", "security", "open"],
  },
];

/** 主段及其下当前账号可见的分组。 */
export interface NavSectionEntry {
  section: NavSection;
  groups: NavNode[];
}

/** 按可见导航树生成主段列表，过滤掉没有任何可见分组的主段。 */
export function buildNavSections(nodes: readonly NavNode[]): NavSectionEntry[] {
  const byId = new Map(nodes.map((node) => [node.id, node]));
  return NAV_SECTIONS.map((section) => ({
    section,
    groups: section.groupIds
      .map((id) => byId.get(id))
      .filter((group): group is NavNode => Boolean(group && group.children && group.children.length > 0)),
  })).filter((entry) => entry.groups.length > 0);
}

/** 路径 → 页面标题与图标，由导航配置派生，不包含分组节点。 */
const ROUTE_META: Record<string, RouteMeta> = Object.fromEntries(
  flattenNav(NAV_DEFINITION)
    .filter((node) => !node.children && Boolean(node.path))
    .map((node) => [
      node.path,
      {
        title: node.name,
        icon: node.icon,
      },
    ])
);

/** 返回页面标题；未登记的路径返回 undefined。 */
export function routeTitle(pathname: string): string | undefined {
  return ROUTE_META[pathname]?.title;
}

/** 返回页面图标；未登记的路径返回 undefined。 */
export function routeIcon(pathname: string): LucideIcon | undefined {
  return ROUTE_META[pathname]?.icon;
}

/** 按路径查找导航节点。 */
export function findNav(nodes: readonly NavNode[], path: string): NavNode | undefined {
  return flattenNav(nodes).find((node) => node.path === path);
}

/** 查找导航节点从根到当前节点的路径。 */
export function findNavTrail(nodes: readonly NavNode[], path: string): NavNode[] {
  for (const node of nodes) {
    if (node.path === path) return [node];
    const childTrail = findNavTrail(node.children ?? [], path);
    if (childTrail.length > 0) return [node, ...childTrail];
  }
  return [];
}

/** 判断导航路径是否处于激活状态。 */
export function isNavActive(pathname: string, href: string) {
  if (href === "/") return pathname === "/";
  return pathname === href || pathname.startsWith(`${href}/`);
}

/** 把导航树拍平成数组。 */
export function flattenNav(nodes: readonly NavNode[]): NavNode[] {
  return nodes.flatMap((node) => [node, ...flattenNav(node.children ?? [])]);
}
