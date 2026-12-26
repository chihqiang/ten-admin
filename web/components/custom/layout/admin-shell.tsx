"use client";

import { Fragment, useCallback, useMemo, useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";

import { normalizeAppPath } from "@/lib/app-path";
import { useRouter } from "nextjs-toploader/app";
import {
  ChevronDown,
  GalleryVerticalEnd,
  KeyRound,
  LogOut,
  Menu as MenuToggleIcon,
  PanelLeftClose,
  PanelLeftOpen,
  UserRound,
} from "lucide-react";

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet";
import { SidebarNav } from "@/components/custom/layout/sidebar-nav";
import { ChangePasswordDialog } from "@/components/custom/auth/change-password-dialog";
import { RouteTabs } from "@/components/custom/layout/route-tabs";
import { ThemeToggle } from "@/theme/theme-toggle";
import { useDocumentTitle } from "@/hooks/use-document-title";
import { useLogout } from "@/hooks/use-logout";
import { findNavTrail, ROUTES, routeTitle, type NavNode } from "@/lib/nav";
import { buildVisibleNav } from "@/lib/permissions";
import { useAuthStore } from "@/lib/stores";
import { cn } from "@/lib/utils";

const SIDEBAR_COLLAPSED_KEY = "ten-admin-sidebar-collapsed";

function readSidebarCollapsed(): boolean {
  if (typeof window === "undefined") return false;
  try {
    return window.localStorage.getItem(SIDEBAR_COLLAPSED_KEY) === "1";
  } catch {
    return false;
  }
}

/** 管理台整体布局。 */
export function AdminShell({ children }: { children: React.ReactNode }) {
  const pathname = normalizeAppPath(usePathname());
  const permissions = useAuthStore((state) => state.permissions);
  const isSuper = useAuthStore((state) => state.isSuper);
  const navNodes = useMemo(() => buildVisibleNav(permissions, isSuper), [permissions, isSuper]);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [passwordOpen, setPasswordOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(readSidebarCollapsed);

  const toggleSidebar = useCallback(() => {
    const next = !sidebarCollapsed;
    setSidebarCollapsed(next);
    try {
      window.localStorage.setItem(SIDEBAR_COLLAPSED_KEY, next ? "1" : "0");
    } catch {
      // localStorage 不可用时只保留当前会话状态。
    }
  }, [sidebarCollapsed]);

  const trail = findNavTrail(navNodes, pathname);
  const pageTitle = trail.at(-1)?.name ?? routeTitle(pathname) ?? "控制台";

  useDocumentTitle(pageTitle);

  return (
    <div
      className={cn(
        "app-shell-bg bg-background relative min-h-svh transition-[grid-template-columns] duration-200 ease-out lg:grid",
        sidebarCollapsed
          ? "lg:grid-cols-[4.5rem_minmax(0,1fr)]"
          : "lg:grid-cols-[16.5rem_minmax(0,1fr)]"
      )}
    >
      <aside className="bg-sidebar/70 border-border/60 hidden border-r backdrop-blur-xl lg:block">
        <div className="sticky top-0 h-svh overflow-hidden">
          <SidebarContent nodes={navNodes} collapsed={sidebarCollapsed} />
        </div>
      </aside>

      <div className="flex min-h-svh min-w-0 flex-col">
        <header className="bg-background/70 border-border/60 sticky top-0 z-20 flex h-16 items-center gap-2 border-b px-4 shadow-[0_1px_3px_rgba(37,99,235,0.08)] backdrop-blur-xl md:gap-3 md:px-6">
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="rounded-lg lg:hidden"
            aria-label="打开导航"
            onClick={() => setMobileOpen(true)}
          >
            <MenuToggleIcon className="size-5" />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="hidden rounded-lg lg:inline-flex"
            aria-label={sidebarCollapsed ? "展开菜单" : "收起菜单"}
            aria-expanded={!sidebarCollapsed}
            title={sidebarCollapsed ? "展开菜单" : "收起菜单"}
            onClick={toggleSidebar}
          >
            {sidebarCollapsed ? (
              <PanelLeftOpen className="size-5" />
            ) : (
              <PanelLeftClose className="size-5" />
            )}
          </Button>

          <div className="min-w-0 flex-1">
            <Breadcrumb>
              <BreadcrumbList className="text-[13px]">
                <BreadcrumbItem className="text-muted-foreground hidden sm:inline-flex">
                  <span>控制台</span>
                </BreadcrumbItem>
                {trail.map((item, index) => (
                  <Fragment key={item.id}>
                    <BreadcrumbSeparator className={index === 0 ? "hidden sm:block" : "block"} />
                    <BreadcrumbItem>
                      {index === trail.length - 1 ? (
                        <BreadcrumbPage className="font-medium">{item.name}</BreadcrumbPage>
                      ) : (
                        <span className="text-muted-foreground">{item.name}</span>
                      )}
                    </BreadcrumbItem>
                  </Fragment>
                ))}
                {trail.length === 0 && (
                  <Fragment>
                    <BreadcrumbSeparator className="hidden sm:block" />
                    <BreadcrumbItem>
                      <BreadcrumbPage className="font-medium">{pageTitle}</BreadcrumbPage>
                    </BreadcrumbItem>
                  </Fragment>
                )}
              </BreadcrumbList>
            </Breadcrumb>
          </div>

          <ThemeToggle />
          <div className="bg-border mx-0.5 hidden h-5 w-px sm:block" />
          <UserMenu onChangePassword={() => setPasswordOpen(true)} />
        </header>

        <div className="bg-background/50 border-border/50 sticky top-16 z-10 border-b px-4 py-1.5 backdrop-blur-xl md:px-6">
          <RouteTabs />
        </div>

        <main className="w-full min-w-0 flex-1 p-4 md:p-6 lg:p-7">
          <div key={pathname} className="animate-in fade-in-0 w-full duration-200 motion-reduce:animate-none">
            {children}
          </div>
        </main>
      </div>

      <Sheet open={mobileOpen} onOpenChange={setMobileOpen}>
        <SheetContent side="left" className="w-72 p-0">
          <SheetTitle className="sr-only">导航</SheetTitle>
          <SidebarContent nodes={navNodes} onNavigate={() => setMobileOpen(false)} />
        </SheetContent>
      </Sheet>

      <ChangePasswordDialog open={passwordOpen} onOpenChange={setPasswordOpen} />
    </div>
  );
}

function SidebarContent({
  nodes,
  onNavigate,
  collapsed = false,
}: {
  nodes: NavNode[];
  onNavigate?: () => void;
  collapsed?: boolean;
}) {
  return (
    <div className="from-blue-500/[0.07] via-background to-emerald-400/[0.05] dark:from-primary/10 dark:via-sidebar dark:to-emerald-400/[0.04] flex h-full flex-col bg-gradient-to-b">
      <div
        className={cn(
          "flex h-16 items-center border-b border-border/70",
          collapsed ? "justify-center px-2" : "px-4"
        )}
      >
        <Link
          href={ROUTES.dashboard}
          onClick={onNavigate}
          title={collapsed ? "Ten Admin" : undefined}
          className="group flex items-center gap-2.5"
        >
          <span className="brand-gradient flex size-9 shrink-0 items-center justify-center rounded-xl text-white shadow-lg shadow-blue-600/25 transition-transform group-hover:scale-[1.05]">
            <GalleryVerticalEnd className="size-4" />
          </span>
          {collapsed ? null : (
            <span className="flex flex-col leading-none">
              <span className="text-sm font-semibold tracking-tight">Ten Admin</span>
              <span className="text-muted-foreground mt-1 text-[10px]">管理控制台</span>
            </span>
          )}
        </Link>
      </div>

      <div className={cn("flex-1 overflow-y-auto py-4", collapsed ? "px-2" : "px-3")}>
        <SidebarNav nodes={nodes} onNavigate={onNavigate} collapsed={collapsed} />
      </div>

      {collapsed ? (
        <div className="text-muted-foreground flex items-center justify-center border-t border-border/70 py-3 text-[11px]">
          <span className="bg-muted/60 rounded-full border px-1.5 py-0.5 font-mono text-[10px]">v0.1</span>
        </div>
      ) : (
        <div className="text-muted-foreground flex items-center justify-between border-t border-border/70 px-4 py-3 text-[11px]">
          <span className="flex items-center gap-1.5">
            <span className="brand-gradient size-1.5 rounded-full" />
            Ten Admin
          </span>
          <span className="bg-muted/60 rounded-full border px-1.5 py-0.5 font-mono text-[10px]">v0.1</span>
        </div>
      )}
    </div>
  );
}

function UserMenu({ onChangePassword }: { onChangePassword: () => void }) {
  const router = useRouter();
  const account = useAuthStore((state) => state.account);
  const { signOut, pending } = useLogout();

  const displayName = account?.nickname || account?.username || "账号";
  const initials = displayName.slice(0, 1).toUpperCase();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          className="hover:bg-muted/70 h-10 gap-2 rounded-full border border-transparent px-1.5 transition-colors hover:border-border/70 sm:pr-2.5"
        >
          <Avatar className="size-7">
            {account?.avatar ? <AvatarImage src={account.avatar} alt={displayName} /> : null}
            <AvatarFallback className="bg-primary/10 text-primary text-xs font-semibold">
              {initials}
            </AvatarFallback>
          </Avatar>
          <span className="hidden max-w-28 truncate text-sm font-medium sm:inline">
            {displayName}
          </span>
          <ChevronDown className="text-muted-foreground hidden size-3.5 sm:block" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuLabel className="font-normal">
          <div className="flex flex-col gap-1">
            <span className="truncate text-sm font-medium">{displayName}</span>
            <span className="text-muted-foreground truncate text-xs">
              {account?.username}
            </span>
          </div>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={() => router.push(ROUTES.profile)}>
          <UserRound className="size-4" />
          个人中心
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={onChangePassword}>
          <KeyRound className="size-4" />
          修改密码
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          variant="destructive"
          disabled={pending}
          onSelect={() => void signOut()}
        >
          <LogOut className="size-4" />
          {pending ? "退出中..." : "退出登录"}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
