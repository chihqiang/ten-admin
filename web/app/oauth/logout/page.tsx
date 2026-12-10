"use client";

import { Suspense, useEffect, useRef, useState } from "react";
import { useSearchParams } from "next/navigation";
import { useRouter } from "nextjs-toploader/app";
import { Loader2 } from "lucide-react";

import { validateOAuthLogout } from "@/api/oauth";
import { useLogout } from "@/hooks/use-logout";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { LoadingState } from "@/components/common/loading-state";

function LogoutContent() {
  const params = useSearchParams();
  const router = useRouter();
  const { signOut } = useLogout();
  const [error, setError] = useState("");
  const started = useRef(false);

  useEffect(() => {
    if (started.current) return;
    started.current = true;
    const clientID = params.get("client_id") ?? "";
    const redirectURI = params.get("post_logout_redirect_uri") ?? "";
    const state = params.get("state");
    const run = async () => {
      if (!clientID) {
        await signOut();
        return;
      }
      try {
        await validateOAuthLogout(clientID, redirectURI);
      } catch {
        setError("登出回跳地址无效，已停止跳转。");
        return;
      }
      let target = redirectURI;
      if (target && state) {
        const url = new URL(target);
        url.searchParams.set("state", state);
        target = url.toString();
      }
      await signOut(target || undefined);
    };
    void run();
  }, [params, signOut]);

  if (error) {
    return (
      <div className="mx-auto max-w-md px-4 py-16">
        <Card>
          <CardHeader><CardTitle>无法退出登录</CardTitle></CardHeader>
          <CardContent className="space-y-4">
            <p className="text-muted-foreground text-sm">{error}</p>
            <Button onClick={() => router.replace("/login")}>返回登录页</Button>
          </CardContent>
        </Card>
      </div>
    );
  }
  return <LoadingState label="正在退出登录..." />;
}

export default function OAuthLogoutPage() {
  return (
    <div className="text-muted-foreground flex min-h-svh items-center justify-center gap-2 text-sm">
      <Suspense fallback={<><Loader2 className="size-4 animate-spin" /> 正在退出登录...</>}>
        <LogoutContent />
      </Suspense>
    </div>
  );
}
