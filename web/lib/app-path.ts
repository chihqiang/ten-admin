import { ROUTES } from "@/types/route";

/** 管理台挂载路径。与 next.config.ts 的 basePath 保持一致。 */
export const APP_BASE_PATH = "/admin";

/**
 * 统一路径格式。
 *
 * Next 的 usePathname 在不同版本下可能带或不带 basePath，
 * 这里统一去掉，菜单和权限判断只关心业务路径。
 */
export function normalizeAppPath(pathname: string): string {
  if (pathname === APP_BASE_PATH) return "/";
  if (pathname.startsWith(`${APP_BASE_PATH}/`)) {
    return pathname.slice(APP_BASE_PATH.length) || "/";
  }
  return pathname || "/";
}

/**
 * 规范化登录后的回跳地址。
 *
 * 仅接受站内绝对路径；根路径 `/` 只是跳转到仪表盘的中转页，
 * 统一直接落到仪表盘，避免标签栏把 `/` 记成「首页」标签。
 */
export function resolveLoginTarget(target: string | null | undefined): string {
  if (!target || !target.startsWith("/") || target.startsWith("//")) {
    return ROUTES.dashboard;
  }
  const [path] = target.split(/[?#]/, 1);
  if (path === ROUTES.home) {
    return ROUTES.dashboard;
  }
  return target;
}
