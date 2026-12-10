/**
 * 菜单管理 API 与菜单树工具。
 *
 * 支持菜单树/按层懒加载、搜索、增删改，以及拍平菜单树供下拉使用。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 菜单类型。 */
export const MenuType = {
  /** 菜单/目录节点。 */
  Menu: 1,
  /** 按钮权限节点。 */
  Button: 2,
} as const;

/** 菜单类型取值。 */
export type MenuType = (typeof MenuType)[keyof typeof MenuType];

/** 菜单节点。 */
export interface MenuOption {
  /** 菜单 ID。 */
  id: number;
  /** 父菜单 ID；0 表示根节点。 */
  parentId: number;
  /** 菜单名称。 */
  name: string;
  /** 权限码；目录/菜单可为空。 */
  permission: string;
  /** 前端路由路径。 */
  path: string;
  /** 图标名称。 */
  icon: string;
  /** 前端组件路径。 */
  component: string;
  /** 访问该菜单时的重定向路径。 */
  redirect: string;
  /** 是否在侧边栏隐藏。 */
  hidden: boolean;
  /** 是否启用页面缓存。 */
  keepAlive: boolean;
  /** 菜单类型。 */
  type: MenuType;
  /** 排序值，越小越靠前。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 子菜单。 */
  children?: MenuOption[];
  /** 懒加载模式下可见的直接子节点数量；完整树接口不返回。 */
  childrenCount?: number;
  /** 创建时间。 */
  createdAt?: string;
  /** 更新时间。 */
  updatedAt?: string;
}

/** 按层加载菜单的查询参数。 */
export interface MenuChildrenParams {
  /** 父菜单 ID；不传表示根节点。 */
  parentId?: number;
  /** 页码，从 1 开始。 */
  page?: number;
  /** 每页条数。 */
  size?: number;
  /** 搜索关键字。 */
  keyword?: string;
  /** 菜单类型。 */
  type?: MenuType;
  /** 状态：0 禁用，1 启用。 */
  status?: number;
}

/** 搜索命中的菜单及其从根到父节点的路径。 */
export interface MenuSearchHit extends MenuOption {
  /** 从根节点到当前菜单父节点的路径。 */
  ancestors: { id: number; name: string }[];
}

/** 创建菜单请求。 */
export interface CreateMenuPayload {
  /** 父菜单 ID；0 表示根节点。 */
  parentId: number;
  /** 菜单名称。 */
  name: string;
  /** 权限码。 */
  permission: string;
  /** 前端路由路径。 */
  path: string;
  /** 图标名称。 */
  icon: string;
  /** 前端组件路径。 */
  component: string;
  /** 重定向路径。 */
  redirect: string;
  /** 是否隐藏。 */
  hidden: boolean;
  /** 是否启用页面缓存。 */
  keepAlive: boolean;
  /** 菜单类型。 */
  type: MenuType;
  /** 排序值。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
}

/** 更新菜单请求，字段与创建一致。 */
export type UpdateMenuPayload = CreateMenuPayload;

/** 拍平后的菜单选项。 */
export interface FlatMenuOption {
  /** 菜单 ID。 */
  id: number;
  /** 菜单名称。 */
  name: string;
  /** 权限码。 */
  permission: string;
  /** 菜单类型。 */
  type: number;
  /** 层级深度，根节点为 0。 */
  depth: number;
}

/** 将菜单树拍平成带层级的列表，用于下拉展示。 */
export function flattenMenuOptions(
  options: MenuOption[],
  depth = 0
): FlatMenuOption[] {
  return options.flatMap((option) => [
    {
      id: option.id,
      name: option.name,
      permission: option.permission,
      type: option.type,
      depth,
    },
    ...flattenMenuOptions(option.children ?? [], depth + 1),
  ]);
}

/** 查询单个菜单详情。 */
export function getMenu(id: number) {
  return client.get<MenuOption>(`menus/${id}`);
}

/** 按层加载菜单，供管理页懒加载使用。 */
export function listMenuChildren(params: MenuChildrenParams = {}) {
  const searchParams = new URLSearchParams();
  if (params.parentId !== undefined) {
    searchParams.set("parentId", String(params.parentId));
  }
  if (params.page) searchParams.set("page", String(params.page));
  if (params.size) searchParams.set("size", String(params.size));
  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.type !== undefined) searchParams.set("type", String(params.type));
  if (params.status !== undefined) searchParams.set("status", String(params.status));

  const query = searchParams.toString();
  return client.get<PageResult<MenuOption>>(`menus/children${query ? `?${query}` : ""}`);
}

/** 返回菜单的全部下级 ID（不含自身），status 可选 0/1。 */
export function listMenuDescendants(id: number, status?: number) {
  const searchParams = new URLSearchParams();
  if (status !== undefined) searchParams.set("status", String(status));
  const query = searchParams.toString();

  return client.get<number[]>(`menus/${id}/descendants${query ? `?${query}` : ""}`);
}

/** 服务端搜索菜单，返回命中节点及祖先路径。 */
export function searchMenus(keyword: string, limit = 20) {
  const searchParams = new URLSearchParams();
  searchParams.set("keyword", keyword);
  searchParams.set("limit", String(limit));

  return client.get<MenuSearchHit[]>(`menus/search?${searchParams.toString()}`);
}

/** 创建菜单。 */
export function createMenu(payload: CreateMenuPayload) {
  return client.post<MenuOption>("menus", payload);
}

/** 更新菜单。 */
export function updateMenu(id: number, payload: UpdateMenuPayload) {
  return client.put<MenuOption>(`menus/${id}`, payload);
}

/** 删除菜单。 */
export function deleteMenu(id: number) {
  return client.delete<{ ok: boolean }>(`menus/${id}`);
}
