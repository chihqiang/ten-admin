"use client";

import { useEffect } from "react";
import Link from "next/link";
import { useRouter } from "nextjs-toploader/app";
import {
  GalleryVerticalEnd,
  Gauge,
  ShieldCheck,
  Sparkles,
  Users,
} from "lucide-react";

import { LoginForm } from "@/components/custom/login/login-form";
import { ThemeToggle } from "@/theme/theme-toggle";
import { ROUTES } from "@/lib/nav";
import { resolveLoginTarget } from "@/lib/app-path";
import { useAuthHydrated } from "@/hooks/use-auth-hydrated";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { useAuthStore } from "@/lib/stores";

const features = [
  {
    icon: ShieldCheck,
    title: "细粒度权限",
    description: "角色、权限、数据范围一体化控制。",
  },
  {
    icon: Gauge,
    title: "可观测运行",
    description: "登录审计、在线会话、系统状态集中查看。",
  },
  {
    icon: Users,
    title: "账号全生命周期",
    description: "从创建、授权到禁用，操作全程留痕。",
  },
];

export default function LoginPage() {
  const router = useRouter();
  const token = useAuthStore((state) => state.token);
  const hydrated = useAuthHydrated();

  useDocumentTitle("登录");

  useEffect(() => {
    if (hydrated && token) {
      const redirect = new URLSearchParams(window.location.search).get("redirect");
      router.replace(resolveLoginTarget(redirect));
    }
  }, [hydrated, token, router]);

  if (hydrated && token) {
    return null;
  }

  return (
    <div className="grid min-h-svh lg:grid-cols-[minmax(0,1fr)_minmax(0,1.08fr)]">
      <main className="relative flex min-h-svh flex-col p-6 md:p-10">
        <header className="flex items-center justify-between">
          <Link href={ROUTES.dashboard} className="flex items-center gap-2.5 font-medium">
            <span className="brand-gradient flex size-9 items-center justify-center rounded-xl text-white shadow-lg shadow-blue-600/25">
              <GalleryVerticalEnd className="size-4" />
            </span>
            <span className="flex flex-col leading-none">
              <span className="text-sm font-semibold tracking-tight">Ten Admin</span>
              <span className="text-muted-foreground mt-1 text-[11px]">管理控制台</span>
            </span>
          </Link>
          <ThemeToggle />
        </header>

        <div className="flex flex-1 items-center justify-center py-10">
          <div className="w-full max-w-sm">
            <LoginForm />
          </div>
        </div>

        <footer className="text-muted-foreground flex items-center justify-between text-xs">
          <span>© {new Date().getFullYear()} Ten Admin</span>
          <span className="hidden sm:inline">安全 · 稳定 · 可审计</span>
        </footer>
      </main>

      <aside className="relative hidden overflow-hidden bg-[#0a1024] text-white lg:flex lg:flex-col lg:justify-between">
        <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_15%_10%,rgba(37,99,235,0.5),transparent_42%),radial-gradient(circle_at_85%_75%,rgba(59,130,246,0.35),transparent_44%),radial-gradient(circle_at_60%_105%,rgba(35,184,148,0.22),transparent_40%)]" />
        <div className="pointer-events-none absolute inset-0 opacity-[0.12] [background-image:linear-gradient(to_right,rgba(255,255,255,.35)_1px,transparent_1px),linear-gradient(to_bottom,rgba(255,255,255,.35)_1px,transparent_1px)] [background-size:36px_36px] [mask-image:radial-gradient(circle_at_50%_40%,black,transparent_75%)]" />
        <div className="pointer-events-none absolute -top-24 -right-24 size-72 rounded-full border border-white/10 bg-white/[0.03]" />
        <div className="pointer-events-none absolute top-24 right-10 size-40 rounded-full border border-white/10 bg-white/[0.02]" />

        <div className="relative z-10 flex items-center gap-2 px-10 pt-10 text-sm text-white/70">
          <Sparkles className="size-4" />
          <span>Ten Admin · Secure by default</span>
        </div>

        <div className="relative z-10 max-w-xl px-10">
          <h1 className="text-4xl leading-tight font-semibold tracking-tight xl:text-5xl">
            让管理回归简单，
            <br />
            让安全成为默认。
          </h1>
          <p className="mt-5 max-w-md text-sm leading-6 text-white/60">
            一套面向团队的现代化后台：清晰的数据权限、完整的审计链路和可扩展的系统能力。
          </p>

          <div className="mt-10 space-y-5">
            {features.map(({ icon: Icon, title, description }) => (
              <div key={title} className="flex gap-3.5">
                <div className="flex size-9 shrink-0 items-center justify-center rounded-lg border border-white/15 bg-gradient-to-br from-white/15 to-white/5 shadow-inner">
                  <Icon className="size-4 text-white/90" />
                </div>
                <div>
                  <p className="text-sm font-medium">{title}</p>
                  <p className="mt-1 text-sm text-white/50">{description}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="relative z-10 border-t border-white/10 px-10 py-8">
          <p className="text-sm leading-6 text-white/50">
            “把复杂的权限和审计留在后台，把简单留给每一位使用者。”
          </p>
        </div>
      </aside>
    </div>
  );
}
