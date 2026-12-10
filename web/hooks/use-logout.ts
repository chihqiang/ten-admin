"use client";

import { useState } from "react";
import { useRouter } from "nextjs-toploader/app";
import { toast } from "sonner";

import { logout as logoutRequest } from "@/api/auth";
import { resetAuthSession } from "@/lib/session";
import { ROUTES } from "@/types/route";

/** 退出登录并清理缓存。 */
export function useLogout() {
  const router = useRouter();
  const [pending, setPending] = useState(false);

  const signOut = async (redirectTo?: string) => {
    setPending(true);
    try {
      await logoutRequest();
    } catch {
      // The local session must be cleared even if the server call fails.
    } finally {
      resetAuthSession();
      setPending(false);
      toast.success("已退出登录");
      if (redirectTo) {
        window.location.assign(redirectTo);
        return;
      }
      router.replace(ROUTES.login);
    }
  };

  return { signOut, pending };
}
