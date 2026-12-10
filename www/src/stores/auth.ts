import { computed, ref } from "vue";
import { defineStore } from "pinia";

import { authApi } from "@/api/auth";
import { ApiError } from "@/lib/client";
import { authStorage } from "@/lib/auth-storage";
import type { LoginResult, User } from "@/api/auth";

/**
 * 用户登录态。
 *
 * 负责 localStorage 恢复、登录/退出、资料刷新和登录态失效清理。
 */
export const useAuthStore = defineStore("auth", () => {
  /** 访问令牌。 */
  const token = ref(authStorage.token());
  /** 刷新令牌。 */
  const refreshToken = ref(authStorage.refreshToken());
  /** 当前用户资料。 */
  const user = ref<User | null>(authStorage.user<User>());
  /** 是否已从 localStorage 恢复。 */
  const hydrated = ref(false);
  /** 登录请求状态。 */
  const loading = ref(false);

  const isAuthenticated = computed(() => Boolean(token.value));
  const displayName = computed(() => user.value?.nickname || user.value?.username || "用户");

  function applySession(result: LoginResult) {
    token.value = result.token;
    refreshToken.value = result.refreshToken;
    user.value = result.user;
    authStorage.save(result.token, result.refreshToken, result.user);
  }

  function setUser(next: User) {
    user.value = next;
    authStorage.saveUser(next);
  }

  function clear() {
    token.value = "";
    refreshToken.value = "";
    user.value = null;
    authStorage.clear();
  }

  /** 恢复本地会话；只执行一次。 */
  function hydrate() {
    if (hydrated.value) return;
    token.value = authStorage.token();
    refreshToken.value = authStorage.refreshToken();
    user.value = authStorage.user<User>();
    hydrated.value = true;
  }

  /** 登录并持久化会话。 */
  async function login(username: string, password: string, captchaId?: string, captchaCode?: string) {
    loading.value = true;
    try {
      const result = await authApi.login(username, password, captchaId, captchaCode);
      applySession(result);
      return result;
    } finally {
      loading.value = false;
    }
  }

  /** 重新拉取当前用户资料；401 时清理登录态。 */
  async function refreshProfile() {
    if (!token.value) return null;
    try {
      const profile = await authApi.profile();
      setUser(profile);
      return profile;
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) clear();
      throw error;
    }
  }

  /** 退出登录，无论接口是否成功都清理本地会话。 */
  async function logout() {
    try {
      if (token.value) await authApi.logout();
    } finally {
      clear();
    }
  }

  return {
    token, refreshToken, user, hydrated, loading,
    isAuthenticated, displayName,
    hydrate, login, logout, refreshProfile, setUser, clear,
  };
});
