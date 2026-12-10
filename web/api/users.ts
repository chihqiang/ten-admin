/**
 * C 端用户与用户组 API。
 *
 * 覆盖用户列表、创建、资料、状态、密码、资产流水/调账，以及用户组管理。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 后台代用户管理的收货地址。 */
export interface AdminUserAddress {
  id: number;
  userId: number;
  receiver: string;
  phone: string;
  provinceCode: string;
  cityCode: string;
  districtCode: string;
  province: string;
  city: string;
  district: string;
  detail: string;
  postalCode: string;
  isDefault: boolean;
}

/** 后台新建用户地址请求。 */
export interface AdminUserAddressPayload {
  receiver: string;
  phone: string;
  provinceCode: string;
  cityCode: string;
  districtCode: string;
  detail: string;
  postalCode: string;
  isDefault: boolean;
}

/** 查询用户地址（后台）。 */
export function listAdminUserAddresses(userId: number) {
  return client.get<AdminUserAddress[]>(`users/${userId}/addresses`);
}

/** 新建用户地址（后台）。 */
export function createAdminUserAddress(userId: number, payload: AdminUserAddressPayload) {
  return client.post<AdminUserAddress>(`users/${userId}/addresses`, payload);
}

/** 用户组。 */
export interface UserGroupItem {
  /** 用户组 ID。 */
  id: number;
  /** 用户组名称。 */
  name: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 排序值，越小越靠前。 */
  sort: number;
  /** 备注。 */
  remark: string;
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 资产类型：1 积分，2 余额。 */
export type UserAssetType = 1 | 2;

/** 用户资产流水。 */
export interface UserAssetLogItem {
  /** 流水 ID。 */
  id: number;
  /** 用户 ID。 */
  userId: number;
  /** 资产类型：1 积分，2 余额。 */
  assetType: UserAssetType;
  /** 变动金额；正数增加、负数扣减。 */
  changeAmount: number;
  /** 变动前金额。 */
  beforeAmount: number;
  /** 变动后金额。 */
  afterAmount: number;
  /** 变动原因。 */
  reason: string;
  /** 业务类型。 */
  bizType: string;
  /** 业务 ID。 */
  bizId: string;
  /** 操作者类型：1 系统，2 管理员，3 C 端用户。 */
  operatorType: 1 | 2 | 3;
  /** 操作者 ID。 */
  operatorId: number;
  /** 创建时间。 */
  createdAt: string;
}

/** 用户资产流水查询参数。 */
export interface UserAssetLogListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 按资产类型筛选：1 积分，2 余额。 */
  assetType?: UserAssetType;
}

/** 资产调账支持的资产类型。 */
export type AdjustableAssetType = "balance" | "points";

/** 后台资产调账请求；amount 正数增加、负数扣减，balance 单位为分。 */
export interface AdjustUserAssetPayload {
  /** 资产类型：balance 余额，points 积分。 */
  assetType: AdjustableAssetType;
  /** 变动金额；正数增加、负数扣减；余额单位为分。 */
  amount: number;
  /** 调账原因。 */
  reason: string;
  /** 幂等键；同一用户、同一资产类型下重复提交只生效一次。 */
  idempotencyKey?: string;
}

/** 后台资产调账结果。 */
export interface UserAssetAdjustResult {
  /** 用户 ID。 */
  userId: number;
  /** 资产类型。 */
  assetType: AdjustableAssetType;
  /** 变动前金额。 */
  beforeAmount: number;
  /** 变动后金额。 */
  afterAmount: number;
  /** 实际变动金额。 */
  changeAmount: number;
  /** 资产流水 ID。 */
  logId: number;
  /** 本次请求的幂等键。 */
  idempotencyKey?: string;
}

/** C 端用户。 */
export interface UserItem {
  /** 用户 ID。 */
  id: number;
  /** 用户组 ID；0 表示未分组。 */
  groupId: number;
  /** 登录用户名。 */
  username: string;
  /** 昵称。 */
  nickname: string;
  /** 头像 URL。 */
  avatar: string;
  /** 手机号。 */
  phone: string;
  /** 邮箱。 */
  email: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 积分余额。 */
  points: number;
  /** 账户余额，单位分。 */
  balance: number;
  /** 最近登录时间；从未登录为 null。 */
  lastLoginAt: string | null;
  /** 创建时间。 */
  createdAt: string;
  /** 更新时间。 */
  updatedAt: string;
}

/** 用户列表查询参数。 */
export interface UserListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 搜索关键字，匹配用户名、昵称等。 */
  keyword?: string;
  /** 状态：0 禁用，1 启用。 */
  status?: number;
  /** 按用户组筛选。 */
  groupId?: number;
}

/** 创建 C 端用户请求。 */
export interface CreateUserPayload {
  /** 登录用户名。 */
  username: string;
  /** 初始密码。 */
  password: string;
  /** 昵称。 */
  nickname: string;
  /** 头像 URL。 */
  avatar: string;
  /** 手机号。 */
  phone: string;
  /** 邮箱。 */
  email: string;
  /** 用户组 ID；0 表示未分组。 */
  groupId: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
}

/** 更新 C 端用户请求。 */
export interface UpdateUserPayload {
  /** 昵称。 */
  nickname: string;
  /** 头像 URL。 */
  avatar: string;
  /** 手机号。 */
  phone: string;
  /** 邮箱。 */
  email: string;
  /** 用户组 ID；0 表示未分组。 */
  groupId: number;
  /** 状态：0 禁用，1 启用。 */
  status: number;
}

/** 用户组列表查询参数。 */
export interface UserGroupListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 搜索关键字，匹配用户组名称。 */
  keyword?: string;
  /** 状态：0 禁用，1 启用。 */
  status?: number;
}

/** 创建用户组请求。 */
export interface CreateUserGroupPayload {
  /** 用户组名称。 */
  name: string;
  /** 状态：0 禁用，1 启用。 */
  status: number;
  /** 排序值。 */
  sort: number;
  /** 备注。 */
  remark: string;
}

/** 更新用户组请求，字段与创建一致。 */
export type UpdateUserGroupPayload = CreateUserGroupPayload;

/** 分页查询用户资产流水。 */
export function listUserAssetLogs(userId: number, params: UserAssetLogListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.assetType) searchParams.set("assetType", String(params.assetType));
  return client.get<PageResult<UserAssetLogItem>>(`users/${userId}/asset-logs?${searchParams.toString()}`);
}

/** 分页查询 C 端用户。 */
export function listUsers(params: UserListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.status !== undefined) searchParams.set("status", String(params.status));
  if (params.groupId) searchParams.set("groupId", String(params.groupId));
  return client.get<PageResult<UserItem>>(`users?${searchParams.toString()}`);
}

/** 创建 C 端用户。 */
export function createUser(payload: CreateUserPayload) {
  return client.post<UserItem>("users", payload);
}

/** 更新 C 端用户。 */
export function updateUser(id: number, payload: UpdateUserPayload) {
  return client.put<UserItem>(`users/${id}`, payload);
}

/** 删除 C 端用户。 */
export function deleteUser(id: number) {
  return client.delete<{ ok: boolean }>(`users/${id}`);
}

/** 启用或禁用 C 端用户。 */
export function setUserStatus(id: number, status: number) {
  return client.put<{ ok: boolean }>(`users/${id}/status`, { status });
}

/** 重置 C 端用户密码。 */
export function resetUserPassword(id: number, password: string) {
  return client.put<{ ok: boolean }>(`users/${id}/password`, { password });
}

/** 后台调整 C 端用户资产（余额/积分）；amount 正数增加、负数扣减。 */
export function adjustUserAsset(id: number, payload: AdjustUserAssetPayload) {
  return client.put<UserAssetAdjustResult>(`users/${id}/asset`, payload);
}

/** 分页查询用户组。 */
export function listUserGroups(params: UserGroupListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.status !== undefined) searchParams.set("status", String(params.status));
  return client.get<PageResult<UserGroupItem>>(`user-groups?${searchParams.toString()}`);
}

/** 获取用户组下拉选项。 */
export function getUserGroupOptions() {
  return client.get<UserGroupItem[]>("user-groups/options");
}

/** 创建用户组。 */
export function createUserGroup(payload: CreateUserGroupPayload) {
  return client.post<UserGroupItem>("user-groups", payload);
}

/** 更新用户组。 */
export function updateUserGroup(id: number, payload: UpdateUserGroupPayload) {
  return client.put<UserGroupItem>(`user-groups/${id}`, payload);
}

/** 删除用户组。 */
export function deleteUserGroup(id: number) {
  return client.delete<{ ok: boolean }>(`user-groups/${id}`);
}
