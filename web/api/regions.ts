/**
 * 行政区划管理 API。
 *
 * 提供核心省/市/区县三级数据的 CRUD，以及 C 端级联下拉使用的下级查询。
 */

import { client } from "@/lib/client";

/** 行政区划层级：1 省，2 市，3 区县。 */
export type RegionLevel = 1 | 2 | 3;

/** 行政区划节点。 */
export interface RegionItem {
  /** 数据库 ID。 */
  id: number;
  /** 行政区划代码，6 位数字。 */
  code: string;
  /** 上级代码；省级为 "0"。 */
  parentCode: string;
  /** 名称。 */
  name: string;
  /** 层级。 */
  level: RegionLevel;
  /** 排序值。 */
  sort: number;
  /** 状态：0 停用，1 启用。 */
  status: number;
  /** 子节点。 */
  children?: RegionItem[];
  /** 是否有下级，用于 C 端级联下拉。 */
  hasChildren?: boolean;
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 新增行政区划请求。 */
export interface CreateRegionPayload {
  /** 6 位行政区划代码。 */
  code: string;
  /** 上级代码；省级传 "0"。 */
  parentCode: string;
  /** 名称。 */
  name: string;
  /** 排序值。 */
  sort: number;
  /** 状态：0 停用，1 启用。 */
  status: number;
}

/** 编辑行政区划请求；代码不可修改。 */
export interface UpdateRegionPayload {
  /** 上级代码；不传表示不修改。 */
  parentCode?: string;
  /** 名称。 */
  name?: string;
  /** 排序值。 */
  sort?: number;
  /** 状态：0 停用，1 启用。 */
  status?: number;
}

/** 获取完整行政区划树。 */
export function getRegionTree() {
  return client.get<RegionItem[]>("system/regions");
}

/** 获取单个行政区划。 */
export function getRegion(id: number) {
  return client.get<RegionItem>(`system/regions/${id}`);
}

/** 新增行政区划。 */
export function createRegion(payload: CreateRegionPayload) {
  return client.post<RegionItem>("system/regions", payload);
}

/** 编辑行政区划；代码不可修改。 */
export function updateRegion(id: number, payload: UpdateRegionPayload) {
  return client.put<RegionItem>(`system/regions/${id}`, payload);
}

/** 删除行政区划。 */
export function deleteRegion(id: number) {
  return client.delete<{ ok: boolean }>(`system/regions/${id}`);
}

/** 获取 C 端级联下拉的下一级；parentCode 为空时返回省级。 */
export function getRegionChildren(parentCode = "0") {
  const searchParams = new URLSearchParams();
  searchParams.set("parentCode", parentCode);
  return client.get<RegionItem[]>(`regions?${searchParams.toString()}`);
}

/** 后台地址表单使用的下一级行政区划。 */
export function getAdminRegionChildren(parentCode = "0") {
  const searchParams = new URLSearchParams();
  searchParams.set("parentCode", parentCode);
  return client.get<RegionItem[]>(`system/regions/children?${searchParams.toString()}`);
}

/** 返回层级中文文案。 */
export function regionLevelLabel(level: number) {
  if (level === 1) return "省";
  if (level === 2) return "市";
  if (level === 3) return "区县";
  return "未知";
}

/** 按名称/代码过滤行政区划树，保留命中节点及其祖先路径。 */
export function filterRegionTree(nodes: RegionItem[], keyword: string): RegionItem[] {
  const term = keyword.trim().toLowerCase();
  if (!term) return nodes;

  return nodes.flatMap((node) => {
    const children = filterRegionTree(node.children ?? [], keyword);
    const matched =
      node.name.toLowerCase().includes(term) || node.code.toLowerCase().includes(term);
    if (!matched && children.length === 0) return [];
    return [{ ...node, children }];
  });
}
