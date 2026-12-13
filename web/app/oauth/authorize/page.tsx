"use client";

import { Suspense } from "react";
import { usePathname, useSearchParams } from "next/navigation";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Loader2, ShieldCheck } from "lucide-react";
import { toast } from "sonner";

import { authorizeOAuth } from "@/api/oauth";
import { ApiError } from "@/lib/client";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { LoginForm } from "@/components/custom/login/login-form";
import { useAuthHydrated } from "@/hooks/use-auth-hydrated";
import { useAuthStore } from "@/lib/stores";
import { LoadingState } from "@/components/common/loading-state";

function AuthorizeContent() {
  const params = useSearchParams();
  const query = {
    clientId: params.get("client_id") ?? "",
    redirectUri: params.get("redirect_uri") ?? "",
    responseType: params.get("response_type") ?? "code",
    scope: params.get("scope") ?? "",
    state: params.get("state") ?? undefined,
    codeChallenge: params.get("code_challenge") ?? undefined,
    codeChallengeMethod: params.get("code_challenge_method") ?? undefined,
    nonce: params.get("nonce") ?? undefined,
  };
  const consent = useQuery({
    queryKey: ["oauth-authorize", query],
    queryFn: () => authorizeOAuth(query),
    enabled: Boolean(query.clientId && query.redirectUri),
    retry: false,
  });
  const approve = useMutation({
    mutationFn: () => authorizeOAuth({
      ...query,
      consented: true,
      consentToken: consent.data?.consentToken,
    }),
    onSuccess: (result) => {
      if (result.redirectUrl) {
        window.location.assign(result.redirectUrl);
        return;
      }
      // 确认令牌过期时会重新要求确认，刷新后让用户再点一次。
      if (result.consentRequired) {
        toast.info("授权确认已过期，请重试");
        void consent.refetch();
      }
    },
    onError: (error) => {
      toast.error("授权失败", { description: error instanceof ApiError ? error.message : "请稍后重试" });
    },
  });

  if (!query.clientId || !query.redirectUri) {
    return <div className="text-destructive py-16 text-center text-sm">缺少 OAuth2 授权参数。</div>;
  }
  if (consent.isPending) return <LoadingState label="加载授权信息..." />;
  if (consent.isError) {
    const message = consent.error instanceof ApiError ? consent.error.message : "授权信息加载失败";
    return <div className="text-destructive py-16 text-center text-sm">{message}</div>;
  }
  const scopes = consent.data.scopes ?? [];
  return (
    <div className="mx-auto max-w-lg py-10">
      <Card>
        <CardHeader>
          <div className="bg-brand-50 text-brand-600 grid size-11 place-items-center rounded-xl"><ShieldCheck className="size-5" /></div>
          <CardTitle className="mt-4">授权登录</CardTitle>
          <p className="text-muted-foreground text-sm">应用「{consent.data.clientName ?? query.clientId}」请求访问你的账户。</p>
        </CardHeader>
        <CardContent className="space-y-5">
          <div className="rounded-xl border p-4">
            <div className="text-sm font-medium">申请权限</div>
            <div className="mt-3 flex flex-wrap gap-2">
              {scopes.map((scope) => <span key={scope} className="bg-muted rounded-full px-2.5 py-1 text-xs">{scope}</span>)}
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => window.history.back()}>取消</Button>
            <Button disabled={approve.isPending} onClick={() => approve.mutate()}>
              {approve.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
              同意授权
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

function AuthorizeGate() {
  const auth = useAuthStore();
  const hydrated = useAuthHydrated();
  const pathname = usePathname();
  const params = useSearchParams();
  if (!hydrated) return <LoadingState label="加载登录状态..." />;
  if (!auth.token) {
    const redirectTo = `${pathname}?${params.toString()}`;
    return (
      <div className="mx-auto max-w-md px-4 py-12">
        <Card>
          <CardHeader>
            <CardTitle>登录后继续授权</CardTitle>
            <p className="text-muted-foreground text-sm">授权前需要确认你的账户身份。</p>
          </CardHeader>
          <CardContent><LoginForm redirectTo={redirectTo} /></CardContent>
        </Card>
      </div>
    );
  }
  return <AuthorizeContent />;
}

export default function OAuthAuthorizePage() {
  return (
    <Suspense fallback={<LoadingState label="加载授权信息..." />}>
      <AuthorizeGate />
    </Suspense>
  );
}
