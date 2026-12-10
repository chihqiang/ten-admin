"use client";

import { useAuthStore } from "@/lib/stores";

/** 判断是否拥有指定权限；业务权限码也走同一个判断。 */
export function usePermission(permission: string) {
  return useAuthStore((state) => state.hasPermission(permission));
}

/** 判断是否拥有任意一个权限。 */
export function useAnyPermission(permissions: readonly string[]) {
  return useAuthStore((state) =>
    permissions.some((permission) => state.hasPermission(permission))
  );
}
