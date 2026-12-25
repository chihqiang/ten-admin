import { create } from "zustand";
import { createJSONStorage, persist, type StateStorage } from "zustand/middleware";

import type { Account, LoginResult, ProfileResult } from "@/api/auth";

/** 与 lib/session.ts 的 AUTH_STORAGE_KEY 一致；这里使用字面量避免与 session.ts 循环依赖。 */
const AUTH_STORAGE_KEY = "ten-admin-auth";

interface AuthState {
  token: string | null;
  refreshToken: string | null;
  expiresAt: string | null;
  account: Account | null;
  roles: string[];
  permissions: string[];
  isSuper: boolean;
  profileLoaded: boolean;
  setSession: (session: LoginResult) => void;
  updateSession: (session: LoginResult) => void;
  setProfile: (profile: ProfileResult) => void;
  setAccount: (account: Account) => void;
  logout: () => void;
  hasPermission: (permission: string) => boolean;
}

const noopStorage: StateStorage = {
  getItem: () => null,
  setItem: () => undefined,
  removeItem: () => undefined,
};

const initialState = {
  token: null,
  refreshToken: null,
  expiresAt: null,
  account: null,
  roles: [] as string[],
  permissions: [] as string[],
  isSuper: false,
  profileLoaded: false,
};

/** 全局登录态 store，持久化 token、账号、角色与权限。 */
export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      ...initialState,
      setSession: (session) =>
        set({
          token: session.token,
          refreshToken: session.refreshToken,
          expiresAt: session.expiresAt,
          account: session.account,
          roles: [],
          permissions: [],
          isSuper: false,
          profileLoaded: false,
        }),
      updateSession: (session) =>
        set({
          token: session.token,
          refreshToken: session.refreshToken,
          expiresAt: session.expiresAt,
          account: session.account,
        }),
      setProfile: (profile) =>
        set({
          account: profile.account,
          roles: profile.roles ?? [],
          permissions: profile.permissions ?? [],
          isSuper: profile.super,
          profileLoaded: true,
        }),
      setAccount: (account) => set({ account }),
      logout: () => set(initialState),
      hasPermission: (permission) => {
        if (!permission) return true;
        const state = get();
        // 与后端一致：超级角色绕过权限码校验。
        if (state.isSuper) return true;
        return state.permissions.includes(permission);
      },
    }),
    {
      name: AUTH_STORAGE_KEY,
      storage: createJSONStorage(() =>
        typeof window === "undefined" ? noopStorage : window.localStorage
      ),
      partialize: ({ token, refreshToken, expiresAt, account }) => ({
        token,
        refreshToken,
        expiresAt,
        account,
      }),
      // 旧结构或损坏的 JSON 不应让水合永久挂起；清理后按空会话继续。
      onRehydrateStorage: () => (_state, error) => {
        if (error && typeof window !== "undefined") {
          window.localStorage.removeItem(AUTH_STORAGE_KEY);
        }
      },
    }
  )
);