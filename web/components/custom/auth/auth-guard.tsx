"use client";

import { useEffect } from "react";
import { usePathname } from "next/navigation";

import { normalizeAppPath } from "@/lib/app-path";
import { useRouter } from "nextjs-toploader/app";
import { useQuery } from "@tanstack/react-query";
import { Loader2, RotateCw } from "lucide-react";

import { getProfile } from "@/api/auth";
import { ChangePasswordDialog } from "@/components/custom/auth/change-password-dialog";
import { NoPermissionView } from "@/components/custom/error/no-permission-view";
import { Button } from "@/components/ui/button";
import { useAuthHydrated } from "@/hooks/use-auth-hydrated";
import { ROUTES } from "@/types/route";
import { canAccessPath } from "@/lib/permissions";
import { useAuthStore } from "@/lib/stores";

/** 登录态与路由权限守卫。 */
export function AuthGuard({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = normalizeAppPath(usePathname());
  const hydrated = useAuthHydrated();
  const token = useAuthStore((state) => state.token);
  const account = useAuthStore((state) => state.account);
  const profileLoaded = useAuthStore((state) => state.profileLoaded);
  const permissions = useAuthStore((state) => state.permissions);
  const isSuper = useAuthStore((state) => state.isSuper);

  const profileQuery = useQuery({
    queryKey: ["auth", "profile", token],
    queryFn: async () => {
      const profile = await getProfile();
      useAuthStore.getState().setProfile(profile);
      return profile;
    },
    enabled: hydrated && Boolean(token),
    staleTime: 60_000,
    retry: 1,
  });

  useEffect(() => {
    if (hydrated && !token) {
      const redirectPath = pathname === ROUTES.home ? ROUTES.dashboard : pathname;
      const redirect = `${redirectPath}${window.location.search}`;
      router.replace(`${ROUTES.login}?redirect=${encodeURIComponent(redirect)}`);
    }
  }, [hydrated, token, router, pathname]);

  const activeAccount = profileQuery.data?.account ?? account;
  const mustChangePassword = Boolean(activeAccount?.mustChangePassword);

  if (!hydrated || (!token && hydrated)) {
    return <GuardLoading />;
  }

  if (!profileLoaded && profileQuery.isError) {
    return (
      <div className="flex min-h-svh items-center justify-center p-6">
        <div className="flex max-w-sm flex-col items-center gap-4 text-center">
          <div className="bg-destructive/10 text-destructive flex size-11 items-center justify-center rounded-full">
            <RotateCw className="size-5" />
          </div>
          <div className="space-y-1">
            <h1 className="text-lg font-semibold">账号信息加载失败</h1>
            <p className="text-muted-foreground text-sm">
              请检查网络或稍后重试。
            </p>
          </div>
          <Button type="button" variant="outline" onClick={() => profileQuery.refetch()}>
            重新加载
          </Button>
        </div>
      </div>
    );
  }

  if (!profileLoaded) {
    return <GuardLoading />;
  }

  const content = isSuper || canAccessPath(pathname, permissions) ? (
    children
  ) : (
    <NoPermissionView />
  );

  if (mustChangePassword) {
    return (
      <>
        {content}
        <ChangePasswordDialog open forced onOpenChange={() => undefined} />
      </>
    );
  }

  return <>{content}</>;
}

function GuardLoading() {
  return (
    <div className="flex min-h-svh items-center justify-center">
      <div className="text-muted-foreground flex items-center gap-2 text-sm">
        <Loader2 className="size-4 animate-spin" />
        正在加载账号信息...
      </div>
    </div>
  );
}
