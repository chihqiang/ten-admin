/**
 * 后台在线会话 API。
 *
 * 查询已登录后台账号的会话，并支持单个会话或账号全部会话强制下线。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** 后台账号在线会话。 */
export interface SessionItem {
  /** 会话 ID。 */
  sessionId: string;
  /** 账号 ID。 */
  accountId: number;
  /** 登录用户名。 */
  username: string;
  /** 昵称。 */
  nickname: string;
  /** 客户端 IP。 */
  ip: string;
  /** 客户端 User-Agent。 */
  userAgent: string;
  /** 会话过期时间。 */
  expiresAt: string;
  /** 最后活跃时间。 */
  lastSeenAt: string;
  /** 会话创建时间。 */
  createdAt: string;
}

/** 在线会话查询参数。 */
export interface SessionListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 按用户名筛选。 */
  username?: string;
  /** 按账号 ID 筛选。 */
  accountId?: number;
  /** 按 IP 筛选。 */
  ip?: string;
  /** 按 User-Agent 筛选。 */
  userAgent?: string;
  /** 是否包含已过期会话。 */
  includeExpired?: boolean;
}

/** 分页查询在线账号会话。 */
export function listSessions(params: SessionListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.username) searchParams.set("username", params.username);
  if (params.accountId) searchParams.set("accountId", String(params.accountId));
  if (params.ip) searchParams.set("ip", params.ip);
  if (params.userAgent) searchParams.set("userAgent", params.userAgent);
  if (params.includeExpired) searchParams.set("includeExpired", "true");

  return client.get<PageResult<SessionItem>>(`sessions?${searchParams.toString()}`);
}

/** 强制下线单个会话。 */
export function revokeSession(sessionId: string) {
  return client.delete<{ ok: boolean }>(`sessions/${encodeURIComponent(sessionId)}`);
}

/** 强制下线账号的全部会话。 */
export function revokeAccountSessions(accountId: number) {
  return client.delete<{ ok: boolean }>(`sessions/account/${accountId}`);
}
