/**
 * 角色与数据范围 API。
 *
 * 角色是权限与数据范围的载体：权限决定可访问的接口与操作，数据范围决定可见数据。
 */

import type { PermissionOption } from "@/api/permissions";
import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 数据范围。 */
export const DataScope = {
  /** 全部数据。 */
  All: "all",
  /** 本部门及下级。 */
  Dept: "dept",
  /** 仅本人。 */
  Self: "self",
  /** 不可见。 */
  None: "none",
} as const;

/** 数据范围取值。 */
export type DataScope = (typeof DataScope)[keyof typeof DataScope];

/** 数据范围下拉选项。 */
export const dataScopeOptions: Array<{ value: DataScope; label: string }> = [
  { value: DataScope.All, label: "全部数据" },
  { value: DataScope.Dept, label: "本部门及下级" },
  { value: DataScope.Self, label: "仅本人" },
  { value: DataScope.None, label: "不可见" },
];

/** 返回数据范围的中文文案；未知值原样返回。 */
export function dataScopeLabel(scope: string) {
  return dataScopeOptions.find((option) => option.value === scope)?.label ?? scope;
}

/** 角色下拉选项。 */
export interface RoleOption {
  /** 角色 ID。 */
  id: number;
  /** 角色编码。 */
  code: string;
  /** 角色名称。 */
  name: string;
  /** 数据范围编码。 */
  dataScope: string;
}

/** 角色列表项。 */
export interface RoleItem {
  /** 角色 ID。 */
  id: number;
  /** 角色编码，创建后不可修改。 */
  code: string;
  /** 角色名称。 */
  name: string;
  /** 备注。 */
  remark: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 数据范围。 */
  dataScope: DataScope;
  /** 已授权的权限。 */
  permissions?: Pick<PermissionOption, "id" | "code" | "name" | "sort" | "status">[];
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 角色列表查询参数。 */
export interface RoleListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 搜索关键字，匹配角色名称/编码。 */
  keyword?: string;
  /** 状态：0 禁用，1 启用。 */
  status?: number;
}

/** 创建角色请求。 */
export interface CreateRolePayload {
  /** 角色编码，创建后不可修改。 */
  code: string;
  /** 角色名称。 */
  name: string;
  /** 备注。 */
  remark: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 初始授权的权限 ID 列表。 */
  permissionIds: number[];
  /** 数据范围。 */
  dataScope: DataScope;
}

/** 更新角色请求。 */
export interface UpdateRolePayload {
  /** 角色名称。 */
  name: string;
  /** 备注。 */
  remark: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 数据范围。 */
  dataScope: DataScope;
  /** 权限 ID 列表；不传表示不修改。 */
  permissionIds?: number[];
}

/** 角色分页结果。 */
export type RolePage = PageResult<RoleItem>;

/** 获取角色下拉选项。 */
export function getRoleOptions() {
  return client.get<RoleOption[]>("roles/options");
}

/** 分页查询角色列表。 */
export function listRoles(params: RoleListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.status !== undefined) searchParams.set("status", String(params.status));
  return client.get<PageResult<RoleItem>>(`roles?${searchParams.toString()}`);
}

/** 创建角色。 */
export function createRole(payload: CreateRolePayload) {
  return client.post<RoleItem>("roles", payload);
}

/** 更新角色。 */
export function updateRole(id: number, payload: UpdateRolePayload) {
  return client.put<RoleItem>(`roles/${id}`, payload);
}

/** 更新角色数据范围。 */
export function updateRoleDataScope(id: number, dataScope: DataScope) {
  return client.put<RoleItem>(`roles/${id}`, { dataScope });
}

/** 删除角色。 */
export function deleteRole(id: number) {
  return client.delete<{ ok: boolean }>(`roles/${id}`);
}

/** 覆盖角色权限授权。 */
export function assignRolePermissions(id: number, permissionIds: number[]) {
  return client.put<{ ok: boolean }>(`roles/${id}/permissions`, { permissionIds });
}
