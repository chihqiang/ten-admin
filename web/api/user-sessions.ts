/**
 * C 端用户会话 API。
 *
 * 查询 C 端用户的在线会话，并支持强制下线。
 */

import { client } from "@/lib/client";
import type { PageResult } from "@/lib/client";

/** C 端用户在线会话。 */
export interface UserSessionItem {
  /** 会话 ID。 */
  sessionId: string;
  /** 用户 ID。 */
  userId: number;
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

/** C 端用户会话查询参数。 */
export interface UserSessionListParams {
  /** 页码，从 1 开始。 */
  page: number;
  /** 每页条数。 */
  size: number;
  /** 按用户 ID 筛选。 */
  userId?: number;
  /** 按用户名筛选。 */
  username?: string;
  /** 按 IP 筛选。 */
  ip?: string;
  /** 按 User-Agent 筛选。 */
  userAgent?: string;
  /** 是否包含已过期会话。 */
  includeExpired?: boolean;
}

/** 分页查询 C 端用户会话。 */
export function listUserSessions(params: UserSessionListParams) {
  const searchParams = new URLSearchParams();
  searchParams.set("page", String(params.page));
  searchParams.set("size", String(params.size));
  if (params.userId) searchParams.set("userId", String(params.userId));
  if (params.username) searchParams.set("username", params.username);
  if (params.ip) searchParams.set("ip", params.ip);
  if (params.userAgent) searchParams.set("userAgent", params.userAgent);
  if (params.includeExpired) searchParams.set("includeExpired", "true");
  return client.get<PageResult<UserSessionItem>>(`user-sessions?${searchParams.toString()}`);
}

/** 强制下线单个用户会话。 */
export function revokeUserSession(sessionId: string) {
  return client.delete<{ ok: boolean }>(`user-sessions/${sessionId}`);
}

/** 强制下线用户全部会话。 */
export function revokeUserSessions(userId: number) {
  return client.delete<{ ok: boolean }>(`user-sessions/user/${userId}`);
}
