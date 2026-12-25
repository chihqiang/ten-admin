import { ApiError, client } from "@/lib/client";
import { clearQueryCache } from "@/lib/query-client";
import { useAuthStore } from "@/lib/stores";
import type { LoginResult } from "@/api/auth";

/** localStorage 中持久化的最小会话信息。 */
interface PersistedAuthState {
  /** zustand persist 包装后的状态。 */
  state?: {
    /** 访问令牌。 */
    token?: string;
    /** 刷新令牌。 */
    refreshToken?: string;
    /** 访问令牌过期时间。 */
    expiresAt?: string;
    /** 登录账号。 */
    account?: LoginResult["account"];
  };
}

/** 跨标签页刷新锁记录。 */
interface RefreshLock {
  /** 锁持有者 ID。 */
  id: string;
  /** 锁过期时间戳，单位毫秒。 */
  expiresAt: number;
}

/** 认证状态在 localStorage 中的存储键。 */
export const AUTH_STORAGE_KEY = "ten-admin-auth";

/** 「记住账号」在 localStorage 中的存储键。 */
export const REMEMBERED_USERNAME_KEY = "ten-admin-remembered-username";

// 跨标签页刷新锁：同一时刻只允许一个标签页执行刷新令牌轮换。
/** 跨标签页刷新锁的 Web Locks 名称。 */
const REFRESH_LOCK_NAME = "ten-admin-refresh";
/** 刷新锁在 localStorage 中的键（Web Locks 不可用时的回退）。 */
const REFRESH_LOCK_KEY = "ten-admin-refresh-lock";
/** 刷新锁有效期，避免标签页崩溃后永久占锁。 */
const LOCK_TTL_MS = 20_000;
/** 抢锁失败后的重试间隔。 */
const WAIT_INTERVAL_MS = 100;

/** 当前标签页进行中的刷新请求，用于合并并发 401。 */
let refreshPromise: Promise<LoginResult> | null = null;

/**
 * 清理会话相关的全部客户端状态：React Query 缓存 + Zustand 登录态。
 * 登出、401、改密后统一走这里，避免只清 token 而把上一个账号的查询缓存
 * 留给下一个账号。
 */
export function resetAuthSession() {
  clearQueryCache();
  useAuthStore.getState().logout();
}

/** 从 localStorage 读取已持久化的会话；格式不完整时返回 null。 */
function readPersistedSession(): LoginResult | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(AUTH_STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as PersistedAuthState;
    const state = parsed.state;
    if (!state?.token || !state.refreshToken || !state.account) return null;
    return {
      token: state.token,
      refreshToken: state.refreshToken,
      expiresAt: state.expiresAt ?? "",
      refreshExpiresAt: "",
      account: state.account,
    };
  } catch {
    return null;
  }
}

/** 其他标签页刚刷新过时，直接同步它写入的令牌，避免重复轮换。 */
function syncNewerSessionFromStorage(): LoginResult | null {
  const persisted = readPersistedSession();
  if (!persisted) return null;

  const current = useAuthStore.getState();
  if (
    persisted.token === current.token &&
    persisted.refreshToken === current.refreshToken
  ) {
    return null;
  }
  // 不同账号的会话不能互相采纳，否则双开标签页会在用户不知情时切换身份。
  if (current.account && persisted.account && current.account.id !== persisted.account.id) {
    return null;
  }
  useAuthStore.getState().updateSession(persisted);
  return persisted;
}

/** 等待指定毫秒。 */
function sleep(ms: number) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

/** 读取当前刷新锁；不存在或格式非法时返回 null。 */
function readLock(): RefreshLock | null {
  try {
    const raw = window.localStorage.getItem(REFRESH_LOCK_KEY);
    return raw ? (JSON.parse(raw) as RefreshLock) : null;
  } catch {
    return null;
  }
}

/** 仅当锁仍属于当前持有者时释放。 */
function releaseLock(id: string) {
  if (readLock()?.id === id) {
    window.localStorage.removeItem(REFRESH_LOCK_KEY);
  }
}

/** 获取跨标签页刷新锁，返回释放函数。 */
async function acquireLock(): Promise<() => void> {
  const id = `${Date.now()}-${Math.random().toString(36).slice(2)}`;
  const deadline = Date.now() + LOCK_TTL_MS;

  while (Date.now() < deadline) {
    const current = readLock();
    if (!current || current.expiresAt < Date.now()) {
      window.localStorage.setItem(
        REFRESH_LOCK_KEY,
        JSON.stringify({ id, expiresAt: Date.now() + LOCK_TTL_MS })
      );
      // 二次确认抢锁成功，避免两个标签页同时写入。
      if (readLock()?.id === id) {
        return () => releaseLock(id);
      }
    }
    await sleep(WAIT_INTERVAL_MS);
  }
  throw new ApiError("登录状态校验超时，请重试", 503);
}

/** 在跨标签页互斥锁内执行刷新；优先使用 Web Locks，旧浏览器回退 localStorage。 */
async function withRefreshLock<T>(task: () => Promise<T>): Promise<T> {
  if (typeof navigator !== "undefined" && navigator.locks) {
    return navigator.locks.request(REFRESH_LOCK_NAME, task);
  }
  const release = await acquireLock();
  try {
    return await task();
  } finally {
    release();
  }
}

/**
 * 刷新访问令牌。
 *
 * 刷新令牌只能使用一次，多标签页同时 401 时会出现「后刷新的标签页把前一个
 * 的令牌作废」的问题。这里用 localStorage 锁串行化刷新，并在抢锁前后同步
 * 其他标签页写入的新令牌，避免不必要的轮换和误登出。
 */
export function refreshSession(): Promise<LoginResult> {
  if (refreshPromise) return refreshPromise;

  refreshPromise = (async () => {
    const synced = syncNewerSessionFromStorage();
    if (synced) return synced;

    return withRefreshLock(async () => {
      const afterLock = syncNewerSessionFromStorage();
      if (afterLock) return afterLock;

      const refreshToken = useAuthStore.getState().refreshToken;
      if (!refreshToken) {
        throw new ApiError("登录已过期，请重新登录", 401);
      }

      const session = await client.secureRequest<LoginResult>(
        "auth/refresh",
        { refreshToken },
        { skipAuthRefresh: true },
      );
      // 等待期间可能已在其他标签页刷新、切换账号或登出；只有当前 refresh token
      // 仍是本次使用的那一枚时才写回，避免旧响应覆盖新会话。
      const current = useAuthStore.getState().refreshToken;
      if (!current || current !== refreshToken) {
        throw new ApiError("登录已过期，请重新登录", 401);
      }
      useAuthStore.getState().updateSession(session);
      return session;
    });
  })().finally(() => {
    refreshPromise = null;
  });

  return refreshPromise;
}
