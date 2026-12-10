/**
 * 后台账号管理 API。
 *
 * 覆盖账号列表、详情、创建、资料修改、状态、密码、角色和 Passkey 管理。
 */

import { client } from "@/lib/client";
import type { Account, AccountStatus } from "@/api/auth";
import type { PageResult } from "@/lib/client";

/** 账号关联的角色摘要。 */
export interface AccountRole {
  /** 角色 ID。 */
  id: number;
  /** 角色编码。 */
  code: string;
  /** 角色名称。 */
  name: string;
  /** 角色状态：0 禁用，1 启用。 */
  status: AccountStatus;
  /** 数据范围编码：all / dept / self / none。 */
  dataScope?: string;
}

/** 账号列表项，在登录账号基础上附带角色摘要。 */
export interface AccountItem extends Account {
  /** 已分配的角色。 */
  roles?: AccountRole[];
}

/** 账号列表查询参数。 */
export interface AccountListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 搜索关键字，匹配用户名、昵称等。 */
  keyword?: string;
  /** 账号状态：0 禁用，1 启用。 */
  status?: AccountStatus;
  /** 按部门筛选。 */
  deptId?: number;
  /** 是否包含部门的下级部门；仅在 deptId 存在时生效。 */
  includeChildDepts?: boolean;
  /** 按角色编码筛选。 */
  roleCode?: string;
}

/** 创建账号请求。 */
export interface CreateAccountPayload {
  /** 登录用户名。 */
  username: string;
  /** 初始密码。 */
  password: string;
  /** 昵称。 */
  nickname: string;
  /** 邮箱。 */
  email: string;
  /** 手机号。 */
  phone: string;
  /** 账号状态：0 禁用，1 启用。 */
  status: AccountStatus;
  /** 所属部门 ID；0 表示未分配部门。 */
  deptId: number;
  /** 初始角色 ID 列表。 */
  roleIds: number[];
  /** 是否要求首次登录修改密码。 */
  mustChangePassword: boolean;
}

/** 更新账号资料请求。 */
export interface UpdateAccountPayload {
  /** 昵称。 */
  nickname: string;
  /** 邮箱。 */
  email: string;
  /** 手机号。 */
  phone: string;
  /** 账号状态：0 禁用，1 启用。 */
  status: AccountStatus;
  /** 所属部门 ID；0 表示未分配部门。 */
  deptId: number;
}

/** 分页查询账号列表。 */
export function listAccounts(params: AccountListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));

  if (params.keyword) searchParams.set("keyword", params.keyword);
  if (params.status !== undefined) searchParams.set("status", String(params.status));
  if (params.deptId) searchParams.set("deptId", String(params.deptId));
  if (params.deptId && params.includeChildDepts) {
    searchParams.set("includeChildDepts", "true");
  }
  if (params.roleCode) searchParams.set("roleCode", params.roleCode);

  return client.get<PageResult<AccountItem>>(`accounts?${searchParams.toString()}`);
}

/** 查询账号详情。 */
export function getAccount(id: number) {
  return client.get<AccountItem>(`accounts/${id}`);
}

/** 创建账号。 */
export function createAccount(payload: CreateAccountPayload) {
  return client.post<AccountItem>("accounts", payload);
}

/** 更新账号资料。 */
export function updateAccount(id: number, payload: UpdateAccountPayload) {
  return client.put<AccountItem>(`accounts/${id}`, payload);
}

/** 删除账号。 */
export function deleteAccount(id: number) {
  return client.delete<{ ok: boolean }>(`accounts/${id}`);
}

/** 启用或禁用账号。 */
export function setAccountStatus(id: number, status: number) {
  return client.put<{ ok: boolean }>(`accounts/${id}/status`, { status });
}

/** 管理员重置账号密码。 */
export function resetAccountPassword(id: number, password: string) {
  return client.put<{ ok: boolean }>(`accounts/${id}/password`, { password });
}

/** 覆盖账号的角色集合。 */
export function assignAccountRoles(id: number, roleIds: number[]) {
  return client.put<{ ok: boolean }>(`accounts/${id}/roles`, { roleIds });
}

/** 清空账号的全部 Passkey。 */
export function resetAccountPasskeys(id: number) {
  return client.delete<{ ok: boolean; deleted: number }>(`accounts/${id}/passkeys`);
}
