/**
 * 审计日志 API。
 *
 * 提供后台操作日志和登录日志的分页查询；时间筛选只传日期，前端补全起止时刻。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 后台操作日志。 */
export interface OperationLog {
  /** 日志 ID。 */
  id: number;
  /** 操作账号 ID。 */
  accountId: number;
  /** 操作账号用户名。 */
  username: string;
  /** 操作标识，例如 user:create。 */
  action: string;
  /** 操作对象类型。 */
  targetType: string;
  /** 操作对象 ID。 */
  targetId: number;
  /** HTTP 方法。 */
  method: string;
  /** 客户端 IP。 */
  ip: string;
  /** 客户端 User-Agent。 */
  userAgent: string;
  /** 请求 ID，用于链路排查。 */
  requestId: string;
  /** HTTP 状态码。 */
  status: number;
  /** 请求体快照。 */
  requestBody: string;
  /** 错误信息；成功时为空。 */
  error: string;
  /** 处理耗时，单位毫秒。 */
  durationMs: number;
  /** 创建时间。 */
  createdAt: string;
}

/** 登录日志。 */
export interface LoginLog {
  /** 日志 ID。 */
  id: number;
  /** 登录账号 ID；账号不存在时可能为 0。 */
  accountId: number;
  /** 登录用户名。 */
  username: string;
  /** 客户端 IP。 */
  ip: string;
  /** 客户端 User-Agent。 */
  userAgent: string;
  /** 请求 ID，用于链路排查。 */
  requestId: string;
  /** 是否登录成功。 */
  success: boolean;
  /** 失败原因；成功时为空。 */
  reason: string;
  /** 创建时间。 */
  createdAt: string;
}

/** 操作日志查询参数。 */
export interface OperationListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 按用户名筛选。 */
  username?: string;
  /** 按账号 ID 筛选。 */
  accountId?: number;
  /** 按操作标识筛选。 */
  action?: string;
  /** 按对象类型筛选。 */
  targetType?: string;
  /** 按 HTTP 状态码筛选。 */
  status?: number;
  /** 开始日期，格式 YYYY-MM-DD。 */
  startTime?: string;
  /** 结束日期，格式 YYYY-MM-DD。 */
  endTime?: string;
}

/** 登录日志查询参数。 */
export interface LoginListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 按用户名筛选。 */
  username?: string;
  /** 按 IP 筛选。 */
  ip?: string;
  /** 按登录结果筛选。 */
  success?: boolean;
  /** 开始日期，格式 YYYY-MM-DD。 */
  startTime?: string;
  /** 结束日期，格式 YYYY-MM-DD。 */
  endTime?: string;
}

/** 分页查询操作日志。 */
export function listOperations(params: OperationListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.username) searchParams.set("username", params.username);
  if (params.accountId) searchParams.set("accountId", String(params.accountId));
  if (params.action) searchParams.set("action", params.action);
  if (params.targetType) searchParams.set("targetType", params.targetType);
  if (params.status !== undefined) searchParams.set("status", String(params.status));
  if (params.startTime) searchParams.set("startTime", `${params.startTime} 00:00:00`);
  if (params.endTime) searchParams.set("endTime", `${params.endTime} 23:59:59`);

  return client.get<PageResult<OperationLog>>(`audit/operations?${searchParams.toString()}`);
}

/** 分页查询登录日志。 */
export function listLogins(params: LoginListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.username) searchParams.set("username", params.username);
  if (params.ip) searchParams.set("ip", params.ip);
  if (params.success !== undefined) searchParams.set("success", String(params.success));
  if (params.startTime) searchParams.set("startTime", `${params.startTime} 00:00:00`);
  if (params.endTime) searchParams.set("endTime", `${params.endTime} 23:59:59`);

  return client.get<PageResult<LoginLog>>(`audit/logins?${searchParams.toString()}`);
}
