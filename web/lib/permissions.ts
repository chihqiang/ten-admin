import { routePermissions } from "@/types/route";

/**
 * 判断当前账号是否有权访问某个页面。
 *
 * 权限与图标的映射统一维护在 types/route.ts；未登记的路径默认拒绝，
 * 新增页面必须登记权限码，避免漏配后对所有登录用户开放。
 * 已登记且 permissions 为空的页面（如首页、个人中心）对所有登录用户开放。
 */
export function canAccessPath(pathname: string, permissions: string[]) {
  const required = routePermissions(pathname);
  if (!required) return false;
  return (
    required.length === 0 ||
    required.some((permission) => permissions.includes(permission))
  );
}
