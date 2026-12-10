import type { MenuNode } from "@/api/auth";

/** 把菜单树拍平成数组。 */
export function flattenMenus(menus: MenuNode[]): MenuNode[] {
  return menus.flatMap((menu) => [menu, ...flattenMenus(menu.children ?? [])]);
}

/** 按路径查找菜单。 */
export function findMenu(menus: MenuNode[], path: string): MenuNode | undefined {
  return flattenMenus(menus).find((menu) => menu.path === path);
}

/** 查找菜单从根到当前节点的路径。 */
export function findMenuTrail(menus: MenuNode[], path: string): MenuNode[] {
  for (const menu of menus) {
    if (menu.path === path) return [menu];
    const childTrail = findMenuTrail(menu.children ?? [], path);
    if (childTrail.length > 0) return [menu, ...childTrail];
  }
  return [];
}

/** 判断菜单路径是否处于激活状态。 */
export function isMenuActive(pathname: string, href: string) {
  if (href === "/") return pathname === "/";
  return pathname === href || pathname.startsWith(`${href}/`);
}
