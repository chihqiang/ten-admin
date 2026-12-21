"use client";

import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { usePathname, useSearchParams } from "next/navigation";
import { useMutation, useQuery } from "@tanstack/react-query";
import {
  AlertCircle,
  Check,
  GalleryVerticalEnd,
  Loader2,
  LockKeyhole,
  RefreshCw,
  ShieldCheck,
  UserRound,
} from "lucide-react";
import { toast } from "sonner";

import { authorizeOAuth } from "@/api/oauth";
import { ApiError } from "@/lib/client";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { LoginForm } from "@/components/custom/login/login-form";
import { LoadingState } from "@/components/common/loading-state";
import { useAuthHydrated } from "@/hooks/use-auth-hydrated";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { useAuthStore } from "@/lib/stores";
import { ThemeToggle } from "@/theme/theme-toggle";
import { ROUTES } from "@/types/route";

const SCOPE_META: Record<string, { label: string; description: string }> = {
  openid: { label: "身份标识", description: "用于确认你的唯一身份。" },
  "account:profile": { label: "基本资料", description: "读取后台账号的昵称与用户名。" },
  "account:email": { label: "邮箱地址", description: "读取后台账号绑定的邮箱。" },
  profile: { label: "个人资料", description: "读取昵称、头像等公开资料。" },
  email: { label: "邮箱地址", description: "读取账号绑定的邮箱。" },
  phone: { label: "手机号", description: "读取账号绑定的手机号。" },
  checkin: { label: "签到信息", description: "读取会员签到相关记录。" },
  "assets:read": { label: "资产信息（只读）", description: "查看账户资产与流水。" },
  "addresses:read": { label: "收货地址（只读）", description: "查看已保存的收货地址。" },
  "addresses:write": { label: "编辑收货地址", description: "新增、修改或删除收货地址。" },
};

function AuthorizeState({
  title,
  description,
  action,
}: {
  title: string;
  description: string;
  action?: ReactNode;
}) {
  return (
    <Card className="gap-0 rounded-2xl py-8 shadow-lg shadow-black/[0.03]">
      <CardContent className="flex flex-col items-center gap-4 px-6 text-center">
        <div className="bg-destructive/10 text-destructive flex size-12 items-center justify-center rounded-2xl">
          <AlertCircle className="size-5" />
        </div>
        <div>
          <h1 className="text-lg font-semibold tracking-tight">{title}</h1>
          <p className="text-muted-foreground mt-1.5 text-sm leading-6">{description}</p>
        </div>
        {action}
      </CardContent>
    </Card>
  );
}

function AuthorizeContent() {
  const params = useSearchParams();
  const account = useAuthStore((state) => state.account);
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
    return (
      <div className="w-full max-w-md">
        <AuthorizeState title="授权请求无效" description="缺少必要的 OAuth2 授权参数，请返回应用重新发起授权。" />
      </div>
    );
  }
  if (consent.isPending) {
    return <LoadingState label="加载授权信息..." className="py-24" />;
  }
  if (consent.isError) {
    const message = consent.error instanceof ApiError ? consent.error.message : "授权信息加载失败";
    return (
      <div className="w-full max-w-md">
        <AuthorizeState
          title="无法加载授权请求"
          description={message}
          action={(
            <Button variant="outline" onClick={() => void consent.refetch()}>
              <RefreshCw className="size-4" />
              重试
            </Button>
          )}
        />
      </div>
    );
  }

  const clientName = consent.data.clientName ?? query.clientId;
  const scopes = consent.data.scopes ?? [];
  const accountName = account?.nickname || account?.username || "当前账号";
  const accountInitial = accountName.slice(0, 1).toUpperCase();

  return (
    <div className="w-full max-w-lg">
      <Card className="gap-0 overflow-hidden rounded-2xl py-0 shadow-lg shadow-black/[0.03]">
        <div className="bg-muted/30 border-b px-6 py-6 sm:px-7">
          <div className="flex items-start justify-between gap-4">
            <div className="min-w-0 space-y-3">
              <div className="text-muted-foreground bg-background inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-medium">
                <ShieldCheck className="text-primary size-3.5" />
                OAuth 2.0 授权
              </div>
              <div>
                <h1 className="text-xl font-semibold tracking-tight">授权登录</h1>
                <p className="text-muted-foreground mt-1.5 text-sm leading-6">
                  应用 <span className="text-foreground font-medium">「{clientName}」</span> 请求访问你的账户。
                </p>
              </div>
            </div>
            <div className="bg-primary/10 text-primary flex size-12 shrink-0 items-center justify-center rounded-2xl">
              <ShieldCheck className="size-6" />
            </div>
          </div>
        </div>

        <CardContent className="space-y-6 px-6 py-6 sm:px-7">
          {account ? (
            <div className="bg-muted/30 flex items-center gap-3 rounded-xl border p-3.5">
              <div className="bg-primary/10 text-primary flex size-9 shrink-0 items-center justify-center rounded-full text-sm font-semibold">
                {accountInitial || <UserRound className="size-4" />}
              </div>
              <div className="min-w-0 flex-1">
                <div className="text-muted-foreground text-[11px]">当前授权账号</div>
                <div className="truncate text-sm font-medium">{accountName}</div>
                {account.username && account.username !== accountName ? (
                  <div className="text-muted-foreground truncate text-xs">{account.username}</div>
                ) : null}
              </div>
              <span className="text-muted-foreground bg-background rounded-full border px-2.5 py-1 text-[11px] font-medium">
                已登录
              </span>
            </div>
          ) : null}

          <div>
            <div className="flex items-center justify-between gap-3">
              <div>
                <h2 className="text-sm font-medium">申请权限</h2>
                <p className="text-muted-foreground mt-0.5 text-xs">同意后应用将获得以下访问权限</p>
              </div>
              <span className="text-muted-foreground bg-muted rounded-full px-2.5 py-1 text-[11px] font-medium">
                {scopes.length} 项
              </span>
            </div>
            <ul className="mt-3 space-y-2">
              {scopes.map((scope) => {
                const meta = SCOPE_META[scope] ?? { label: scope, description: "应用请求访问此权限。" };
                return (
                  <li key={scope} className="bg-background flex items-start gap-3 rounded-xl border p-3.5">
                    <span className="bg-primary/10 text-primary mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg">
                      <Check className="size-4" />
                    </span>
                    <div className="min-w-0">
                      <div className="text-sm font-medium">{meta.label}</div>
                      <p className="text-muted-foreground mt-0.5 text-xs leading-5">{meta.description}</p>
                      <code className="text-muted-foreground/80 mt-1 inline-block font-mono text-[11px]">{scope}</code>
                    </div>
                  </li>
                );
              })}
            </ul>
          </div>

          <div className="bg-muted/40 text-muted-foreground flex items-start gap-2 rounded-xl px-3.5 py-3 text-xs leading-5">
            <LockKeyhole className="mt-0.5 size-3.5 shrink-0" />
            <p>授权后应用可访问上述信息；你可以随时在控制台撤销授权。</p>
          </div>

          <div className="flex flex-col-reverse gap-2 sm:flex-row">
            <Button
              variant="outline"
              size="lg"
              className="sm:flex-1"
              onClick={() => window.history.back()}
              disabled={approve.isPending}
            >
              取消
            </Button>
            <Button
              size="lg"
              className="sm:flex-1"
              disabled={approve.isPending}
              onClick={() => approve.mutate()}
            >
              {approve.isPending ? <Loader2 className="size-4 animate-spin" /> : <ShieldCheck className="size-4" />}
              {approve.isPending ? "授权中..." : "同意授权"}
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
  if (!hydrated) return <LoadingState label="加载登录状态..." className="py-24" />;
  if (!auth.token) {
    const redirectTo = `${pathname}?${params.toString()}`;
    return (
      <div className="w-full max-w-md">
        <div className="bg-card text-card-foreground rounded-2xl border p-6 shadow-lg shadow-black/[0.03] sm:p-8">
          <div className="bg-muted/40 mb-7 flex items-start gap-3 rounded-xl border p-3.5">
            <span className="bg-primary/10 text-primary flex size-9 shrink-0 items-center justify-center rounded-lg">
              <ShieldCheck className="size-4" />
            </span>
            <div className="min-w-0">
              <p className="text-sm font-medium">OAuth 2.0 授权请求</p>
              <p className="text-muted-foreground mt-1 text-xs leading-5">登录后将确认是否同意应用访问你的账户。</p>
            </div>
          </div>
          <LoginForm redirectTo={redirectTo} />
        </div>
      </div>
    );
  }
  return <AuthorizeContent />;
}

export default function OAuthAuthorizePage() {
  useDocumentTitle("授权登录");

  return (
    <div className="relative flex min-h-svh flex-col overflow-hidden">
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(circle_at_top,rgba(120,120,120,0.14),transparent_45%)]"
      />
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 -z-10 opacity-[0.04] [background-image:linear-gradient(to_right,currentColor_1px,transparent_1px),linear-gradient(to_bottom,currentColor_1px,transparent_1px)] [background-size:32px_32px]"
      />

      <header className="mx-auto flex w-full max-w-5xl items-center justify-between px-6 py-6">
        <Link href={ROUTES.login} className="flex items-center gap-2.5 font-medium">
          <span className="bg-primary text-primary-foreground flex size-9 items-center justify-center rounded-xl shadow-sm">
            <GalleryVerticalEnd className="size-4" />
          </span>
          <span className="flex flex-col leading-none">
            <span className="text-sm font-semibold tracking-tight">Ten Admin</span>
            <span className="text-muted-foreground mt-1 text-[11px]">授权中心</span>
          </span>
        </Link>
        <ThemeToggle />
      </header>

      <main className="relative flex flex-1 items-center justify-center px-4 pb-10 sm:px-6">
        <Suspense fallback={<LoadingState label="加载授权信息..." className="py-24" />}>
          <AuthorizeGate />
        </Suspense>
      </main>

      <footer className="text-muted-foreground flex items-center justify-center gap-1.5 px-6 py-6 text-xs">
        <LockKeyhole className="size-3.5" />
        仅在你确认后才会向应用授予权限
      </footer>
    </div>
  );
}
