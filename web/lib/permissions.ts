import { NAV_DEFINITION, flattenNav, type NavNode } from "@/lib/nav";

/** 导航配置中的页面节点（不含分组与隐藏配置之外的结构）。 */
const LEAF_NODES = flattenNav(NAV_DEFINITION).filter(
  (node) => !node.children && Boolean(node.path)
);

/** 路径 → 页面权限码；由静态导航配置派生，不包含分组节点。 */
const ROUTE_PERMISSIONS = new Map<string, string | undefined>(
  LEAF_NODES.map((node) => [node.path, node.permission] as const)
);

/** 仅超级管理员可访问的页面路径。 */
const ROUTE_SUPER_ONLY = new Set<string>(
  LEAF_NODES.filter((node) => node.superOnly).map((node) => node.path)
);

/** 详情页按列表路径前缀继承权限；避免 `/payment/intents/{id}` 落到默认放行。 */
const ROUTE_PREFIX_PERMISSIONS: readonly [string, readonly string[]][] = [
  ["/payment/intents/", ["payment:intent:read"]],
];

/** 返回页面所需权限码；未登记的路径返回 undefined。 */
export function routePermissions(pathname: string): readonly string[] | undefined {
  if (ROUTE_PERMISSIONS.has(pathname)) {
    const permission = ROUTE_PERMISSIONS.get(pathname);
    return permission ? [permission] : [];
  }
  for (const [prefix, permissions] of ROUTE_PREFIX_PERMISSIONS) {
    if (pathname.startsWith(prefix)) return permissions;
  }
  return undefined;
}

/** 返回页面是否仅超级管理员可访问。 */
export function routeSuperOnly(pathname: string): boolean {
  return ROUTE_SUPER_ONLY.has(pathname);
}

/**
 * 判断当前账号是否有权访问某个页面。
 *
 * 页面权限与标题统一维护在 lib/nav.ts 的导航配置中；未登记的路径默认拒绝，
 * 新增页面必须登记权限码，避免漏配后对所有登录用户开放。
 * 已登记且权限为空的页面（如首页、个人中心）对所有登录用户开放；
 * superOnly 页面只有超管可以访问。
 */
export function canAccessPath(pathname: string, permissions: string[]) {
  // 仅超管页面由调用方通过 isSuper 放行，普通账号一律拒绝。
  if (routeSuperOnly(pathname)) return false;
  const required = routePermissions(pathname);
  if (!required) return false;
  return (
    required.length === 0 ||
    required.some((permission) => permissions.includes(permission))
  );
}

function filterVisible(node: NavNode, permissions: string[], isSuper: boolean): NavNode | null {
  if (node.hidden) return null;
  if (node.children) {
    const children = node.children
      .map((child) => filterVisible(child, permissions, isSuper))
      .filter((child): child is NavNode => child !== null);
    if (children.length === 0) return null;
    return { ...node, children };
  }
  if (!node.path) return null;
  if (isSuper) return node;
  return canAccessPath(node.path, permissions) ? node : null;
}

/** 按当前账号权限过滤静态导航，生成可见导航树。 */
export function buildVisibleNav(permissions: string[], isSuper: boolean): NavNode[] {
  return NAV_DEFINITION.map((node) => filterVisible(node, permissions, isSuper)).filter(
    (node): node is NavNode => node !== null
  );
}
