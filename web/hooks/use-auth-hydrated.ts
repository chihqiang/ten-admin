"use client";

import { useEffect, useState } from "react";

import { useAuthStore } from "@/lib/stores";

/**
 * 等待 Zustand persist 完成水合。
 *
 * localStorage 被禁用、旧数据损坏或存储写入异常时，persist 可能永远不触发
 * onFinishHydration。这里加一个兜底超时，保证应用至少能以内存态继续使用，
 * 而不是卡在“正在加载账号信息”。
 */
export function useAuthHydrated() {
  const [hydrated, setHydrated] = useState(false);

  useEffect(() => {
    let active = true;
    const finish = () => {
      if (active) setHydrated(true);
    };

    if (useAuthStore.persist.hasHydrated()) {
      const timer = window.setTimeout(finish, 0);
      return () => {
        active = false;
        window.clearTimeout(timer);
      };
    }

    const unsubscribe = useAuthStore.persist.onFinishHydration(finish);
    const fallback = window.setTimeout(finish, 1500);
    return () => {
      active = false;
      unsubscribe();
      window.clearTimeout(fallback);
    };
  }, []);

  return hydrated;
}
