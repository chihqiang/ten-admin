import { routePermissions } from "@/types/route";

/**
 * 判断当前账号是否有权访问某个页面。
 *
 * 权限与图标的映射统一维护在 types/route.ts；未登记的路径默认放行，
 * 由页面自身的接口权限与 404 兜底。
 */
export function canAccessPath(pathname: string, permissions: string[]) {
  const required = routePermissions(pathname);
  if (!required || required.length === 0) return true;
  return required.some((permission) => permissions.includes(permission));
}
