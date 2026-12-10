"use client";

import { useQuery } from "@tanstack/react-query";

import { getSiteConfig } from "@/api/auth";

/** 站点公开配置；登录页和 Passkey 设置共用同一份缓存。 */
export function useSiteConfig() {
  return useQuery({
    queryKey: ["site", "config"],
    queryFn: getSiteConfig,
    staleTime: 5 * 60_000,
  });
}
