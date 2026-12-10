/** 用户端登录态本地存储。 */
const TOKEN_KEY = "ten-admin-www:token";
const REFRESH_KEY = "ten-admin-www:refresh-token";
const USER_KEY = "ten-admin-www:user";

export const authStorage = {
  /** 读取访问令牌。 */
  token(): string {
    return localStorage.getItem(TOKEN_KEY) ?? "";
  },
  /** 读取刷新令牌。 */
  refreshToken(): string {
    return localStorage.getItem(REFRESH_KEY) ?? "";
  },
  /** 读取缓存的用户资料。 */
  user<T>(): T | null {
    const raw = localStorage.getItem(USER_KEY);
    if (!raw) return null;
    try {
      return JSON.parse(raw) as T;
    } catch {
      return null;
    }
  },
  /** 保存完整会话。 */
  save(token: string, refreshToken: string, user: unknown): void {
    localStorage.setItem(TOKEN_KEY, token);
    localStorage.setItem(REFRESH_KEY, refreshToken);
    localStorage.setItem(USER_KEY, JSON.stringify(user));
  },
  /** 只更新用户资料缓存。 */
  saveUser(user: unknown): void {
    localStorage.setItem(USER_KEY, JSON.stringify(user));
  },
  /** 清理全部登录缓存。 */
  clear(): void {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(REFRESH_KEY);
    localStorage.removeItem(USER_KEY);
  },
};
