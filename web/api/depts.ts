/**
 * 部门管理 API 与部门树工具。
 *
 * 提供部门树/下拉选项、增删改，以及拍平、标签格式化、ID 收集和关键字过滤。
 */

import { client } from "@/lib/client";

/** 部门节点。 */
export interface DeptItem {
  /** 部门 ID。 */
  id: number;
  /** 父部门 ID；0 表示根部门。 */
  parentId: number;
  /** 部门名称。 */
  name: string;
  /** 负责人。 */
  leader: string;
  /** 排序值，越小越靠前。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 子部门。 */
  children?: DeptItem[];
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 部门下拉选项，等同于部门节点。 */
export type DeptOption = DeptItem;

/** 创建部门请求。 */
export interface CreateDeptPayload {
  /** 父部门 ID；0 表示根部门。 */
  parentId: number;
  /** 部门名称。 */
  name: string;
  /** 负责人。 */
  leader: string;
  /** 排序值。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
}

/** 更新部门请求，字段与创建一致。 */
export type UpdateDeptPayload = CreateDeptPayload;

/** 拍平后的部门选项。 */
export interface FlatDeptOption {
  /** 部门 ID。 */
  id: number;
  /** 部门名称。 */
  name: string;
  /** 层级深度，根节点为 0。 */
  depth: number;
}

/** 将部门树拍平成带层级的列表，用于下拉展示。 */
export function flattenDeptOptions(
  options: DeptItem[],
  depth = 0
): FlatDeptOption[] {
  return options.flatMap((option) => [
    { id: option.id, name: option.name, depth },
    ...flattenDeptOptions(option.children ?? [], depth + 1),
  ]);
}

/** 按层级缩进部门名称。 */
export function formatDeptLabel(option: FlatDeptOption) {
  return `${"\u3000".repeat(option.depth)}${option.name}`;
}

/** 收集部门自身及全部下级部门的 ID。 */
export function collectDeptIds(dept: DeptItem): number[] {
  return [dept.id, ...(dept.children ?? []).flatMap(collectDeptIds)];
}

/** 在部门树中查找目标部门，返回其自身及全部下级 ID。 */
export function collectDeptDescendantIds(
  depts: DeptItem[],
  targetId: number
): number[] {
  for (const dept of depts) {
    if (dept.id === targetId) return collectDeptIds(dept);
    const found = collectDeptDescendantIds(dept.children ?? [], targetId);
    if (found.length > 0) return found;
  }
  return [];
}

/** 按名称关键字过滤部门树，保留命中节点及其祖先路径。 */
export function filterDeptTree(nodes: DeptItem[], keyword: string): DeptItem[] {
  const term = keyword.trim().toLowerCase();
  if (!term) return nodes;

  return nodes.flatMap((node) => {
    const children = filterDeptTree(node.children ?? [], keyword);
    const matched = node.name.toLowerCase().includes(term);
    if (!matched && children.length === 0) return [];
    return [{ ...node, children }];
  });
}

/** 获取部门下拉选项。 */
export function getDeptOptions() {
  return client.get<DeptItem[]>("depts/options");
}

/** 获取部门树。 */
export function getDeptTree() {
  return client.get<DeptItem[]>("depts");
}

/** 创建部门。 */
export function createDept(payload: CreateDeptPayload) {
  return client.post<DeptItem>("depts", payload);
}

/** 更新部门。 */
export function updateDept(id: number, payload: UpdateDeptPayload) {
  return client.put<DeptItem>(`depts/${id}`, payload);
}

/** 删除部门。 */
export function deleteDept(id: number) {
  return client.delete<{ ok: boolean }>(`depts/${id}`);
}
