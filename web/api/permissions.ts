/**
 * 权限目录 API。
 *
 * 权限目录维护仅超级管理员可用；权限选项供角色配置页选择。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 权限分组。 */
export interface PermissionGroup {
  /** 分组 ID。 */
  id: number;
  /** 分组名称。 */
  name: string;
  /** 排序值。 */
  sort: number;
}

/** 权限目录项。 */
export interface PermissionItem {
  /** 权限 ID。 */
  id: number;
  /** 权限码。 */
  code: string;
  /** 权限名称。 */
  name: string;
  /** 权限分组 ID；0 表示未分组。 */
  groupId: number;
  /** 权限分组。 */
  group?: PermissionGroup | null;
  /** 排序值。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 是否内置；内置权限不可编辑、不可删除，只能启停。 */
  builtIn: boolean;
  /** 备注。 */
  remark: string;
  /** 创建时间。 */
  createdAt?: string;
  /** 更新时间。 */
  updatedAt?: string;
}

/** 角色配置页使用的权限选项。 */
export interface PermissionOption {
  /** 权限 ID。 */
  id: number;
  /** 权限码。 */
  code: string;
  /** 权限名称。 */
  name: string;
  /** 权限分组 ID。 */
  groupId: number;
  /** 权限分组名称。 */
  groupName: string;
  /** 排序值。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
}

/** 权限列表查询参数。 */
export interface PermissionListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 搜索关键字，匹配权限码或名称。 */
  keyword?: string;
  /** 状态：0 禁用，1 启用。 */
  status?: number;
  /** 权限分组 ID；0 表示未分组。 */
  groupId?: number;
}

/** 新增权限请求。 */
export interface CreatePermissionPayload {
  /** 权限码，创建后不可修改。 */
  code: string;
  /** 权限名称。 */
  name: string;
  /** 权限分组 ID；0 表示未分组。 */
  groupId?: number;
  /** 排序值。 */
  sort: number;
  /** 状态：0 禁用，1 启用。 */
  status?: number;
  /** 备注。 */
  remark?: string;
}

/** 编辑自定义权限请求。 */
export interface UpdatePermissionPayload {
  /** 权限名称。 */
  name?: string;
  /** 权限分组 ID；0 表示未分组。 */
  groupId?: number;
  /** 排序值。 */
  sort?: number;
  /** 备注。 */
  remark?: string;
}

/** 角色配置页可选权限目录。 */
export function getPermissionOptions() {
  return client.get<PermissionOption[]>("permissions/options");
}

/** 权限分组列表。 */
export function getPermissionGroups() {
  return client.get<PermissionGroup[]>("permission-groups");
}

/** 新增/编辑权限分组请求。 */
export interface SavePermissionGroupPayload {
  /** 分组名称。 */
  name: string;
  /** 排序值。 */
  sort: number;
}

/** 新增权限分组。 */
export function createPermissionGroup(payload: SavePermissionGroupPayload) {
  return client.post<PermissionGroup>("permission-groups", payload);
}

/** 编辑权限分组。 */
export function updatePermissionGroup(id: number, payload: SavePermissionGroupPayload) {
  return client.put<PermissionGroup>(`permission-groups/${id}`, payload);
}

/** 删除空权限分组。 */
export function deletePermissionGroup(id: number) {
  return client.delete<{ ok: boolean }>(`permission-groups/${id}`);
}

/** 分页查询权限目录。 */
export function listPermissions(params: PermissionListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.status !== undefined) searchParams.set("status", String(params.status));
  if (params.groupId !== undefined) searchParams.set("groupId", String(params.groupId));
  return client.get<PageResult<PermissionItem>>(`permissions?${searchParams.toString()}`);
}

/** 新增自定义权限。 */
export function createPermission(payload: CreatePermissionPayload) {
  return client.post<PermissionItem>("permissions", payload);
}

/** 编辑自定义权限基础信息。 */
export function updatePermission(id: number, payload: UpdatePermissionPayload) {
  return client.put<PermissionItem>(`permissions/${id}`, payload);
}

/** 启用/禁用权限。 */
export function setPermissionStatus(id: number, status: number) {
  return client.put<PermissionItem>(`permissions/${id}/status`, { status });
}

/** 删除自定义权限。 */
export function deletePermission(id: number) {
  return client.delete<{ ok: boolean }>(`permissions/${id}`);
}
